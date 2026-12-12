package schedule

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// Applier is what a firing drives: the download engine's switches.
type Applier interface {
	PauseDownloads(paused bool)
	PausePostProcessing(paused bool)
	SetBandwidthLimit(bytesPerSec int64)
}

// Clock is the time source; tests inject their own.
type Clock interface {
	Now() time.Time
	// After returns a channel that receives once d has passed.
	After(d time.Duration) <-chan time.Time
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// Options configure a Scheduler.
type Options struct {
	Repo *Repo
	// Apply receives the switches a firing flips. It must not be the
	// controller that reports manual actions back to the scheduler.
	Apply Applier
	// Settings persists the switches so GET /status and a restart see them.
	Settings *settings.Store
	// OnApplied runs after a firing changed the global status.
	OnApplied func(ctx context.Context)
	Clock     Clock
	Logger    *slog.Logger
}

// Scheduler applies the schedule's rules at their times.
//
// Override semantics: a manual change of one dimension (downloads,
// bandwidth, post-processing) is made directly and the scheduler leaves it
// alone, because it only acts at boundaries. At the next boundary of a rule
// for the same dimension the schedule takes over again and the override
// ends. Overrides are held in memory; a restart applies the state the
// schedule implies for the current time.
type Scheduler struct {
	o    Options
	wake chan struct{}

	mu        sync.Mutex
	cfg       Config
	loc       *time.Location
	last      time.Time // evaluated up to here; zero means "apply the implied state"
	overrides map[string]bool
}

// New returns a Scheduler.
func New(o Options) *Scheduler {
	if o.Clock == nil {
		o.Clock = realClock{}
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Scheduler{o: o, wake: make(chan struct{}, 1), overrides: map[string]bool{}, loc: time.UTC}
}

// State is the schedule with its runtime state, as the API reports it.
type State struct {
	Config
	// Overrides lists the dimensions a manual action currently holds until
	// their next boundary.
	Overrides []string `json:"overrides"`
	// Next is the next time a rule fires, when there is one.
	Next *NextFiring `json:"next,omitempty"`
}

// NextFiring describes the next boundary.
type NextFiring struct {
	At     time.Time `json:"at"`
	RuleID string    `json:"rule_id"`
	Action string    `json:"action"`
}

func (s *Scheduler) load(ctx context.Context) error {
	c, err := s.o.Repo.Get(ctx)
	if err != nil {
		return err
	}
	loc, err := LoadLocation(c.Timezone)
	if err != nil {
		s.o.Logger.Warn("schedule: bad stored time zone, using UTC", "zone", c.Timezone, "err", err)
		loc = time.UTC
	}
	s.mu.Lock()
	s.cfg, s.loc, s.last = c, loc, time.Time{}
	s.mu.Unlock()
	return nil
}

// State returns the stored schedule with its overrides and next boundary.
func (s *Scheduler) State(ctx context.Context) (State, error) {
	c, err := s.o.Repo.Get(ctx)
	if err != nil {
		return State{}, err
	}
	loc, err := LoadLocation(c.Timezone)
	if err != nil {
		loc = time.UTC
	}
	st := State{Config: c, Overrides: []string{}}
	s.mu.Lock()
	for d := range s.overrides {
		st.Overrides = append(st.Overrides, d)
	}
	s.mu.Unlock()
	slices.Sort(st.Overrides)
	if f, ok := Next(c.Rules, loc, s.o.Clock.Now()); ok {
		st.Next = &NextFiring{At: f.At.UTC(), RuleID: f.Rule.ID, Action: f.Rule.Action}
	}
	return st, nil
}

// Set validates and stores a new schedule and has the scheduler apply the
// state it implies right away.
func (s *Scheduler) Set(ctx context.Context, c Config) (State, error) {
	if _, err := s.o.Repo.Save(ctx, c); err != nil {
		return State{}, err
	}
	if err := s.load(ctx); err != nil {
		return State{}, err
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return s.State(ctx)
}

// Manual records that dimension was changed by hand (API, UI or the SABnzbd
// API). The change itself is made by the caller.
func (s *Scheduler) Manual(dim string) {
	s.mu.Lock()
	s.overrides[dim] = true
	s.mu.Unlock()
}

// Run applies the implied state at start, then each boundary as it comes,
// until ctx ends.
func (s *Scheduler) Run(ctx context.Context) error {
	if err := s.load(ctx); err != nil {
		return err
	}
	for {
		now := s.o.Clock.Now()
		s.evaluate(ctx, now)

		s.mu.Lock()
		rules, loc := s.cfg.Rules, s.loc
		s.mu.Unlock()
		var timer <-chan time.Time
		if f, ok := Next(rules, loc, now); ok {
			timer = s.o.Clock.After(f.At.Sub(now))
		}
		select {
		case <-ctx.Done():
			return nil
		case <-s.wake:
		case <-timer:
		}
	}
}

// evaluate applies, per dimension, the newest firing in (last, now].
func (s *Scheduler) evaluate(ctx context.Context, now time.Time) {
	s.mu.Lock()
	rules, loc, from := s.cfg.Rules, s.loc, s.last
	s.last = now
	s.mu.Unlock()
	if min := now.AddDate(0, 0, -8); from.Before(min) {
		from = min // also the start-up case: look back for the implied state
	}
	newest := map[string]Firing{}
	for _, f := range Firings(rules, loc, from, now) {
		newest[f.Rule.Dimension()] = f
	}
	changed := false
	for _, dim := range []string{DimDownloads, DimBandwidth, DimPostProcessing} {
		f, ok := newest[dim]
		if !ok {
			continue
		}
		if s.apply(ctx, f) {
			changed = true
		}
	}
	if changed && s.o.OnApplied != nil {
		s.o.OnApplied(ctx)
	}
}

func (s *Scheduler) apply(ctx context.Context, f Firing) bool {
	r := f.Rule
	var err error
	switch r.Action {
	case ActionPause, ActionResume:
		p := r.Action == ActionPause
		if s.o.Settings != nil {
			err = s.o.Settings.SetDownloadsPaused(ctx, p)
		}
		if err == nil {
			s.o.Apply.PauseDownloads(p)
		}
	case ActionPausePostProcess, ActionResumePostProcess:
		p := r.Action == ActionPausePostProcess
		if s.o.Settings != nil {
			err = s.o.Settings.SetPostProcessingPaused(ctx, p)
		}
		if err == nil {
			s.o.Apply.PausePostProcessing(p)
		}
	case ActionBandwidth:
		var v int64
		if r.Value != nil {
			v = *r.Value
		}
		if s.o.Settings != nil {
			err = s.o.Settings.SetBandwidthLimitFrom(ctx, v, settings.LimitRule)
		}
		if err == nil {
			s.o.Apply.SetBandwidthLimit(v)
		}
	}
	if err != nil {
		s.o.Logger.Error("schedule: could not apply rule", "rule", r.ID, "action", r.Action, "err", err)
		return false
	}
	s.mu.Lock()
	delete(s.overrides, r.Dimension())
	s.mu.Unlock()
	s.o.Logger.Info("schedule: applied rule", "rule", r.ID, "action", r.Action, "at", f.At)
	return true
}
