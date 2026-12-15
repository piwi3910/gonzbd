package engine

// Work-conserving scheduling across jobs.
//
// MaxActiveJobs (default 1) is how many jobs the engine starts on purpose.
// One slow or stalled job must not hold the queue, though: a job whose
// remaining articles every server of it already answered "missing" for, or
// that waits on one slow server, leaves the connections of the other servers
// idle while the next job waits. Both reference clients avoid that by taking
// the next article from the next job when the top job has none for a free
// connection:
//
//   - SABnzbd, nzbqueue.py NzbQueue.get_articles:
//     "for nzo in self.__nzo_list: ... if not nzo.server_in_try_list(server):
//     nzo.get_articles(server, servers, fetch_limit); if server.article_queue:
//     break ... if self.__top_only: break", with cfg.top_only default False.
//   - NZBGet, QueueCoordinator::GetNextArticle: "find an unpaused file with
//     the highest priority, then take the next article from the file. if the
//     file doesn't have any articles left for download, we store that fact and
//     search again", over every NZB in queue order.
//
// gonzbd keeps a job's workers per job, so the same effect comes from starting
// the next queued job: when a server has had free connections for
// Options.IdleSpillAfter (default 3 s) with every running job unable to use
// them, one more job starts, even beyond MaxActiveJobs. It never takes
// connections from the jobs ahead of it: a server's connections are one pool
// for all jobs (slotSem), a free unit goes to the most urgent waiting job
// (sem.acquireRank, rank = priority, then start order), and the ceilings of
// the servers hold for all jobs together. A healthy job keeps every
// connection busy, so a queue behind it never starts early.

import (
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// hardMaxJobs bounds the jobs downloaded at once, whatever the setting.
const hardMaxJobs = 8

// spillCap is the most jobs idle-connection spill may have running at once,
// when MaxActiveJobs is lower: the stalled job, the one using its idle
// connections and room for one more.
const spillCap = 3

// idleTracker remembers since when each server has had free connections.
type idleTracker struct {
	mu    sync.Mutex
	since map[string]time.Time
	last  time.Time // the last sample; an old one is not trusted
}

// runRank is the urgency of j among the running jobs: a higher priority first
// (a forced job above all), then the job that started first.
func (e *Engine) runRank(j job.Job) int64 {
	p := j.Priority
	if e.isForced(j.ID) {
		p = ForcePriority + 1
	}
	p = min(max(p, -2), ForcePriority+1)
	return int64(ForcePriority+2-p)<<40 | (e.seq.Add(1) & (1<<40 - 1))
}

// spill reports whether one more job should start because the connections of
// a server sat idle long enough. active is the jobs running now.
func (e *Engine) spill(active int) bool {
	if e.o.IdleSpillAfter < 0 || active == 0 || active >= max(spillCap, e.o.MaxActiveJobs) || active >= hardMaxJobs {
		e.idle.reset()
		return false
	}
	if e.isPaused() || e.quiesced.Load() || e.lim.limited() {
		// Nothing runs, or the speed limit, not the jobs, is what keeps the
		// connections from being busy.
		e.idle.reset()
		return false
	}
	now := time.Now()
	idle := false
	srvs := e.eligible()
	e.idle.mu.Lock()
	defer e.idle.mu.Unlock()
	if e.idle.since == nil || now.Sub(e.idle.last) > time.Second {
		e.idle.since = map[string]time.Time{}
	}
	e.idle.last = now
	seen := map[string]bool{}
	for _, s := range srvs {
		if s.Slots <= 0 || e.health.isDown(s.ID) {
			continue
		}
		seen[s.ID] = true
		used, capacity := e.slotSem(s).usage()
		if used >= capacity {
			delete(e.idle.since, s.ID)
			continue
		}
		at, ok := e.idle.since[s.ID]
		if !ok {
			e.idle.since[s.ID] = now
			continue
		}
		if now.Sub(at) >= e.o.IdleSpillAfter {
			idle = true
		}
	}
	for id := range e.idle.since {
		if !seen[id] {
			delete(e.idle.since, id)
		}
	}
	if idle {
		clear(e.idle.since) // the new job gets its own grace period before another starts
	}
	return idle
}

func (t *idleTracker) reset() {
	t.mu.Lock()
	clear(t.since)
	t.mu.Unlock()
}
