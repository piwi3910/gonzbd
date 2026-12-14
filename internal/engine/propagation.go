package engine

import (
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Propagation delay (GONZBD-178): a job whose newest article was posted less
// than the configured delay ago waits in the queue until every server has had
// time to receive it. The delay is a hint that orders work. It holds a job
// only while it is queued, never one that already downloads; Force and the
// force priority skip it; it never fails a job; and a held job does not block
// the jobs behind it. The scheduling tick that already runs every
// pollInterval starts the job when its time comes; the check below reads two
// integers and a cached setting, so a held job costs no polling of its own.

// ForcePriority is the job priority that starts a job at once.
const ForcePriority = 2

// propagationCache is how long the delay setting is kept before Options is
// asked again.
const propagationCache = time.Second

// propagationDelay returns the delay in force, cached for a second.
func (e *Engine) propagationDelay() time.Duration {
	if e.o.PropagationDelay == nil {
		return 0
	}
	e.propMu.Lock()
	defer e.propMu.Unlock()
	if now := time.Now(); !e.propRead || now.Sub(e.propAt) >= propagationCache {
		e.propVal, e.propAt, e.propRead = max(e.o.PropagationDelay(), 0), now, true
	}
	return e.propVal
}

// PropagationHold reports until when j is held back for propagation. held is
// false when the job is not held: no delay is set, the NZB gave no post date,
// the time has passed, the job is not queued, or it is forced.
//
// The time derives from the stored post date, so it survives a restart. A
// post date in the future (a wrong clock at the poster) counts from when the
// job was added, so a job never waits longer than the delay.
func (e *Engine) PropagationHold(j job.Job) (until time.Time, held bool) {
	if j.State != job.Queued || j.PostDate <= 0 || j.Priority >= ForcePriority || e.isForced(j.ID) {
		return time.Time{}, false
	}
	delay := e.propagationDelay()
	if delay <= 0 {
		return time.Time{}, false
	}
	post := time.Unix(j.PostDate, 0)
	if post.After(j.CreatedAt) {
		post = j.CreatedAt
	}
	until = post.Add(delay)
	return until, time.Now().Before(until)
}
