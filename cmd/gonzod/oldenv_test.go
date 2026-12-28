package main

import (
	"bytes"
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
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

// TestOldInstanceNameMigrates: a stored instance name that is exactly the old
// default becomes the new default and is logged once; a custom name, a name
// that only resembles the old one, and an unset value stay as they are; a
// second run does nothing.
//
// Fails if: the old default stays, a custom or unset name is changed, the
// match is not exact, or a second run logs or writes again.
func TestOldInstanceNameMigrates(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gonzo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	ss := settings.New(st)
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	// Unset stays unset.
	if err := migrateOldInstanceName(ctx, ss, logger); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := ss.Get(ctx, settings.KeyInstanceName); ok || buf.Len() != 0 {
		t.Fatalf("unset value touched: ok=%v log=%q", ok, buf.String())
	}

	// Custom and look-alike names stay.
	for _, name := range []string{"Basement NAS", strings.ToUpper(oldInstanceName), oldInstanceName + " 2", ""} {
		if err := ss.Set(ctx, settings.KeyInstanceName, name); err != nil {
			t.Fatal(err)
		}
		if err := migrateOldInstanceName(ctx, ss, logger); err != nil {
			t.Fatal(err)
		}
		if got, _ := ss.String(ctx, settings.KeyInstanceName, "unset"); got != name {
			t.Errorf("name %q changed to %q", name, got)
		}
	}
	if buf.Len() != 0 {
		t.Fatalf("logged for names that stay: %q", buf.String())
	}

	// The old default is renamed, logged once, and a second run is a no-op.
	if err := ss.Set(ctx, settings.KeyInstanceName, oldInstanceName); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := migrateOldInstanceName(ctx, ss, logger); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := ss.String(ctx, settings.KeyInstanceName, "unset"); got != settings.DefaultInstanceName {
		t.Errorf("old default became %q, want %q", got, settings.DefaultInstanceName)
	}
	if n := strings.Count(buf.String(), "level=INFO"); n != 1 {
		t.Errorf("want one info line, got %d:\n%s", n, buf.String())
	}
}
