package schedule

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"time"
)

// CategoryKey is how a category is matched: lower case, "" for the default
// category ("*"). It is the key the engine's PolicyKey gives.
func CategoryKey(c string) string {
	if c == "*" {
		return ""
	}
	return strings.ToLower(c)
}

// Hold is a rule scoped to categories pausing the jobs of those categories.
type Hold struct {
	RuleID      string
	RuleName    string
	Categories  []string
	IgnoreForce bool
}

// Limit is a rule scoped to categories capping their jobs together.
type Limit struct {
	RuleID      string
	RuleName    string
	BytesPerSec int64
	// Percent is the share of the line speed the limit was given as, 0 for bytes.
	Percent    int
	Categories []string
}

// Scopes is what the rules scoped to categories put in force now, keyed by
// CategoryKey. Per category and switch the rule latest in the list wins, the
// way it does for global rules, and a manual change, a timed change or
// vacation mode of a switch outranks the rules of that switch.
type Scopes struct {
	// Holds pause downloads for a category.
	Holds map[string]Hold
	// Limits cap the combined speed of a category's jobs.
	Limits map[string]Limit
	// PostProcessing holds back post-processing for a category.
	PostProcessing map[string]Hold
}

// ScopeApplier receives the scopes whenever they change. The engine and the
// post-processing pipeline sit behind it.
type ScopeApplier interface {
	SetScopes(Scopes)
}

// scopeSigs are the signatures of the category rules in force for a switch:
// when it changes a rule of that switch started or ended, which also ends a
// manual change of the switch, as a global boundary does.
func scopeSigs(rules []Rule, win map[scopeKey]span) map[string]string {
	by := map[string][]string{}
	for k, sp := range win {
		by[k.dim] = append(by[k.dim], k.category+"="+rules[sp.idx].ID+"@"+sp.start.UTC().Format(time.RFC3339))
	}
	out := map[string]string{}
	for d, l := range by {
		slices.Sort(l)
		out[d] = strings.Join(l, ",")
	}
	return out
}

// buildScopes resolves the winning category rules into Scopes, leaving out
// the switches in suppress.
func buildScopes(rules []Rule, win map[scopeKey]span, suppress map[string]bool, lineSpeed int64) Scopes {
	sc := Scopes{Holds: map[string]Hold{}, Limits: map[string]Limit{}, PostProcessing: map[string]Hold{}}
	for k, sp := range win {
		if suppress[k.dim] {
			continue
		}
		r := rules[sp.idx]
		h := Hold{RuleID: r.ID, RuleName: ruleName(rules, sp.idx), Categories: slices.Clone(r.Categories), IgnoreForce: r.ForcedIgnore()}
		switch {
		case r.Action == ActionPause:
			sc.Holds[k.category] = h
		case r.Action == ActionPausePostProcess:
			sc.PostProcessing[k.category] = h
		case r.Action == ActionBandwidth && r.Percent != nil:
			// A share of the line speed does nothing until one is measured.
			if lineSpeed > 0 {
				bps := max(lineSpeed*int64(*r.Percent)/100, 1)
				sc.Limits[k.category] = Limit{RuleID: r.ID, RuleName: h.RuleName, BytesPerSec: bps, Percent: *r.Percent, Categories: h.Categories}
			}
		case r.Action == ActionBandwidth && r.Value != nil && *r.Value > 0:
			sc.Limits[k.category] = Limit{RuleID: r.ID, RuleName: h.RuleName, BytesPerSec: *r.Value, Categories: h.Categories}
		}
	}
	return sc
}

// syncScopes recomputes the scopes at now and hands them on when they
// changed. It runs at every evaluation and whenever a manual change is made,
// which can suspend a switch's category rules.
func (s *Scheduler) syncScopes(ctx context.Context, now time.Time) {
	s.scopeMu.Lock()
	defer s.scopeMu.Unlock()
	s.mu.Lock()
	rules, loc, ov := s.cfg.Rules, s.loc, s.ov
	s.mu.Unlock()
	vac, _ := ov.Vacation.ActiveAt(now, loc)

	win := buildTimeline(rules, loc, now, now).scopedAt(now)
	sigs := scopeSigs(rules, win)
	suppress := map[string]bool{}
	s.mu.Lock()
	for _, d := range dimensions {
		if sigs[d] != s.scopeSig[d] {
			delete(s.overrides, d) // a category rule of the switch started or ended
		}
	}
	s.scopeSig = sigs
	s.mu.Unlock()
	for _, d := range dimensions {
		s.mu.Lock()
		manual := s.overrides[d]
		s.mu.Unlock()
		suppress[d] = vac || manual || s.timedHold(ctx, d)
	}
	next := buildScopes(rules, win, suppress, s.lineSpeed())

	s.mu.Lock()
	same := reflect.DeepEqual(s.scopes, next)
	s.scopes = next
	s.mu.Unlock()
	if same {
		return
	}
	if s.o.Scopes != nil {
		s.o.Scopes.SetScopes(next)
	}
	s.o.Logger.Info("schedule: category rules in force", "holds", len(next.Holds), "limits", len(next.Limits), "postprocessing", len(next.PostProcessing))
	if s.o.OnScopes != nil {
		s.o.OnScopes(next)
	}
}

// lineSpeed returns the measured line speed, 0 when there is none.
func (s *Scheduler) lineSpeed() int64 {
	if s.o.LineSpeed == nil {
		return 0
	}
	return s.o.LineSpeed()
}

// LineSpeedChanged tells the scheduler the measured line speed moved: the
// limits of category rules given as a share of it are worked out again.
func (s *Scheduler) LineSpeedChanged() { s.pushScopes() }

// pushScopes is syncScopes for a caller without a context: a manual change.
func (s *Scheduler) pushScopes() {
	s.syncScopes(context.Background(), s.o.Clock.Now())
}

// HoldFor returns the category rule that holds back the downloads of jobs of
// the category right now. A forced job is held only when the rule does not
// let Force-priority jobs ignore it, which the caller decides with
// Hold.IgnoreForce.
func (s *Scheduler) HoldFor(category string) (Hold, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.scopes.Holds[CategoryKey(category)]
	return h, ok
}

// PostProcessingHoldFor is HoldFor for post-processing.
func (s *Scheduler) PostProcessingHoldFor(category string) (Hold, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.scopes.PostProcessing[CategoryKey(category)]
	return h, ok
}

// LimitFor returns the category rule capping the speed of jobs of the
// category right now.
func (s *Scheduler) LimitFor(category string) (Limit, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.scopes.Limits[CategoryKey(category)]
	return l, ok
}
