// Package httpserver is the HTTP front of Gonzo: routing under an optional
// base path, the embedded UI, health probes, request logging and panic
// recovery. It uses only the standard library (GONZBD-ADR-7).
//
// # Health endpoints
//
// The probes are served at /healthz/... and, when a BaseURL is set, also at
// BaseURL/healthz/..., so a reverse proxy and an orchestrator can each reach
// them. Every response is JSON of the form {"status":"..."}.
//
//	/healthz/startup  503 {"status":"starting"} until MarkStarted, then 200 {"status":"ok"}.
//	                  Use it as a startup probe: Gonzo marks it as soon as the
//	                  listener runs (config valid, state lock held), before the
//	                  store's migrations and startup reconciliation, so a long
//	                  migration is not mistaken for a hung start. /ready covers those.
//	/healthz/live     200 {"status":"ok"} for as long as the process can serve
//	                  requests. It never depends on other state; a failing
//	                  liveness probe means the process should be restarted.
//	/healthz/ready    503 {"status":"not_ready"} until SetReady(true), 200
//	                  {"status":"ok"} after, and 503 again after SetReady(false)
//	                  (for example while shutting down). Use it to gate traffic.
package httpserver

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const shutdownTimeout = 15 * time.Second

// Options configure a Server.
type Options struct {
	Addr    string
	BaseURL string // path prefix: "" or e.g. "/gonzo"
	Logger  *slog.Logger
	UI      http.Handler // mounted at BaseURL + "/"; nil serves no UI
	// TrustedProxies are the peers whose X-Forwarded-For / X-Forwarded-Proto
	// headers are believed (see ClientIP). Empty trusts none.
	TrustedProxies []netip.Prefix
}

// Server is the Gonzo HTTP server.
type Server struct {
	addr     string
	base     string
	log      *slog.Logger
	mux      *http.ServeMux
	started  atomic.Bool
	ready    atomic.Bool
	wrapped  atomic.Pointer[http.Handler] // mux behind SetMiddleware, if set
	observe  atomic.Pointer[RequestObserver]
	trusted  []netip.Prefix
	drain    atomic.Bool
	onAccept atomic.Pointer[func(net.Conn)]
	acme     atomic.Pointer[http.Handler] // answers /.well-known/acme-challenge/ while HTTPS is on

	patMu    sync.Mutex
	patterns []string // what Handle registered, for Patterns
}

// RequestObserver receives one finished request: its URL path (never the
// query), status and duration. Streams (SSE) are reported when they end.
type RequestObserver func(r *http.Request, status int, took time.Duration)

// SetObserver registers fn to be told about every finished request, for
// response-time telemetry. It must be cheap and must not block.
func (s *Server) SetObserver(fn RequestObserver) { s.observe.Store(&fn) }

// New builds a Server. BaseURL is normalised to have a leading and no
// trailing slash.
func New(o Options) *Server {
	log := o.Logger
	if log == nil {
		log = slog.Default()
	}
	base := strings.Trim(o.BaseURL, "/")
	if base != "" {
		base = "/" + base
	}
	s := &Server{addr: o.Addr, base: base, log: log, mux: http.NewServeMux(), trusted: o.TrustedProxies}

	for _, prefix := range uniquePrefixes(base) {
		s.mux.HandleFunc("GET "+prefix+"/healthz/startup", s.startup)
		s.mux.HandleFunc("GET "+prefix+"/healthz/live", live)
		s.mux.HandleFunc("GET "+prefix+"/healthz/ready", s.readiness)
	}
	if o.UI != nil {
		if base == "" {
			s.mux.Handle("/", o.UI)
		} else {
			s.mux.Handle(base+"/", http.StripPrefix(base, o.UI))
		}
	}
	return s
}

func uniquePrefixes(base string) []string {
	if base == "" {
		return []string{""}
	}
	return []string{"", base}
}

// Handle registers an API route. The pattern uses Go 1.22+ syntax
// ("GET /api/jobs/{id}") and is prefixed with BaseURL.
func (s *Server) Handle(pattern string, h http.Handler) {
	s.mux.Handle(s.prefixed(pattern), h)
	s.patMu.Lock()
	s.patterns = append(s.patterns, pattern)
	s.patMu.Unlock()
}

// Patterns returns the patterns passed to Handle, without the base URL prefix, in the order
// they were registered. A test compares them with api/openapi.yaml (GONZBD-214).
func (s *Server) Patterns() []string {
	s.patMu.Lock()
	defer s.patMu.Unlock()
	return slices.Clone(s.patterns)
}

func (s *Server) prefixed(pattern string) string {
	if s.base == "" {
		return pattern
	}
	if i := strings.IndexAny(pattern, " \t"); i >= 0 {
		rest := strings.TrimLeft(pattern[i:], " \t")
		return pattern[:i] + " " + s.base + rest
	}
	return s.base + pattern
}

// Handler returns the full handler including logging and recovery.
func (s *Server) Handler() http.Handler {
	routed := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The certificate authority's HTTP-01 request comes before sign-in and the base path.
		if h := s.acme.Load(); h != nil && strings.HasPrefix(r.URL.Path, acmeChallengePath) {
			(*h).ServeHTTP(w, r)
			return
		}
		if h := s.wrapped.Load(); h != nil {
			(*h).ServeHTTP(w, r)
			return
		}
		s.mux.ServeHTTP(w, r)
	})
	return s.resolveClients(s.logRequests(s.recoverPanics(s.refuseWhileDraining(routed))))
}

// acmeChallengePath is where a certificate authority fetches an HTTP-01 answer (RFC 8555 section 8.3).
const acmeChallengePath = "/.well-known/acme-challenge/"

// SetACMEChallenge makes h answer the certificate authority's HTTP-01 requests on this server, ahead
// of authentication; nil, the default, leaves the path to the normal routes (GONZBD-350).
func (s *Server) SetACMEChallenge(h http.Handler) {
	if h == nil {
		s.acme.Store(nil)
		return
	}
	s.acme.Store(&h)
}

// SetMiddleware wraps every route (probes and UI included) in mw from now
// on. It exists because components such as authentication need the store,
// which opens after the server has started answering startup probes.
func (s *Server) SetMiddleware(mw func(http.Handler) http.Handler) {
	h := mw(s.mux)
	s.wrapped.Store(&h)
}

// Drain starts refusing new work: readiness turns false at once and every
// request that would add or change anything (any method but GET, HEAD and
// OPTIONS, and the SABnzbd add* modes sent as GET) is answered 503 with
// Retry-After, while reads, the health probes and the event stream keep
// working until the server stops. It is the first step of a graceful
// shutdown.
func (s *Server) Drain() {
	s.drain.Store(true)
	s.SetReady(false)
}

// Draining reports whether Drain was called.
func (s *Server) Draining() bool { return s.drain.Load() }

func (s *Server) refuseWhileDraining(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.drain.Load() && refusedWhileDraining(r) {
			w.Header().Set("Retry-After", "30")
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"shutting down","detail":"Gonzo is stopping and accepts no new work"}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func refusedWhileDraining(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return strings.HasPrefix(strings.ToLower(r.URL.Query().Get("mode")), "add")
	}
	return true
}

// OnAccept sets a hook that runs on every accepted connection before it is
// served, for DSCP marking (GONZBD-258). The listener runs before the settings
// are loaded, so the hook is set later; nil removes it. It must be quick.
func (s *Server) OnAccept(fn func(net.Conn)) {
	if fn == nil {
		s.onAccept.Store(nil)
		return
	}
	s.onAccept.Store(&fn)
}

// acceptHook runs the OnAccept hook on each accepted connection.
type acceptHook struct {
	net.Listener
	s *Server
}

func (l acceptHook) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err == nil {
		if f := l.s.onAccept.Load(); f != nil {
			(*f)(c)
		}
	}
	return c, err
}

// MarkStarted turns the startup probe OK.
func (s *Server) MarkStarted() { s.started.Store(true) }

// SetReady sets the readiness probe state.
func (s *Server) SetReady(ready bool) { s.ready.Store(ready) }

// ListenAndServe listens on the configured address and serves until ctx is
// cancelled, then shuts down gracefully.
func (s *Server) ListenAndServe(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	return s.Serve(ctx, ln)
}

// Serve is ListenAndServe on an existing listener.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	// Request contexts end when the server stops, so long-lived streams
	// (SSE) do not hold the graceful shutdown until its deadline.
	baseCtx, endRequests := context.WithCancel(context.WithoutCancel(ctx))
	defer endRequests()
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return baseCtx },
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(acceptHook{ln, s}) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	s.SetReady(false)
	endRequests()
	shutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		_ = srv.Close()
		return err
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// ServeTLS serves the same handler on a second listener, over TLS with cfg, until ctx ends (GONZBD-350).
// Unlike Serve it leaves the readiness probe alone: this listener comes and goes with a setting.
func (s *Server) ServeTLS(ctx context.Context, ln net.Listener, cfg *tls.Config) error {
	baseCtx, endRequests := context.WithCancel(context.WithoutCancel(ctx))
	defer endRequests()
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig:         cfg,
		BaseContext:       func(net.Listener) context.Context { return baseCtx },
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ServeTLS(acceptHook{ln, s}, "", "") }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	endRequests()
	shutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		_ = srv.Close()
		return err
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func writeStatus(w http.ResponseWriter, code int, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}

func (s *Server) startup(w http.ResponseWriter, _ *http.Request) {
	if s.started.Load() {
		writeStatus(w, http.StatusOK, "ok")
		return
	}
	writeStatus(w, http.StatusServiceUnavailable, "starting")
}

func live(w http.ResponseWriter, _ *http.Request) { writeStatus(w, http.StatusOK, "ok") }

func (s *Server) readiness(w http.ResponseWriter, _ *http.Request) {
	if s.ready.Load() {
		writeStatus(w, http.StatusOK, "ok")
		return
	}
	writeStatus(w, http.StatusServiceUnavailable, "not_ready")
}
