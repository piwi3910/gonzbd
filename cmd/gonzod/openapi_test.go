package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	openapi "github.com/piwi3910/gonzo/api"
	"github.com/piwi3910/gonzo/internal/apispec"
)

// registeredRoutes starts the real server and returns the patterns it registered on its mux.
func registeredRoutes(t *testing.T) []string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	dir := t.TempDir()
	env := []string{
		"GONZO_LISTEN=" + addr,
		"GONZO_STATE_DIR=" + dir + "/state",
		"GONZO_TEMP_DIR=" + dir + "/tmp",
		"GONZO_INCOMPLETE_DIR=" + dir + "/incomplete",
		"GONZO_COMPLETE_DIR=" + dir + "/complete",
	}
	var patterns []string
	startedFor.Store(dir+"/incomplete", func(a *app) { patterns = a.srv.Patterns() })
	t.Cleanup(func() { startedFor.Delete(dir + "/incomplete") })
	ctx, cancel := context.WithCancel(context.Background())
	var logs syncBuffer
	done := make(chan error, 1)
	go func() { done <- runServe(ctx, "", env, &logs) }()
	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get(fmt.Sprintf("http://%s/healthz/ready", addr))
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("not ready in time; logs:\n%s", logs.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("serve did not stop after cancel")
	}
	return patterns
}

func TestOpenAPIMatchesRoutes(t *testing.T) {
	// Fails when a route of the native API (/api/v1) the server registers is missing from
	// api/openapi.yaml, or the document describes an operation the server does not have
	// (GONZBD-ADR-18: the document is the contract, and CI keeps it in step).
	documented, err := apispec.Operations(openapi.Spec)
	if err != nil {
		t.Fatal(err)
	}
	doc := map[string]bool{}
	for _, op := range documented {
		if _, p, _ := strings.Cut(op, " "); strings.HasPrefix(p, "/api/v1/") {
			doc[op] = true
		} else {
			t.Errorf("openapi.yaml documents %q outside /api/v1", op)
		}
	}
	routes := registeredRoutes(t)
	reg := map[string]bool{}
	for _, pat := range routes {
		method, p, ok := strings.Cut(pat, " ")
		if !ok {
			// A pattern without a method answers every method; the SABnzbd-compatible API,
			// metrics and the UI are such routes, the native API must not be.
			if strings.HasPrefix(pat, "/api/v1/") {
				t.Errorf("route %q has no method: every /api/v1 route names its method", pat)
			}
			continue
		}
		if !strings.HasPrefix(p, "/api/v1/") {
			continue // the SABnzbd-compatible API, /metrics and the health probes are documented elsewhere
		}
		op := method + " " + p
		reg[op] = true
		if !doc[op] {
			t.Errorf("route %q is not in api/openapi.yaml", op)
		}
	}
	for op := range doc {
		if !reg[op] {
			t.Errorf("api/openapi.yaml documents %q but the server registers no such route", op)
		}
	}
	if len(reg) < 100 {
		t.Fatalf("only %d /api/v1 routes registered: the server did not start as expected (%v)", len(reg), slices.Sorted(func(yield func(string) bool) {
			for k := range reg {
				if !yield(k) {
					return
				}
			}
		}))
	}
}
