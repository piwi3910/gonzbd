package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

// TestServeBecomesReady fails if `gonzbd serve` stops opening the store and
// flipping readiness, or stops shutting down cleanly on cancel.
func TestServeBecomesReady(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	dir := t.TempDir()
	env := []string{
		"GONZBD_LISTEN=" + addr,
		"GONZBD_STATE_DIR=" + dir + "/state",
		"GONZBD_TEMP_DIR=" + dir + "/tmp",
		"GONZBD_INCOMPLETE_DIR=" + dir + "/incomplete",
		"GONZBD_COMPLETE_DIR=" + dir + "/complete",
	}
	ctx, cancel := context.WithCancel(context.Background())
	var logs bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- runServe(ctx, "", env, &logs) }()

	deadline := time.Now().Add(10 * time.Second)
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
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not stop after cancel")
	}
}
