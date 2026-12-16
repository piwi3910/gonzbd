package engine

import "time"

// A speed limit for one job (GONZBD-252).
//
// The job's token bucket sits beside the global, category and schedule buckets,
// and an article takes from all of them, so the lowest rate holds. The job's
// workers wait for it before they take a memory share or a connection slot
// (stream.go process), so a limited job leaves its spare connections idle and
// the work-conserving rules of spill.go hand them to the next job.
//
// A job without a limit has no bucket at all (jobRun.jobLim is nil): its hot
// path pays one atomic load per article.

// throttleWindow is how long after a wait on its bucket a limited job counts as
// held back by its limit.
const throttleWindow = time.Second

// setSpeedLimit sets the job's limit in bytes per second; 0 removes it.
func (r *jobRun) setSpeedLimit(bps int64) {
	cur := r.jobLim.Load()
	switch {
	case bps <= 0:
		if cur != nil {
			r.jobLim.Store(nil)
		}
	case cur == nil:
		l := &limiter{}
		l.setRate(bps)
		r.jobLim.Store(l)
	default:
		cur.mu.Lock()
		same := int64(cur.rate) == bps
		cur.mu.Unlock()
		if !same {
			cur.setRate(bps)
		}
	}
}

// throttledByLimit reports whether the job's own limit held an article back in
// the last moment. Such a job leaves connections idle on purpose, so it does
// not count against the number of jobs downloaded at once: the next job starts
// and uses them.
func (r *jobRun) throttledByLimit(now int64) bool {
	l := r.jobLim.Load()
	return l != nil && now-l.waitedAt.Load() < int64(throttleWindow)
}
