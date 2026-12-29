package acmetls

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"
)

// ServeTLS serves the web app on ln with the TLS configuration, until ctx ends. The web server passes
// its own handler, so HTTPS answers exactly what plain HTTP does.
type ServeTLS func(ctx context.Context, ln net.Listener, cfg *tls.Config) error

// Service starts and stops what the setting needs: the manager, the HTTPS listener and the optional
// challenge listener. With the setting off none of them exists.
type Service struct {
	Manager *Manager
	HTTP01  *HTTP01
	// Serve runs the HTTPS server; required.
	Serve  ServeTLS
	Logger *slog.Logger
	// Mount, when set, is told the HTTP-01 answerer while the setting is on and nil when it is off, so
	// the main listener can answer the challenge too.
	Mount func(http.Handler)
	// Context ends everything the service started; nil is never.
	Context context.Context

	apply     sync.Mutex // one Apply at a time
	mu        sync.Mutex
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	listenErr *Problem
	cfg       Config
}

// Apply makes the service match cfg: it stops what ran, and when cfg is enabled starts the manager and
// the listeners. A listener that cannot bind is logged and shows in Status; the other parts keep going.
// Context ends everything.
func (s *Service) Apply(cfg Config) {
	parent := s.Context
	if parent == nil {
		parent = context.Background()
	}
	s.apply.Lock()
	defer s.apply.Unlock()
	cfg = cfg.Normalize()
	s.stop()
	s.mu.Lock()
	s.cfg, s.listenErr = cfg, nil
	s.mu.Unlock()
	s.Manager.SetConfig(cfg)
	on := cfg.Enabled && cfg.Validate() == nil
	if s.Mount != nil {
		if on && !cfg.DNS01() { // DNS-01 answers nothing over HTTP
			s.Mount(s.HTTP01)
		} else {
			s.Mount(nil)
		}
	}
	if !on {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.Manager.Run(ctx)
	}()
	s.listenHTTPS(ctx, cfg.HTTPSListen)
	if cfg.ChallengeListen != "" && !cfg.DNS01() {
		s.listenChallenge(ctx, cfg.ChallengeListen)
	}
}

func (s *Service) bind(addr string) (net.Listener, bool) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		p := ListenError(addr, err)
		s.mu.Lock()
		s.listenErr = &p
		s.mu.Unlock()
		s.Logger.Warn("HTTPS: cannot listen", "address", addr, "err", err)
		return nil, false
	}
	return ln, true
}

func (s *Service) listenHTTPS(ctx context.Context, addr string) {
	ln, ok := s.bind(addr)
	if !ok {
		return
	}
	tc := &tls.Config{
		MinVersion: tls.VersionTLS12, GetCertificate: s.Manager.GetCertificate, NextProtos: []string{"h2", "http/1.1"},
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		if err := s.Serve(ctx, ln, tc); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.Logger.Warn("HTTPS server stopped", "err", err)
		}
	}()
	s.Logger.Info("HTTPS: listening", "address", ln.Addr().String())
}

func (s *Service) listenChallenge(ctx context.Context, addr string) {
	ln, ok := s.bind(addr)
	if !ok {
		return
	}
	srv := &http.Server{Handler: s.HTTP01, ReadHeaderTimeout: 10 * time.Second}
	s.wg.Add(2)
	go func() {
		defer s.wg.Done()
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.Logger.Warn("challenge listener stopped", "err", err)
		}
	}()
	go func() {
		defer s.wg.Done()
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	s.Logger.Info("HTTPS: answering the HTTP-01 challenge", "address", ln.Addr().String())
}

func (s *Service) stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.cancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}

// Close stops everything and waits for it.
func (s *Service) Close() { s.stop() }

// Status is the manager's status plus a listener that could not bind.
func (s *Service) Status() Status {
	st := s.Manager.Status()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listenErr != nil && st.State != "off" {
		st.State, st.LastError = "failed", s.listenErr
	}
	return st
}
