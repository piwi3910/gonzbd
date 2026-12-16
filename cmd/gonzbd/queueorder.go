package main

import (
	"context"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/events"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/linespeed"
	"github.com/piwi3910/gonzbd/internal/queuepolicy"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// GONZBD-157: the queue order and the measured line speed.

// queueOrder gives jobs their placement and the engine its small-jobs-first
// threshold from the stored policy, which it reads at most once a second.
type queueOrder struct {
	repo *queuepolicy.Repo
	line *linespeed.Tracker

	mu   sync.Mutex
	at   time.Time
	pol  queuepolicy.Policy
	read bool
}

func newQueueOrder(repo *queuepolicy.Repo, line *linespeed.Tracker) *queueOrder {
	return &queueOrder{repo: repo, line: line}
}

// policy returns the stored policy, cached for a second.
func (q *queueOrder) policy(ctx context.Context) queuepolicy.Policy {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.read && time.Since(q.at) < time.Second {
		return q.pol
	}
	p, err := q.repo.Get(ctx)
	if err != nil {
		if q.read {
			return q.pol
		}
		p = queuepolicy.Default()
	}
	q.pol, q.at, q.read = p, time.Now(), true
	return p
}

// placement is where a new job goes; every submission reads it afresh.
func (q *queueOrder) placement(ctx context.Context) string {
	p, err := q.repo.Get(ctx)
	if err != nil {
		return job.PlaceBottom
	}
	return p.Placement
}

// publishLineSpeed works a percent limit out again under a new line speed
// and tells live clients. A limit given in bytes is not touched.
func publishLineSpeed(ctx context.Context, sets *settings.Store, line *linespeed.Tracker, ctl *controller, bus *events.Bus, f linespeed.Figure) {
	if pct, err := sets.BandwidthPercent(ctx); err == nil && pct > 0 {
		bps, _ := line.Resolve(pct)
		if err := sets.RefreshBandwidthBytes(ctx, bps); err == nil {
			ctl.SetBandwidthLimit(bps)
			publishStatus(ctx, sets, bus)
		}
	}
	bus.Publish("queue", "line_speed", f)
}

// fairOrder says the queue order is "by user in turn" (GONZBD-253): the jobs of different users
// start in turns, weighted by the users' priority weights.
func (q *queueOrder) fairOrder() bool {
	return q.policy(context.Background()).OwnerOrder == queuepolicy.OrderUsers
}

// smallBytes is the size up to which a queued job starts ahead of larger ones
// of its priority: the measured line speed times the seconds of the setting.
// It is 0 while the setting is off or no line speed is measured.
func (q *queueOrder) smallBytes() int64 {
	p := q.policy(context.Background())
	if !p.SmallFirst {
		return 0
	}
	return q.line.BytesPerSec() * int64(p.SmallSeconds)
}
