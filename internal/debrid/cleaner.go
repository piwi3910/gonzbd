package debrid

import (
	"context"
	"log/slog"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Cleaner deletes the items gonzbd added at a service once their job is published (completed) or
// cancelled, and only those: the id of every item comes from a job of ours. A failed job keeps its
// item, so a retry can use it. A deletion that fails (the service is down) is tried again at the next
// change and at least every hour; the item then stays at the service until it works.
type Cleaner struct {
	Jobs     *job.Repo
	Manager  *Manager
	Log      *slog.Logger
	Interval time.Duration // between sweeps without a change; default 1h

	kick chan struct{}
}

// NewCleaner returns a Cleaner; start it with Run and register Observe with Repo.OnChange.
func NewCleaner(jobs *job.Repo, m *Manager, log *slog.Logger) *Cleaner {
	return &Cleaner{Jobs: jobs, Manager: m, Log: log, kick: make(chan struct{}, 1)}
}

// Observe is the job repository's change hook: a debrid job that completed or was cancelled wakes the
// sweep. It does no I/O.
func (c *Cleaner) Observe(j job.Job) {
	if j.Kind == job.KindDebrid && (j.State == job.Completed || j.State == job.Cancelled) {
		select {
		case c.kick <- struct{}{}:
		default:
		}
	}
}

// Run sweeps at start, on every kick and every Interval until ctx ends.
func (c *Cleaner) Run(ctx context.Context) {
	every := c.Interval
	if every <= 0 {
		every = time.Hour
	}
	t := time.NewTicker(every)
	defer t.Stop()
	c.Sweep(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.kick:
		case <-t.C:
		}
		c.Sweep(ctx)
	}
}

// Sweep deletes every pending item once.
func (c *Cleaner) Sweep(ctx context.Context) {
	pending, err := c.Jobs.DebridCleanups(ctx, job.Completed, job.Cancelled)
	if err != nil {
		c.Log.Warn("debrid: listing the items to delete", "err", err)
		return
	}
	for _, p := range pending {
		if ctx.Err() != nil {
			return
		}
		cl, err := c.Manager.Client(ctx, p.AccountID)
		if err != nil {
			// The account is gone: there is nothing to delete with, and nothing to retry.
			_ = c.Jobs.MarkDebridRemoteDeleted(ctx, p.JobID)
			continue
		}
		dctx, cancel := context.WithTimeout(ctx, time.Minute)
		err = cl.Delete(dctx, p.RemoteID, p.Input == job.DebridLink)
		cancel()
		if err != nil {
			c.Log.Warn("debrid: cannot delete an item at the service, will try again", "job", p.JobID, "service", cl.Service(), "err", err)
			continue
		}
		if err := c.Jobs.MarkDebridRemoteDeleted(ctx, p.JobID); err != nil {
			c.Log.Warn("debrid: cannot record the deletion", "job", p.JobID, "err", err)
		}
	}
}
