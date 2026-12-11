package main

import (
	"bytes"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestProbeURL fails if an unspecified listen host is not mapped to loopback
// or the base path is dropped.
func TestProbeURL(t *testing.T) {
	for _, c := range []struct{ listen, base, want string }{
		{":8080", "", "http://127.0.0.1:8080/healthz/ready"},
		{"0.0.0.0:8080", "/gonzbd", "http://127.0.0.1:8080/gonzbd/healthz/ready"},
		{"[::]:9000", "", "http://127.0.0.1:9000/healthz/ready"},
		{"127.0.0.2:8080", "", "http://127.0.0.2:8080/healthz/ready"},
	} {
		got, err := probeURL(c.listen, c.base, "ready")
		if err != nil || got != c.want {
			t.Errorf("probeURL(%q, %q) = %q, %v; want %q", c.listen, c.base, got, err, c.want)
		}
	}
}

// TestHealthcheckCommand: `gonzbd healthcheck` exits 1 while nothing listens
// and 0 once serve is ready, using the same env configuration as serve.
// Fails if the subcommand stops finding the port or base path from config.
func TestHealthcheckCommand(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	t.Setenv("GONZBD_LISTEN", addr)
	t.Setenv("GONZBD_BASE_URL", "/gz")
	var out, errb bytes.Buffer
	if code := healthcheckCmd([]string{"-timeout", "500ms"}, &out, &errb); code != 1 {
		t.Fatalf("healthcheck with nothing listening = %d, want 1 (%s)", code, errb.String())
	}
	r := startServe(t, "GONZBD_LISTEN="+addr, "GONZBD_BASE_URL=/gz")
	_ = r
	waitFor(t, "ready", 15*time.Second, func() bool {
		resp, err := http.Get("http://" + addr + "/gz/healthz/ready") //nolint:noctx // test
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
	out.Reset()
	errb.Reset()
	if code := healthcheckCmd(nil, &out, &errb); code != 0 {
		t.Fatalf("healthcheck against a ready instance = %d (%s)", code, errb.String())
	}
}

// TestApplyMemoryLimit fails if the Go memory limit ignores the cgroup limit,
// overrides an explicit GOMEMLIMIT, or is set without a container limit.
func TestApplyMemoryLimit(t *testing.T) {
	dir := t.TempDir()
	write := func(v string) {
		if err := os.WriteFile(filepath.Join(dir, "memory.max"), []byte(v), 0o600); err != nil { //nolint:gosec // test temp dir
			t.Fatal(err)
		}
	}
	write("1073741824\n")
	if got := applyMemoryLimit(nil, dir); got != 1073741824/10*9 {
		t.Fatalf("limit %d, want 90%% of 1 GiB", got)
	}
	if got := applyMemoryLimit([]string{"GOMEMLIMIT=2GiB"}, dir); got != 0 {
		t.Fatalf("explicit GOMEMLIMIT overridden: %d", got)
	}
	write("max\n")
	if got := applyMemoryLimit(nil, dir); got != 0 {
		t.Fatalf("limit %d without a container limit", got)
	}
	if got := applyMemoryLimit(nil, filepath.Join(dir, "none")); got != 0 {
		t.Fatalf("limit %d without cgroup v2", got)
	}
}
