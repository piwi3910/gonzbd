package api

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/settings"
)

// TestSeedingPausedPersistsAndPublishes: PUT /status takes seeding_paused alone, GET /status and the
// "status" topic of the live stream carry it, a body without it leave it as it is, the downloads
// pause stays separate, and a settings store and API built over the same database (a restart) still
// answer it, to the torrent client's cached view as well.
// Fails if: the flag is missing from GET or the event, is lost with the process, moves the downloads
// pause or the protocols, or is cleared by an unrelated PUT.
func TestSeedingPausedPersistsAndPublishes(t *testing.T) {
	q := newQueueEnv(t)
	bus := events.NewBus(10 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go bus.Run(ctx)
	q.api = New(Options{Jobs: q.jobs, Control: q.ctl, Settings: q.set, Queue: q.qs, Bus: bus})
	q.mux = http.NewServeMux()
	q.api.Routes(q.mux)
	srv := httptest.NewServer(bus.Handler())
	t.Cleanup(srv.Close)
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	type status struct {
		SeedingPaused   bool     `json:"seeding_paused"`
		DownloadsPaused bool     `json:"downloads_paused"`
		PausedProtocols []string `json:"paused_protocols"`
	}
	var s status
	q.json(t, "GET", "/api/v1/status", "", 200, &s)
	if s.SeedingPaused || q.set.SeedingPausedCached() {
		t.Fatalf("default status = %+v, want seeding not paused", s)
	}
	if rec := q.do("GET", "/api/v1/status", nil, ""); !strings.Contains(rec.Body.String(), `"seeding_paused":false`) {
		t.Errorf("GET /status = %s, want seeding_paused present when false", rec.Body)
	}

	q.json(t, "PUT", "/api/v1/status", `{"seeding_paused":true}`, 200, &s)
	if !s.SeedingPaused || s.DownloadsPaused || len(s.PausedProtocols) != 0 || len(q.ctl.downloads) != 0 {
		t.Fatalf("PUT answered %+v (engine calls %v), want only seeding paused", s, q.ctl.downloads)
	}
	if !q.set.SeedingPausedCached() {
		t.Error("the torrent client's view does not see the pause at once")
	}
	q.json(t, "PUT", "/api/v1/status", `{"downloads_paused":true}`, 200, &s)
	if !s.SeedingPaused || !s.DownloadsPaused {
		t.Errorf("a PUT without seeding_paused changed it: %+v", s)
	}
	q.json(t, "PUT", "/api/v1/status", `{"downloads_paused":false}`, 200, nil)

	found := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<16), 1<<20)
		for sc.Scan() {
			if l := sc.Text(); strings.HasPrefix(l, "data: ") && strings.Contains(l, `"topic":"status"`) && strings.Contains(l, `"seeding_paused":true`) {
				found <- l
				return
			}
		}
	}()
	select {
	case <-found:
	case <-time.After(5 * time.Second):
		t.Fatal("no status event with seeding_paused on the stream")
	}

	// A restart: a new settings store and API over the same database.
	q.set = settings.New(q.st)
	q.api = New(Options{Jobs: q.jobs, Control: q.ctl, Settings: q.set})
	q.mux = http.NewServeMux()
	q.api.Routes(q.mux)
	q.json(t, "GET", "/api/v1/status", "", 200, &s)
	if !s.SeedingPaused || !q.set.SeedingPausedCached() {
		t.Errorf("after the restart: %+v, cached %v, want seeding paused", s, q.set.SeedingPausedCached())
	}
	q.json(t, "PUT", "/api/v1/status", `{"seeding_paused":false}`, 200, &s)
	if s.SeedingPaused || q.set.SeedingPausedCached() {
		t.Errorf("resumed: %+v", s)
	}
	if v, err := q.set.SeedingPaused(context.Background()); err != nil || v {
		t.Errorf("stored flag = %v, %v", v, err)
	}
}

// TestManualSeedingPauseTakesOverFromSchedule (GONZBD-322): a pause of uploading that a rule set stays the
// schedule's while a request leaves it as it is, and becomes the user's when a request changes it; the
// schedule is told that switch was changed by hand.
// Fails if: an untouched pause loses its mark, a changed one keeps it, or the schedule is not told.
func TestManualSeedingPauseTakesOverFromSchedule(t *testing.T) {
	q := newQueueEnv(t)
	ctl := &dimControl{}
	q.api = New(Options{Jobs: q.jobs, Control: ctl, Settings: q.set, Queue: q.qs})
	q.mux = http.NewServeMux()
	q.api.Routes(q.mux)
	ctx := context.Background()
	if ch, err := q.set.ScheduleSeedingPause(ctx, true); err != nil || !ch {
		t.Fatalf("rule pause: %v %v", ch, err)
	}
	q.json(t, "PUT", "/api/v1/status", `{"seeding_paused":true}`, 200, nil) // already paused: no change
	if on, _ := q.set.ScheduledSeedingPause(ctx); !on {
		t.Error("a request that left the pause as it is took it from the schedule")
	}
	if m, _ := ctl.seen(); len(m) != 0 {
		t.Errorf("manual marks %v, want none", m)
	}
	q.json(t, "PUT", "/api/v1/status", `{"seeding_paused":false}`, 200, nil)
	q.json(t, "PUT", "/api/v1/status", `{"seeding_paused":true}`, 200, nil)
	if on, _ := q.set.ScheduledSeedingPause(ctx); on {
		t.Error("a pause set by hand is still the schedule's")
	}
	if m, _ := ctl.seen(); len(m) != 2 || m[0] != "seeding" {
		t.Errorf("manual marks %v, want seeding twice", m)
	}
}
