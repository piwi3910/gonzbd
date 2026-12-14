package api

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/activity"
)

// TestActivityOldPauseTypesStillFilter: the v0.1.0 types status.paused and
// status.resumed are deprecated but still accepted by the type filter, which
// maps them to queue.paused and queue.resumed and still finds the entries
// recorded under the old names.
// Fails if an old name finds nothing, finds the other direction, or the new
// name misses entries recorded before the rename.
func TestActivityOldPauseTypesStillFilter(t *testing.T) {
	e := newActEnv(t)
	ctx := context.Background()
	for _, ev := range []activity.Event{
		{Type: "status.paused", Source: "scheduler", Title: "Downloads paused"},
		{Type: "status.resumed", Source: "scheduler", Title: "Downloads resumed"},
		{Type: "queue.paused", Source: "queue", Title: "Queue paused"},
		{Type: "queue.resumed", Source: "queue", Title: "Queue resumed"},
		{Type: "job.failed", Source: "job", Title: "X failed"},
	} {
		if _, err := e.act.Record(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	titles := func(typ string) map[string]bool {
		var pg activityPage
		e.json(t, "GET", "/api/v1/activity?type="+typ, "", 200, &pg)
		m := map[string]bool{}
		for _, ev := range pg.Events {
			m[ev.Title] = true
		}
		return m
	}
	for _, typ := range []string{"status.paused", "queue.paused"} {
		if m := titles(typ); len(m) != 2 || !m["Downloads paused"] || !m["Queue paused"] {
			t.Errorf("type=%s found %v, want both paused entries", typ, m)
		}
	}
	for _, typ := range []string{"status.resumed", "queue.resumed"} {
		if m := titles(typ); len(m) != 2 || !m["Downloads resumed"] || !m["Queue resumed"] {
			t.Errorf("type=%s found %v, want both resumed entries", typ, m)
		}
	}
}
