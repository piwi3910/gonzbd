// Package httpserver is the HTTP front of gonzbd: routing under an optional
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
//	                  Use it as a startup probe: it turns OK once initialisation
//	                  (config, store, reconciliation) has finished.
//	/healthz/live     200 {"status":"ok"} for as long as the process can serve
//	                  requests. It never depends on other state; a failing
//	                  liveness probe means the process should be restarted.
//	/healthz/ready    503 {"status":"not_ready"} until SetReady(true), 200
//	                  {"status":"ok"} after, and 503 again after SetReady(false)
//	                  (for example while shutting down). Use it to gate traffic.
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

const shutdownTimeout = 15 * time.Second

// Options configure a Server.
type Options struct {
	Addr    string
	BaseURL string // path prefix: "" or e.g. "/gonzbd"
	Logger  *slog.Logger
	UI      http.Handler // mounted at BaseURL + "/"; nil serves no UI
}

// Server is the gonzbd HTTP server.
type Server struct {
	addr    string
	base    string
	log     *slog.Logger
	mux     *http.ServeMux
	started atomic.Bool
	ready   atomic.Bool
	wrapped atomic.Pointer[http.Handler] // mux behind SetMiddleware, if set
	observe atomic.Pointer[RequestObserver]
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
	s := &Server{addr: o.Addr, base: base, log: log, mux: http.NewServeMux()}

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
		if h := s.wrapped.Load(); h != nil {
			(*h).ServeHTTP(w, r)
			return
		}
		s.mux.ServeHTTP(w, r)
	})
	return s.logRequests(s.recoverPanics(routed))
}

// SetMiddleware wraps every route (probes and UI included) in mw from now
// on. It exists because components such as authentication need the store,
// which opens after the server has started answering startup probes.
func (s *Server) SetMiddleware(mw func(http.Handler) http.Handler) {
	h := mw(s.mux)
	s.wrapped.Store(&h)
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
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	s.SetReady(false)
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
