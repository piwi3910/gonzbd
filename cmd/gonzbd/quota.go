package main

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/quota"
	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/store"
)

// GONZBD-242, GONZBD-253: the download allowance of a user and the fair order between users.

// quotaParts is the quota tracker and what it needs from the rest of the app.
type quotaParts struct {
	tracker *quota.Tracker
	eng     *engine.Engine // set by bind, once the engine exists
	jobs    *job.Repo
	// held announces a hold to the notification dispatcher (notify.Dispatcher.JobHeld); nil
	// announces nothing.
	held func(notify.HeldJob)
}

// zoneCache reads the schedule's time zone at most every 30 seconds: the tracker asks for it at
// every count and every admission.
type zoneCache struct {
	repo *schedule.Repo
	mu   sync.Mutex
	at   time.Time
	loc  *time.Location
}

func (z *zoneCache) get() *time.Location {
	z.mu.Lock()
	defer z.mu.Unlock()
	if z.loc != nil && time.Since(z.at) < 30*time.Second {
		return z.loc
	}
	loc := time.UTC
	if c, err := z.repo.Get(context.Background()); err == nil {
		if l, err := schedule.LoadLocation(c.Timezone); err == nil {
			loc = l
		}
	}
	z.loc, z.at = loc, time.Now()
	return loc
}

// newQuota builds the tracker. Its Run and the engine's options are wired by the caller.
func newQuota(ctx context.Context, st *store.Store, jobs *job.Repo, held func(notify.HeldJob), logger *slog.Logger) (*quotaParts, error) {
	q := &quotaParts{jobs: jobs, held: held}
	zones := &zoneCache{repo: schedule.NewRepo(st)}
	q.tracker = quota.New(st, quota.Options{Zone: zones.get, Logger: logger, OnHeld: q.onHeld})
	if err := q.tracker.Reload(ctx); err != nil {
		return nil, err
	}
	return q, nil
}

// bind gives the quota the engine whose holds it reports.
func (q *quotaParts) bind(eng *engine.Engine) { q.eng = eng }

// engineOptions adds the quota's admitters, the weights, the usage counting and the fair order
// to the engine's options. fair says whether the queue order is "by user in turn".
func (q *quotaParts) engineOptions(o *engine.Options, fair func() bool) {
	o.Admitters = append(o.Admitters, q.tracker.Admitters()...)
	o.OwnerUsage = q.tracker.Count
	o.OwnerWeight = q.tracker.Weight
	o.FairOrder = fair
}

// onHeld announces the jobs of a user that its allowance holds, once for each period: through
// the job.held notification (GONZBD-256) with the hold kind quota, the same path every other hold
// takes, so a burst is one summary, a user's devices hear about their own jobs only and the push
// offers Open, never Resume. An admitter holds a job without pausing it, so there is no state
// change for the hold observer to see; this is the announcement of it. It returns false while no
// job of the user is held, so the notice is tried again.
func (q *quotaParts) onHeld(ctx context.Context, userID int64, s quota.Status) bool {
	if q.eng == nil {
		return false
	}
	octx := owner.With(ctx, owner.Actor{ID: userID, Scoped: true})
	queued, err := q.jobs.List(octx, job.ListFilter{States: []job.State{job.Queued}})
	if err != nil {
		return false
	}
	told := false
	for _, j := range queued {
		h, held := q.eng.HeldBy(j)
		if !held || h.Kind != quota.KindQuota {
			continue
		}
		if q.held != nil {
			q.held(notify.HeldJob{ID: j.ID, Name: j.Name, Kind: job.HoldQuota, Reason: h.Reason})
		}
		told = true
	}
	return told
}
