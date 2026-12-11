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
	"syscall"

	"github.com/piwi3910/gonzbd/internal/config"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/privdrop"
	"github.com/piwi3910/gonzbd/internal/redact"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/web"
)

// serve loads and validates the configuration, opens the store (running
// migrations), assembles the components and serves until SIGINT/SIGTERM.
// Readiness turns true only after startup reconciliation.
func serve(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", os.Getenv("GONZBD_CONFIG"), "path to the JSON config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	// Before anything is opened: root is dropped to PUID/PGID or refused.
	warning, err := privdrop.Apply(os.Environ())
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd serve: %v\n", err)
		return 1
	}
	if warning != "" {
		fmt.Fprintf(stderr, "gonzbd serve: warning: %s\n", warning)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := runServe(ctx, *configPath, os.Environ(), stderr); err != nil {
		fmt.Fprintf(stderr, "gonzbd serve: %v\n", err)
		return 1
	}
	return 0
}

func runServe(ctx context.Context, configPath string, environ []string, stderr io.Writer) error {
	cfg, err := config.Load(configPath, environ)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	// Structured, redacted logs (GONZBD-82): secrets never reach the output.
	logger := slog.New(redact.NewHandler(stderr, cfg.LogFormat, logLevel(cfg.LogLevel)))
	logger.Info("starting gonzbd", "config", cfg)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	srv := httpserver.New(httpserver.Options{Addr: cfg.Listen, BaseURL: cfg.BaseURL, Logger: logger, UI: web.Handler()})
	srv.MarkStarted()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe(ctx) }()

	st, err := store.Open(ctx, filepath.Join(cfg.StateDir, "gonzbd.db"))
	if err != nil {
		cancel()
		return errors.Join(fmt.Errorf("open store: %w", err), <-errc)
	}
	defer func() { _ = st.Close() }()
	a, err := start(ctx, cfg, st, srv, logger)
	if err != nil {
		cancel()
		return errors.Join(err, <-errc)
	}
	srv.SetReady(true)
	logger.Info("ready", "listen", cfg.Listen)

	err = <-errc
	srv.SetReady(false)
	cancel()
	a.wait()
	return err
}

func logLevel(s string) slog.Level {
	var l slog.Level
	if err := l.UnmarshalText([]byte(s)); err != nil {
		return slog.LevelInfo
	}
	return l
}
