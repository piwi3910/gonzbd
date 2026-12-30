package schedule

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// driven are the dimensions the scheduler applies: the three of the schedule grid, the alternative
// speeds and the limit of each protocol and group (GONZBD-251, GONZBD-306).
var driven = slices.Concat(dimensions, []string{DimAltSpeed, DimSeeding}, limitDims, pauseDims)

// limitDims are the limits of the protocols and groups, one dimension each.
var limitDims = []string{
	DimProtocolLimit(settings.TargetUsenet), DimProtocolLimit(settings.TargetDirect),
	DimProtocolLimit(settings.TargetHTTP), DimProtocolLimit(settings.TargetRemote), DimProtocolLimit(settings.TargetDebrid),
	DimProtocolLimit(settings.TargetTorrent), DimProtocolLimit(settings.TargetTorrentUp),
}

// pauseDims are the pauses of the protocols, one dimension each (GONZBD-321).
var pauseDims = func() []string {
	out := make([]string, 0, len(job.AllKinds))
	for _, k := range job.AllKinds {
		out = append(out, DimProtocolPause(string(k)))
	}
	return out
}()

// actionAltSpeedOff is what the scheduler applies when no alt_speed rule holds any more; it is not
// an action a rule can have.
const actionAltSpeedOff = "alt_speed_off"

// actionSeedingOff is what the scheduler applies when no pause_seeding rule holds any more: it lets
// go of the pause a rule set, and only that one.
const actionSeedingOff = "seeding_off"

// isCore reports whether dim is one of the dimensions of the schedule grid.
func isCore(dim string) bool { return slices.Contains(dimensions, dim) }

// Applier is what a boundary drives: the download engine's switches.
type Applier interface {
	PauseDownloads(paused bool)
	PausePostProcessing(paused bool)
	SetBandwidthLimit(bytesPerSec int64)
}

// ProtocolJobs pauses the downloading jobs of protocols and resumes the ones that pause held.
type ProtocolJobs interface {
	PauseProtocolRuns(ctx context.Context, kinds []job.Kind) (int, error)
	ResumeProtocolRuns(ctx context.Context, kinds []job.Kind) (int, error)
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

// FloorStore is the one stored free-space threshold shared with the Storage
// settings.
type FloorStore interface {
	MinFreeBytes() int64
	SetMinFreeBytes(ctx context.Context, n int64) error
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
	// Scopes receives what the rules scoped to categories hold back, whenever
	// it changes (GONZBD-144); nil leaves category rules unenforced.
	Scopes ScopeApplier
	// OnScopes runs after the scopes changed, so clients can look again at
	// what holds their jobs.
	OnScopes func(Scopes)
	// RefreshPasswords runs when a refresh_passwords rule reaches its time
	// (GONZBD-235). It runs in its own goroutine; nil leaves those rules idle.
	RefreshPasswords func(ctx context.Context)
	// OnVacationEnded runs when vacation mode switched itself off at its end
	// date; until is the last day it covered (GONZBD-145).
	// LineSpeed returns the measured line speed in bytes per second (0 = not
	// measured); a bandwidth rule given as a percent is a share of it
	// (GONZBD-157).
	LineSpeed func() int64
	// Protocols moves the jobs of a protocol when a pause or resume rule with a target holds or
	// lets go of it (GONZBD-321); nil leaves those rules unenforced. job.Repo is one.
	Protocols ProtocolJobs
	// OnProtocols runs after a rule paused or resumed a protocol, so the queue and the status
	// are published again.
	OnProtocols func(ctx context.Context)
	// OnSeeding runs after a rule paused or resumed uploading, so the status is published again
	// (GONZBD-322).
	OnSeeding func(ctx context.Context)
	// Servers turns servers on and off for the disable_server rules; nil leaves
	// those rules unenforced (GONZBD-157).
	Servers ServerSwitch
	// OnServer runs after a rule turned a server off or on again.
	OnServer        func(serverID, ruleID string, enabled bool)
	OnVacationEnded func(ctx context.Context, until string)
	// Floor, when set, is where the low-disk threshold lives: the Storage
	// settings' "Pause intake below" (GONZBD-153). The override reads and
	// writes that one value instead of a copy of its own, so the two panes
	// can never disagree. Nil keeps the value in the overrides row.
	Floor  FloorStore
	Clock  Clock
	Logger *slog.Logger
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

	ov       Overrides         // the stored overrides (GONZBD-145)
	vacOn    bool              // vacation mode was in force at the last evaluation
	scopes   Scopes            // the category rules in force (GONZBD-144)
	scopeSig map[string]string // per dimension, which category rules were in force
	scopeMu  sync.Mutex        // one scope computation at a time
	taskSeen time.Time         // the moment the one-shot rules were last looked at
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
		inForce: map[string]string{}, reapply: map[string]bool{}, ov: DefaultOverrides(), scopeSig: map[string]string{},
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
	ov, err := s.o.Repo.Overrides(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.ov = ov
	c.Rules = c.inForce() // a paused schedule applies nothing
	s.cfg, s.loc = c, loc
	s.taskSeen = time.Time{} // changed rules do not replay the time that passed
	if len(s.inForce) == 0 {
		s.inForce = applied // a restart: remember what ran before
	}
	for _, d := range driven {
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

// Reload reads the stored schedule again and has the scheduler apply the
// state it implies right away. It is for a change made in the database by
// other code than Set, such as a settings import.
func (s *Scheduler) Reload(ctx context.Context) error {
	if err := s.load(ctx); err != nil {
		return err
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return nil
}

// SetUseHost switches between the host's time zone and the chosen one and has
// the scheduler apply the state that implies right away.
func (s *Scheduler) SetUseHost(ctx context.Context, on bool) (State, error) {
	if err := s.o.Repo.SetUseHost(ctx, on); err != nil {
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

// Location is the time zone the rules are read in: the one the schedule is
// configured with, or the host's when that is in force (GONZBD-243 reads the
// provider hours in it).
func (s *Scheduler) Location() *time.Location {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loc
}

// Chosen returns the zone chosen by hand, whether or not the host's is in force.
func (s *Scheduler) Chosen(ctx context.Context) (string, error) { return s.o.Repo.Chosen(ctx) }

// Manual records that dimension was changed by hand (API, UI or the SABnzbd
// API). The change itself is made by the caller.
func (s *Scheduler) Manual(dim string) {
	s.mu.Lock()
	s.overrides[dim] = true
	s.mu.Unlock()
	// A manual change outranks the category rules of its switch too.
	s.pushScopes()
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
	now := s.o.Clock.Now()
	eff := Resolve(c, now, anchor)
	s.mu.Lock()
	ov, loc := s.ov, s.loc
	s.mu.Unlock()
	if on, end := ov.Vacation.ActiveAt(now, loc); on {
		e := end.UTC()
		eff.Vacation = &VacationInfo{Until: ov.Vacation.Until, EndsAt: e}
	}
	s.mu.Lock()
	for d := range s.overrides {
		eff.Overrides = append(eff.Overrides, d)
	}
	s.mu.Unlock()
	slices.Sort(eff.Overrides)
	return eff, nil
}

// ForceBlocked returns the rule that keeps a Force-priority job of the given
// category from running right now: a pause-downloads rule in force, global or
// scoped to the category, that does not let forced jobs ignore it, unless
// something outranks the rule (a manual resume, a timed change, vacation mode).
func (s *Scheduler) ForceBlocked(ctx context.Context, category string) (Rule, bool) {
	s.mu.Lock()
	rules, loc, held, ov := s.cfg.Rules, s.loc, s.overrides[DimDownloads], s.ov
	s.mu.Unlock()
	now := s.o.Clock.Now()
	if vac, _ := ov.Vacation.ActiveAt(now, loc); vac {
		return Rule{}, false
	}
	if held || s.timedHold(ctx, DimDownloads) {
		return Rule{}, false
	}
	tl := buildTimeline(rules, loc, now, now)
	if sp, ok := tl.at(DimDownloads, now); ok && rules[sp.idx].Action == ActionPause && !rules[sp.idx].ForcedIgnore() {
		return rules[sp.idx], true
	}
	if sp, ok := tl.scopedAt(now)[scopeKey{CategoryKey(category), DimDownloads}]; ok &&
		rules[sp.idx].Action == ActionPause && !rules[sp.idx].ForcedIgnore() {
		return rules[sp.idx], true
	}
	return Rule{}, false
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
		next := time.Time{}
		if bp := tl.breakpoints(now, now.Add(lookback)); len(bp) > 0 {
			next = bp[0]
		}
		if tasks := taskRules(rules); len(tasks) > 0 {
			if f := Firings(tasks, loc, now, now.Add(lookback)); len(f) > 0 && (next.IsZero() || f[0].At.Before(next)) {
				next = f[0].At
			}
		}
		s.mu.Lock()
		ov := s.ov
		s.mu.Unlock()
		if on, end := ov.Vacation.ActiveAt(now, loc); on && (next.IsZero() || end.Before(next)) {
			next = end // vacation mode switches itself off then
		}
		if !next.IsZero() {
			timer = s.o.Clock.After(next.Sub(now))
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
	ov, wasVac := s.ov, s.vacOn
	s.mu.Unlock()

	// Vacation mode: full speed until its last day has passed, then it
	// switches itself off and the rules take over again.
	vac, _ := ov.Vacation.ActiveAt(now, loc)
	if ov.Vacation.Enabled && !vac {
		s.endVacation(ctx, ov)
	}
	if wasVac && !vac {
		for _, d := range driven {
			reapply[d] = true
		}
	}
	activating := vac && !wasVac
	s.mu.Lock()
	s.vacOn = vac
	s.mu.Unlock()

	s.fireTasks(ctx, rules, loc, now)
	tl := buildTimeline(rules, loc, now, now)
	next := map[string]string{}
	changed := false
	for _, dim := range driven {
		var rule *Rule
		if sp, ok := tl.at(dim, now); ok {
			rule = &rules[sp.idx]
			// A rule recurring every day is a new span each time, so a manual
			// change ends at its next start even when the rule is the same.
			next[dim] = rule.ID + "@" + sp.start.UTC().Format(time.RFC3339)
		}
		before, after := prev[dim], next[dim]
		force := reapply[dim] || activating
		if before == after && !force {
			continue
		}
		if before != after {
			s.emit(rules, before, dim, EventRuleEnded, now)
			s.emit(rules, after, dim, EventRuleStarted, now)
		}
		if vac {
			// Vacation outranks every rule and timed change; a manual change wins. The limits
			// of the protocols and the alternative speeds are only touched where a rule has
			// held them: without one they are what the user set.
			if force && (isCore(dim) || rule != nil || before != "") && s.applyVacation(ctx, dim) {
				changed = true
			}
			continue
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
	s.syncServers(ctx, now)
	s.syncScopes(ctx, now)
	if changed && s.o.OnApplied != nil {
		s.o.OnApplied(ctx)
	}
}

// applyVacation puts a switch at full speed for vacation mode, unless it was
// changed by hand, which still wins. A timed pause or limit is not such a
// change: vacation overrides it.
func (s *Scheduler) applyVacation(ctx context.Context, dim string) bool {
	s.mu.Lock()
	manual := s.overrides[dim]
	s.mu.Unlock()
	if manual && !s.timedHold(ctx, dim) {
		return false
	}
	return s.applyDefault(ctx, dim)
}

// endVacation switches vacation mode off once its last day has passed and
// says so.
func (s *Scheduler) endVacation(ctx context.Context, ov Overrides) {
	until := ov.Vacation.Until
	if cur, err := s.o.Repo.Overrides(ctx); err == nil {
		ov = cur // a concurrent change of the other overrides is kept
	}
	ov.Vacation = Vacation{}
	if err := s.o.Repo.SaveOverrides(ctx, ov); err != nil {
		s.o.Logger.Error("schedule: could not switch vacation mode off", "err", err)
		return
	}
	s.mu.Lock()
	s.ov.Vacation = Vacation{}
	s.mu.Unlock()
	s.o.Logger.Info("schedule: vacation mode ended", "until", until)
	if s.o.OnVacationEnded != nil {
		s.o.OnVacationEnded(ctx, until)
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
	case DimAltSpeed:
		return s.apply(ctx, Rule{ID: "default", Action: actionAltSpeedOff})
	case DimSeeding:
		return s.apply(ctx, Rule{ID: "default", Action: actionSeedingOff})
	default:
		if t, ok := strings.CutPrefix(dim, "protocolpause."); ok {
			return s.apply(ctx, Rule{ID: "default", Action: ActionResume, Target: t})
		}
		zero := int64(0)
		if t, ok := strings.CutPrefix(dim, "bandwidth."); ok {
			return s.apply(ctx, Rule{ID: "default", Action: ActionBandwidth, Target: t, Value: &zero})
		}
		return s.apply(ctx, Rule{ID: "default", Action: ActionBandwidth, Value: &zero})
	}
}

func (s *Scheduler) apply(ctx context.Context, r Rule) bool {
	var err error
	switch r.Action {
	case ActionPause, ActionResume:
		p := r.Action == ActionPause
		if r.Target != "" {
			err = s.applyProtocolPause(ctx, r.Target, p)
			break
		}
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
	case ActionPauseSeeding, actionSeedingOff:
		// Precedence: a pause of uploading by hand is the user's and no rule lifts it; a rule that
		// finds uploading paused already leaves it as it is; a change by hand (PUT /status) takes
		// the pause out of the schedule's hands until the next boundary of its rules.
		if s.o.Settings != nil {
			var changed bool
			if changed, err = s.o.Settings.ScheduleSeedingPause(ctx, r.Action == ActionPauseSeeding); err == nil && changed && s.o.OnSeeding != nil {
				defer s.o.OnSeeding(ctx)
			}
		}
	case ActionAltSpeed, actionAltSpeedOff:
		// A rule switches the alternative speeds on; the default, when the window of the last one
		// has ended, switches them off.
		if s.o.Settings != nil {
			err = s.o.Settings.SetAltSpeed(ctx, r.Action == ActionAltSpeed)
		}
		if err == nil {
			s.refreshLimits(ctx)
		}
	case ActionBandwidth:
		if r.Target != "" {
			var v int64
			if r.Value != nil {
				v = *r.Value
			}
			if s.o.Settings != nil {
				err = s.o.Settings.SetTargetLimitFrom(ctx, r.Target, v, settings.LimitRule)
			}
			if err == nil {
				s.refreshLimits(ctx)
			}
			break
		}
		if r.Percent != nil {
			var bps int64
			if sp := s.lineSpeed(); sp > 0 {
				bps = max(sp*int64(*r.Percent)/100, 1)
			}
			if s.o.Settings != nil {
				err = s.o.Settings.SetBandwidthPercentFrom(ctx, *r.Percent, bps, settings.LimitRule)
			}
			if err == nil {
				s.o.Apply.SetBandwidthLimit(bps)
			}
			break
		}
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

// applyProtocolPause pauses or resumes one protocol for a rule (GONZBD-321). Precedence: a pause
// that is paused by hand is the user's and no rule lifts it, and a rule that finds the protocol
// paused already does not take it over; a manual change of the protocol (PUT /status) takes the
// pause out of the schedule's hands until the next boundary of its rules. The global pause is
// separate and wins over all of it.
func (s *Scheduler) applyProtocolPause(ctx context.Context, target string, pause bool) error {
	if s.o.Settings == nil {
		return nil
	}
	k, ok := job.ParseKind(target)
	if !ok {
		return nil
	}
	changed, err := s.o.Settings.ScheduleProtocolPause(ctx, k, pause)
	if err != nil || !changed {
		return err
	}
	if s.o.Protocols != nil {
		// The setting is written first, so the engine already holds the queued jobs when the
		// running ones stop.
		var jerr error
		if pause {
			_, jerr = s.o.Protocols.PauseProtocolRuns(ctx, []job.Kind{k})
		} else {
			_, jerr = s.o.Protocols.ResumeProtocolRuns(ctx, []job.Kind{k})
		}
		if jerr != nil {
			s.o.Logger.Error("schedule: could not move the jobs of a protocol", "protocol", target, "pause", pause, "err", jerr)
		}
	}
	if s.o.OnProtocols != nil {
		s.o.OnProtocols(ctx)
	}
	return nil
}

// refreshLimits has the engine read the stored limits again. It is told the stored global limit; an
// engine that reads its limits from the settings (the alternative speeds change what applies) takes
// them from there.
func (s *Scheduler) refreshLimits(ctx context.Context) {
	if rl, ok := s.o.Apply.(interface{ RefreshLimits() }); ok {
		rl.RefreshLimits()
		return
	}
	if s.o.Settings == nil {
		return
	}
	n, err := s.o.Settings.BandwidthLimit(ctx)
	if err != nil {
		s.o.Logger.Error("schedule: could not read the global limit", "err", err)
		return
	}
	s.o.Apply.SetBandwidthLimit(n)
}

// taskRules are the enabled one-shot rules.
func taskRules(rules []Rule) []Rule {
	var out []Rule
	for _, r := range rules {
		if r.Action == ActionRefreshPasswords && r.IsEnabled() {
			out = append(out, r)
		}
	}
	return out
}

// fireTasks runs the one-shot actions whose time came since the last look. The
// first look only sets the mark: a rule whose time passed while Gonzo was not
// running is not made up for. Several firings at once run the action once.
func (s *Scheduler) fireTasks(ctx context.Context, rules []Rule, loc *time.Location, now time.Time) {
	s.mu.Lock()
	from := s.taskSeen
	s.taskSeen = now
	s.mu.Unlock()
	if from.IsZero() || s.o.RefreshPasswords == nil {
		return
	}
	if fs := Firings(taskRules(rules), loc, from, now); len(fs) > 0 {
		s.o.Logger.Info("schedule: refreshing the password lists", "rule", fs[0].Rule.ID)
		go s.o.RefreshPasswords(ctx)
	}
}
