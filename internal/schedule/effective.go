package schedule

import (
	"fmt"
	"slices"
	"time"
)

// The dimensions in the order a display ranks them.
var dimensions = []string{DimDownloads, DimBandwidth, DimPostProcessing}

// lookback is how far before a moment the evaluation reads rules: a rule
// that started up to a week ago and has no end is still in force.
const lookback = 8 * 24 * time.Hour

// span is one stretch a rule holds. A zero end means no later rule for the
// dimension has started: the span has no end yet.
type span struct {
	start, end time.Time
	idx        int // index into the rules
}

// timeline holds the spans of every global rule per dimension.
type timeline struct {
	rules []Rule
	dims  map[string][]span
}

// buildTimeline expands the rules into spans overlapping [from-lookback, to+1d].
func buildTimeline(rules []Rule, loc *time.Location, from, to time.Time) *timeline {
	tl := &timeline{rules: rules, dims: map[string][]span{}}
	f, t := from.Add(-lookback).In(loc), to.In(loc)
	day := time.Date(f.Year(), f.Month(), f.Day(), 12, 0, 0, 0, loc).AddDate(0, 0, -1)
	last := time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, loc).AddDate(0, 0, 1)
	for ; !day.After(last); day = day.AddDate(0, 0, 1) {
		name := dayNames[(int(day.Weekday())+6)%7]
		for i, r := range rules {
			if !r.Global() || !slices.Contains(r.Days, name) {
				continue
			}
			fm, err := ParseClock(r.Time)
			if err != nil {
				continue
			}
			sp := span{idx: i, start: instant(day.Year(), day.Month(), day.Day(), fm, loc)}
			if r.Until != "" {
				um, err := ParseClock(r.Until)
				if err != nil {
					continue
				}
				end := day
				if um <= fm {
					end = day.AddDate(0, 0, 1)
				}
				sp.end = instant(end.Year(), end.Month(), end.Day(), um, loc)
			}
			dim := r.Dimension()
			tl.dims[dim] = append(tl.dims[dim], sp)
		}
	}
	for dim, sps := range tl.dims {
		slices.SortStableFunc(sps, func(a, b span) int { return a.start.Compare(b.start) })
		for i := range sps {
			if !sps[i].end.IsZero() {
				continue
			}
			// Open-ended: holds until the next rule of the dimension starts.
			for _, o := range sps[i+1:] {
				if o.start.After(sps[i].start) {
					sps[i].end = o.start
					break
				}
			}
		}
		tl.dims[dim] = sps
	}
	return tl
}

// at returns the span in force for dim at t: among the spans holding at t
// the rule latest in the list wins, and of one rule the span started last.
func (tl *timeline) at(dim string, t time.Time) (span, bool) {
	var best span
	found := false
	for _, sp := range tl.dims[dim] {
		if sp.start.After(t) || (!sp.end.IsZero() && !t.Before(sp.end)) {
			continue
		}
		if !found || sp.idx > best.idx || (sp.idx == best.idx && sp.start.After(best.start)) {
			best, found = sp, true
		}
	}
	return best, found
}

// resolved is the span in force per dimension at one moment.
type resolved map[string]*span

func (tl *timeline) resolve(t time.Time) resolved {
	out := resolved{}
	for _, d := range dimensions {
		if sp, ok := tl.at(d, t); ok {
			out[d] = &sp
		}
	}
	return out
}

func (res resolved) ruleIdx(dim string) int {
	if sp := res[dim]; sp != nil {
		return sp.idx
	}
	return -1
}

func (res resolved) same(o resolved) bool {
	for _, d := range dimensions {
		if res.ruleIdx(d) != o.ruleIdx(d) {
			return false
		}
	}
	return true
}

// breakpoints returns every instant a span starts or ends within (from, to), sorted.
func (tl *timeline) breakpoints(from, to time.Time) []time.Time {
	var bp []time.Time
	for _, sps := range tl.dims {
		for _, sp := range sps {
			for _, t := range []time.Time{sp.start, sp.end} {
				if t.After(from) && t.Before(to) {
					bp = append(bp, t)
				}
			}
		}
	}
	slices.SortFunc(bp, func(a, b time.Time) int { return a.Compare(b) })
	return slices.CompactFunc(bp, func(a, b time.Time) bool { return a.Equal(b) })
}

// ---- the effective schedule, as the API reports it ----

// Display states of one hour.
const (
	StateFull    = "full"
	StateLimited = "limited"
	StatePausePP = "postprocessing_paused"
	StatePaused  = "paused"
)

// Cell is the state in force for one hour of the week.
type Cell struct {
	State string `json:"state"`
	// Limit is the bandwidth limit in bytes per second for StateLimited.
	Limit    int64  `json:"limit,omitempty"`
	RuleID   string `json:"rule_id,omitempty"`
	RuleName string `json:"rule_name,omitempty"`
	// Mixed marks an hour in which the state changes; the cell shows the
	// state that holds for most of it.
	Mixed bool `json:"mixed,omitempty"`
}

// Day is one row of the week grid.
type Day struct {
	Day   string `json:"day"`  // mon ... sun
	Date  string `json:"date"` // YYYY-MM-DD
	Hours []Cell `json:"hours"`
}

// InForce is the rule in force for one dimension.
type InForce struct {
	Dimension string     `json:"dimension"`
	RuleID    string     `json:"rule_id"`
	RuleName  string     `json:"rule_name"`
	Action    string     `json:"action"`
	Value     *int64     `json:"value,omitempty"`
	Since     time.Time  `json:"since"`
	Until     *time.Time `json:"until,omitempty"` // when it stops holding; absent without an end
}

// Change is the next time the state in force changes.
type Change struct {
	At time.Time `json:"at"`
	// Kind is "start" (a rule starts holding) or "end" (the rule in force
	// ends and none takes its place).
	Kind      string     `json:"kind"`
	Dimension string     `json:"dimension"`
	RuleID    string     `json:"rule_id"`
	RuleName  string     `json:"rule_name"`
	Action    string     `json:"action"`
	Value     *int64     `json:"value,omitempty"`
	EndsAt    *time.Time `json:"ends_at,omitempty"` // for a start: when the rule stops holding
}

// Timed is a timed pause or limit from PUT /api/v1/status; it outranks rules.
type Timed struct {
	PauseUntil *time.Time `json:"pause_until,omitempty"`
	LimitUntil *time.Time `json:"limit_until,omitempty"`
}

// Effective is the schedule resolved against the clock: what the rules say,
// before manual and timed changes. Precedence, highest first: a manual
// change (held until the next boundary of its dimension), a timed pause or
// limit (until it ends), then the rule in force.
type Effective struct {
	Timezone  string    `json:"timezone"`
	Now       time.Time `json:"now"`
	WeekStart string    `json:"week_start"` // the Monday, YYYY-MM-DD
	Grid      []Day     `json:"grid"`
	// Current is the state the rules put in force now.
	Current Cell      `json:"current"`
	InForce []InForce `json:"in_force"`
	Next    *Change   `json:"next"`
	// Overrides lists the dimensions a manual change holds until their next
	// boundary; Timed carries the timed pause and limit that hold too.
	Overrides []string `json:"overrides"`
	Timed     Timed    `json:"timed"`
}

func ruleName(rules []Rule, i int) string {
	if n := rules[i].Name; n != "" {
		return n
	}
	return fmt.Sprintf("Rule %d", i+1)
}

// cellOf picks the one state shown for a moment: a pause outranks a limit,
// which outranks paused post-processing.
func cellOf(rules []Rule, res resolved) Cell {
	if i := res.ruleIdx(DimDownloads); i >= 0 && rules[i].Action == ActionPause {
		return Cell{State: StatePaused, RuleID: rules[i].ID, RuleName: ruleName(rules, i)}
	}
	if i := res.ruleIdx(DimBandwidth); i >= 0 && rules[i].Value != nil && *rules[i].Value > 0 {
		return Cell{State: StateLimited, Limit: *rules[i].Value, RuleID: rules[i].ID, RuleName: ruleName(rules, i)}
	}
	if i := res.ruleIdx(DimPostProcessing); i >= 0 && rules[i].Action == ActionPausePostProcess {
		return Cell{State: StatePausePP, RuleID: rules[i].ID, RuleName: ruleName(rules, i)}
	}
	// Full speed. Name the rule that says so, when one does.
	for _, d := range []string{DimBandwidth, DimDownloads, DimPostProcessing} {
		if i := res.ruleIdx(d); i >= 0 {
			return Cell{State: StateFull, RuleID: rules[i].ID, RuleName: ruleName(rules, i)}
		}
	}
	return Cell{State: StateFull}
}

// weekStart is the Monday 00:00 of the week holding day, in loc.
func weekStart(day time.Time, loc *time.Location) time.Time {
	d := day.In(loc)
	noon := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, loc)
	back := (int(noon.Weekday()) + 6) % 7
	m := noon.AddDate(0, 0, -back)
	return time.Date(m.Year(), m.Month(), m.Day(), 0, 0, 0, 0, loc)
}

// Resolve evaluates the rules for the week holding anchor at the moment now.
func Resolve(c Config, now, anchor time.Time) Effective {
	loc, err := LoadLocation(c.Timezone)
	if err != nil {
		loc = time.UTC
	}
	rules := c.inForce()
	ws := weekStart(anchor, loc)
	we := weekStart(ws.AddDate(0, 0, 8), loc) // the next Monday
	lo, hi := ws, we
	if now.Before(lo) {
		lo = now
	}
	if h := now.Add(lookback); h.After(hi) {
		hi = h
	}
	tl := buildTimeline(rules, loc, lo, hi)
	eff := Effective{
		Timezone: c.Timezone, Now: now.UTC(), WeekStart: ws.Format("2006-01-02"),
		InForce: []InForce{}, Overrides: []string{},
	}

	// The week grid: for each hour the state that holds for most of it.
	type key struct {
		state, rule string
		limit       int64
	}
	bp := tl.breakpoints(ws, we)
	starts := append([]time.Time{ws}, bp...)
	cells := map[key]Cell{}
	for d := range 7 {
		date := ws.AddDate(0, 0, d)
		row := Day{Day: dayNames[d], Date: date.Format("2006-01-02")}
		for h := range 24 {
			hs := time.Date(date.Year(), date.Month(), date.Day(), h, 0, 0, 0, loc)
			he := time.Date(date.Year(), date.Month(), date.Day(), h+1, 0, 0, 0, loc)
			if !he.After(hs) {
				he = hs.Add(time.Hour)
			}
			held := map[key]time.Duration{}
			var order []key
			// Segments overlapping the hour: they start at the hour start or at a breakpoint inside it.
			for i, s := range starts {
				e := we
				if i+1 < len(starts) {
					e = starts[i+1]
				}
				if !e.After(hs) || !s.Before(he) {
					continue
				}
				c := cellOf(rules, tl.resolve(laterOf(s, hs)))
				k := key{c.State, c.RuleID, c.Limit}
				cells[k] = c
				if _, ok := held[k]; !ok {
					order = append(order, k)
				}
				held[k] += earlierOf(e, he).Sub(laterOf(s, hs))
			}
			best := order[0]
			for _, k := range order[1:] {
				if held[k] > held[best] {
					best = k
				}
			}
			cell := cells[best]
			cell.Mixed = len(order) > 1
			row.Hours = append(row.Hours, cell)
		}
		eff.Grid = append(eff.Grid, row)
	}

	// Now and next.
	cur := tl.resolve(now)
	eff.Current = cellOf(rules, cur)
	for _, d := range dimensions {
		sp := cur[d]
		if sp == nil {
			continue
		}
		in := InForce{
			Dimension: d, RuleID: rules[sp.idx].ID, RuleName: ruleName(rules, sp.idx),
			Action: rules[sp.idx].Action, Value: rules[sp.idx].Value, Since: sp.start.UTC(),
		}
		if !sp.end.IsZero() {
			u := sp.end.UTC()
			in.Until = &u
		}
		eff.InForce = append(eff.InForce, in)
	}
	for _, t := range tl.breakpoints(now, now.Add(lookback)) {
		nxt := tl.resolve(t)
		if nxt.same(cur) {
			continue
		}
		for _, d := range dimensions {
			if nxt.ruleIdx(d) == cur.ruleIdx(d) {
				continue
			}
			ch := Change{At: t.UTC(), Dimension: d}
			if sp := nxt[d]; sp != nil {
				ch.Kind, ch.RuleID, ch.RuleName = "start", rules[sp.idx].ID, ruleName(rules, sp.idx)
				ch.Action, ch.Value = rules[sp.idx].Action, rules[sp.idx].Value
				if !sp.end.IsZero() {
					e := sp.end.UTC()
					ch.EndsAt = &e
				}
			} else {
				i := cur[d].idx
				ch.Kind, ch.RuleID, ch.RuleName = "end", rules[i].ID, ruleName(rules, i)
				ch.Action, ch.Value = rules[i].Action, rules[i].Value
			}
			eff.Next = &ch
			break
		}
		break
	}
	return eff
}

func laterOf(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func earlierOf(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// nextBoundary returns the next instant after now at which any rule starts or
// ends, with the rule that does. Unlike Effective.Next it also counts a rule
// starting again with nothing changing: it still ends a manual override.
func nextBoundary(c Config, now time.Time) *NextFiring {
	loc, err := LoadLocation(c.Timezone)
	if err != nil {
		loc = time.UTC
	}
	tl := buildTimeline(c.inForce(), loc, now, now.Add(lookback))
	bp := tl.breakpoints(now, now.Add(lookback))
	if len(bp) == 0 {
		return nil
	}
	best := -1
	for _, sps := range tl.dims {
		for _, sp := range sps {
			if sp.start.Equal(bp[0]) || sp.end.Equal(bp[0]) {
				best = max(best, sp.idx)
			}
		}
	}
	if best < 0 {
		return nil
	}
	return &NextFiring{At: bp[0].UTC(), RuleID: c.Rules[best].ID, Action: c.Rules[best].Action}
}
