package debrid

import (
	"context"
	"log/slog"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// UsenetCleaner deletes the NZBs Gonzo sent to TorBox's Usenet downloader (GONZBD-296) once their job
// is published (completed) or cancelled, and only those: the id of every item comes from a job of ours.
// A failed job keeps its item, so a retry can use it. A deletion that fails is tried again at the next
// change and at least every hour.
type UsenetCleaner struct {
	Jobs     *job.Repo
	Manager  *Manager
	Log      *slog.Logger
	Interval time.Duration // between sweeps without a change; default 1h

	kick chan struct{}
}

// NewUsenetCleaner returns a UsenetCleaner; start it with Run and register Observe with Repo.OnChange.
func NewUsenetCleaner(jobs *job.Repo, m *Manager, log *slog.Logger) *UsenetCleaner {
	return &UsenetCleaner{Jobs: jobs, Manager: m, Log: log, kick: make(chan struct{}, 1)}
}

// Observe is the job repository's change hook: an NZB job that completed or was cancelled may have an
// item at TorBox, so it wakes the sweep (one indexed query when nothing is pending). It does no I/O.
func (c *UsenetCleaner) Observe(j job.Job) {
	if j.Kind.OrNZB().Usenet() && (j.State == job.Completed || j.State == job.Cancelled) {
		select {
		case c.kick <- struct{}{}:
		default:
		}
	}
}

// Run sweeps at start, on every kick and every Interval until ctx ends.
func (c *UsenetCleaner) Run(ctx context.Context) {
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
func (c *UsenetCleaner) Sweep(ctx context.Context) {
	pending, err := c.Jobs.TorboxCleanups(ctx, job.Completed, job.Cancelled)
	if err != nil {
		c.Log.Warn("debrid: listing the TorBox Usenet items to delete", "err", err)
		return
	}
	for _, p := range pending {
		if ctx.Err() != nil {
			return
		}
		cl, err := c.Manager.Usenet(ctx, p.AccountID)
		if err != nil {
			// The account is gone: there is nothing to delete with, and nothing to retry.
			_ = c.Jobs.MarkTorboxRemoteDeleted(ctx, p.JobID)
			continue
		}
		dctx, cancel := context.WithTimeout(ctx, time.Minute)
		err = cl.UsenetDelete(dctx, p.RemoteID)
		cancel()
		if err != nil {
			c.Log.Warn("debrid: cannot delete a TorBox Usenet item, will try again", "job", p.JobID, "err", err)
			continue
		}
		if err := c.Jobs.MarkTorboxRemoteDeleted(ctx, p.JobID); err != nil {
			c.Log.Warn("debrid: cannot record the deletion", "job", p.JobID, "err", err)
		}
	}
}
