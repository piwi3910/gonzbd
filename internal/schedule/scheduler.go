package schedule

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// Applier is what a boundary drives: the download engine's switches.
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

// Event kinds reported through Options.OnEvent.
const (
	EventRuleStarted = "rule_started"
	EventRuleEnded   = "rule_ended"
)

// Event reports a rule starting or ending to live clients.
type Event struct {
	Kind      string
	Rule      Rule
	Dimension string
	At        time.Time
}

// Options configure a Scheduler.
type Options struct {
	Repo *Repo
	// Apply receives the switches a boundary flips. It must not be the
	// controller that reports manual actions back to the scheduler.
	Apply Applier
	// Settings persists the switches so GET /status and a restart see them,
	// and tells the scheduler about timed pauses and limits it must not
	// override.
	Settings *settings.Store
	// OnApplied runs after a boundary changed the global status.
	OnApplied func(ctx context.Context)
	// OnEvent runs when a rule starts or ends holding.
	OnEvent func(Event)
	Clock   Clock
	Logger  *slog.Logger
}

// Scheduler applies the schedule's rules at their boundaries.
//
// Precedence, highest first: a manual change, a timed pause or limit, the
// rule in force. A manual change of one dimension (downloads, bandwidth,
// post-processing) is made directly and the scheduler leaves it alone,
// because it only acts when the rule in force for a dimension changes. At
// that boundary the schedule takes over again and the override ends. A timed
// pause or limit (PUT /status with pause_until or limit_until) holds against
// boundaries until it ends; Reapply then lets the rule in force take over.
// Overrides are held in memory; a restart applies the state the schedule
// implies for the current time.
type Scheduler struct {
	o    Options
	wake chan struct{}

	mu        sync.Mutex
	cfg       Config
	loc       *time.Location
	inForce   map[string]string // dimension -> span (rule ID and start) last applied
	reapply   map[string]bool   // dimensions to apply again at the next evaluation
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
	return &Scheduler{
		o: o, wake: make(chan struct{}, 1), overrides: map[string]bool{}, loc: time.UTC,
		inForce: map[string]string{}, reapply: map[string]bool{},
	}
}

// State is the schedule with its runtime state, as the API reports it.
type State struct {
	Config
	// Overrides lists the dimensions a manual action currently holds until
	// their next boundary.
	Overrides []string `json:"overrides"`
	// Next is the next time a rule starts or ends, when there is one.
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
	applied, err := s.o.Repo.Applied(ctx)
	if err != nil {
		return err
	}
	loc, err := LoadLocation(c.Timezone)
	if err != nil {
		s.o.Logger.Warn("schedule: bad stored time zone, using UTC", "zone", c.Timezone, "err", err)
		loc = time.UTC
	}
	s.mu.Lock()
	c.Rules = c.inForce() // a paused schedule applies nothing
	s.cfg, s.loc = c, loc
	if len(s.inForce) == 0 {
		s.inForce = applied // a restart: remember what ran before
	}
	for _, d := range dimensions {
		s.reapply[d] = true // the saved rules apply at once
	}
	s.mu.Unlock()
	return nil
}

// State returns the stored schedule with its overrides and next boundary.
func (s *Scheduler) State(ctx context.Context) (State, error) {
	c, err := s.o.Repo.Get(ctx)
	if err != nil {
		return State{}, err
	}
	st := State{Config: c, Overrides: []string{}}
	s.mu.Lock()
	for d := range s.overrides {
		st.Overrides = append(st.Overrides, d)
	}
	s.mu.Unlock()
	slices.Sort(st.Overrides)
	st.Next = nextBoundary(c, s.o.Clock.Now())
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

// Reapply makes the rules in force for the given dimensions take over again
// at once, ending manual overrides. The timed pause and limit call it when
// they end.
func (s *Scheduler) Reapply(dims ...string) {
	s.mu.Lock()
	for _, d := range dims {
		s.reapply[d] = true
	}
	s.mu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Effective resolves the stored schedule for the week holding anchor.
func (s *Scheduler) Effective(ctx context.Context, anchor time.Time) (Effective, error) {
	c, err := s.o.Repo.Get(ctx)
	if err != nil {
		return Effective{}, err
	}
	eff := Resolve(c, s.o.Clock.Now(), anchor)
	s.mu.Lock()
	for d := range s.overrides {
		eff.Overrides = append(eff.Overrides, d)
	}
	s.mu.Unlock()
	slices.Sort(eff.Overrides)
	return eff, nil
}

// ForceBlocked returns the rule that keeps Force-priority jobs from running
// right now: a pause-downloads rule in force that does not let them ignore
// it, unless something outranks the rule (a manual resume, a timed change).
func (s *Scheduler) ForceBlocked(ctx context.Context) (Rule, bool) {
	s.mu.Lock()
	rules, loc, held := s.cfg.Rules, s.loc, s.overrides[DimDownloads]
	s.mu.Unlock()
	if held || s.timedHold(ctx, DimDownloads) {
		return Rule{}, false
	}
	now := s.o.Clock.Now()
	sp, ok := buildTimeline(rules, loc, now, now).at(DimDownloads, now)
	if !ok || rules[sp.idx].Action != ActionPause || rules[sp.idx].ForcedIgnore() {
		return Rule{}, false
	}
	return rules[sp.idx], true
}

// timedHold reports whether a timed pause or limit holds the dimension.
func (s *Scheduler) timedHold(ctx context.Context, dim string) bool {
	if s.o.Settings == nil {
		return false
	}
	switch dim {
	case DimDownloads:
		_, ok, err := s.o.Settings.PausedUntil(ctx)
		return err == nil && ok
	case DimBandwidth:
		_, ok, err := s.o.Settings.LimitUntil(ctx)
		return err == nil && ok
	}
	return false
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
		tl := buildTimeline(rules, loc, now, now.Add(lookback))
		if bp := tl.breakpoints(now, now.Add(lookback)); len(bp) > 0 {
			timer = s.o.Clock.After(bp[0].Sub(now))
		}
		select {
		case <-ctx.Done():
			return nil
		case <-s.wake:
		case <-timer:
		}
	}
}

// evaluate compares, per dimension, the rule in force with the one last
// applied and applies what changed. A dimension marked for reapplying gets
// its rule applied even when nothing changed.
func (s *Scheduler) evaluate(ctx context.Context, now time.Time) {
	s.mu.Lock()
	rules, loc := s.cfg.Rules, s.loc
	reapply := s.reapply
	s.reapply = map[string]bool{}
	prev := maps.Clone(s.inForce)
	s.mu.Unlock()

	tl := buildTimeline(rules, loc, now, now)
	next := map[string]string{}
	changed := false
	for _, dim := range dimensions {
		var rule *Rule
		if sp, ok := tl.at(dim, now); ok {
			rule = &rules[sp.idx]
			// A rule recurring every day is a new span each time, so a manual
			// change ends at its next start even when the rule is the same.
			next[dim] = rule.ID + "@" + sp.start.UTC().Format(time.RFC3339)
		}
		before, after := prev[dim], next[dim]
		if before == after && !reapply[dim] {
			continue
		}
		if before != after {
			s.emit(rules, before, dim, EventRuleEnded, now)
			s.emit(rules, after, dim, EventRuleStarted, now)
		}
		if s.timedHold(ctx, dim) {
			continue // a timed pause or limit outranks the rule until it ends
		}
		switch {
		case rule != nil:
			if s.apply(ctx, *rule) {
				changed = true
			}
		case before != "":
			if s.applyDefault(ctx, dim) {
				changed = true
			}
		}
	}
	s.mu.Lock()
	s.inForce = next
	s.mu.Unlock()
	if !maps.Equal(prev, next) {
		if err := s.o.Repo.SetApplied(ctx, next); err != nil {
			s.o.Logger.Error("schedule: could not remember the applied rules", "err", err)
		}
	}
	if changed && s.o.OnApplied != nil {
		s.o.OnApplied(ctx)
	}
}

func (s *Scheduler) emit(rules []Rule, span, dim, kind string, at time.Time) {
	id, _, _ := strings.Cut(span, "@")
	if id == "" || s.o.OnEvent == nil {
		return
	}
	for _, r := range rules {
		if r.ID == id {
			s.o.OnEvent(Event{Kind: kind, Rule: r, Dimension: dim, At: at})
			return
		}
	}
}

// applyDefault restores a dimension when the rule that held it has ended
// and none replaces it: downloads and post-processing run, bandwidth is
// unlimited.
func (s *Scheduler) applyDefault(ctx context.Context, dim string) bool {
	switch dim {
	case DimDownloads:
		return s.apply(ctx, Rule{ID: "default", Action: ActionResume})
	case DimPostProcessing:
		return s.apply(ctx, Rule{ID: "default", Action: ActionResumePostProcess})
	default:
		zero := int64(0)
		return s.apply(ctx, Rule{ID: "default", Action: ActionBandwidth, Value: &zero})
	}
}

func (s *Scheduler) apply(ctx context.Context, r Rule) bool {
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
	s.o.Logger.Info("schedule: applied rule", "rule", r.ID, "action", r.Action)
	return true
}
