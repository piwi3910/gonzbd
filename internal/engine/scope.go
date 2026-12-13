package engine

import (
	"sync"
	"sync/atomic"
)

// CategoryHold keeps the downloads of one category from fetching: a schedule
// rule scoped to that category pauses it (GONZBD-144).
type CategoryHold struct {
	RuleID   string
	RuleName string
	// IgnoreForce lets a forced job fetch anyway.
	IgnoreForce bool
}

// CategoryLimit caps the combined speed of the categories a schedule rule is
// scoped to. Categories whose limit carries the same RuleID share one cap.
type CategoryLimit struct {
	RuleID      string
	BytesPerSec int64
}

// CategoryScopes is what the schedule's category rules put in force right
// now, keyed by PolicyKey. The global pause and limit apply on top of it.
type CategoryScopes struct {
	Holds  map[string]CategoryHold
	Limits map[string]CategoryLimit
}

// scopeSnapshot is an immutable resolved copy of CategoryScopes: the limits
// are already the token buckets, shared per rule.
type scopeSnapshot struct {
	holds map[string]CategoryHold
	lims  map[string]*limiter
}

// scopeCache is what one run remembers of the snapshot it last looked up, so
// an article costs two atomic loads and a pointer comparison.
type scopeCache struct {
	snap *scopeSnapshot
	lim  *limiter
}

// scopeState holds the live scopes and the token buckets of the rules.
type scopeState struct {
	mu    sync.Mutex
	rules map[string]*limiter // by rule id
	snap  atomic.Pointer[scopeSnapshot]
}

// SetCategoryScopes replaces the category pauses and caps. Runs notice a new
// pause within one wake-up and a new cap within one limiter step. It is cheap
// and does no I/O; the scheduler calls it when a category rule starts or ends.
func (e *Engine) SetCategoryScopes(sc CategoryScopes) {
	s := &e.scopes
	s.mu.Lock()
	next := map[string]*limiter{}
	snap := &scopeSnapshot{holds: map[string]CategoryHold{}, lims: map[string]*limiter{}}
	for k, h := range sc.Holds {
		snap.holds[k] = h
	}
	for k, l := range sc.Limits {
		b := next[l.RuleID]
		if b == nil {
			if b = s.rules[l.RuleID]; b == nil {
				b = &limiter{}
			}
			b.setRate(l.BytesPerSec)
			next[l.RuleID] = b
		}
		snap.lims[k] = b
	}
	s.rules = next // a rule that is gone loses its bucket
	s.snap.Store(snap)
	s.mu.Unlock()
	// Wake the runs held by a pause so they look again.
	e.pauseMu.Lock()
	close(e.resume)
	e.resume = make(chan struct{})
	e.pauseMu.Unlock()
}

// categoryHold returns the pause that holds the category's jobs.
func (e *Engine) categoryHold(key string) (CategoryHold, bool) {
	snap := e.scopes.snap.Load()
	if snap == nil {
		return CategoryHold{}, false
	}
	h, ok := snap.holds[key]
	return h, ok
}

// heldByCategory reports whether a category rule keeps a job with the given
// forced state from fetching.
func (e *Engine) heldByCategory(key string, forced bool) bool {
	h, ok := e.categoryHold(key)
	return ok && (!forced || !h.IgnoreForce)
}

// scopeLimiter returns the combined cap the run's category is under, nil when
// there is none.
func (r *jobRun) scopeLimiter() *limiter {
	snap := r.e.scopes.snap.Load()
	if snap == nil {
		return nil
	}
	if c := r.scopeCache.Load(); c != nil && c.snap == snap {
		return c.lim
	}
	c := &scopeCache{snap: snap, lim: snap.lims[r.catKey]}
	r.scopeCache.Store(c)
	return c.lim
}
