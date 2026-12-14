package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/audit"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/jobview"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/par2state"
	"github.com/piwi3910/gonzbd/internal/queuestate"
	"github.com/piwi3910/gonzbd/internal/servers"
)

type fakeLive struct {
	mu sync.Mutex
	m  map[string]engine.Inspection
}

func (f *fakeLive) Inspect(id string) (engine.Inspection, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	in, ok := f.m[id]
	return in, ok
}

type fakeServers struct {
	snaps []servers.Snapshot
	elig  []dl.Server
}

func (f *fakeServers) Snapshots() []servers.Snapshot { return f.snaps }
func (f *fakeServers) Eligible() []dl.Server         { return f.elig }

// fakeProber answers STAT from a predicate on the message id.
type fakeProber struct {
	has func(id string) bool
	err error
}

func (p *fakeProber) Body(context.Context, string, []byte) ([]byte, error) { return nil, nil }
func (p *fakeProber) Probe(_ context.Context, ids []string) ([]bool, error) {
	if p.err != nil {
		return nil, p.err
	}
	out := make([]bool, len(ids))
	for i, id := range ids {
		out[i] = p.has(id)
	}
	return out, nil
}

type nzbSpec struct {
	name string
	segs int
}

// nzbOf builds an NZB whose message ids are "<file index>-<segment>@t".
func nzbOf(files ...nzbSpec) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">`)
	for i, f := range files {
		fmt.Fprintf(&b, `<file poster="p@e.com" date="1700000000" subject="[1/1] - &quot;%s&quot; yEnc (1/%d)"><groups><group>alt.test</group></groups><segments>`, f.name, f.segs)
		for s := 1; s <= f.segs; s++ {
			fmt.Fprintf(&b, `<segment bytes="1000" number="%d">%d-%d@t</segment>`, s, i, s)
		}
		b.WriteString(`</segments></file>`)
	}
	b.WriteString(`</nzb>`)
	return b.String()
}

type detailEnv struct {
	*env
	live   *fakeLive
	srv    *fakeServers
	qs     *queuestate.Tracker
	cats   *categories.Repo
	au     *audit.Log
	reproc []string
	stats  engine.Stats
	// plan is what the retry plan answers; nil leaves the plan out of the answer.
	plan func(job.Job) (job.RetryPlan, error)
}

func newDetailEnv(t *testing.T) *detailEnv {
	t.Helper()
	e := newEnv(t, 0)
	d := &detailEnv{env: e, live: &fakeLive{m: map[string]engine.Inspection{}}, srv: &fakeServers{}, au: audit.New(e.st)}
	d.cats = categories.NewRepo(e.st)
	complete := filepath.Join(t.TempDir(), "complete")
	svc := intake.New(intake.Options{Jobs: e.jobs, Categories: d.cats, CompleteDir: complete})
	t.Cleanup(svc.Wait)
	d.qs = queuestate.New(queuestate.Options{Jobs: e.jobs, Settings: e.set})
	d.qs.Watch(e.jobs)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Intake: svc, Queue: d.qs, Store: e.st,
		Live: d.live, ServerSource: d.srv, EngineStats: func() engine.Stats { return d.stats },
		RetryPlan: func(_ context.Context, j job.Job) (job.RetryPlan, error) {
			if d.plan == nil {
				return job.RetryPlan{}, errors.New("no plan")
			}
			return d.plan(j)
		},
		Logger: slog.New(slog.NewTextHandler(discard{}, nil)),
		Reprocess: func(ctx context.Context, id string) error {
			d.reproc = append(d.reproc, id)
			return e.jobs.Transition(ctx, id, job.Verifying, "")
		},
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return d
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

func (d *detailEnv) create(t *testing.T, name, nzb string) job.Job {
	t.Helper()
	j, err := d.jobs.Create(context.Background(), job.NewJob{Name: name, Bytes: 1000, NZB: []byte(nzb), Password: "hunter2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.jobs.History(context.Background(), j.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.jobs.Transition(context.Background(), j.ID, job.Queued, ""); err != nil {
		t.Fatal(err)
	}
	return j
}

func (d *detailEnv) to(t *testing.T, id string, states ...job.State) {
	t.Helper()
	for _, s := range states {
		why := ""
		if job.RequiresExplanation(s) {
			why = "because"
		}
		if err := d.jobs.Transition(context.Background(), id, s, why); err != nil {
			t.Fatal(err)
		}
	}
}

// checkpoint stores a download checkpoint: done holds the indices of the
// written segments of file idx.
func (d *detailEnv) checkpoint(t *testing.T, id string, idx int, name string, total int, done ...int) {
	t.Helper()
	bm := make([]byte, (total+7)/8)
	for _, k := range done {
		bm[k>>3] |= 1 << (k & 7)
	}
	err := d.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO download_files(job_id, idx, name, size, total_segments, bitmap, updated_at) VALUES (?,?,?,?,?,?,?)`,
			id, idx, name, int64(total)*1000, total, bm, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func rangeInts(from, to int) []int {
	var out []int
	for i := from; i < to; i++ {
		out = append(out, i)
	}
	return out
}

// TestJobFiles: the files view of a queued job comes from its NZB and
// checkpoints, a running job from the engine, and a finished one from what
// was published.
// Fails if: a file's status, progress, missing count, PAR2 flags or held-back
// flag is wrong in any of the three sources, or paging ignores its limit.
func TestJobFiles(t *testing.T) {
	d := newDetailEnv(t)
	ctx := context.Background()
	nzb := nzbOf(nzbSpec{"movie.r00", 10}, nzbSpec{"movie.r01", 10}, nzbSpec{"movie.par2", 1}, nzbSpec{"movie.vol000+04.par2", 4})
	j := d.create(t, "Movie", nzb)
	d.checkpoint(t, j.ID, 0, "movie.r00", 10, rangeInts(0, 10)...)
	d.checkpoint(t, j.ID, 1, "movie.r01", 10, rangeInts(0, 5)...)

	var f jobview.Files
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/files", "", 200, &f)
	if f.Live || f.Total != 4 || len(f.Files) != 4 {
		t.Fatalf("%+v", f)
	}
	want := []struct {
		name, status string
		done         int
		par2, held   bool
	}{
		{"movie.r00", jobview.FileDone, 10, false, false},
		{"movie.r01", jobview.FileQueued, 5, false, false},
		{"movie.par2", jobview.FileQueued, 0, true, false},
		{"movie.vol000+04.par2", jobview.FileHeldBack, 0, true, true},
	}
	for i, w := range want {
		g := f.Files[i]
		if g.Name != w.name || g.Status != w.status || g.SegmentsDone != w.done || g.IsPar2 != w.par2 || g.HeldBack != w.held {
			t.Errorf("file %d = %+v, want %+v", i, g, w)
		}
	}
	if f.Files[1].BytesDone != 5000 || f.Files[1].Size != 10000 || f.Files[0].BytesDone != 10000 {
		t.Errorf("bytes: %+v", f.Files[:2])
	}

	// A running download is read from the engine, which knows dead and in-flight articles.
	d.to(t, j.ID, job.Downloading)
	st1 := make([]engine.SegState, 10)
	for i := range st1 {
		st1[i] = engine.SegDone
	}
	st1[3], st1[4] = engine.SegDead, engine.SegDead
	st2 := make([]engine.SegState, 10)
	st2[0], st2[1] = engine.SegDone, engine.SegInflight
	vol := []engine.SegState{engine.SegHeld, engine.SegHeld, engine.SegHeld, engine.SegHeld}
	d.live.m[j.ID] = engine.Inspection{JobID: j.ID, Files: []engine.InspectFile{
		{Name: "movie.r00", Bytes: 10000, States: st1},
		{Name: "movie.r01", Bytes: 10000, States: st2},
		{Name: "movie.par2", Bytes: 1000, Index: true, States: []engine.SegState{engine.SegDone}},
		{Name: "movie.vol000+04.par2", Bytes: 4000, Volume: true, States: vol},
	}}
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/files", "", 200, &f)
	if !f.Live {
		t.Fatalf("a running download is read from the engine: %+v", f)
	}
	if g := f.Files[0]; g.MissingArticles != 2 || g.Status != jobview.FileMissing || g.SegmentsDone != 8 {
		t.Errorf("dead articles: %+v", g)
	}
	if g := f.Files[1]; g.Status != jobview.FileDownloading || g.SegmentsDone != 1 {
		t.Errorf("in flight: %+v", g)
	}
	if g := f.Files[3]; !g.HeldBack || g.Status != jobview.FileHeldBack {
		t.Errorf("held back: %+v", g)
	}

	// Paging.
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/files?limit=2&offset=1", "", 200, &f)
	if len(f.Files) != 2 || f.Files[0].Name != "movie.r01" || f.Total != 4 {
		t.Fatalf("%+v", f)
	}
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/files?limit=0", "", 400, nil)
	d.json(t, "GET", "/api/v1/jobs/nope/files", "", 404, nil)

	// A completed job: everything written, recovery volumes only done when fetched.
	delete(d.live.m, j.ID)
	d.to(t, j.ID, job.Verifying, job.Finalizing, job.Completed)
	if err := d.st.Tx(ctx, func(tx *sql.Tx) error { _, err := tx.Exec(`DELETE FROM download_files`); return err }); err != nil { // finalizing drops the checkpoints
		t.Fatal(err)
	}
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/files", "", 200, &f)
	if f.Files[0].Status != jobview.FileDone || f.Files[1].Status != jobview.FileDone || f.Files[3].Status != jobview.FileHeldBack {
		t.Fatalf("completed: %+v", f.Files)
	}
	if err := par2state.NewRepo(d.st).Save(context.Background(), j.ID, par2state.State{HasPar2: true, RecoveryAvailable: 4, RecoveryFetched: 2}); err != nil {
		t.Fatal(err)
	}
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/files", "", 200, &f)
	if f.Files[3].Status != jobview.FileDone {
		t.Fatalf("fetched volume: %+v", f.Files[3])
	}
}

// TestArticleMapBuckets: the article map has fixed, bounded buckets in file
// order and every article lands in exactly one.
// Fails if: bucket counts do not add up to the articles, the order is not file
// order, the bucket count is not bounded, held-back articles are counted, or
// the recoverable split ignores the recovery blocks.
func TestArticleMapBuckets(t *testing.T) {
	d := newDetailEnv(t)
	j := d.create(t, "Map", nzbOf(nzbSpec{"a.r00", 600}, nzbSpec{"a.r01", 400}, nzbSpec{"a.vol0+1.par2", 50}))
	d.to(t, j.ID, job.Downloading)
	a := make([]engine.SegState, 600)
	b := make([]engine.SegState, 400)
	for i := range a {
		a[i] = engine.SegDone
	}
	a[10], a[11], a[12] = engine.SegDead, engine.SegDead, engine.SegDead
	b[0] = engine.SegInflight // everything else pending
	held := make([]engine.SegState, 50)
	for i := range held {
		held[i] = engine.SegHeld
	}
	d.live.m[j.ID] = engine.Inspection{JobID: j.ID, Recovery: 2, Files: []engine.InspectFile{
		{Name: "a.r00", Bytes: 600000, States: a}, {Name: "a.r01", Bytes: 400000, States: b},
		{Name: "a.vol0+1.par2", Bytes: 50000, Volume: true, States: held},
	}}
	var m jobview.ArticleMap
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/articles?buckets=10", "", 200, &m)
	if m.TotalArticles != 1000 || m.Buckets != 10 || m.PerBucket != 100 || len(m.Cells) != 10 {
		t.Fatalf("%+v", m)
	}
	for i, c := range m.Cells {
		if n := c.Done + c.InFlight + c.MissingRecoverable + c.Missing + c.Pending; n != 100 {
			t.Errorf("bucket %d holds %d articles: %+v", i, n, c)
		}
	}
	if c := m.Cells[0]; c.Done != 97 || c.MissingRecoverable != 2 || c.Missing != 1 {
		t.Errorf("first bucket %+v", c)
	}
	if c := m.Cells[6]; c.InFlight != 1 || c.Pending != 99 {
		t.Errorf("a bucket in the second file %+v", c)
	}
	if c := m.Cells[9]; c.Pending != 100 || c.Done != 0 {
		t.Errorf("last bucket %+v", c)
	}
	if m.Totals.Done != 597 || m.Totals.InFlight != 1 || m.Totals.Pending != 399 || m.Totals.MissingRecoverable != 2 || m.Totals.Missing != 1 {
		t.Errorf("totals %+v", m.Totals)
	}
	if len(m.WorstFiles) != 1 || m.WorstFiles[0].Name != "a.r00" || m.WorstFiles[0].Missing != 3 {
		t.Errorf("worst files %+v", m.WorstFiles)
	}

	// The default is 480 buckets; fewer articles than buckets give one bucket each.
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/articles", "", 200, &m)
	if m.Buckets != 480 || len(m.Cells) != 480 || m.PerBucket != 3 {
		t.Fatalf("default: %d buckets, %d cells, %d per", m.Buckets, len(m.Cells), m.PerBucket)
	}
	sum := 0
	for _, c := range m.Cells {
		sum += c.Done + c.InFlight + c.MissingRecoverable + c.Missing + c.Pending
	}
	if sum != 1000 {
		t.Fatalf("cells hold %d articles", sum)
	}
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/articles?buckets=5000", "", 400, nil)
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/articles?buckets=0", "", 400, nil)
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/articles?buckets=2000", "", 200, &m)
	if m.Buckets != 1000 || len(m.Cells) != 1000 || m.PerBucket != 1 {
		t.Fatalf("one per bucket: %d %d", m.Buckets, m.PerBucket)
	}

	// Not running: the map comes from the checkpoints. The first file is done, the second half done.
	delete(d.live.m, j.ID)
	d.to(t, j.ID, job.Paused)
	d.checkpoint(t, j.ID, 0, "a.r00", 600, rangeInts(0, 600)...)
	d.checkpoint(t, j.ID, 1, "a.r01", 400, rangeInts(0, 200)...)
	d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/articles?buckets=10", "", 200, &m)
	if m.Live || m.TotalArticles != 1000 || m.Totals.Done != 800 || m.Totals.Pending != 200 {
		t.Fatalf("checkpoints: %+v", m)
	}
}

// TestJobExplain: the explanation names what limits the job and carries the
// numbers behind it.
// Fails if: a queued, paused or finished job is explained as downloading, or
// a running job's limit (providers, bandwidth cap, disk) is misnamed.
func TestJobExplain(t *testing.T) {
	d := newDetailEnv(t)
	j1 := d.create(t, "First", nzbOf(nzbSpec{"a", 1}))
	j2 := d.create(t, "Second", nzbOf(nzbSpec{"b", 1}))
	explain := func(id string) jobview.Explanation {
		t.Helper()
		var ex jobview.Explanation
		d.json(t, "GET", "/api/v1/jobs/"+id+"/explain", "", 200, &ex)
		return ex
	}
	if ex := explain(j2.ID); ex.Limit != jobview.LimitQueued || len(ex.Evidence) == 0 || ex.Evidence[0].Value != 1 {
		t.Fatalf("queued behind one job: %+v", ex)
	}
	d.to(t, j2.ID, job.Paused)
	if ex := explain(j2.ID); ex.Limit != jobview.LimitPaused {
		t.Fatalf("paused: %+v", ex)
	}

	d.to(t, j1.ID, job.Downloading)
	pub := d.qs.Tee(nil)
	pub.Publish("job", j1.ID, engine.Progress{JobID: j1.ID, Speed: 50 << 20, BytesDone: 100, BytesTotal: 1000})
	d.srv.snaps = []servers.Snapshot{
		{ID: "alpha", Name: "Alpha", Enabled: true, Pool: &nntp.PoolStats{Active: 56, Ceiling: 56}},
		{ID: "bravo", Name: "Bravo", Enabled: true, Pool: &nntp.PoolStats{Active: 10, Ceiling: 40}},
	}
	ex := explain(j1.ID)
	if ex.Limit != jobview.LimitProviders || !strings.Contains(ex.Summary, "Alpha is at its 56 connections") || !strings.Contains(ex.Title, "50.0 MiB/s") {
		t.Fatalf("providers: %+v", ex)
	}
	if ex.ShareOfBandwidth == nil || *ex.ShareOfBandwidth != 1 {
		t.Fatalf("share %v", ex.ShareOfBandwidth)
	}
	hasEv := func(ex jobview.Explanation, key string) bool {
		for _, e := range ex.Evidence {
			if e.Key == key {
				return true
			}
		}
		return false
	}
	if !hasEv(ex, "speed") || !hasEv(ex, "conns_alpha") {
		t.Fatalf("evidence %+v", ex.Evidence)
	}

	if err := d.set.SetBandwidthLimit(context.Background(), 52<<20); err != nil {
		t.Fatal(err)
	}
	if ex := explain(j1.ID); ex.Limit != jobview.LimitBandwidth {
		t.Fatalf("bandwidth cap: %+v", ex)
	}
	if err := d.set.SetBandwidthLimit(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	d.stats = engine.Stats{MemoryBudget: 100, MemoryInUse: 90}
	if ex := explain(j1.ID); ex.Limit != jobview.LimitDisk {
		t.Fatalf("disk: %+v", ex)
	}
	d.stats = engine.Stats{}
	d.srv.snaps = nil
	if ex := explain(j1.ID); ex.Limit != jobview.LimitUnknown {
		t.Fatalf("no limit: %+v", ex)
	}

	d.to(t, j1.ID, job.Failed)
	if ex := explain(j1.ID); ex.Limit != jobview.LimitFinished || !strings.Contains(ex.Summary, "because") {
		t.Fatalf("failed: %+v", ex)
	}
	d.json(t, "GET", "/api/v1/jobs/nope/explain", "", 404, nil)
}

// TestPatchJobFields: PATCH changes category, name, password, post_process,
// output_dir and paused_until, validating before it changes anything.
// Fails if: a field is not stored, an unusable destination is accepted, one
// bad field still lets the others through, a finished job can be edited, or a
// timed pause does not pause the job and resume it when it ends.
func TestPatchJobFields(t *testing.T) {
	d := newDetailEnv(t)
	ctx := context.Background()
	if err := d.cats.Put(ctx, categories.Category{Name: "movies", Dir: "Movies", PostProcess: 3}); err != nil {
		t.Fatal(err)
	}
	j := d.create(t, "Old.Name", nzbOf(nzbSpec{"a", 1}))
	var got struct {
		Job    jobDTO       `json:"job"`
		Detail jobDetailDTO `json:"detail"`
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"name":"New.Name","category":"movies","password":"s3cret","post_process":1}`, 200, nil)
	d.json(t, "GET", "/api/v1/jobs/"+j.ID, "", 200, &got)
	if got.Job.Name != "New.Name" || got.Job.Category != "movies" || got.Detail.PostProcess != 1 || !got.Detail.HasPassword || got.Detail.OutputDir != "Movies" {
		t.Fatalf("%+v", got)
	}
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.Password != "s3cret" {
		t.Fatalf("password %q", cur.Password)
	}
	// The password never appears in the JSON of the job.
	if rec := d.do("GET", "/api/v1/jobs/"+j.ID, nil, ""); strings.Contains(rec.Body.String(), "s3cret") {
		t.Fatalf("password leaked: %s", rec.Body)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"output_dir":"Films/4K"}`, 200, nil)
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.OutputDir != filepath.Join("Films", "4K") {
		t.Fatalf("output dir %q", cur.OutputDir)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"category":"movies","output_dir":"Elsewhere"}`, 200, nil)
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.OutputDir != "Elsewhere" {
		t.Fatalf("explicit output_dir must win over the category's: %q", cur.OutputDir)
	}

	// Validation: nothing changes when any field is refused.
	for _, body := range []string{
		`{"output_dir":"../escape"}`, `{"output_dir":"/etc"}`, `{"output_dir":"a/../../b"}`,
		`{"name":"  "}`, `{"name":"bad\u0000name"}`, `{"post_process":4}`, `{"category":"nope"}`,
		`{"paused_until":"2001-01-01T00:00:00Z"}`, `{"paused_until":"tomorrow"}`, `{"bogus":1}`,
	} {
		d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, body, 400, nil)
	}
	var eb errorBody
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"name":"Changed","output_dir":"../x"}`, 400, &eb)
	if eb.Field != "output_dir" {
		t.Fatalf("field %q", eb.Field)
	}
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.Name != "New.Name" {
		t.Fatalf("a refused request changed the name to %q", cur.Name)
	}

	// A timed pause pauses the job and ends by itself.
	until := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"paused_until":"`+until+`"}`, 200, nil)
	d.json(t, "GET", "/api/v1/jobs/"+j.ID, "", 200, &got)
	if got.Job.State != job.Paused || got.Detail.PausedUntil == nil {
		t.Fatalf("%+v", got)
	}
	if ids, err := d.jobs.ResumeDue(ctx, time.Now()); err != nil || len(ids) != 0 {
		t.Fatalf("resumed early: %v %v", ids, err)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"paused_until":null}`, 200, nil)
	got.Detail = jobDetailDTO{} // decoding does not clear fields the JSON omits
	d.json(t, "GET", "/api/v1/jobs/"+j.ID, "", 200, &got)
	if got.Job.State != job.Paused || got.Detail.PausedUntil != nil {
		t.Fatalf("cleared timer: %+v", got)
	}
	if err := d.jobs.SetPausedUntil(ctx, j.ID, time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if ids, err := d.jobs.ResumeDue(ctx, time.Now()); err != nil || len(ids) != 1 || ids[0] != j.ID {
		t.Fatalf("not resumed: %v %v", ids, err)
	}
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.State != job.Queued {
		t.Fatalf("state %s", cur.State)
	}
	if _, ok, _ := d.jobs.PausedUntil(ctx, j.ID); ok {
		t.Fatal("timer left behind after the job resumed")
	}
	// Priority and position still work together with fields.
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"priority":1,"name":"Prio"}`, 200, nil)
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.Priority != 1 || cur.Name != "Prio" {
		t.Fatalf("%+v", cur)
	}

	// Finished jobs are fixed.
	d.to(t, j.ID, job.Cancelled)
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"name":"Late"}`, 409, nil)
	d.json(t, "PATCH", "/api/v1/jobs/nope", `{"name":"X"}`, 404, nil)
}

// TestPasswordRevealAudited: revealing the archive password returns it and
// leaves an audit entry without the password; without the entry nothing is
// revealed.
// Fails if: the password is returned without an audit row, the row holds the
// password, the response can be cached, or an audit failure still reveals it.
func TestPasswordRevealAudited(t *testing.T) {
	d := newDetailEnv(t)
	j := d.create(t, "Secret", nzbOf(nzbSpec{"a", 1}))
	rec := d.do("GET", "/api/v1/jobs/"+j.ID+"/password/reveal", nil, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"password":"hunter2"`) || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %s %v", rec.Code, rec.Body, rec.Header())
	}
	es, err := d.au.Recent(context.Background(), 10)
	if err != nil || len(es) != 1 {
		t.Fatalf("%v %v", es, err)
	}
	if e := es[0]; e.Action != "job.password.reveal" || e.TargetType != "job" || e.TargetID != j.ID || e.Actor == "" || e.At.IsZero() {
		t.Fatalf("%+v", e)
	}
	if strings.Contains(fmt.Sprint(es[0]), "hunter2") {
		t.Fatalf("the audit entry holds the password: %+v", es[0])
	}
	// Changing the password is recorded too, again without the value.
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"password":"newpass"}`, 200, nil)
	es, _ = d.au.Recent(context.Background(), 10)
	if len(es) != 2 || es[0].Action != "job.password.set" || strings.Contains(fmt.Sprint(es), "newpass") {
		t.Fatalf("%+v", es)
	}
	d.json(t, "GET", "/api/v1/jobs/nope/password/reveal", "", 404, nil)

	// No audit table, no reveal.
	err = d.st.Tx(context.Background(), func(tx *sql.Tx) error { _, err := tx.Exec(`DROP TABLE audit_log`); return err })
	if err != nil {
		t.Fatal(err)
	}
	rec = d.do("GET", "/api/v1/jobs/"+j.ID+"/password/reveal", nil, "")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "newpass") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// TestRetryDownloadMode: retrying a failed job in download mode queues it
// again and keeps what it had downloaded; postprocess mode runs the existing
// post-processing retry.
// Fails if: the job does not go back to queued, its checkpoints are dropped,
// a job that did not fail is retried, a mode is missing or unknown, or
// postprocess mode does not reach the reprocess hook.
func TestRetryDownloadMode(t *testing.T) {
	d := newDetailEnv(t)
	ctx := context.Background()
	j := d.create(t, "Retry", nzbOf(nzbSpec{"a.r00", 10}))
	d.to(t, j.ID, job.Downloading, job.Failed)
	d.checkpoint(t, j.ID, 0, "a.r00", 10, rangeInts(0, 7)...)

	d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{}`, 400, nil)
	d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{"mode":"sideways"}`, 400, nil)
	var out jobDTO
	d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{"mode":"download"}`, 202, &out)
	if out.State != job.Queued {
		t.Fatalf("%+v", out)
	}
	var n int
	if err := d.st.Read().QueryRow(`SELECT COUNT(*) FROM download_files WHERE job_id = ?`, j.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("checkpoints kept: %d %v", n, err)
	}
	// Queued again, not failed: a second retry is refused.
	d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{"mode":"download"}`, 409, nil)
	d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{"mode":"postprocess"}`, 409, nil)
	var detail struct{ Detail jobDetailDTO }
	d.to(t, j.ID, job.Downloading, job.Failed)
	d.json(t, "GET", "/api/v1/jobs/"+j.ID, "", 200, &detail)
	if detail.Detail.Retries != 1 {
		t.Fatalf("retries %d", detail.Detail.Retries)
	}

	d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{"mode":"postprocess"}`, 202, nil)
	if len(d.reproc) != 1 || d.reproc[0] != j.ID {
		t.Fatalf("reprocess calls: %v", d.reproc)
	}
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.State != job.Verifying {
		t.Fatalf("state %s", cur.State)
	}
	d.json(t, "POST", "/api/v1/jobs/nope/retry", `{"mode":"download"}`, 404, nil)
}

// TestHealthcheckVerdict: the health check asks every server about a sample,
// predicts completeness from the union and judges it against the PAR2 blocks.
// Fails if: a complete job is not healthy, missing articles that PAR2 covers
// are not repairable, ones it cannot cover are not likely to fail, a server
// that cannot be reached is counted as missing everything, or no answer is
// not unknown.
func TestHealthcheckVerdict(t *testing.T) {
	d := newDetailEnv(t)
	// 200 data articles and 100 recovery blocks. Article n of file 0 is "0-n@t".
	j := d.create(t, "Health", nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5}))
	setServers := func(ps ...*fakeProber) {
		d.srv.elig = nil
		d.srv.snaps = nil
		for i, p := range ps {
			id := fmt.Sprintf("s%d", i)
			d.srv.elig = append(d.srv.elig, dl.Server{ID: id, Name: "Srv" + id, Fetcher: p})
			d.srv.snaps = append(d.srv.snaps, servers.Snapshot{ID: id, Name: "Srv" + id})
		}
	}
	everything := &fakeProber{has: func(string) bool { return true }}
	nothing := &fakeProber{has: func(string) bool { return false }}
	// The sample takes every 5th article: missing the ones numbered 1..k of 200 loses part of it.
	missingFirst := func(k int) *fakeProber {
		return &fakeProber{has: func(id string) bool {
			var f, n int
			_, _ = fmt.Sscanf(id, "%d-%d@t", &f, &n)
			return n > k
		}}
	}
	check := func() jobview.Healthcheck {
		t.Helper()
		var hc jobview.Healthcheck
		d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/healthcheck", "", 200, &hc)
		return hc
	}

	setServers(everything, nothing)
	hc := check()
	if hc.Verdict != jobview.VerdictHealthy || hc.PredictedCompleteness == nil || *hc.PredictedCompleteness != 1 || hc.Sampled != jobview.SampleSize || len(hc.Servers) != 2 {
		t.Fatalf("%+v", hc)
	}
	if hc.Servers[0].Present+hc.Servers[1].Present != jobview.SampleSize || hc.Par2Blocks != 100 {
		t.Fatalf("%+v", hc)
	}

	// 20 of the first 200 articles gone everywhere: about 10% missing, 20 articles, covered by 100 blocks.
	setServers(missingFirst(20), missingFirst(20))
	hc = check()
	if hc.Verdict != jobview.VerdictRepairable || hc.PredictedMissing < 10 || hc.PredictedMissing > 30 || hc.Par2Coverage < 1 {
		t.Fatalf("repairable: %+v", hc)
	}
	// Half of the job gone: 100 articles, more than the blocks.
	setServers(missingFirst(110), nothing)
	hc = check()
	if hc.Verdict != jobview.VerdictLikelyFail || hc.Par2Coverage >= 1 || *hc.PredictedCompleteness >= 0.6 {
		t.Fatalf("likely to fail: %+v", hc)
	}
	// A second server that has what the first lacks makes it healthy again.
	setServers(missingFirst(110), &fakeProber{has: func(id string) bool { return !missingFirst(110).has(id) }})
	if hc = check(); hc.Verdict != jobview.VerdictHealthy {
		t.Fatalf("union of servers: %+v", hc)
	}
	// A server that cannot be probed is reported, not counted as having nothing.
	setServers(everything, &fakeProber{err: nntp.ErrNoSpareConnection})
	hc = check()
	if hc.Verdict != jobview.VerdictHealthy || hc.Servers[1].Error == "" && hc.Servers[0].Error == "" {
		t.Fatalf("%+v", hc)
	}
	// No server answers: unknown.
	setServers(&fakeProber{err: nntp.ErrNoSpareConnection})
	if hc = check(); hc.Verdict != jobview.VerdictUnknown || hc.PredictedCompleteness != nil {
		t.Fatalf("%+v", hc)
	}
	d.json(t, "POST", "/api/v1/jobs/nope/healthcheck", "", 404, nil)
}

// TestJobLogsTail: ?tail=n keeps the last n lines of every stage log.
func TestJobLogsTail(t *testing.T) {
	if got := tailLines("a\nb\nc\nd\n", 2); got != "c\nd" {
		t.Fatalf("%q", got)
	}
	if got := tailLines("a\nb", 5); got != "a\nb" {
		t.Fatalf("%q", got)
	}
	if got := tailLines("a\nb", 0); got != "a\nb" {
		t.Fatalf("%q", got)
	}
}
