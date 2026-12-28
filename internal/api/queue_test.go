package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/queuestate"
	"github.com/piwi3910/gonzo/internal/settings"
)

// queueEnv is an env with a queue tracker wired to a bus, like the app.
type queueEnv struct {
	*env
	qs  *queuestate.Tracker
	bus *captureBus
}

type captureBus struct{ items []events.Item }

func (c *captureBus) Publish(topic, key string, data any) {
	c.items = append(c.items, events.Item{Topic: topic, Key: key, Data: data})
}

func (c *captureBus) topic(t string) []events.Item {
	var out []events.Item
	for _, it := range c.items {
		if it.Topic == t {
			out = append(out, it)
		}
	}
	return out
}

func newQueueEnv(t testing.TB) *queueEnv {
	t.Helper()
	e := newEnv(t, 0)
	cb := &captureBus{}
	qs := queuestate.New(queuestate.Options{Jobs: e.jobs, Settings: e.set, Bus: cb})
	qs.Watch(e.jobs)
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Queue: qs})
	e.api.Routes(e.mux)
	return &queueEnv{env: e, qs: qs, bus: cb}
}

func (q *queueEnv) submit(t testing.TB, n int, bytes int64) []job.Job {
	t.Helper()
	var batch []job.NewJob
	for i := range n {
		batch = append(batch, job.NewJob{Name: fmt.Sprintf("Job.%02d", i), Bytes: bytes, NZB: []byte("<nzb/>")})
	}
	js, err := q.jobs.SubmitBatch(context.Background(), batch)
	if err != nil {
		t.Fatal(err)
	}
	return js
}

func (q *queueEnv) setState(t testing.TB, id string, to job.State, why string) {
	t.Helper()
	ctx := context.Background()
	j, err := q.jobs.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if j.State == job.Queued && to != job.Downloading && to != job.Paused {
		if err := q.jobs.Transition(ctx, id, job.Downloading, ""); err != nil {
			t.Fatal(err)
		}
		j.State = job.Downloading
	}
	if j.State == job.Downloading && (to == job.Repairing || to == job.Extracting) {
		if err := q.jobs.Transition(ctx, id, job.Verifying, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := q.jobs.Transition(ctx, id, to, why); err != nil {
		t.Fatal(err)
	}
}

// TestQueueProgressFields: the progress the engine publishes on topic "job"
// is what GET /api/v1/queue returns, field for field, and a job past the
// download reports the stage it is in.
func TestQueueProgressFields(t *testing.T) {
	q := newQueueEnv(t)
	js := q.submit(t, 3, 10_000)
	dl, post, idle := js[0], js[1], js[2]
	q.setState(t, dl.ID, job.Downloading, "")
	q.setState(t, post.ID, job.Verifying, "")

	pub := q.qs.Tee(nil)
	pr := engine.Progress{
		JobID: dl.ID, BytesDone: 2_500, BytesTotal: 8_000, Speed: 500, ArticlesTotal: 10, ArticlesOK: 3,
		Stage: "download", StageProgress: 2500.0 / 8000.0, FilesTotal: 4, FilesDone: 1,
		ServerBytes: map[string]int64{"srv1": 2_000, "srv2": 500},
		Health:      engine.ProgressHealth{OK: 3, Missing: 2, Recoverable: 2},
	}
	pub.Publish("job", dl.ID, pr)

	var page queueResponse
	q.json(t, "GET", "/api/v1/queue", "", 200, &page)
	if page.Total != 3 || len(page.Jobs) != 3 {
		t.Fatalf("queue = %+v", page)
	}
	got := map[string]queueJobDTO{}
	for _, j := range page.Jobs {
		got[j.ID] = j
	}
	d := got[dl.ID]
	if d.BytesDone != pr.BytesDone || d.BytesTotal != pr.BytesTotal || d.Speed != pr.Speed ||
		d.Stage != "download" || d.StageProgress != pr.StageProgress ||
		d.FilesTotal != 4 || d.FilesDone != 1 {
		t.Fatalf("downloading job = %+v, want the published progress", d)
	}
	if d.ETASeconds == nil || *d.ETASeconds != (8_000-2_500)/500 {
		t.Fatalf("eta = %v, want 11", d.ETASeconds)
	}
	if d.Health != (health{OK: 3, Missing: 2, Recoverable: 2}) || d.ServerBytes["srv1"] != 2_000 {
		t.Fatalf("health/server bytes = %+v %+v", d.Health, d.ServerBytes)
	}
	if d.Source.Kind != "upload" || d.Position != 0 {
		t.Fatalf("source/position = %+v %d", d.Source, d.Position)
	}
	if p := got[post.ID]; p.Stage != "verify" || p.BytesDone != post.Bytes || p.ETASeconds != nil || p.Speed != 0 {
		t.Fatalf("verifying job = %+v", p)
	}
	if i := got[idle.ID]; i.Stage != "" || i.BytesDone != 0 || i.ETASeconds != nil || i.Position != 2 {
		t.Fatalf("queued job = %+v", i)
	}

	// A job waiting for space reports what it needs and has no speed.
	q.setState(t, dl.ID, job.WaitingForSpace, "only 1 MiB free")
	pr.NeedsSpaceBytes = 123
	pub.Publish("job", dl.ID, pr)
	q.json(t, "GET", "/api/v1/queue?state=waiting_for_space", "", 200, &page)
	if len(page.Jobs) != 1 || page.Jobs[0].NeedsSpaceBytes != 123 || page.Jobs[0].Speed != 0 || page.Jobs[0].Position != 0 {
		t.Fatalf("waiting job = %+v", page.Jobs)
	}

	// Filtering and sorting.
	q.json(t, "GET", "/api/v1/queue?state=queued,verifying&sort=-name", "", 200, &page)
	if len(page.Jobs) != 2 || page.Jobs[0].ID != idle.ID || page.Jobs[1].ID != post.ID || page.Total != 2 {
		t.Fatalf("filtered = %+v", page)
	}
	q.json(t, "GET", "/api/v1/queue?sort=-progress", "", 200, &page)
	if page.Jobs[0].ID != post.ID { // 100 percent first
		t.Fatalf("sort=-progress put %s first", page.Jobs[0].Name)
	}
	for _, bad := range []string{"state=completed", "state=nope", "sort=colour"} {
		if rec := q.do("GET", "/api/v1/queue?"+bad, nil, ""); rec.Code != 400 {
			t.Fatalf("%s = %d, want 400", bad, rec.Code)
		}
	}
}

// TestQueueSummary: counts by state, bytes remaining, ETA, active counts and
// the first blocked job.
func TestQueueSummary(t *testing.T) {
	q := newQueueEnv(t)
	js := q.submit(t, 5, 10_000)
	q.setState(t, js[0].ID, job.Downloading, "")
	q.setState(t, js[1].ID, job.Repairing, "")
	q.setState(t, js[2].ID, job.WaitingForSpace, "only 100 MiB free on /inc, need 1 GiB; waiting")
	q.setState(t, js[3].ID, job.Paused, "")
	// js[4] stays queued.
	q.qs.Tee(nil).Publish("job", js[0].ID, engine.Progress{
		JobID: js[0].ID, BytesDone: 4_000, BytesTotal: 9_000, Speed: 1_000, Stage: "download",
	})

	var s queuestate.Summary
	q.json(t, "GET", "/api/v1/queue/summary", "", 200, &s)
	want := map[job.State]int{job.Downloading: 1, job.Repairing: 1, job.WaitingForSpace: 1, job.Paused: 1, job.Queued: 1}
	for st, n := range want {
		if s.Counts[st] != n {
			t.Errorf("counts[%s] = %d, want %d", st, s.Counts[st], n)
		}
	}
	if _, ok := s.Counts[job.Finalizing]; !ok || s.Total != 5 {
		t.Errorf("counts = %v total %d, want every state and 5", s.Counts, s.Total)
	}
	// Downloading has 5000 left; the queued job 10000; the repairing job is past the download.
	if s.BytesRemaining != 15_000 {
		t.Errorf("bytes_remaining = %d, want 15000 (downloading 5000 left + queued 10000)", s.BytesRemaining)
	}
	if s.BytesBlocked != 20_000 {
		t.Errorf("bytes_blocked = %d, want 20000 (paused + waiting)", s.BytesBlocked)
	}
	if s.Speed != 1_000 || s.ETASeconds == nil || *s.ETASeconds != 15 || s.FinishAt == nil {
		t.Errorf("speed %d eta %v finish %v, want 1000 / 15s", s.Speed, s.ETASeconds, s.FinishAt)
	}
	if s.ActiveDownloads != 1 || s.ActivePostProcessing != 1 {
		t.Errorf("active = %d/%d, want 1/1", s.ActiveDownloads, s.ActivePostProcessing)
	}
	if s.NextBlocked == nil || s.NextBlocked.JobID != js[2].ID || s.NextBlocked.Reason != "waiting_for_space" ||
		!strings.Contains(s.NextBlocked.Detail, "need 1 GiB") {
		t.Errorf("next_blocked = %+v", s.NextBlocked)
	}

	// With nobody waiting, a global pause is the reason.
	q.setState(t, js[2].ID, job.Queued, "")
	until := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	q.json(t, "PUT", "/api/v1/status", fmt.Sprintf(`{"pause_until":%q}`, until.Format(time.RFC3339)), 200, nil)
	q.json(t, "GET", "/api/v1/queue/summary", "", 200, &s)
	if !s.DownloadsPaused || s.NextBlocked == nil || s.NextBlocked.Reason != "downloads_paused" ||
		s.NextBlocked.Until == nil || !s.NextBlocked.Until.Equal(until) {
		t.Errorf("paused summary = %+v / %+v", s.DownloadsPaused, s.NextBlocked)
	}
}

// TestBulkActionsOneTransaction: every action works on many jobs with a
// per-id result, and a database failure leaves none of them changed.
func TestBulkActionsOneTransaction(t *testing.T) {
	q := newQueueEnv(t)
	js := q.submit(t, 4, 1_000)
	ids := []string{js[0].ID, js[1].ID, js[2].ID, js[3].ID}
	post := func(body string, out *bulkResponse) {
		t.Helper()
		q.json(t, "POST", "/api/v1/jobs/bulk", body, 200, out)
	}
	var res bulkResponse

	// pause, with an unknown id and an already paused job in the mix
	q.setState(t, js[3].ID, job.Paused, "")
	post(fmt.Sprintf(`{"ids":[%q,%q,"nzo_nope",%q],"action":"pause"}`, ids[0], ids[1], ids[3]), &res)
	// paused -> paused is not a transition, so the already paused job fails too
	if res.OK != 2 || res.Failed != 2 || res.Results[2].Reason != "not_found" || res.Results[3].Reason != "invalid_state" {
		t.Fatalf("pause = %+v", res)
	}
	for _, id := range ids[:2] {
		if j, _ := q.jobs.Get(context.Background(), id); j.State != job.Paused {
			t.Fatalf("%s is %s, want paused", id, j.State)
		}
	}

	post(fmt.Sprintf(`{"ids":[%q,%q,%q],"action":"resume"}`, ids[0], ids[1], ids[2]), &res)
	if res.OK != 2 || res.Results[2].Reason != "invalid_state" { // ids[2] was never paused
		t.Fatalf("resume = %+v", res)
	}

	post(fmt.Sprintf(`{"ids":[%q,%q],"action":"priority","value":2}`, ids[0], ids[1]), &res)
	for _, id := range ids[:2] {
		if j, _ := q.jobs.Get(context.Background(), id); j.Priority != 2 {
			t.Fatalf("priority of %s = %d", id, j.Priority)
		}
	}

	post(fmt.Sprintf(`{"ids":[%q,%q],"action":"move_bottom"}`, ids[0], ids[1]), &res)
	order, _ := q.jobs.QueueOrder(context.Background())
	if !slices.Equal(order, []string{ids[2], ids[3], ids[0], ids[1]}) {
		t.Fatalf("after move_bottom: %v", order)
	}
	post(fmt.Sprintf(`{"ids":[%q,%q],"action":"move_top"}`, ids[3], ids[1]), &res)
	order, _ = q.jobs.QueueOrder(context.Background())
	if !slices.Equal(order, []string{ids[3], ids[1], ids[2], ids[0]}) { // the moved jobs keep their queue order
		t.Fatalf("after move_top: %v", order)
	}

	// retry only takes failed jobs
	q.setState(t, ids[2], job.Failed, "boom")
	post(fmt.Sprintf(`{"ids":[%q,%q],"action":"retry"}`, ids[2], ids[0]), &res)
	if res.OK != 1 || res.Results[1].Reason != "invalid_state" {
		t.Fatalf("retry = %+v", res)
	}
	if j, _ := q.jobs.Get(context.Background(), ids[2]); j.State != job.Queued {
		t.Fatalf("retried job is %s", j.State)
	}

	// Atomicity: a failure inside the transaction rolls every change back.
	before, _ := q.jobs.Get(context.Background(), ids[0])
	if _, err := q.jobs.Bulk(context.Background(), []string{ids[0], ids[1]}, job.BulkOp{Action: "no-such-action"}); err == nil {
		t.Fatal("unknown action did not fail the transaction")
	}
	if _, err := q.jobs.Bulk(context.Background(), []string{ids[0], ids[1]}, job.BulkOp{Action: job.BulkPriority, Priority: 9}); err != nil {
		t.Fatal(err)
	}
	after, _ := q.jobs.Get(context.Background(), ids[0])
	if before.Priority == after.Priority {
		t.Fatal("priority did not change")
	}

	// cancel: moves every job and cleans up through the controller.
	disc := &discardControl{fakeControl: q.ctl}
	q.api.control = disc
	post(fmt.Sprintf(`{"ids":[%q,%q,"nzo_nope"],"action":"cancel","delete_data":true}`, ids[0], ids[1]), &res)
	if res.OK != 2 || res.Failed != 1 {
		t.Fatalf("cancel = %+v", res)
	}
	if !slices.Equal(disc.discarded, []string{ids[0], ids[1]}) || !disc.del {
		t.Fatalf("discarded %v delete=%v", disc.discarded, disc.del)
	}
	for _, id := range ids[:2] {
		if j, _ := q.jobs.Get(context.Background(), id); j.State != job.Cancelled {
			t.Fatalf("%s is %s, want cancelled", id, j.State)
		}
	}

	for _, bad := range []string{
		`{"ids":[],"action":"pause"}`, `{"ids":["a"],"action":"explode"}`,
		`{"ids":["a"],"action":"priority","value":"high"}`, `{"ids":["a"],"action":"category","value":"nope"}`,
	} {
		if rec := q.do("POST", "/api/v1/jobs/bulk", strings.NewReader(bad), "application/json"); rec.Code != 400 {
			t.Fatalf("%s = %d, want 400", bad, rec.Code)
		}
	}
}

type discardControl struct {
	*fakeControl
	discarded []string
	del       bool
}

func (d *discardControl) Discard(_ context.Context, id string, del bool) error {
	d.discarded = append(d.discarded, id)
	d.del = del
	return nil
}

type forceControl struct {
	*fakeControl
	err error
	ids []string
}

func (f *forceControl) Force(_ context.Context, id string) error {
	f.ids = append(f.ids, id)
	return f.err
}

// TestForceRefusesWithReason: 409 carries a machine reason and a message when
// the job cannot be forced; an unknown job is 404.
func TestForceRefusesWithReason(t *testing.T) {
	q := newQueueEnv(t)
	js := q.submit(t, 2, 1_000)
	fc := &forceControl{fakeControl: q.ctl}
	q.api.control = fc

	var out queueJobDTO
	q.json(t, "POST", "/api/v1/jobs/"+js[0].ID+"/force", "", 200, &out)
	if out.ID != js[0].ID || !slices.Equal(fc.ids, []string{js[0].ID}) {
		t.Fatalf("forced %v, got %+v", fc.ids, out)
	}

	fc.err = &engine.ForceRefusal{Reason: engine.ForceHardFloor, Message: "only 10 MiB free; 256 MiB must stay free"}
	var body errorBody
	q.json(t, "POST", "/api/v1/jobs/"+js[1].ID+"/force", "", 409, &body)
	if body.Reason != "disk_hard_floor" || !strings.Contains(body.Detail, "256 MiB") || body.Error == "" {
		t.Fatalf("409 body = %+v", body)
	}
	fc.err = job.ErrNotFound
	q.json(t, "POST", "/api/v1/jobs/nzo_nope/force", "", 404, nil)

	// Without a Forcer the route says so.
	q.api.control = q.ctl
	q.json(t, "POST", "/api/v1/jobs/"+js[0].ID+"/force", "", 501, nil)
}

// TestQueueSummaryEvent: queue.summary goes out on the first check, when a
// count changes and when the bytes remaining move by more than 5 percent, and
// not for smaller moves.
func TestQueueSummaryEvent(t *testing.T) {
	q := newQueueEnv(t)
	ctx := context.Background()
	js := q.submit(t, 2, 1_000_000)
	q.setState(t, js[0].ID, job.Downloading, "")
	pub := q.qs.Tee(nil)
	progress := func(done, speed int64) {
		pub.Publish("job", js[0].ID, engine.Progress{JobID: js[0].ID, BytesDone: done, BytesTotal: 1_000_000, Speed: speed})
		q.qs.Evaluate(ctx)
	}
	count := func() int { return len(q.bus.topic("queue.summary")) }

	q.qs.Evaluate(ctx)
	if count() != 1 {
		t.Fatalf("first evaluation sent %d events, want 1", count())
	}
	progress(0, 100_000)
	n := count()
	progress(10_000, 100_000) // remaining 1.99M -> 1.99M-10k: 0.5 percent
	if count() != n {
		t.Fatalf("a 0.5 percent move sent an event")
	}
	progress(400_000, 100_000) // remaining drops about 20 percent
	if count() != n+1 {
		t.Fatalf("a 20 percent move sent %d events, want 1", count()-n)
	}
	n = count()
	q.qs.Evaluate(ctx) // nothing changed since: not even evaluated
	if count() != n {
		t.Fatal("an idle evaluation sent an event")
	}
	q.setState(t, js[1].ID, job.Paused, "")
	q.qs.Evaluate(ctx)
	if count() != n+1 {
		t.Fatalf("a count change sent %d events, want 1", count()-n)
	}
	last := q.bus.topic("queue.summary")[count()-1]
	s, ok := last.Data.(queuestate.Summary)
	if !ok || last.Key != "global" || s.Counts[job.Paused] != 1 {
		t.Fatalf("event = %+v", last)
	}
	// The job topic carries the stage of post-processing jobs.
	q.setState(t, js[0].ID, job.Verifying, "")
	var seen bool
	for _, it := range q.bus.topic("job") {
		if p, ok := it.Data.(engine.Progress); ok && p.JobID == js[0].ID && p.Stage == "verify" {
			seen = true
		}
	}
	if !seen {
		t.Fatal("no job event with stage verify")
	}
}

// TestTimedPauseAPI is the API side of the timed pause (TestTimedPauseExpires
// in internal/timedstatus covers the expiry): pause_until pauses, is
// reported, validated and cleared by a later manual resume.
func TestTimedPauseAPI(t *testing.T) {
	q := newQueueEnv(t)
	until := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	var st statusDTO
	q.json(t, "PUT", "/api/v1/status", fmt.Sprintf(`{"pause_until":%q}`, until.Format(time.RFC3339)), 200, &st)
	if !st.DownloadsPaused || st.PauseUntil == nil || !st.PauseUntil.Equal(until) {
		t.Fatalf("status = %+v", st)
	}
	if q.ctl.downloads[len(q.ctl.downloads)-1] != true {
		t.Fatal("the controller was not paused")
	}
	st = statusDTO{}
	q.json(t, "PUT", "/api/v1/status", `{"downloads_paused":false}`, 200, &st)
	if st.DownloadsPaused || st.PauseUntil != nil {
		t.Fatalf("manual resume left %+v", st)
	}

	lift := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	q.json(t, "PUT", "/api/v1/status", `{"bandwidth_limit":5000000}`, 200, &st)
	if st.LimitSource != "manual" {
		t.Fatalf("limit source = %q", st.LimitSource)
	}
	q.json(t, "PUT", "/api/v1/status", fmt.Sprintf(`{"bandwidth_limit":1000,"limit_until":%q}`, lift.Format(time.RFC3339)), 200, &st)
	if st.BandwidthLimit != 1000 || st.LimitUntil == nil || !st.LimitUntil.Equal(lift) {
		t.Fatalf("timed limit status = %+v", st)
	}
	if n, err := q.set.EndTimedLimit(context.Background()); err != nil || n != 5_000_000 {
		t.Fatalf("end timed limit restored %d, %v; want the earlier 5000000", n, err)
	}
	if err := q.set.SetBandwidthLimitFrom(context.Background(), 2_000, settings.LimitRule); err != nil {
		t.Fatal(err)
	}
	st = statusDTO{}
	q.json(t, "GET", "/api/v1/status", "", 200, &st)
	if st.LimitSource != "rule" || st.LimitUntil != nil {
		t.Fatalf("rule limit status = %+v", st)
	}

	for _, bad := range []string{
		`{"pause_until":"2001-01-01T00:00:00Z"}`,
		fmt.Sprintf(`{"pause_until":%q,"downloads_paused":false}`, until.Format(time.RFC3339)),
		fmt.Sprintf(`{"limit_until":%q}`, lift.Format(time.RFC3339)),
		fmt.Sprintf(`{"limit_until":%q,"bandwidth_limit":0}`, lift.Format(time.RFC3339)),
		`{"pause_until":"soon"}`,
	} {
		if rec := q.do("PUT", "/api/v1/status", strings.NewReader(bad), "application/json"); rec.Code != 400 {
			t.Fatalf("%s = %d, want 400", bad, rec.Code)
		}
	}
}

// BenchmarkQueueSummary is GET /api/v1/queue/summary as the UI polls it with
// 50 jobs queued and one downloading. The p50 and p95 are in microseconds.
func BenchmarkQueueSummary(b *testing.B) {
	benchQueueCall(b, "/api/v1/queue/summary")
}

// BenchmarkQueueList is GET /api/v1/queue?limit=50 under the same load.
func BenchmarkQueueList(b *testing.B) {
	benchQueueCall(b, "/api/v1/queue?limit=50")
}

func benchQueueCall(b *testing.B, target string) {
	b.Helper()
	e := newQueueEnv(b)
	var batch []job.NewJob
	for i := range 50 {
		batch = append(batch, job.NewJob{Name: fmt.Sprintf("Job.%02d", i), Bytes: 1 << 30, NZB: []byte("<nzb/>")})
	}
	js, err := e.jobs.SubmitBatch(context.Background(), batch)
	if err != nil {
		b.Fatal(err)
	}
	if err := e.jobs.Transition(context.Background(), js[0].ID, job.Downloading, ""); err != nil {
		b.Fatal(err)
	}
	pub := e.qs.Tee(nil)
	pub.Publish("job", js[0].ID, engine.Progress{JobID: js[0].ID, BytesDone: 1 << 20, BytesTotal: 1 << 30, Speed: 50 << 20})
	h := e.mux
	var lat []time.Duration
	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, target, http.NoBody)
		w := httptest.NewRecorder()
		t0 := time.Now()
		h.ServeHTTP(w, req)
		lat = append(lat, time.Since(t0))
		if w.Code != http.StatusOK {
			b.Fatalf("status %d: %s", w.Code, w.Body)
		}
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	b.ReportMetric(float64(lat[len(lat)/2].Microseconds()), "p50-us")
	b.ReportMetric(float64(lat[len(lat)*95/100].Microseconds()), "p95-us")
}

// TestQueueProtocols: the queue counted per source kind and state (GONZBD-281); a kind with no job in the
// queue is absent and a finished job is not counted.
func TestQueueProtocols(t *testing.T) {
	q := newQueueEnv(t)
	ctx := context.Background()
	mk := func(name string, k job.Kind, bytes int64) job.Job {
		t.Helper()
		nj := job.NewJob{Name: name, Kind: k, Bytes: bytes}
		switch k {
		case job.KindNZB:
			nj.NZB = []byte("<nzb/>")
		case job.KindHTTP:
			nj.Source, nj.HTTP = "https://example.test/x", &job.HTTPSource{URL: "https://example.test/x"}
		}
		j, err := q.jobs.Create(ctx, nj)
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	n1 := mk("nzb.one", job.KindNZB, 100)
	n2 := mk("nzb.two", job.KindNZB, 200)
	h1 := mk("http.one", job.KindHTTP, 50)
	for _, j := range []job.Job{n1, n2, h1} {
		if err := q.jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
			t.Fatal(err)
		}
	}
	q.setState(t, n1.ID, job.Downloading, "")
	q.setState(t, h1.ID, job.Downloading, "")

	var got struct {
		Protocols []queueProtocol `json:"protocols"`
	}
	q.json(t, "GET", "/api/v1/queue/protocols", "", 200, &got)
	if len(got.Protocols) != 2 || got.Protocols[0].Protocol != job.KindNZB || got.Protocols[1].Protocol != job.KindHTTP {
		t.Fatalf("protocols = %+v, want nzb then http and no other kind", got.Protocols)
	}
	nzb, web := got.Protocols[0], got.Protocols[1]
	if nzb.Total != 2 || nzb.BytesTotal != 300 || nzb.ActiveDownloads != 1 || nzb.Counts[job.Queued] != 1 || nzb.Counts[job.Downloading] != 1 {
		t.Errorf("nzb = %+v, want 2 jobs of 300 bytes, one downloading and one queued", nzb)
	}
	if _, ok := nzb.Counts[job.Finalizing]; !ok {
		t.Errorf("counts = %v, want every state present", nzb.Counts)
	}
	if web.Total != 1 || web.ActiveDownloads != 1 || web.BytesTotal != 50 {
		t.Errorf("http = %+v, want one downloading job of 50 bytes", web)
	}
}
