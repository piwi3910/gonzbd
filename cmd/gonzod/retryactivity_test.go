package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/store"
)

// TestCrossRetryActivity (GONZBD-320): an attempt that added a release and one that did not each reach
// the activity log with a code and params the web app words, tied to the failed job.
// Fails if either entry has no params, loses the failed job, the new job or the reason code, or the two
// share a type.
func TestCrossRetryActivity(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gonzo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	svc := activity.New(st)
	go func() { _ = svc.Run(ctx) }()
	f := crossRetryActivity(svc)
	failed := job.Job{ID: "j1", Name: "Show.S01E01", Kind: job.KindNZB}
	f(ctx, failed, crossretry.Attempt{JobID: "j1", Target: "torrent", State: crossretry.StateAdded, NewJobID: "j2", Title: "Show.S01E01.1080p"})
	f(ctx, failed, crossretry.Attempt{JobID: "j1", Target: "torrent", State: crossretry.StateNoMatch, Code: crossretry.CodeNoMatch, Params: map[string]any{"candidates": 4}})
	var page activity.Page
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if page, err = svc.List(ctx, activity.Filter{Source: activity.SourceJob}); err == nil && len(page.Events) == 2 {
			break
		}
	}
	if err != nil || len(page.Events) != 2 {
		t.Fatalf("%d entries (%v), want 2", len(page.Events), err)
	}
	for _, e := range page.Events {
		if e.TargetType != "job" || e.TargetID != "j1" || e.Params["from_kind"] != "nzb" || e.Params["to_kind"] != "torrent" || e.Params["name"] != "Show.S01E01" {
			t.Errorf("entry %+v lacks the failed job or the protocols", e)
		}
		switch e.Type {
		case "job.retry_added":
			if e.Params["new_job_id"] != "j2" || e.Params["release"] != "Show.S01E01.1080p" {
				t.Errorf("added entry params = %v", e.Params)
			}
		case "job.retry_none":
			if e.Params["code"] != "no_match" || e.Params["candidates"] != float64(4) {
				t.Errorf("none entry params = %v", e.Params)
			}
		default:
			t.Errorf("type %q", e.Type)
		}
	}
}
