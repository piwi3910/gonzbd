// Package timedstatus ends the timed pause and the timed bandwidth limit
// (PUT /api/v1/status with pause_until or limit_until) when their time is
// up. The end times are persisted in settings, so a restart picks up where
// the previous run left off: a timer that ran out while Gonzo was down fires
// at start.
package timedstatus

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/settings"
)

// Applier is what an expiry drives: the engine's switches. Pass the raw
// controller, not the one that reports manual changes to the scheduler.
type Applier interface {
	PauseDownloads(paused bool)
	SetBandwidthLimit(bytesPerSec int64)
}

// Options configure a Timer.
type Options struct {
	Settings *settings.Store
	Apply    Applier
	// OnExpired runs after an expiry changed the global status; kind is
	// "pause", "limit" or "protocol_pause".
	OnExpired func(ctx context.Context, kind string)
	// ResumeProtocols resumes the jobs a protocol pause paused, once the timed pause of those
	// protocols ended (GONZBD-311). The pause is already lifted in the settings.
	ResumeProtocols func(ctx context.Context, kinds []job.Kind) error
	Clock           schedule.Clock // default: wall clock
	Logger          *slog.Logger
}

// Timer carries out expiries.
type Timer struct {
	o    Options
	wake chan struct{}
	mu   sync.Mutex
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// New returns a Timer.
func New(o Options) *Timer {
	if o.Clock == nil {
		o.Clock = realClock{}
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Timer{o: o, wake: make(chan struct{}, 1)}
}

// Reschedule makes Run re-read the end times, after a timed pause or limit
// was set or cleared.
func (t *Timer) Reschedule() {
	select {
	case t.wake <- struct{}{}:
	default:
	}
}

// Run ends timed pauses and limits as their time comes, until ctx ends.
func (t *Timer) Run(ctx context.Context) error {
	for {
		next := t.expire(ctx)
		var timer <-chan time.Time
		if !next.IsZero() {
			timer = t.o.Clock.After(max(next.Sub(t.o.Clock.Now()), 0))
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.wake:
		case <-timer:
		}
	}
}

// expire ends what is due and returns the earliest end still to come.
func (t *Timer) expire(ctx context.Context) (next time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.o.Clock.Now()
	st := t.o.Settings
	if until, ok, err := st.PausedUntil(ctx); err != nil {
		t.o.Logger.Error("timed status: reading pause_until", "err", err)
	} else if ok {
		if now.Before(until) {
			next = until
		} else if err := st.SetDownloadsPaused(ctx, false); err != nil {
			t.o.Logger.Error("timed status: ending the timed pause", "err", err)
		} else {
			t.o.Apply.PauseDownloads(false)
			t.o.Logger.Info("timed pause ended", "until", until)
			t.fired(ctx, "pause")
		}
	}
	if n := t.expireProtocols(ctx, now); !n.IsZero() && (next.IsZero() || n.Before(next)) {
		next = n
	}
	if until, ok, err := st.LimitUntil(ctx); err != nil {
		t.o.Logger.Error("timed status: reading limit_until", "err", err)
	} else if ok {
		if now.Before(until) {
			if next.IsZero() || until.Before(next) {
				next = until
			}
		} else if n, err := st.EndTimedLimit(ctx); err != nil {
			t.o.Logger.Error("timed status: ending the timed limit", "err", err)
		} else {
			t.o.Apply.SetBandwidthLimit(n)
			t.o.Logger.Info("timed limit ended", "until", until, "restored", n)
			t.fired(ctx, "limit")
		}
	}
	return next
}

func (t *Timer) fired(ctx context.Context, kind string) {
	if t.o.OnExpired != nil {
		t.o.OnExpired(ctx, kind)
	}
}

// expireProtocols lifts the timed pauses of protocols that are due, resumes their jobs, and returns
// the earliest end still to come. A pause without an end is not touched.
func (t *Timer) expireProtocols(ctx context.Context, now time.Time) (next time.Time) {
	st := t.o.Settings
	cur, err := st.ProtocolsPaused(ctx)
	if err != nil {
		t.o.Logger.Error("timed status: reading protocols_paused", "err", err)
		return next
	}
	left := settings.PausedProtocols{}
	var due []job.Kind
	for _, k := range job.AllKinds {
		until, ok := cur[k]
		switch {
		case !ok:
		case until.IsZero() || now.Before(until):
			left[k] = until
			if !until.IsZero() && (next.IsZero() || until.Before(next)) {
				next = until
			}
		default:
			due = append(due, k)
		}
	}
	if len(due) == 0 {
		return next
	}
	if err := st.SetProtocolsPaused(ctx, left); err != nil {
		t.o.Logger.Error("timed status: ending a timed protocol pause", "err", err)
		return next
	}
	if t.o.ResumeProtocols != nil {
		if err := t.o.ResumeProtocols(ctx, due); err != nil {
			t.o.Logger.Error("timed status: resuming the jobs of a protocol", "err", err)
		}
	}
	t.o.Logger.Info("timed protocol pause ended", "protocols", due)
	t.fired(ctx, "protocol_pause")
	return next
}
