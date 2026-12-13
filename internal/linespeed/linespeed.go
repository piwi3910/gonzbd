// Package linespeed keeps gonzbd's measured line speed (GONZBD-157): a robust
// figure for how fast the connection delivers when nothing holds it back, so a
// speed limit can be a percentage of it.
//
// The figure comes from the decoded-byte counter the engine already keeps.
// Every WindowSeconds the average rate of the window is a sample; idle windows
// and windows held back by the bandwidth limit are no sample. The estimate is a
// high percentile (P90) of the recent samples, so one burst does not set it
// and a slow stretch does not lower it. It is blended into a persisted value,
// so a restart keeps it and it follows a changed line over a few sessions.
package linespeed

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Tuning constants. They are fixed: a measurement is not something to tune.
const (
	// WindowSeconds is the length of one sample.
	WindowSeconds = 10
	// MinSamples is how many sustained windows the first figure needs.
	MinSamples = 3
	// MaxSamples bounds the samples kept (about ten minutes of downloading).
	MaxSamples = 60
	// Percentile of the samples that is the estimate.
	Percentile = 0.90
	// blend is the weight of a new estimate against the stored figure.
	blend = 0.3
	// changeShare is how far the figure moves before listeners hear of it and
	// before it is written again.
	changeShare = 0.05
	// limitBound is the share of the limit above which a window counts as held
	// back by the limit: it says the line is at least this fast, not how fast.
	limitBound = 0.9
)

// Figure is the line speed as the API reports it.
type Figure struct {
	// BytesPerSec is the measured line speed; 0 when nothing was measured yet.
	BytesPerSec int64 `json:"bytes_per_sec"`
	Measured    bool  `json:"measured"`
	// Samples is how many sustained windows the figure rests on.
	Samples    int       `json:"samples"`
	MeasuredAt time.Time `json:"measured_at,omitzero"`
}

// Repo persists the figure.
type Repo struct{ s *store.Store }

// NewRepo returns a Repo backed by s.
func NewRepo(s *store.Store) *Repo { return &Repo{s: s} }

// Get returns the stored figure; the zero Figure when none was stored.
func (r *Repo) Get(ctx context.Context) (Figure, error) {
	var f Figure
	var at string
	err := r.s.Read().QueryRowContext(ctx, `SELECT bytes_per_s, samples, measured_at FROM line_speed WHERE id = 1`).Scan(&f.BytesPerSec, &f.Samples, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return Figure{}, nil
	}
	if err != nil {
		return Figure{}, fmt.Errorf("linespeed: get: %w", err)
	}
	f.Measured = f.BytesPerSec > 0
	f.MeasuredAt, _ = time.Parse(time.RFC3339, at)
	return f, nil
}

// Set stores the figure.
func (r *Repo) Set(ctx context.Context, f Figure) error {
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO line_speed(id, bytes_per_s, samples, measured_at) VALUES (1, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET bytes_per_s = excluded.bytes_per_s, samples = excluded.samples, measured_at = excluded.measured_at`,
			f.BytesPerSec, f.Samples, f.MeasuredAt.UTC().Format(time.RFC3339))
		return err
	})
	if err != nil {
		return fmt.Errorf("linespeed: set: %w", err)
	}
	return nil
}

// Options configure a Tracker.
type Options struct {
	Repo *Repo
	// OnChange runs when the figure moved enough to matter, with the new
	// figure; a percent limit is applied again then.
	OnChange func(Figure)
	// Now is the clock; time.Now by default.
	Now func() time.Time
}

// Tracker measures the line speed.
type Tracker struct {
	o Options

	mu      sync.Mutex
	cur     Figure
	samples []float64 // recent window averages, oldest first
	winSecs int
	winSum  float64
	last    int64
	haveLst bool
}

// New returns a Tracker holding the stored figure.
func New(ctx context.Context, o Options) (*Tracker, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	t := &Tracker{o: o}
	if o.Repo != nil {
		f, err := o.Repo.Get(ctx)
		if err != nil {
			return nil, err
		}
		t.cur = f
	}
	return t, nil
}

// Figure returns the current figure.
func (t *Tracker) Figure() Figure {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cur
}

// BytesPerSec returns the measured line speed, 0 when nothing was measured.
func (t *Tracker) BytesPerSec() int64 { return t.Figure().BytesPerSec }

// Resolve turns a percentage of the line speed into bytes per second. It
// returns 0 (no limit) when nothing was measured: a percent limit then does
// nothing, and ok is false so the caller can say so.
func (t *Tracker) Resolve(percent int) (bytesPerSec int64, ok bool) {
	bps := t.BytesPerSec()
	if bps <= 0 || percent <= 0 {
		return 0, false
	}
	return max(bps*int64(percent)/100, 1), true
}

// Run samples every second until ctx ends. total returns the engine's decoded
// bytes since start and limit the bandwidth limit in force, in bytes per second.
func (t *Tracker) Run(ctx context.Context, total func() int64, limit func() int64) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			t.Sample(ctx, total(), limit())
		}
	}
}

// Sample feeds one second: total is the decoded byte counter now and limit the
// bandwidth limit in force. Every WindowSeconds it closes a window.
func (t *Tracker) Sample(ctx context.Context, total, limit int64) {
	t.mu.Lock()
	if !t.haveLst || total < t.last {
		t.last, t.haveLst = total, true
		t.mu.Unlock()
		return
	}
	rate := float64(total - t.last)
	t.last = total
	t.winSecs++
	t.winSum += rate
	if t.winSecs < WindowSeconds {
		t.mu.Unlock()
		return
	}
	avg := t.winSum / float64(t.winSecs)
	held := limit > 0 && avg >= limitBound*float64(limit)
	t.winSecs, t.winSum = 0, 0
	if avg <= 0 || held {
		t.mu.Unlock()
		return
	}
	t.samples = append(t.samples, avg)
	if len(t.samples) > MaxSamples {
		t.samples = t.samples[len(t.samples)-MaxSamples:]
	}
	next, moved := t.update()
	t.mu.Unlock()
	if moved {
		t.publish(ctx, next)
	}
}

// update recomputes the figure from the samples; it returns the new figure
// and whether it moved enough to store and announce.
func (t *Tracker) update() (Figure, bool) {
	if len(t.samples) < MinSamples {
		return t.cur, false
	}
	est := Estimate(t.samples)
	prev := float64(t.cur.BytesPerSec)
	want := est
	if prev > 0 {
		want = prev*(1-blend) + est*blend
	}
	if prev > 0 && abs(want-prev) < changeShare*prev {
		return t.cur, false
	}
	t.cur = Figure{BytesPerSec: int64(want), Measured: true, Samples: t.cur.Samples + 1, MeasuredAt: t.o.Now().UTC()}
	return t.cur, true
}

func (t *Tracker) publish(ctx context.Context, f Figure) {
	if t.o.Repo != nil {
		_ = t.o.Repo.Set(ctx, f)
	}
	if t.o.OnChange != nil {
		t.o.OnChange(f)
	}
}

// Estimate is the Percentile of the samples (nearest rank). It is 0 for none.
func Estimate(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	s := slices.Clone(samples)
	slices.Sort(s)
	i := int(float64(len(s))*Percentile+0.9999999) - 1
	return s[min(max(i, 0), len(s)-1)]
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
