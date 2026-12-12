package engine

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// CategoryPolicy is what the engine honours of a category's settings
// (GONZBD-137): its own speed cap and its place in the start order.
type CategoryPolicy struct {
	// SpeedCap limits the category's running jobs together, in decoded bytes
	// per second; 0 is no cap. The global limit applies on top.
	SpeedCap int64
	// StartBeforeLower starts the category's jobs before queued jobs of the
	// same priority whose category is further down the order.
	StartBeforeLower bool
	// Order is the category's position in the order, from 1; 0 is unknown.
	Order int
}

// policyKey is how a job's category is looked up: lower case, "" for the
// default category.
func policyKey(category string) string {
	if category == "*" {
		return ""
	}
	return strings.ToLower(category)
}

// PolicyKey returns the key CategoryPolicies maps use for a category name.
func PolicyKey(category string) string { return policyKey(category) }

// policyRefresh is how long the category settings are cached. A changed cap
// reaches running jobs within this time.
const policyRefresh = time.Second

// categoryCaps keeps one token bucket per category and the cached settings.
type categoryCaps struct {
	mu       sync.Mutex
	last     time.Time
	policies map[string]CategoryPolicy
	lims     map[string]*limiter
}

// refresh reads the category settings when the cache is older than
// policyRefresh (or force is set) and updates the rates of the buckets.
func (e *Engine) refreshCategories(ctx context.Context, force bool) map[string]CategoryPolicy {
	c := &e.caps
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.o.CategoryPolicies == nil {
		return nil
	}
	if !force && c.policies != nil && time.Since(c.last) < policyRefresh {
		return c.policies
	}
	p := e.o.CategoryPolicies(ctx)
	if p == nil {
		p = map[string]CategoryPolicy{}
	}
	c.policies, c.last = p, time.Now()
	if c.lims == nil {
		c.lims = map[string]*limiter{}
	}
	for k, l := range c.lims {
		l.setRate(p[k].SpeedCap) // a category that is gone has no cap
	}
	return p
}

// categoryLimiter returns the bucket of a category, created on first use
// with the current cap. It is nil when no category settings are provided.
func (e *Engine) categoryLimiter(ctx context.Context, category string) *limiter {
	if e.o.CategoryPolicies == nil {
		return nil
	}
	p := e.refreshCategories(ctx, true)
	k := policyKey(category)
	c := &e.caps
	c.mu.Lock()
	defer c.mu.Unlock()
	l, ok := c.lims[k]
	if !ok {
		l = &limiter{}
		l.setRate(p[k].SpeedCap)
		c.lims[k] = l
	}
	return l
}

// startOrder sorts the queued jobs into the order they start in: job
// priority first, then the queue position the list already has. A job whose
// category has StartBeforeLower moves ahead of the jobs of the same priority
// whose category is further down the category order; the jobs it passes keep
// their relative order. queued must be in queue order.
func startOrder(queued []job.Job, pol map[string]CategoryPolicy) {
	slices.SortStableFunc(queued, func(a, b job.Job) int { return b.Priority - a.Priority })
	if len(pol) == 0 {
		return
	}
	order := func(j job.Job) int {
		if o := pol[policyKey(j.Category)].Order; o > 0 {
			return o
		}
		return 1 << 30 // categories without a place (the default) are last
	}
	var out []job.Job
	for i := 0; i < len(queued); {
		k := i
		for k < len(queued) && queued[k].Priority == queued[i].Priority {
			k++
		}
		group := make([]job.Job, 0, k-i)
		for _, j := range queued[i:k] {
			at := len(group)
			if pol[policyKey(j.Category)].StartBeforeLower {
				// Ahead of the earliest job of a category further down.
				for p, o := range group {
					if order(o) > order(j) {
						at = p
						break
					}
				}
			}
			group = slices.Insert(group, at, j)
		}
		out = append(out, group...)
		i = k
	}
	copy(queued, out)
}
