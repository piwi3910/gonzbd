package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

// TestQbitOldSignInRemoved: GONZBD-290. A qBittorrent API sign-in stored by an earlier version
// (qbit.username, qbit.password_hash) is deleted at start, the activity log says so once and names
// that apps must use an API key, a second start finds nothing and writes nothing, and a start
// without one writes nothing.
// Fails if: a stored name or hash survives, the entry is missing, is written again at the next
// start, or is written when nothing was stored.
func TestQbitOldSignInRemoved(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gonzo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	svc := activity.New(st)
	go func() { _ = svc.Run(ctx) }()
	p := &activityParts{svc: svc}
	sets := settings.New(st)
	entries := func(want int) []activity.Event {
		t.Helper()
		var page activity.Page
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if page, err = svc.List(ctx, activity.Filter{Type: "settings.qbit_sign_in_removed"}); err == nil && len(page.Events) == want {
				break
			}
		}
		if err != nil || len(page.Events) != want {
			t.Fatalf("%d activity entries (%v), want %d", len(page.Events), err, want)
		}
		return page.Events
	}

	// Nothing stored: nothing is written.
	if err := p.removeOldQbitSignIn(ctx, sets); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	entries(0)

	if err := sets.Set(ctx, "qbit.username", "arr"); err != nil {
		t.Fatal(err)
	}
	if err := sets.Set(ctx, "qbit.password_hash", "argon2id$x"); err != nil {
		t.Fatal(err)
	}
	if err := sets.Set(ctx, "qbit.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if err := p.removeOldQbitSignIn(ctx, sets); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"qbit.username", "qbit.password_hash"} {
		if _, ok, _ := sets.Get(ctx, k); ok {
			t.Errorf("%s is still stored", k)
		}
	}
	if v, ok, _ := sets.Get(ctx, "qbit.enabled"); !ok || v != "false" {
		t.Errorf("the switch changed: %q %v", v, ok)
	}
	ev := entries(1)
	if ev[0].Level != activity.LevelWarn || !strings.Contains(ev[0].Detail, "API key") {
		t.Errorf("entry %+v does not name the API key", ev[0])
	}

	// The next start finds nothing: still one entry.
	if err := p.removeOldQbitSignIn(ctx, sets); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	entries(1)
}
