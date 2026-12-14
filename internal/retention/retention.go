// Package retention prunes old history. It removes terminal job rows from the
// database and nothing else: output in the complete directory is never
// touched (GONZBD-75). Failed jobs can be kept until they are handled:
// retried (they leave the failed state) or removed (GONZBD-158).
package retention

import (
	"context"
	"log/slog"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// Pruner applies the history retention settings.
type Pruner struct {
	Jobs     *job.Repo
	Settings *settings.Store
	Logger   *slog.Logger
	Interval time.Duration    // default 1 hour
	Now      func() time.Time // default time.Now
}

// PruneOnce applies the current settings once and returns how many history
// rows it deleted. The settings are read each time, so a change applies at the
// next run.
func (p *Pruner) PruneOnce(ctx context.Context) (int, error) {
	days, count, err := p.Settings.HistoryRetention(ctx)
	if err != nil {
		return 0, err
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	keep, err := p.Settings.HistoryKeepFailed(ctx)
	if err != nil {
		return 0, err
	}
	// Archive first: a job the retention removes in the same run need not move.
	if ad, err := p.Settings.HistoryArchiveDays(ctx); err != nil {
		return 0, err
	} else if ad > 0 {
		n, err := p.Jobs.ArchiveBefore(ctx, now().AddDate(0, 0, -ad))
		if err != nil {
			return 0, err
		}
		if n > 0 {
			p.logger().Info("history archive moved old jobs", "jobs", n)
		}
	}
	o := job.PruneOptions{KeepNewest: count, KeepFailed: keep}
	if days > 0 {
		o.Before = now().AddDate(0, 0, -days)
	}
	return p.Jobs.Prune(ctx, o)
}

// Run prunes at startup and then every Interval until ctx ends.
func (p *Pruner) Run(ctx context.Context) error {
	every := p.Interval
	if every <= 0 {
		every = time.Hour
	}
	log := p.logger()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		n, err := p.PruneOnce(ctx)
		switch {
		case ctx.Err() != nil:
			return nil
		case err != nil:
			log.Error("history retention failed", "err", err)
		case n > 0:
			log.Info("history retention removed old jobs", "jobs", n)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

func (p *Pruner) logger() *slog.Logger {
	if p.Logger == nil {
		return slog.Default()
	}
	return p.Logger
}
