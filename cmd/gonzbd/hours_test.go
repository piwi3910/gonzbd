package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// TestProviderHourActivity: GONZBD-243. A priority lowering, a hold and their end
// each reach the activity log with the server, the reason and its numbers, so
// the decision can be found where the other tuning decisions are.
// Fails if: a kind of provider-hours decision is not logged, loses its reason,
// is not tied to the server, or has no distinct title.
func TestProviderHourActivity(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	svc := activity.New(st)
	go func() { _ = svc.Run(ctx) }()
	p := &activityParts{svc: svc}
	sv := tuning.HourServer{ID: "s1", Name: "Alpha", Enabled: true}
	reasons := map[string]string{
		tuning.KindHourLower:   "Alpha is lowered in priority for this hour. Slow on Mondays at 20:00: 1.0 MB/s against a typical 5.0 MB/s, in 4 of 4 observed weeks",
		tuning.KindHourHold:    "Alpha is held for this hour. Failing on Tuesdays at 03:00: 20.0% of articles failed against a typical 0.0%, in 4 of 4 observed weeks",
		tuning.KindHourRestore: "Alpha is back at its normal priority: Monday 21:00 is not marked worse for this server",
	}
	for kind, reason := range reasons {
		p.hourDecision(sv, tuning.HourDecision{ServerID: "s1", Kind: kind, Reason: reason})
	}
	var page activity.Page
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		page, err = svc.List(ctx, activity.Filter{Type: "tuning."})
		if err == nil && len(page.Events) == len(reasons) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil || len(page.Events) != len(reasons) {
		t.Fatalf("%d activity entries (%v), want %d", len(page.Events), err, len(reasons))
	}
	titles := map[string]bool{}
	for _, e := range page.Events {
		kind := strings.TrimPrefix(e.Type, "tuning.")
		if e.Detail != reasons[kind] || e.TargetType != "server" || e.TargetID != "s1" || e.Source != activity.SourceServer {
			t.Errorf("entry %+v does not carry the decision's reason, server and source", e)
		}
		titles[e.Title] = true
	}
	if len(titles) != len(reasons) {
		t.Errorf("titles %v are not distinct per kind", titles)
	}
}
