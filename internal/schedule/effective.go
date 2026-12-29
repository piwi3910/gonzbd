package schedule

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// The dimensions in the order a display ranks them.
var dimensions = []string{DimDownloads, DimBandwidth, DimPostProcessing}

// resolveDims are the dimensions the effective week resolves: the three of the grid, then the
// limits and pauses of the protocols, whose rules it reports with their target (GONZBD-321) and the switch of uploading (GONZBD-322).
var resolveDims = slices.Concat(dimensions, limitDims, pauseDims, []string{DimSeeding})

// lookback is how far before a moment the evaluation reads rules: a rule
// that started up to a week ago and has no end is still in force.
const lookback = 8 * 24 * time.Hour

// span is one stretch a rule holds. A zero end means no later rule for the
// dimension has started: the span has no end yet.
type span struct {
	start, end time.Time
	idx        int // index into the rules
}

// timeline holds the spans of every global rule per dimension, and the spans
// of the rules scoped to categories apart from them: a category rule never
// changes the global state, it holds for the jobs of its categories only.
type timeline struct {
	rules  []Rule
	dims   map[string][]span
	scoped []span
	// servers are the windows of the disable_server rules (GONZBD-157).
	servers []span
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
			if !r.IsEnabled() || !slices.Contains(r.Days, name) {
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
			if r.Action == ActionRefreshPasswords {
				continue // an event at a time, not a stretch that holds
			}
			if r.Action == ActionDisableServer {
				tl.servers = append(tl.servers, sp)
				continue
			}
			if !r.Global() {
				tl.scoped = append(tl.scoped, sp)
				continue
			}
			dim := r.Dimension()
			tl.dims[dim] = append(tl.dims[dim], sp)
		}
	}
	// An open-ended category rule holds until a later rule of the same switch
	// starts for one of its categories.
	slices.SortStableFunc(tl.scoped, func(a, b span) int { return a.start.Compare(b.start) })
	for i := range tl.scoped {
		sp := &tl.scoped[i]
		if !sp.end.IsZero() {
			continue
		}
		for _, o := range tl.scoped[i+1:] {
			if o.start.After(sp.start) && tl.sharesScope(sp.idx, o.idx) {
				sp.end = o.start
				break
			}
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

// sharesScope reports whether two category rules drive the same switch for a
// common category.
func (tl *timeline) sharesScope(a, b int) bool {
	ra, rb := tl.rules[a], tl.rules[b]
	if ra.Dimension() != rb.Dimension() {
		return false
	}
	for _, c := range ra.Categories {
		if slices.ContainsFunc(rb.Categories, func(x string) bool { return CategoryKey(x) == CategoryKey(c) }) {
			return true
		}
	}
	return false
}

// scopeKey is one switch of one category.
type scopeKey struct{ category, dim string }

// scopedAt returns, per category and switch, the span of the category rule in
// force at t: among the rules holding at t the one latest in the list wins,
// like it does for global rules.
func (tl *timeline) scopedAt(t time.Time) map[scopeKey]span {
	var out map[scopeKey]span
	for _, sp := range tl.scoped {
		if sp.start.After(t) || (!sp.end.IsZero() && !t.Before(sp.end)) {
			continue
		}
		r := tl.rules[sp.idx]
		for _, c := range r.Categories {
			k := scopeKey{CategoryKey(c), r.Dimension()}
			if b, ok := out[k]; !ok || sp.idx > b.idx || (sp.idx == b.idx && sp.start.After(b.start)) {
				if out == nil {
					out = map[scopeKey]span{}
				}
				out[k] = sp
			}
		}
	}
	return out
}

// scopedRules lists the category rules in force at t that win for at least
// one category, in list order, each with the span in force.
func (tl *timeline) scopedRules(t time.Time) []span {
	var out []span
	for _, sp := range tl.scopedAt(t) {
		if !slices.ContainsFunc(out, func(o span) bool { return o.idx == sp.idx }) {
			out = append(out, sp)
		}
	}
	slices.SortFunc(out, func(a, b span) int { return a.idx - b.idx })
	return out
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

// shadowedAt returns the IDs of the rules that hold for dim at t but lose to the rule at index win.
func (tl *timeline) shadowedAt(rules []Rule, dim string, t time.Time, win int) []string {
	var out []string
	for _, sp := range tl.dims[dim] {
		if sp.idx == win || sp.start.After(t) || (!sp.end.IsZero() && !t.Before(sp.end)) {
			continue
		}
		if id := rules[sp.idx].ID; !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// resolved is the span in force per dimension at one moment.
type resolved map[string]*span

func (tl *timeline) resolve(t time.Time) resolved {
	out := resolved{}
	for _, d := range resolveDims {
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
	for _, d := range resolveDims {
		if res.ruleIdx(d) != o.ruleIdx(d) {
			return false
		}
	}
	return true
}

// breakpoints returns every instant a span starts or ends within (from, to), sorted.
func (tl *timeline) breakpoints(from, to time.Time) []time.Time {
	var bp []time.Time
	add := func(sps []span) {
		for _, sp := range sps {
			for _, t := range []time.Time{sp.start, sp.end} {
				if t.After(from) && t.Before(to) {
					bp = append(bp, t)
				}
			}
		}
	}
	for _, sps := range tl.dims {
		add(sps)
	}
	add(tl.scoped)
	add(tl.servers)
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
	Limit int64 `json:"limit,omitempty"`
	// Percent is the limit as a share of the measured line speed (StateLimited).
	Percent  int    `json:"percent,omitempty"`
	RuleID   string `json:"rule_id,omitempty"`
	RuleName string `json:"rule_name,omitempty"`
	// Mixed marks an hour in which the state changes; the cell shows the
	// state that holds for most of it.
	Mixed bool `json:"mixed,omitempty"`
	// Scoped lists the category rules in force in this hour: what they hold
	// back applies to the jobs of their categories only, so State above stays
	// the global state.
	Scoped []ScopedCell `json:"scoped,omitempty"`
	// DisabledServers lists the disable_server rules in force in this hour
	// and the servers each turns off; State above is not affected.
	DisabledServers []ServerCell `json:"disabled_servers,omitempty"`
	// Protocols lists the protocols a pause or resume rule with a target holds in this hour
	// (GONZBD-321); State above is the global state and is not affected.
	Protocols []ProtocolCell `json:"protocols,omitempty"`
	// SeedingPaused is true while a pause_seeding rule holds uploading in this hour (GONZBD-322);
	// State above is the state of the downloads and is not affected.
	SeedingPaused bool `json:"seeding_paused,omitempty"`
}

// ProtocolCell is the state a pause or resume rule with a target puts in force for one protocol:
// StatePaused or StateFull (running).
type ProtocolCell struct {
	Target   string `json:"target"`
	State    string `json:"state"`
	RuleID   string `json:"rule_id"`
	RuleName string `json:"rule_name"`
}

// ServerCell is a disable_server rule in force for an hour: the server IDs it
// turns off.
type ServerCell struct {
	RuleID   string   `json:"rule_id"`
	RuleName string   `json:"rule_name"`
	Servers  []string `json:"servers"`
}

// ScopedCell is the state a rule scoped to categories puts in force for the
// jobs of those categories.
type ScopedCell struct {
	State      string   `json:"state"`
	Limit      int64    `json:"limit,omitempty"`
	Percent    int      `json:"percent,omitempty"`
	RuleID     string   `json:"rule_id"`
	RuleName   string   `json:"rule_name"`
	Categories []string `json:"categories"`
}

// Day is one row of the week grid.
type Day struct {
	Day   string `json:"day"`  // mon ... sun
	Date  string `json:"date"` // YYYY-MM-DD
	Hours []Cell `json:"hours"`
}

// InForce is the rule in force for one dimension.
type InForce struct {
	Dimension string `json:"dimension"`
	RuleID    string `json:"rule_id"`
	RuleName  string `json:"rule_name"`
	Action    string `json:"action"`
	Value     *int64 `json:"value,omitempty"`
	Percent   *int   `json:"percent,omitempty"`
	// Target is what the rule acts on when it has one: a limit or a protocol (GONZBD-321).
	Target string    `json:"target,omitempty"`
	Since  time.Time `json:"since"`
	// Shadowed lists the IDs of the other rules of the same switch (and target) that hold now but
	// lose to this one, the rule later in the list (GONZBD-321).
	Shadowed []string   `json:"shadowed,omitempty"`
	Until    *time.Time `json:"until,omitempty"` // when it stops holding; absent without an end
	// Categories is set for a rule scoped to categories: it holds for the
	// jobs of those categories only.
	Categories []string `json:"categories,omitempty"`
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
	Percent   *int       `json:"percent,omitempty"`
	Target    string     `json:"target,omitempty"`
	EndsAt    *time.Time `json:"ends_at,omitempty"` // for a start: when the rule stops holding
	// Categories is set when the rule is scoped to categories.
	Categories []string `json:"categories,omitempty"`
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
	// Vacation is set while vacation mode is in force: it outranks the rules
	// and timed changes above, while a manual change still wins.
	Vacation *VacationInfo `json:"vacation,omitempty"`
}

// VacationInfo describes vacation mode in force.
type VacationInfo struct {
	Until  string    `json:"until"` // the last day, YYYY-MM-DD
	EndsAt time.Time `json:"ends_at"`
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
	if i := res.ruleIdx(DimBandwidth); i >= 0 && rules[i].Percent != nil {
		return Cell{State: StateLimited, Percent: *rules[i].Percent, RuleID: rules[i].ID, RuleName: ruleName(rules, i)}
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
		scoped      string
		protocols   string
		seeding     bool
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
				at := laterOf(s, hs)
				c := cellOf(rules, tl.resolve(at))
				c.Scoped = scopedCells(rules, tl.scopedRules(at))
				c.DisabledServers = serverCells(rules, tl.serversAt(at))
				c.Protocols = protocolCells(rules, tl.resolve(at))
				c.SeedingPaused = tl.resolve(at)[DimSeeding] != nil
				k := key{c.State, c.RuleID, c.Limit, scopedID(c.Scoped) + "|" + serverCellsID(c.DisabledServers), protocolCellsID(c.Protocols), c.SeedingPaused}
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
	curScoped := tl.scopedRules(now)
	eff.Current.Scoped = scopedCells(rules, curScoped)
	eff.Current.Protocols = protocolCells(rules, cur)
	eff.Current.SeedingPaused = cur[DimSeeding] != nil
	for _, d := range resolveDims {
		sp := cur[d]
		if sp == nil {
			continue
		}
		in := InForce{
			Dimension: d, RuleID: rules[sp.idx].ID, RuleName: ruleName(rules, sp.idx),
			Action: rules[sp.idx].Action, Value: rules[sp.idx].Value, Percent: rules[sp.idx].Percent,
			Target: rules[sp.idx].Target, Since: sp.start.UTC(), Shadowed: tl.shadowedAt(rules, d, now, sp.idx),
		}
		if !sp.end.IsZero() {
			u := sp.end.UTC()
			in.Until = &u
		}
		eff.InForce = append(eff.InForce, in)
	}
	for _, sp := range curScoped {
		r := rules[sp.idx]
		in := InForce{
			Dimension: r.Dimension(), RuleID: r.ID, RuleName: ruleName(rules, sp.idx),
			Action: r.Action, Value: r.Value, Percent: r.Percent, Target: r.Target, Since: sp.start.UTC(), Categories: slices.Clone(r.Categories),
		}
		if !sp.end.IsZero() {
			u := sp.end.UTC()
			in.Until = &u
		}
		eff.InForce = append(eff.InForce, in)
	}
	for _, t := range tl.breakpoints(now, now.Add(lookback)) {
		nxt := tl.resolve(t)
		nxtScoped := tl.scopedRules(t)
		if nxt.same(cur) {
			if ch, ok := scopedChange(rules, curScoped, nxtScoped, t); ok {
				eff.Next = &ch
				break
			}
			continue
		}
		for _, d := range resolveDims {
			if nxt.ruleIdx(d) == cur.ruleIdx(d) {
				continue
			}
			ch := Change{At: t.UTC(), Dimension: d}
			if sp := nxt[d]; sp != nil {
				ch.Kind, ch.RuleID, ch.RuleName = "start", rules[sp.idx].ID, ruleName(rules, sp.idx)
				ch.Action, ch.Value, ch.Percent = rules[sp.idx].Action, rules[sp.idx].Value, rules[sp.idx].Percent
				ch.Target = rules[sp.idx].Target
				if !sp.end.IsZero() {
					e := sp.end.UTC()
					ch.EndsAt = &e
				}
			} else {
				i := cur[d].idx
				ch.Kind, ch.RuleID, ch.RuleName = "end", rules[i].ID, ruleName(rules, i)
				ch.Action, ch.Value, ch.Percent = rules[i].Action, rules[i].Value, rules[i].Percent
				ch.Target = rules[i].Target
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
	for _, sps := range append([][]span{tl.scoped}, slices.Collect(maps.Values(tl.dims))...) {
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

// scopedCells describes the category rules in force.
func scopedCells(rules []Rule, sps []span) []ScopedCell {
	var out []ScopedCell
	for _, sp := range sps {
		r := rules[sp.idx]
		c := ScopedCell{State: StateFull, RuleID: r.ID, RuleName: ruleName(rules, sp.idx), Categories: slices.Clone(r.Categories)}
		switch {
		case r.Action == ActionPause:
			c.State = StatePaused
		case r.Action == ActionPausePostProcess:
			c.State = StatePausePP
		case r.Action == ActionBandwidth && r.Percent != nil:
			c.State, c.Percent = StateLimited, *r.Percent
		case r.Action == ActionBandwidth && r.Value != nil && *r.Value > 0:
			c.State, c.Limit = StateLimited, *r.Value
		}
		out = append(out, c)
	}
	return out
}

// protocolCells lists, in the order of the protocols, the pause or resume rules with a target in
// force in res.
func protocolCells(rules []Rule, res resolved) []ProtocolCell {
	var out []ProtocolCell
	for _, d := range pauseDims {
		sp := res[d]
		if sp == nil {
			continue
		}
		r := rules[sp.idx]
		c := ProtocolCell{Target: r.Target, State: StateFull, RuleID: r.ID, RuleName: ruleName(rules, sp.idx)}
		if r.Action == ActionPause {
			c.State = StatePaused
		}
		out = append(out, c)
	}
	return out
}

// protocolCellsID identifies a set of protocol cells, to tell hours apart.
func protocolCellsID(cs []ProtocolCell) string {
	var b strings.Builder
	for _, c := range cs {
		b.WriteString(c.Target + ":" + c.RuleID + ",")
	}
	return b.String()
}

// serverCells groups the servers held off by the rule that wins for each.
func serverCells(rules []Rule, held map[string]int) []ServerCell {
	byRule := map[int][]string{}
	for _, id := range slices.Sorted(maps.Keys(held)) {
		byRule[held[id]] = append(byRule[held[id]], id)
	}
	var out []ServerCell
	for _, idx := range slices.Sorted(maps.Keys(byRule)) {
		out = append(out, ServerCell{RuleID: rules[idx].ID, RuleName: ruleName(rules, idx), Servers: byRule[idx]})
	}
	return out
}

// serverCellsID identifies a set of server cells, to tell hours apart.
func serverCellsID(cs []ServerCell) string {
	var b strings.Builder
	for _, c := range cs {
		b.WriteString(c.RuleID)
		b.WriteByte(':')
		b.WriteString(strings.Join(c.Servers, "+"))
		b.WriteByte(',')
	}
	return b.String()
}

// scopedID identifies a set of scoped cells, to tell hours apart.
func scopedID(cs []ScopedCell) string {
	var b strings.Builder
	for _, c := range cs {
		b.WriteString(c.RuleID)
		b.WriteByte(',')
	}
	return b.String()
}

// scopedChange describes the first category rule that starts or ends
// between two moments, when there is one.
func scopedChange(rules []Rule, cur, nxt []span, at time.Time) (Change, bool) {
	has := func(sps []span, idx int) bool {
		return slices.ContainsFunc(sps, func(s span) bool { return s.idx == idx })
	}
	for _, sp := range nxt {
		if has(cur, sp.idx) {
			continue
		}
		r := rules[sp.idx]
		ch := Change{
			At: at.UTC(), Kind: "start", Dimension: r.Dimension(), RuleID: r.ID, RuleName: ruleName(rules, sp.idx),
			Action: r.Action, Value: r.Value, Percent: r.Percent, Categories: slices.Clone(r.Categories),
		}
		if !sp.end.IsZero() {
			e := sp.end.UTC()
			ch.EndsAt = &e
		}
		return ch, true
	}
	for _, sp := range cur {
		if has(nxt, sp.idx) {
			continue
		}
		r := rules[sp.idx]
		return Change{
			At: at.UTC(), Kind: "end", Dimension: r.Dimension(), RuleID: r.ID, RuleName: ruleName(rules, sp.idx),
			Action: r.Action, Value: r.Value, Percent: r.Percent, Categories: slices.Clone(r.Categories),
		}, true
	}
	return Change{}, false
}
