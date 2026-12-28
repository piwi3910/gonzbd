package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// TestOldEnvVarsReported: a set GONZBD_* variable is logged once as an error
// naming its GONZO_* replacement, its value stays out of the log, and the new
// variables and unrelated ones are not reported.
func TestOldEnvVarsReported(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	reportOldEnv([]string{
		"GONZBD_API_KEY=sekrit-value",
		"GONZBD_STATE_DIR=/config",
		"GONZO_LISTEN=:8080",
		"PATH=/usr/bin",
	}, logger)
	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("want one line per old variable, got %d:\n%s", len(lines), out)
	}
	for _, want := range []string{"GONZBD_API_KEY", "GONZO_API_KEY", "GONZBD_STATE_DIR", "GONZO_STATE_DIR"} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %s:\n%s", want, out)
		}
	}
	for _, l := range lines {
		if !strings.Contains(l, "level=ERROR") {
			t.Errorf("not an error line: %s", l)
		}
	}
	if strings.Contains(out, "sekrit-value") || strings.Contains(out, "GONZO_LISTEN") {
		t.Errorf("the log leaks a value or reports a new variable:\n%s", out)
	}
}

// TestOldEnvVarsIgnored: the old name does not set anything.
func TestOldEnvVarsIgnored(t *testing.T) {
	if got := oldEnvVars([]string{"GONZO_PORT=1", "X=2"}); len(got) != 0 {
		t.Errorf("reported %v", got)
	}
}
