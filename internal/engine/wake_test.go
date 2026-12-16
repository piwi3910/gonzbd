package engine

import (
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// slowTick makes the scheduler tick so slow that only Wake can start a job
// after the first pass.
func slowTick(t *testing.T) {
	t.Helper()
	old := pollInterval
	pollInterval = time.Hour
	t.Cleanup(func() { pollInterval = old })
}

// TestWakeStartsQueuedJobAtOnce: a job queued after the scheduler's first
// pass starts when Wake is called, without waiting for the tick.
// Fails if: Wake does nothing, or a queued job waits for the poll interval.
func TestWakeStartsQueuedJobAtOnce(t *testing.T) {
	slowTick(t)
	v := newEnv(t)
	rel := smallRelease(3)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	e := v.engine(nil)
	v.start(e)
	time.Sleep(100 * time.Millisecond) // the first pass is over; the next tick is an hour away
	j := v.submit("late", rel)
	e.Wake()
	v.waitState(j.ID, 5*time.Second, job.Completed)
}

// TestFinishedJobAdmitsNextAtOnce: with one active job at a time, the job
// behind a finished download starts as the slot is released, not at the
// next tick.
// Fails if: releasing a slot does not wake the scheduler.
func TestFinishedJobAdmitsNextAtOnce(t *testing.T) {
	slowTick(t)
	v := newEnv(t)
	rel := smallRelease(3)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	e := v.engine(func(o *Options) { o.MaxActiveJobs = 1 })
	a := v.submit("first", rel)
	b := v.submit("second", rel)
	c := v.submit("third", rel)
	v.start(e)
	for _, j := range []job.Job{a, b, c} {
		v.waitState(j.ID, 5*time.Second, job.Completed)
	}
}

// TestCheckpointSyncsFilesTogether: the final checkpoint of a job of many small files fsyncs
// them in flight together, so a file system whose fsync is a log commit pays for a few commits
// and not one per file.
// Fails if: the files are fsynced one after the other (100 files at 20 ms each take 2 s).
func TestCheckpointSyncsFilesTogether(t *testing.T) {
	v := newEnv(t)
	var specs []nntptest.FileSpec
	for i := range 100 {
		specs = append(specs, nntptest.FileSpec{Name: fmt.Sprintf("f%03d.bin", i), Size: 1000})
	}
	rel := nntptest.GenerateRelease(77, nntptest.ReleaseSpec{Name: "many", Files: specs, ArticleSize: 1000})
	oneServer(v, t, rel, nntptest.Options{}, 8)
	j := v.submit("many", rel)
	var inFlight, peak atomic.Int32
	e := v.engine(func(o *Options) {
		o.CheckpointInterval = time.Hour
		o.SyncFile = func(f *os.File) error {
			n := inFlight.Add(1)
			defer inFlight.Add(-1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(20 * time.Millisecond) // one log commit
			return f.Sync()
		}
	})
	start := time.Now()
	v.start(e)
	v.waitState(j.ID, 20*time.Second, job.Completed)
	if took := time.Since(start); took > 1500*time.Millisecond {
		t.Fatalf("the job took %v: its 100 files were fsynced in turn (peak %d at once)", took, peak.Load())
	}
	if peak.Load() < 2 {
		t.Fatalf("at most %d fsync at once", peak.Load())
	}
}
