package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/buildinfo"
	"github.com/piwi3910/gonzo/internal/config"
	"github.com/piwi3910/gonzo/internal/httpserver"
	"github.com/piwi3910/gonzo/internal/logring"
	"github.com/piwi3910/gonzo/internal/privdrop"
	"github.com/piwi3910/gonzo/internal/redact"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/web"
)

// serve loads and validates the configuration, opens the store (running
// migrations), assembles the components and serves until SIGINT/SIGTERM.
// Readiness turns true only after startup reconciliation.
func serve(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", os.Getenv("GONZO_CONFIG"), "path to the JSON config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	// Before anything is opened: root is dropped to PUID/PGID or refused.
	warning, err := privdrop.Apply(os.Environ())
	if err != nil {
		fmt.Fprintf(stderr, "gonzod serve: %v\n", err)
		return 1
	}
	if warning != "" {
		fmt.Fprintf(stderr, "gonzod serve: warning: %s\n", warning)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := runServe(ctx, *configPath, os.Environ(), stderr); err != nil {
		fmt.Fprintf(stderr, "gonzod serve: %v\n", err)
		return 1
	}
	return 0
}

// runServe runs Gonzo until ctx is cancelled (SIGTERM/SIGINT), then shuts
// down in order (see app.shutdown). The HTTP server and the components run
// on contexts of their own, so cancelling ctx starts the shutdown sequence
// instead of tearing everything down at once.
func runServe(ctx context.Context, configPath string, environ []string, stderr io.Writer) error {
	cfg, err := config.Load(configPath, environ)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	// Structured, redacted logs (GONZBD-82): secrets never reach the output.
	// The ring behind GET /api/v1/logs sees the same redacted records and owns
	// the level, which PUT /api/v1/logs/level can raise for a while.
	ring := logring.New(logLevel(cfg.LogLevel))
	logRingPtr.Store(ring)
	logger := slog.New(ring.Handler(redact.NewHandler(stderr, cfg.LogFormat, ring.Level())))
	reportOldEnv(environ, logger)
	// One instance per state directory; restore and offline backup rely on it.
	lock, err := backup.LockState(cfg.StateDir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Unlock() }()
	// GONZBD-154: the base URL, public URL and trusted proxies an admin stored
	// in Settings apply here, unless the environment or the config file set
	// them. Read before the store opens: the listener starts first.
	cfg.ApplyStored(store.PeekSettings(ctx, filepath.Join(cfg.StateDir, backup.DBFile), "base_url", "public_url", "trusted_proxies"), logger.Warn)
	trusted, err := cfg.TrustedProxyPrefixes()
	if err != nil {
		return err
	}
	logger.Info("starting gonzo", "config", cfg)
	if limit := applyMemoryLimit(environ, "/sys/fs/cgroup"); limit > 0 {
		logger.Info("Go memory limit set from the container memory limit", "bytes", limit)
	}

	appCtx, cancelApp := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelApp()
	httpCtx, stopHTTP := context.WithCancel(context.WithoutCancel(ctx))
	defer stopHTTP()
	srv := httpserver.New(httpserver.Options{
		Addr: cfg.Listen, BaseURL: cfg.BaseURL, Logger: logger, UI: web.Handler(), TrustedProxies: trusted,
	})
	// Startup passes as soon as the listener runs, so an orchestrator does
	// not restart Gonzo during long migrations or reconciliation; readiness
	// stays false until both are done.
	srv.MarkStarted()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe(httpCtx) }()

	// GONZBD-161: the backup key lives beside the database, not in it, so it
	// is there before any migration runs; every backup seals its secrets with it.
	backupKey, err := backup.LoadOrCreateKey(cfg.StateDir)
	if err != nil {
		stopHTTP()
		return errors.Join(err, <-errc)
	}
	// GONZBD-154: the first start of a new version writes a "before upgrade"
	// backup of the database before any migration runs.
	st, err := store.OpenWith(appCtx, filepath.Join(cfg.StateDir, backup.DBFile), store.Options{
		BeforeMigrate: backup.BeforeUpgrade(backup.ServiceOptions{
			Dir: filepath.Join(cfg.StateDir, "backups"), TempDir: cfg.TempDir, Logger: logger, Key: backupKey,
		}, buildinfo.Version),
	})
	if err != nil {
		stopHTTP()
		return errors.Join(fmt.Errorf("open store: %w", err), <-errc)
	}
	defer func() { _ = st.Close() }()
	if err := settings.New(st).Set(appCtx, settings.KeyLastVersion, buildinfo.Version); err != nil {
		logger.Warn("could not record the running version", "err", err)
	}
	if err := migrateOldInstanceName(appCtx, settings.New(st), logger); err != nil {
		logger.Warn("could not rename the old instance name", "err", err)
	}
	a, err := start(appCtx, cfg, st, srv, logger)
	if err != nil {
		cancelApp()
		stopHTTP()
		return errors.Join(err, <-errc)
	}
	srv.SetReady(true)
	logger.Info("ready", "listen", cfg.Listen)
	releaseStartupGarbage(appCtx)

	select {
	case err := <-errc: // the listener failed
		srv.SetReady(false)
		cancelApp()
		a.wait()
		return err
	case <-ctx.Done():
	}
	return a.shutdown(srv, cfg.ShutdownTimeout.Std(), cancelApp, stopHTTP, errc)
}

// startupSettle is how long after readiness the start-up work (reconciliation, the first disk and
// clock probes, the first ticks) has had to finish.
const startupSettle = 20 * time.Second

// releaseStartupGarbage returns what start-up allocated and dropped to the operating system, once.
// The collector runs when the heap doubles, and an idle server allocates next to nothing, so the
// garbage of the last stretch of start-up (about half the heap) otherwise stays resident until the
// runtime's two-minute forced collection, and the scavenger returns it only slowly after that. One
// collection after start-up costs a few milliseconds and is the whole of it: a server that is busy
// collects on its own.
func releaseStartupGarbage(ctx context.Context) {
	t := time.AfterFunc(startupSettle, debug.FreeOSMemory)
	go func() {
		<-ctx.Done()
		t.Stop()
	}()
}

func logLevel(s string) slog.Level {
	var l slog.Level
	if err := l.UnmarshalText([]byte(s)); err != nil {
		return slog.LevelInfo
	}
	return l
}
