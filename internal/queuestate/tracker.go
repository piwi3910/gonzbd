// Package queuestate keeps the live numbers of the queue that the REST API
// and the event stream share: the latest per-job progress the engine
// published, and the queue summary derived from it.
//
// The Tracker sits in the engine's event path (Tee), so it sees the same
// aggregated engine.Progress values the UI gets on topic "job", at most once
// per progress interval per job and never per article. GET /api/v1/queue
// reads them back, which is how a reload paints the numbers the stream was
// showing.
//
// The summary is cheap to poll: the database part (counts by state, the
// first blocked job, the pause switch) is cached for a second and dropped
// when a job changes, and the live part is a sum over the few jobs that are
// running.
package queuestate

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// Publisher is the shape of the event bus.
type Publisher interface {
	Publish(topic, key string, data any)
}

const (
	// staleAfter is how long a progress value counts as live: the engine
	// publishes every 500 ms while a job runs.
	staleAfter = 5 * time.Second
	// cacheTTL is how long the database part of the summary is reused.
	cacheTTL = time.Second
	// stageEvery is the shortest time between two "job" events a stage's
	// progress publishes for one job.
	stageEvery = 200 * time.Millisecond
	// changeRatio is the relative change in bytes remaining or ETA that makes
	// the summary event fire (the counts fire on any change).
	changeRatio = 0.05
)

// Options configure a Tracker.
type Options struct {
	Jobs     *job.Repo
	Settings *settings.Store // nil: the summary never reports a pause
	Bus      Publisher       // nil: no queue.summary events
	Now      func() time.Time
	// Upload, when set, returns the upload numbers of a torrent job and nil for any other job
	// (GONZBD-309). The tracker adds them to the "job" events it forwards and to View.
	Upload func(j job.Job) *engine.Upload
	// Hold, when set, says whether the engine holds downloads by itself and why:
	// a required server is unreachable (GONZBD-179).
	Hold func() (reason string, held bool)
}

type entry struct {
	p        engine.Progress
	at       time.Time
	state    job.State
	jobBytes int64
	// owner is who owns the job, once known (GONZBD-241): the summary of a scoped actor counts
	// only the jobs it owns.
	owner     int64
	haveOwner bool
}

// stageEntry is how far the running post-processing stage of a job is.
type stageEntry struct {
	state    job.State
	stage    string
	fraction float64
	at       time.Time // when it was reported
	pub      time.Time // when it was last published
}

// Tracker records progress and serves queue state.
type Tracker struct {
	o   Options
	now func() time.Time

	mu    sync.Mutex
	m     map[string]*entry
	stage map[string]*stageEntry
	// torrents says per job id whether it is a torrent job, as far as its changes have told.
	torrents sync.Map

	dirty atomic.Bool

	cmu    sync.Mutex
	cache  dbPart
	cached time.Time
	cvalid bool

	emu       sync.Mutex
	last      Summary
	haveLast  bool
	published atomic.Int64
}

// New returns a Tracker. Call Watch to follow job changes.
func New(o Options) *Tracker {
	t := &Tracker{o: o, now: o.Now, m: map[string]*entry{}, stage: map[string]*stageEntry{}}
	if t.now == nil {
		t.now = time.Now
	}
	return t
}

// SetUpload sets Options.Upload after the API exists. Call it before serving.
func (t *Tracker) SetUpload(f func(job.Job) *engine.Upload) { t.o.Upload = f }

// SetHold sets Options.Hold after the engine exists. Call it before serving.
func (t *Tracker) SetHold(f func() (string, bool)) { t.o.Hold = f }

// Watch makes the tracker follow every committed job change: it keeps the
// job's state, drops what it knows about jobs that left the queue, and
// publishes stage changes of post-processing on topic "job".
func (t *Tracker) Watch(jobs *job.Repo) { jobs.OnChange(t.onChange) }

// Tee returns a publisher that records "job" progress and forwards every
// publication to next (which may be nil).
func (t *Tracker) Tee(next Publisher) Publisher { return tee{t: t, next: next} }

type tee struct {
	t    *Tracker
	next Publisher
}

func (p tee) Publish(topic, key string, data any) {
	if topic == "job" {
		if pr, ok := data.(engine.Progress); ok {
			p.t.record(pr)
			data = p.t.withUpload(pr)
		}
	}
	if p.next != nil {
		p.next.Publish(topic, key, data)
	}
}

// withUpload adds the upload numbers of a torrent job to a progress value on its way to the bus.
func (t *Tracker) withUpload(p engine.Progress) engine.Progress {
	if t.o.Upload == nil || t.o.Jobs == nil {
		return p
	}
	// The kind of a job is known from its changes, so a Usenet job's progress, the common case and the
	// most frequent event, costs a map lookup and no database read.
	if v, ok := t.torrents.Load(p.JobID); ok && !v.(bool) {
		return p
	}
	j, err := t.o.Jobs.Get(context.Background(), p.JobID)
	if err != nil {
		return p
	}
	t.torrents.Store(p.JobID, j.Kind == job.KindTorrent)
	if j.Kind != job.KindTorrent {
		return p
	}
	p.Upload = t.o.Upload(j)
	return p
}

func (t *Tracker) record(p engine.Progress) {
	now := t.now()
	t.mu.Lock()
	e := t.m[p.JobID]
	if e == nil {
		e = &entry{state: job.Downloading}
		t.m[p.JobID] = e
	}
	e.p, e.at = p, now
	t.mu.Unlock()
	t.dirty.Store(true)
}

// StageProgress records how far the running verify, repair or extract stage of
// j is (fraction 0..1, from the worker reporting it) and publishes it on topic
// "job", at most a few times a second per job. It is memory only: nothing is
// written to the database. A report for a stage the job is no longer in is
// ignored.
func (t *Tracker) StageProgress(j job.Job, stage string, fraction float64) {
	if stageOf(j.State) != stage {
		return
	}
	now := t.now()
	fraction = max(0, min(fraction, 1))
	t.mu.Lock()
	e := t.stage[j.ID]
	if e == nil || e.state != j.State {
		e = &stageEntry{state: j.State, stage: stage}
		t.stage[j.ID] = e
	}
	e.fraction, e.at = max(e.fraction, fraction), now
	due := now.Sub(e.pub) >= stageEvery
	if due {
		e.pub = now
	}
	t.mu.Unlock()
	if due && t.o.Bus != nil {
		t.o.Bus.Publish("job", j.ID, t.View(j).Progress)
	}
}

func (t *Tracker) onChange(j job.Job) {
	t.mu.Lock()
	if se := t.stage[j.ID]; se != nil && se.state != j.State {
		delete(t.stage, j.ID) // a new stage, or a retry of one, starts at 0
	}
	switch j.State {
	case job.Completed, job.Failed, job.Cancelled:
		t.torrents.Delete(j.ID)
		delete(t.m, j.ID)
		delete(t.stage, j.ID)
	default:
		t.torrents.Store(j.ID, j.Kind == job.KindTorrent)
		if e := t.m[j.ID]; e != nil {
			e.state, e.jobBytes = j.State, j.Bytes
			e.owner, e.haveOwner = j.OwnerID, true
		}
	}
	t.mu.Unlock()
	t.Invalidate()
	if st := stageOf(j.State); st != "" && st != "download" && t.o.Bus != nil {
		t.o.Bus.Publish("job", j.ID, t.View(j).Progress)
	}
}

// Invalidate drops the cached database part and schedules a summary check,
// after a job was added or changed.
func (t *Tracker) Invalidate() {
	t.cmu.Lock()
	t.cvalid = false
	t.cmu.Unlock()
	t.dirty.Store(true)
}

func stageOf(s job.State) string {
	switch s {
	case job.Downloading, job.WaitingForSpace:
		return "download"
	case job.Verifying:
		return "verify"
	case job.Repairing:
		return "repair"
	case job.Extracting:
		return "extract"
	case job.Finalizing:
		return "finalize"
	}
	return ""
}

// JobView is what the queue shows of one job's progress. Progress holds
// the same fields, with the same values, as the engine's "job" events.
type JobView struct {
	Progress engine.Progress
	// ETASeconds is nil when it is unknown (not downloading, or no speed).
	ETASeconds *int64
	// Live says Progress came from the engine within the last few seconds.
	Live bool
}

// View returns the progress of j. A job the engine has not run since start
// reports zero progress; a job past the download reports it complete.
func (t *Tracker) View(j job.Job) JobView {
	t.mu.Lock()
	e := t.m[j.ID]
	var p engine.Progress
	var at time.Time
	if e != nil {
		p, at = e.p, e.at
	}
	var sp float64
	if se := t.stage[j.ID]; se != nil && se.state == j.State {
		sp = se.fraction
	}
	t.mu.Unlock()
	v := t.view(j, p, at, e != nil)
	if v.Progress.Stage != "" && v.Progress.Stage != "download" {
		v.Progress.StageProgress = sp
	}
	if t.o.Upload != nil && j.Kind == job.KindTorrent {
		v.Progress.Upload = t.o.Upload(j)
	}
	return v
}

func (t *Tracker) view(j job.Job, p engine.Progress, at time.Time, have bool) JobView {
	v := JobView{}
	live := have && t.now().Sub(at) <= staleAfter
	switch st := stageOf(j.State); {
	case st != "" && st != "download":
		// Past the download: everything is on disk. The stage's own progress
		// (View fills it in) is what the workers reported, 0 before the first
		// report.
		v.Progress = engine.Progress{
			JobID: j.ID, BytesDone: j.Bytes, BytesTotal: j.Bytes, Stage: st,
			FilesTotal: p.FilesTotal, FilesDone: p.FilesTotal,
			Health: p.Health, ServerBytes: p.ServerBytes,
		}
		return v
	case !have:
		v.Progress = engine.Progress{JobID: j.ID, BytesTotal: j.Bytes}
		if j.State == job.Downloading || j.State == job.WaitingForSpace {
			v.Progress.Stage = "download"
		}
		return v
	}
	v.Progress, v.Live = p, live
	v.Progress.Stage = "download"
	if j.State != job.Downloading || !live || p.Paused {
		v.Progress.Speed, v.Progress.ETASeconds = 0, 0
	}
	if j.State != job.WaitingForSpace {
		v.Progress.NeedsSpaceBytes = 0
	}
	if v.Progress.Speed > 0 {
		left := max(p.BytesTotal-p.BytesDone, 0)
		eta := left / v.Progress.Speed
		v.ETASeconds = &eta
		v.Progress.ETASeconds = eta
	}
	return v
}

// Forget drops what the tracker holds for id.
func (t *Tracker) Forget(id string) {
	t.mu.Lock()
	delete(t.m, id)
	delete(t.stage, id)
	t.mu.Unlock()
	t.torrents.Delete(id)
}

// Published counts the queue.summary events sent, for tests.
func (t *Tracker) Published() int64 { return t.published.Load() }
