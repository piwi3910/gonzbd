package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestMain turns the test binary into the harness child when asked to, so the
// parent can re-exec os.Executable() without building anything.
func TestMain(m *testing.M) {
	if os.Getenv(childEnv) != "" {
		os.Exit(child())
	}
	os.Exit(m.Run())
}

// TestCrashHarnessSmoke runs a few kill -9 iterations per mode. Fails if an
// acknowledged submission or the last checkpoint is missing after SIGKILL, if
// the database fails to reopen or integrity_check, or if the harness itself
// stops working (child dies early, no ACKs seen).
func TestCrashHarnessSmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("kill -9 harness skipped under -short")
	}
	for _, mode := range []string{"NORMAL", "FULL"} {
		t.Run(mode, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := parent([]string{"-iterations", "20", "-mode", mode, "-max-ms", "80", "-dir", t.TempDir()}, &out, &errOut)
			if code != 0 {
				t.Fatalf("exit %d\n%s\n%s", code, out.String(), errOut.String())
			}
			if !strings.Contains(out.String(), "iterations=20") || strings.Contains(out.String(), " acks=0 ") {
				t.Fatalf("harness did not exercise anything: %s", out.String())
			}
		})
	}
}
