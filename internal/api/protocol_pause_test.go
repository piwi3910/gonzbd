package api

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/queuestate"
	"github.com/piwi3910/gonzo/internal/settings"
)

type pausedStatus struct {
	DownloadsPaused    bool                 `json:"downloads_paused"`
	PausedProtocols    []string             `json:"paused_protocols"`
	ProtocolPauseUntil map[string]time.Time `json:"protocol_pause_until"`
	PauseUntil         *time.Time           `json:"pause_until"`
}

func (e *env) status(t *testing.T) pausedStatus {
	t.Helper()
	var s pausedStatus
	e.json(t, "GET", "/api/v1/status", "", 200, &s)
	return s
}

// startJob records a job of kind k and moves it to downloading when asked.
func startJob(t *testing.T, e *env, name string, k job.Kind, downloading bool) job.Job {
	t.Helper()
	ctx := context.Background()
	js, err := e.jobs.SubmitBatch(ctx, []job.NewJob{{Name: name, Kind: k}})
	if err != nil {
		t.Fatal(err)
	}
	if downloading {
		if err := e.jobs.Transition(ctx, js[0].ID, job.Downloading, ""); err != nil {
			t.Fatal(err)
		}
	}
	return js[0]
}

// TestStatusPausedProtocols: GET /status lists no paused protocol by default; PUT paused_protocols
// replaces the list, answers it and leaves the global flag alone; an unknown name is 400 with its
// field and changes nothing; an empty list resumes everything.
// Fails if: the list is missing or null, the global flag moves with it, a bad request applies part of
// its body, or the list does not replace.
func TestStatusPausedProtocols(t *testing.T) {
	e := protocolEnv(t)
	if s := e.status(t); s.PausedProtocols == nil || len(s.PausedProtocols) != 0 || s.DownloadsPaused {
		t.Fatalf("default status = %+v, want an empty list and no global pause", s)
	}
	var s pausedStatus
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent","nzb"]}`, 200, &s)
	if !slices.Equal(s.PausedProtocols, []string{"nzb", "torrent"}) || s.DownloadsPaused {
		t.Fatalf("PUT answered %+v, want nzb and torrent paused and the global flag unchanged", s)
	}
	if got := e.status(t); !slices.Equal(got.PausedProtocols, []string{"nzb", "torrent"}) {
		t.Errorf("GET = %+v", got)
	}
	if len(e.ctl.downloads) != 0 {
		t.Errorf("the engine's global pause was called with %v", e.ctl.downloads)
	}
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent"]}`, 200, &s)
	if !slices.Equal(s.PausedProtocols, []string{"torrent"}) {
		t.Errorf("a new list must replace the old one, got %v", s.PausedProtocols)
	}
	rec := e.do("PUT", "/api/v1/status", strings.NewReader(`{"paused_protocols":["usenet"],"downloads_paused":true}`), "application/json")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "paused_protocols") {
		t.Errorf("unknown protocol = %d %s, want 400 naming the field", rec.Code, rec.Body)
	}
	if got := e.status(t); got.DownloadsPaused || !slices.Equal(got.PausedProtocols, []string{"torrent"}) {
		t.Errorf("a refused request changed %+v", got)
	}
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":[]}`, 200, &s)
	if len(s.PausedProtocols) != 0 || s.PausedProtocols == nil {
		t.Errorf("an empty list = %#v, want []", s.PausedProtocols)
	}
}

// TestPausedProtocolHoldsOnlyItsJobs: pausing torrents pauses the downloading torrent, holds the queued
// one in the engine, accepts a new torrent and holds it too, and leaves Usenet running.
// Fails if: a torrent keeps downloading, a torrent can start, a new torrent is refused, or a Usenet job
// is paused or held.
func TestPausedProtocolHoldsOnlyItsJobs(t *testing.T) {
	e := protocolEnv(t)
	ctx := context.Background()
	td := startJob(t, e, "torrent downloading", job.KindTorrent, true)
	tq := startJob(t, e, "torrent queued", job.KindTorrent, false)
	nd := startJob(t, e, "usenet downloading", job.KindNZB, true)
	nq := startJob(t, e, "usenet queued", job.KindNZB, false)
	tv := startJob(t, e, "torrent verifying", job.KindTorrent, true)
	if err := e.jobs.Transition(ctx, tv.ID, job.Verifying, ""); err != nil {
		t.Fatal(err)
	}

	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent"]}`, 200, nil)

	got, _ := e.jobs.Get(ctx, td.ID)
	if got.State != job.Paused || got.Reason.Code != job.ReasonProtocolPaused || got.Reason.Params["protocol"] != "torrent" {
		t.Errorf("the downloading torrent = %s %+v, want paused with protocol_paused", got.State, got.Reason)
	}
	if hold, _ := e.jobs.HoldOf(ctx, td.ID); hold != job.HoldProtocolPaused {
		t.Errorf("hold = %q, want %q", hold, job.HoldProtocolPaused)
	}
	for id, want := range map[string]job.State{tq.ID: job.Queued, nd.ID: job.Downloading, nq.ID: job.Queued, tv.ID: job.Verifying} {
		if j, _ := e.jobs.Get(ctx, id); j.State != want {
			t.Errorf("%s is %s, want %s", j.Name, j.State, want)
		}
	}

	// A torrent added now is accepted, and waits.
	added := startJob(t, e, "torrent added while paused", job.KindTorrent, false)
	eng := engine.New(engine.Options{Admitters: []engine.Admitter{engine.ProtocolPausedAdmitter(e.set.ProtocolsPausedCached)}})
	for _, j := range []job.Job{tq, added} {
		if h, held := eng.HeldBy(j); !held || h.Kind != job.HoldProtocolPaused {
			t.Errorf("%s: HeldBy = %+v %v, want held by protocol_paused", j.Name, h, held)
		}
	}
	if _, held := eng.HeldBy(nq); held {
		t.Error("a Usenet job is held while only torrents are paused")
	}

	// The queue shows why.
	var q struct {
		Jobs []struct {
			ID           string         `json:"id"`
			PausedReason string         `json:"paused_reason"`
			PausedParams map[string]any `json:"paused_params"`
		} `json:"jobs"`
	}
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	for _, j := range q.Jobs {
		if j.ID == td.ID && (j.PausedReason != "protocol_paused" || j.PausedParams["protocol"] != "torrent") {
			t.Errorf("queue row %+v, want paused_reason protocol_paused", j)
		}
	}
}

// TestResumeProtocolKeepsManualPauses: resuming the protocol queues the jobs the protocol pause paused
// and not the one the user paused by hand, before or during the pause.
// Fails if: a hand-paused job is resumed, or a job the pause paused stays paused.
func TestResumeProtocolKeepsManualPauses(t *testing.T) {
	e := protocolEnv(t)
	ctx := context.Background()
	byUser := startJob(t, e, "by user", job.KindTorrent, true)
	byProtocol := startJob(t, e, "by protocol", job.KindTorrent, true)
	if err := e.jobs.Pause(ctx, byUser.ID); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent"]}`, 200, nil)
	if j, _ := e.jobs.Get(ctx, byUser.ID); j.State != job.Paused || j.Reason.Code == job.ReasonProtocolPaused {
		t.Fatalf("the job the user paused = %s %+v, want it as the user left it", j.State, j.Reason)
	}
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":[]}`, 200, nil)
	if j, _ := e.jobs.Get(ctx, byProtocol.ID); j.State != job.Queued || j.Reason.Code != "" {
		t.Errorf("the job the protocol paused = %s %+v, want queued", j.State, j.Reason)
	}
	if hold, _ := e.jobs.HoldOf(ctx, byProtocol.ID); hold != "" {
		t.Errorf("hold after the resume = %q", hold)
	}
	if j, _ := e.jobs.Get(ctx, byUser.ID); j.State != job.Paused {
		t.Errorf("the job the user paused = %s, want paused", j.State)
	}
}

// TestPausedProtocolsSurviveRestart: the pause and its end are stored; a settings store and API built
// over the same database answer them, and the engine's hold still applies.
// Fails if: the state is kept in memory only.
func TestPausedProtocolsSurviveRestart(t *testing.T) {
	e := protocolEnv(t)
	until := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent","http"],"protocol_pause_until":{"http":"`+until.Format(time.RFC3339)+`"}}`, 200, nil)
	e.set = settings.New(e.st) // a restart: a new settings store and API over the same database
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	s := e.status(t)
	if !slices.Equal(s.PausedProtocols, []string{"http", "torrent"}) || !s.ProtocolPauseUntil["http"].Equal(until) || len(s.ProtocolPauseUntil) != 1 {
		t.Errorf("after the restart: %+v, want http (until %s) and torrent paused", s, until)
	}
	if !e.set.ProtocolsPausedCached()[job.KindTorrent] {
		t.Error("the engine's view does not hold torrents after the restart")
	}
}

// TestTimedProtocolPause: protocol_pause_until pauses a protocol until a time, with the same limits as
// pause_until (future, at most a year), only for protocols in paused_protocols when both come, null
// lifts the end, and a protocol named only in protocol_pause_until is paused. Another protocol's
// pause and the global pause_until are untouched.
// Fails if: a past time or an unlisted protocol is accepted, an end is lost, or pause_until moves.
func TestTimedProtocolPause(t *testing.T) {
	e := protocolEnv(t)
	at := func(d time.Duration) string { return `"` + time.Now().Add(d).UTC().Format(time.RFC3339) + `"` }
	for name, body := range map[string]string{
		"past":            `{"protocol_pause_until":{"torrent":` + at(-time.Minute) + `}}`,
		"too far":         `{"protocol_pause_until":{"torrent":` + at(400*24*time.Hour) + `}}`,
		"unknown":         `{"protocol_pause_until":{"usenet":` + at(time.Hour) + `}}`,
		"not in the list": `{"paused_protocols":["nzb"],"protocol_pause_until":{"torrent":` + at(time.Hour) + `}}`,
	} {
		if rec := e.do("PUT", "/api/v1/status", strings.NewReader(body), "application/json"); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s, want 400", name, rec.Code, rec.Body)
		}
	}
	if s := e.status(t); len(s.PausedProtocols) != 0 {
		t.Fatalf("a refused request paused %v", s.PausedProtocols)
	}
	var s pausedStatus
	e.json(t, "PUT", "/api/v1/status", `{"protocol_pause_until":{"torrent":`+at(time.Hour)+`}}`, 200, &s)
	if !slices.Equal(s.PausedProtocols, []string{"torrent"}) || s.ProtocolPauseUntil["torrent"].IsZero() || s.PauseUntil != nil || s.DownloadsPaused {
		t.Errorf("a timed pause = %+v, want torrent paused with an end and no global pause", s)
	}
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent","nzb"]}`, 200, &s)
	if s.ProtocolPauseUntil["torrent"].IsZero() || len(s.ProtocolPauseUntil) != 1 {
		t.Errorf("a pause that goes on must keep its end: %+v", s)
	}
	s = pausedStatus{} // decoding into a map merges
	e.json(t, "PUT", "/api/v1/status", `{"protocol_pause_until":{"torrent":null}}`, 200, &s)
	if len(s.ProtocolPauseUntil) != 0 || len(s.PausedProtocols) != 2 {
		t.Errorf("null must lift the end and keep the pause: %+v", s)
	}
}

// TestGlobalPauseWinsOverProtocolPause: the global flag is independent of the protocol list: it stays
// as set when protocols are paused or resumed, a global resume does not resume a paused protocol, and
// the SABnzbd-style reading (the global flag in GET /status) is the same as before.
// Fails if: a protocol pause sets or clears downloads_paused, or the global resume clears the protocols.
func TestGlobalPauseWinsOverProtocolPause(t *testing.T) {
	e := protocolEnv(t)
	ctx := context.Background()
	tq := startJob(t, e, "torrent", job.KindTorrent, true)
	e.json(t, "PUT", "/api/v1/status", `{"downloads_paused":true,"paused_protocols":["torrent"]}`, 200, nil)
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":[]}`, 200, nil)
	if s := e.status(t); !s.DownloadsPaused {
		t.Fatalf("resuming a protocol cleared the global pause: %+v", s)
	}
	if j, _ := e.jobs.Get(ctx, tq.ID); j.State != job.Queued { // queued, and the engine's global pause keeps it from starting
		t.Errorf("job = %s, want queued behind the global pause", j.State)
	}
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent"]}`, 200, nil)
	e.json(t, "PUT", "/api/v1/status", `{"downloads_paused":false}`, 200, nil)
	if s := e.status(t); s.DownloadsPaused || !slices.Equal(s.PausedProtocols, []string{"torrent"}) {
		t.Errorf("a global resume = %+v, want the protocol still paused", s)
	}
	if got, ok, _ := e.set.Get(ctx, settings.KeyDownloadsPaused); ok && got == "true" {
		t.Errorf("the stored global flag = %q", got)
	}
}

// TestSSEStatusCarriesPausedProtocols: the "status" topic of the live stream and the aggregated
// queue.summary (which the browser tab status is derived from) both carry paused_protocols.
// Fails if: a pause is not published, or the summary does not change with it.
func TestSSEStatusCarriesPausedProtocols(t *testing.T) {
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

	q.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["torrent"]}`, 200, nil)

	found := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<16), 1<<20)
		for sc.Scan() {
			if l := sc.Text(); strings.HasPrefix(l, "data: ") && strings.Contains(l, `"topic":"status"`) {
				found <- l
				return
			}
		}
	}()
	select {
	case l := <-found:
		if !strings.Contains(l, `"paused_protocols":["torrent"]`) {
			t.Errorf("the status event = %s, want paused_protocols", l)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no status event on the stream")
	}

	before := len(q.bus.topic("queue.summary"))
	q.qs.Invalidate()
	q.qs.Evaluate(context.Background())
	items := q.bus.topic("queue.summary")
	if len(items) != before+1 {
		t.Fatalf("queue.summary events %d -> %d, want one more", before, len(items))
	}
	if s, ok := items[len(items)-1].Data.(queuestate.Summary); !ok || !slices.Equal(s.PausedProtocols, []string{"torrent"}) {
		t.Errorf("summary = %+v, want paused_protocols [torrent]", items[len(items)-1].Data)
	}
}

// TestManualProtocolPauseTakesOverFromSchedule (GONZBD-321): a protocol the schedule paused stays the
// schedule's while a request leaves it as it is, and becomes the user's when a request changes it
// (resume, or a new end); the schedule is told that switch was changed by hand. A protocol the
// schedule did not pause is never in its hands.
// Fails if: an untouched protocol loses its mark, a changed one keeps it, or the schedule is not told.
func TestManualProtocolPauseTakesOverFromSchedule(t *testing.T) {
	e := protocolEnv(t)
	ctl := &dimControl{}
	e.api = New(Options{Jobs: e.jobs, Control: ctl, Settings: e.set, Store: e.st, Activity: activity.New(e.st)})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	ctx := context.Background()
	for _, k := range []job.Kind{job.KindRemote, job.KindHTTP} {
		if ch, err := e.set.ScheduleProtocolPause(ctx, k, true); err != nil || !ch {
			t.Fatalf("schedule pause %s: %v %v", k, ch, err)
		}
	}
	owned := func() []job.Kind {
		m, err := e.set.ScheduledPauses(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var out []job.Kind
		for _, k := range job.AllKinds {
			if m[k] {
				out = append(out, k)
			}
		}
		return out
	}
	// The UI sends the whole list when it toggles another protocol: the two stay the schedule's.
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["http","remote","torrent"]}`, 200, nil)
	if got := owned(); !slices.Equal(got, []job.Kind{job.KindHTTP, job.KindRemote}) {
		t.Errorf("after an unrelated change the schedule holds %v, want http and remote", got)
	}
	if m, _ := ctl.seen(); !slices.Equal(m, []string{"protocolpause.torrent"}) {
		t.Errorf("manual marks %v, want only torrent", m)
	}
	e.json(t, "PUT", "/api/v1/status", `{"paused_protocols":["http","torrent"]}`, 200, nil) // remote resumed by hand
	if got := owned(); !slices.Equal(got, []job.Kind{job.KindHTTP}) {
		t.Errorf("after a hand resume of remote the schedule holds %v, want http", got)
	}
	e.json(t, "PUT", "/api/v1/status", `{"protocol_pause_until":{"http":"`+time.Now().Add(time.Hour).UTC().Format(time.RFC3339)+`"}}`, 200, nil)
	if got := owned(); len(got) != 0 {
		t.Errorf("after a hand end for http the schedule holds %v, want nothing", got)
	}
	if m, _ := ctl.seen(); !slices.Equal(m, []string{"protocolpause.torrent", "protocolpause.remote", "protocolpause.http"}) {
		t.Errorf("manual marks %v", m)
	}
}
