// Package timedstatus ends the timed pause and the timed bandwidth limit
// (PUT /api/v1/status with pause_until or limit_until) when their time is
// up. The end times are persisted in settings, so a restart picks up where
// the previous run left off: a timer that ran out while gonzbd was down fires
// at start.
package timedstatus

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/settings"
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
	// "pause" or "limit".
	OnExpired func(ctx context.Context, kind string)
	Clock     schedule.Clock // default: wall clock
	Logger    *slog.Logger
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
