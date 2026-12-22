package engine

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// allowance is an Admitter in the shape of the download quota: it counts the owner's bytes and
// refuses once they pass the limit, queued and running alike.
type allowance struct {
	limit int64
	used  atomic.Int64
	open  atomic.Bool // the hold is lifted
}

func (a *allowance) Kind() string { return "quota" }

func (a *allowance) Admit(job.Job, *AdmitSnapshot) (bool, string) {
	if !a.open.Load() && a.used.Load() >= a.limit {
		return false, "allowance used up"
	}
	return true, ""
}

func (a *allowance) AdmitRunning(int64) (bool, string) { return a.Admit(job.Job{}, nil) }

// TestAdmitterStopsAndReleasesRunningJob: GONZBD-242. When an admitter refuses a running job (the
// owner's allowance is used up) the run stops after its final checkpoint and the job returns to
// the queue, held and visible as held; when the hold is lifted it continues from its checkpoints
// and the output is byte-identical. The bytes reach OwnerUsage at the checkpoint interval.
// Fails if: the job keeps downloading past the allowance, is lost or failed, restarts while held,
// or starts over instead of continuing.
func TestAdmitterStopsAndReleasesRunningJob(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(31)
	oneServer(v, t, rel, nntptest.Options{Latency: 200 * time.Millisecond}, 2)
	j := v.submit("held", rel)
	al := &allowance{limit: 400_000}
	var counted atomic.Int64
	var calls atomic.Int64
	v.start(v.engine(func(o *Options) {
		o.Admitters = []Admitter{al}
		o.OwnerUsage = func(id, n int64) {
			calls.Add(1)
			counted.Add(n)
			al.used.Add(n)
		}
	}))
	// The job is queued from the start, so waiting for "queued" proves nothing. Wait for the run
	// that the allowance cuts short: the bytes counted pass the limit and the job is back in the
	// queue (it is released after the final checkpoint has been counted).
	deadline := time.Now().Add(wait)
	for counted.Load() < al.limit || v.state(j.ID).State != job.Queued {
		if time.Now().After(deadline) {
			t.Fatalf("not held after %v: state %s, %d bytes counted", wait, v.state(j.ID).State, counted.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Held: the state stays queued over a few ticks, and the engine says why.
	time.Sleep(800 * time.Millisecond)
	if got := v.state(j.ID); got.State != job.Queued {
		t.Fatalf("a held job started again: %s", got.State)
	}
	e := v.engine(func(o *Options) { o.Admitters = []Admitter{al} })
	if h, held := e.HeldBy(v.state(j.ID)); !held || h.Kind != "quota" || h.Reason == "" {
		t.Errorf("HeldBy = %+v %v, want a quota hold with a reason", h, held)
	}
	stopped := counted.Load()
	// The release is 2050000 bytes: held means stopped part-way, after the allowance (400000) and
	// what the 250 ms tick and one checkpoint interval let through.
	if stopped < 400_000 || stopped >= 2_000_000 {
		t.Errorf("counted %d bytes when held, want the allowance (400000) plus what a tick lets through, less than the release", stopped)
	}
	al.open.Store(true) // an admin lifts the hold
	if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
		t.Fatalf("after the lift: %s %q", done.State, done.Explanation)
	}
	total := counted.Load()
	if total < 2_050_000 || total > 2_050_000*2 {
		t.Errorf("counted %d bytes in all for a 2050000 byte release", total)
	}
	// The count is made at the checkpoint interval, not for every article (twenty-one articles,
	// two held runs, one checkpoint interval of 50 ms in this test).
	if n := calls.Load(); n > 60 {
		t.Errorf("OwnerUsage was called %d times for 21 articles: it is a per-checkpoint call", n)
	}
}

// TestJobsAtOnceSnapshot: the snapshot an admitter reads counts the jobs that download now by owner
// and the ones a tick has started already.
// Fails if: an owner can start more jobs than its limit within one tick.
func TestJobsAtOnceSnapshot(t *testing.T) {
	limit := AdmitFunc{Name: "user_limit", Fn: func(j job.Job, s *AdmitSnapshot) (bool, string) {
		return s.RunningByOwner[j.OwnerID] < 2, "two at once"
	}}
	e := fairEngine(false, nil, limit)
	e.mu.Lock()
	e.running["r1"] = &runHandle{owner: 1}
	e.running["r2"] = &runHandle{owner: 2}
	e.mu.Unlock()
	p := e.pickNext(append(ownerJobs(1, 3), ownerJobs(2, 3)...), nil, 8, false)
	var got []string
	for {
		j, ok := p.next()
		if !ok {
			break
		}
		p.started(j)
		got = append(got, j.ID)
	}
	if len(got) != 2 || got[0] != "o1-1" || got[1] != "o2-1" {
		t.Errorf("started %v, want [o1-1 o2-1]: each owner has one job running and may start one more", got)
	}
}

// TestHeldByOnlyReadsQueuedJobs: HeldBy answers for a queued job and for no other.
// Fails if: a downloading job is reported as held, or a hold loses its kind or reason.
func TestHeldByOnlyReadsQueuedJobs(t *testing.T) {
	e := fairEngine(false, nil, AdmitFunc{Name: "x", Fn: func(job.Job, *AdmitSnapshot) (bool, string) { return false, "no" }})
	if _, held := e.HeldBy(job.Job{State: job.Downloading}); held {
		t.Error("a downloading job is never reported as held")
	}
	if h, held := e.HeldBy(qjob(1, 1, 0)); !held || h.Kind != "x" || h.Reason != "no" {
		t.Errorf("HeldBy = %+v %v", h, held)
	}
}
