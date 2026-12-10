package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/api"
	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/config"
	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/events"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// reconcileHook, when set by a test, runs after startup reconciliation and
// before readiness turns true.
var reconcileHook func(context.Context)

// app is the assembled set of components behind `gonzbd serve`.
type app struct {
	engine  *engine.Engine
	servers *servers.Manager
	bus     *events.Bus
	wg      sync.WaitGroup
}

// controller adapts the engine to api.Controller. Post-processing does not
// exist until M2; its pause flag is kept so the API round-trips it.
type controller struct {
	*engine.Engine
	postProcessingPaused atomic.Bool
}

func (c *controller) PausePostProcessing(paused bool) { c.postProcessingPaused.Store(paused) }

// accountLimiters hands out one nntp.AccountLimiter per provider account so
// server entries on the same account share its connection allowance.
type accountLimiters struct {
	mu sync.Mutex
	m  map[string]*nntp.AccountLimiter
}

func (a *accountLimiters) get(s servers.Server) *nntp.AccountLimiter {
	if s.Account == "" || s.AccountMaxConns < 1 {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	key := fmt.Sprintf("%s\x00%d", s.Account, s.AccountMaxConns)
	if l, ok := a.m[key]; ok {
		return l
	}
	l := nntp.NewAccountLimiter(s.AccountMaxConns)
	a.m[key] = l
	return l
}

// newFetcher builds the production fetcher for a server: an nntp.Pool.
func newFetcher(acc *accountLimiters, logger *slog.Logger) func(servers.Server) (dl.Fetcher, int, io.Closer) {
	return func(s servers.Server) (dl.Fetcher, int, io.Closer) {
		depth := max(1, s.PipelineDepth)
		p := nntp.NewPool(nntp.Config{
			Host: s.Host, Port: s.Port, TLS: s.TLS,
			Username: s.Username, Password: s.Password,
			DialTimeout: 30 * time.Second, IOTimeout: 60 * time.Second,
		}, nntp.PoolOptions{
			MaxConns: s.MaxConns, PipelineDepth: depth, Account: acc.get(s),
			Logger: logger.With("server", s.Name),
		})
		return p, s.MaxConns * depth, p
	}
}

// start builds every component on the open store, registers routes and the
// auth middleware on srv, reconciles interrupted work and starts the
// background loops. It returns once the app may report ready.
func start(ctx context.Context, cfg config.Config, st *store.Store, srv *httpserver.Server, logger *slog.Logger) (*app, error) {
	for _, d := range []string{cfg.IncompleteDir, cfg.CompleteDir} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			return nil, fmt.Errorf("create %s: %w", d, err)
		}
	}
	jobs := job.NewRepo(st)
	sets := settings.New(st)
	bus := events.NewBus(500 * time.Millisecond)
	mgr := servers.NewManager(servers.NewRepo(st), servers.ManagerOptions{
		NewFetcher: newFetcher(&accountLimiters{m: map[string]*nntp.AccountLimiter{}}, logger),
		Logger:     logger,
	})
	eng := engine.New(engine.Options{
		Jobs: jobs, Store: st, Servers: mgr, Usage: mgr, Events: bus, Logger: logger,
		IncompleteDir: cfg.IncompleteDir, CompleteDir: cfg.CompleteDir,
		MinFreeIncomplete: cfg.MinFreeIncomplete, MinFreeComplete: cfg.MinFreeComplete,
	})
	ctl := &controller{Engine: eng}
	if err := applySettings(ctx, sets, ctl); err != nil {
		return nil, err
	}

	authSvc := auth.New(st, auth.Options{BasePath: cfg.BaseURL, Logger: logger})
	authSvc.Routes(srv)
	mgr.Routes(srv)
	api.New(api.Options{Jobs: jobs, Control: ctl, Bus: bus, Settings: sets, Logger: logger}).Routes(srv)
	srv.SetMiddleware(authSvc.Middleware)

	rep, err := eng.Reconcile(ctx)
	if err != nil {
		return nil, fmt.Errorf("reconcile: %w", err)
	}
	logger.Info("startup reconciliation",
		"requeued", len(rep.Requeued), "failed", len(rep.Failed), "recovered", len(rep.Recovered),
		"missing_output", rep.MissingOutput, "orphans", rep.Orphans)
	if reconcileHook != nil {
		reconcileHook(ctx)
	}

	a := &app{engine: eng, servers: mgr, bus: bus}
	a.goRun(logger, "servers", func() error { return mgr.Start(ctx) })
	a.goRun(logger, "events", func() error { bus.Run(ctx); return nil })
	a.goRun(logger, "engine", func() error { return eng.Run(ctx) })
	return a, nil
}

func applySettings(ctx context.Context, sets *settings.Store, ctl *controller) error {
	paused, err := sets.DownloadsPaused(ctx)
	if err != nil {
		return err
	}
	ctl.PauseDownloads(paused)
	pp, err := sets.PostProcessingPaused(ctx)
	if err != nil {
		return err
	}
	ctl.PausePostProcessing(pp)
	limit, err := sets.BandwidthLimit(ctx)
	if err != nil {
		return err
	}
	ctl.SetBandwidthLimit(limit)
	return nil
}

func (a *app) goRun(logger *slog.Logger, name string, f func() error) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		if err := f(); err != nil && ctxErr(err) == nil {
			logger.Error("component stopped", "component", name, "err", err)
		}
	}()
}

// wait blocks until every background loop has returned (they stop when the
// context passed to start is cancelled, checkpointing first).
func (a *app) wait() { a.wg.Wait() }

func ctxErr(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil
	}
	return err
}
