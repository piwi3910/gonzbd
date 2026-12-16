package engine

import (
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
