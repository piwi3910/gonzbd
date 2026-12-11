package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/piwi3910/gonzbd/internal/config"
)

// healthcheckCmd probes the local instance's health endpoint and exits 0 when
// it answers 200, 1 otherwise. It exists so the distroless image can declare
// a Docker HEALTHCHECK without a shell or curl. It reads the same
// configuration as serve (env and -config) to find the port and base path.
func healthcheckCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("healthcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", os.Getenv("GONZBD_CONFIG"), "path to the JSON config file")
	probe := fs.String("probe", "ready", "probe to check: ready, live or startup")
	timeout := fs.Duration("timeout", 3*time.Second, "request timeout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	switch *probe {
	case "ready", "live", "startup":
	default:
		fmt.Fprintf(stderr, "gonzbd healthcheck: unknown probe %q (ready, live or startup)\n", *probe)
		return 2
	}
	cfg, err := config.Load(*configPath, os.Environ())
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd healthcheck: %v\n", err)
		return 1
	}
	u, err := probeURL(cfg.Listen, cfg.BaseURL, *probe)
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd healthcheck: %v\n", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd healthcheck: %v\n", err)
		return 1
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd healthcheck: %s: %v\n", *probe, err)
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(stderr, "gonzbd healthcheck: %s: HTTP %d\n", *probe, resp.StatusCode)
		return 1
	}
	fmt.Fprintf(stdout, "%s: ok\n", *probe)
	return 0
}

// probeURL turns the listen address into a loopback URL for the probe: an
// unspecified host (":8080", "0.0.0.0:8080", "[::]:8080") is reached on
// 127.0.0.1.
func probeURL(listen, base, probe string) (string, error) {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "", fmt.Errorf("listen %q: %w", listen, err)
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + base + "/healthz/" + probe, nil
}
