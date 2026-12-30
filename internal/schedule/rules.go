// Package schedule runs time-of-day rules that pause or resume downloads,
// limit bandwidth and pause post-processing (GONZBD-90).
//
// Rules fire at a weekday and wall-clock time in one IANA time zone. The
// evaluation is a pure function of the rules, the zone and the clock, so a
// test can walk it across a daylight-saving transition. Scheduler applies
// the result and lets manual actions override it until the next boundary.
package schedule

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the container image may carry no zoneinfo database

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// Actions a rule can take.
const (
	ActionPause             = "pause"
	ActionResume            = "resume"
	ActionBandwidth         = "bandwidth"
	ActionPausePostProcess  = "pause_postprocessing"
	ActionResumePostProcess = "resume_postprocessing"
	// ActionDisableServer turns the servers of a rule off for its window and
	// puts each back as it was when the window ends (GONZBD-157).
	ActionDisableServer = "disable_server"
	// ActionRefreshPasswords fetches the password list sources once, at the
	// rule's time on its days (GONZBD-235). It is an event, not a state: it has
	// no window and holds nothing.
	ActionRefreshPasswords = "refresh_passwords"
	// ActionAltSpeed switches the alternative speeds on for the window of the rule and off at its
	// end (GONZBD-251): while they are on, the alternative limit of the global limit, of each
	// protocol group and of the BitTorrent upload replaces the normal one where it is set.
	ActionAltSpeed = "alt_speed"
	// ActionPauseSeeding stops uploading (seeding) for the window of the rule and lets it go on at
	// its end (GONZBD-322). Downloads are not affected.
	ActionPauseSeeding = "pause_seeding"
)

// Dimensions are the independent switches a rule drives. A manual change of
// one dimension never disturbs another.
const (
	DimDownloads      = "downloads"
	DimBandwidth      = "bandwidth"
	DimPostProcessing = "postprocessing"
	// DimServers is the switch of the disable_server rules. It is not one of the
	// dimensions the schedule grid shows: any number of servers can be held at once.
	DimServers = "servers"
	// DimAltSpeed is the switch of the alternative speeds (GONZBD-251). Like the limits of the
	// protocol groups (DimProtocolLimit) it is not one of the dimensions the schedule grid shows.
	DimAltSpeed = "altspeed"
	// DimSeeding is the switch of the pause_seeding rules (GONZBD-322); not a dimension of the grid.
	DimSeeding = "seeding"
	// DimTasks is where the one-shot actions (refresh_passwords) sit; they
	// hold no state, so it is not one of the dimensions the grid shows either.
	DimTasks = "tasks"
)

// dayNames are the weekdays in rule order, Monday first.
var dayNames = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// Rule is one schedule entry.
//
// A rule holds from Time on the listed days. With Until set it is a window:
// it holds from Time until Until, and a window whose Until is at or before
// Time runs overnight into the next day (the days name the day it starts).
// Without Until the rule is open-ended, the way rules were before windows
// existed: it holds until the next rule for the same dimension starts.
// Where rules for one dimension overlap, the one later in the list wins.
type Rule struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Days []string
	// Time is when the rule starts, HH:MM in the schedule's time zone. It is
	// "from" in JSON; "time" is accepted and written as well for clients that
	// predate windows.
	Time string
	// Until is when the window ends, HH:MM; "" makes the rule open-ended.
	Until  string
	Action string
	// Value is the bandwidth limit in bytes per second (0 = unlimited) for
	// the bandwidth action, and nil for every other action.
	Value *int64
	// Percent is the bandwidth limit as a share (1 to 100) of the measured line
	// speed, instead of Value. It does nothing until a line speed is measured.
	Percent *int
	// Target names the limit a bandwidth rule sets (GONZBD-251, GONZBD-306): usenet, direct, http, remote, debrid, torrent or
	// torrent_up. Empty is the global limit, as before; the rule then may also give a percent.
	Target string
	// Servers are the server IDs the disable_server action turns off.
	Servers []string
	// Categories scopes the rule to jobs of these categories (GONZBD-144): it
	// pauses or caps those jobs only and never changes the global pause, limit
	// or post-processing. The scheduler hands the rules in force to the engine
	// as Scopes; the effective week lists them apart from the global state.
	Categories []string
	// IgnoreForce lets a Force-priority job run through the rule's pause
	// (nil reads as true, which is how forced jobs always behaved).
	IgnoreForce *bool
	// Enabled is nil (on) unless the rule was switched off.
	Enabled *bool
}

// IsEnabled reports whether the rule takes part in the schedule.
func (r Rule) IsEnabled() bool { return r.Enabled == nil || *r.Enabled }

// ForcedIgnore reports whether Force-priority jobs ignore the rule.
func (r Rule) ForcedIgnore() bool { return r.IgnoreForce == nil || *r.IgnoreForce }

// Global reports whether the rule changes the global state: it is enabled and
// not scoped to categories.
func (r Rule) Global() bool {
	return r.IsEnabled() && len(r.Categories) == 0 && r.Action != ActionDisableServer
}

type ruleJSON struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Days        []string `json:"days"`
	From        string   `json:"from"`
	Time        string   `json:"time,omitempty"`
	Until       string   `json:"until"`
	Action      string   `json:"action"`
	Value       *int64   `json:"value,omitempty"`
	Percent     *int     `json:"percent,omitempty"`
	Target      string   `json:"target,omitempty"`
	Servers     []string `json:"servers"`
	Categories  []string `json:"categories"`
	IgnoreForce *bool    `json:"ignore_force"`
	Enabled     *bool    `json:"enabled"`
}

// MarshalJSON writes the API shape, always with enabled and ignore_force.
func (r Rule) MarshalJSON() ([]byte, error) {
	on, ig := r.IsEnabled(), r.ForcedIgnore()
	cats := r.Categories
	if cats == nil {
		cats = []string{}
	}
	servers := r.Servers
	if servers == nil {
		servers = []string{}
	}
	return json.Marshal(ruleJSON{
		ID: r.ID, Name: r.Name, Days: r.Days, From: r.Time, Time: r.Time, Until: r.Until,
		Action: r.Action, Value: r.Value, Percent: r.Percent, Target: r.Target, Servers: servers, Categories: cats, IgnoreForce: &ig, Enabled: &on,
	})
}

// UnmarshalJSON reads the API shape; "time" stands in for a missing "from".
func (r *Rule) UnmarshalJSON(b []byte) error {
	var j ruleJSON
	if err := json.Unmarshal(b, &j); err != nil {
		return err
	}
	if j.From == "" {
		j.From = j.Time
	}
	*r = Rule{
		ID: j.ID, Name: j.Name, Days: j.Days, Time: j.From, Until: j.Until, Action: j.Action,
		Value: j.Value, Percent: j.Percent, Target: j.Target, Servers: j.Servers, Categories: j.Categories, IgnoreForce: j.IgnoreForce, Enabled: j.Enabled,
	}
	return nil
}

// Dimension returns the switch the rule drives.
func (r Rule) Dimension() string {
	switch r.Action {
	case ActionPause, ActionResume:
		if r.Target != "" {
			return DimProtocolPause(r.Target)
		}
		return DimDownloads
	case ActionBandwidth:
		if r.Target != "" {
			return DimProtocolLimit(r.Target)
		}
		return DimBandwidth
	case ActionAltSpeed:
		return DimAltSpeed
	case ActionPauseSeeding:
		return DimSeeding
	case ActionDisableServer:
		return DimServers
	case ActionRefreshPasswords:
		return DimTasks
	default:
		return DimPostProcessing
	}
}

// DimProtocolLimit is the dimension of the limit a bandwidth rule with a target sets.
func DimProtocolLimit(target string) string { return "bandwidth." + target }

// DimProtocolPause is the dimension of the pause of one protocol (a job kind), which the pause and
// resume rules with a target drive (GONZBD-321). It is not one of the dimensions the grid shows.
func DimProtocolPause(target string) string { return "protocolpause." + target }

// ValidationError names the offending field ("rules[1].time").
type ValidationError struct {
	Field  string
	Detail string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Detail }

func bad(field, format string, a ...any) error {
	return &ValidationError{Field: field, Detail: fmt.Sprintf(format, a...)}
}

// ParseClock parses "HH:MM" into minutes after midnight.
func ParseClock(s string) (int, error) {
	h, m, ok := strings.Cut(s, ":")
	if !ok || len(h) != 2 || len(m) != 2 {
		return 0, errors.New(`use 24-hour HH:MM, for example "07:30"`)
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, errors.New(`use 24-hour HH:MM, for example "07:30"`)
	}
	return hh*60 + mm, nil
}

// LoadLocation resolves an IANA zone name; "" means UTC.
func LoadLocation(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	if name == "Local" {
		return nil, errors.New(`use an IANA zone name such as "Europe/Brussels"`)
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("unknown time zone %q: use an IANA name such as \"Europe/Brussels\"", name)
	}
	return loc, nil
}

// Normalize validates a rule and returns it with days lower-cased, ordered
// Monday to Sunday and without duplicates. field prefixes error fields.
func Normalize(r Rule, field string) (Rule, error) {
	if len(r.Days) == 0 {
		return r, bad(field+".days", "pick at least one day")
	}
	seen := map[string]bool{}
	for _, d := range r.Days {
		d = strings.ToLower(strings.TrimSpace(d))
		if !slices.Contains(dayNames, d) {
			return r, bad(field+".days", "%q is not a day; use mon, tue, wed, thu, fri, sat or sun", d)
		}
		seen[d] = true
	}
	r.Days = nil
	for _, d := range dayNames {
		if seen[d] {
			r.Days = append(r.Days, d)
		}
	}
	from, err := ParseClock(r.Time)
	if err != nil {
		return r, bad(field+".from", "%s", err.Error())
	}
	if r.Until != "" {
		until, err := ParseClock(r.Until)
		if err != nil {
			return r, bad(field+".until", "%s", err.Error())
		}
		if until == from {
			return r, bad(field+".until", "until must differ from from; leave it empty to hold until the next rule")
		}
	}
	r.Name = strings.TrimSpace(r.Name)
	if len([]rune(r.Name)) > maxNameLen {
		return r, bad(field+".name", "at most %d characters", maxNameLen)
	}
	if r.Categories, err = normalizeCategories(r.Categories, field+".categories"); err != nil {
		return r, err
	}
	if r.Action != ActionDisableServer {
		if len(r.Servers) > 0 {
			return r, bad(field+".servers", "only the disable_server action takes servers")
		}
		r.Servers = nil
	}
	if r.Target == settings.TargetGlobal {
		r.Target = ""
	}
	if r.Target != "" && r.Action != ActionBandwidth && r.Action != ActionPause && r.Action != ActionResume {
		return r, bad(field+".target", "only the bandwidth, pause and resume actions take a target")
	}
	switch r.Action {
	case ActionBandwidth:
		if r.Target != "" {
			if !settings.ValidTarget(r.Target) {
				return r, bad(field+".target", "use global, usenet, direct, torrent or torrent_up")
			}
			if r.Percent != nil {
				return r, bad(field+".percent", "a percent of the line speed is for the global limit; give the limit of a protocol in bytes per second")
			}
			if len(r.Categories) > 0 {
				return r, bad(field+".categories", "the limit of a protocol is not scoped to categories")
			}
		}
		switch {
		case r.Percent != nil && r.Value != nil && *r.Value > 0:
			return r, bad(field+".percent", "give the limit in bytes per second or as a percent of the line speed, not both")
		case r.Percent != nil:
			if *r.Percent < 1 || *r.Percent > 100 {
				return r, bad(field+".percent", "use 1 to 100 percent of the measured line speed")
			}
			r.Value = nil
		case r.Value == nil || *r.Value < 0:
			return r, bad(field+".value", "a bandwidth rule needs a limit in bytes per second (0 means unlimited) or a percent of the line speed")
		}
	case ActionPause, ActionResume, ActionPausePostProcess, ActionResumePostProcess:
		if r.Value != nil || r.Percent != nil {
			return r, bad(field+".value", "only the bandwidth action takes a value")
		}
		if r.Target != "" {
			if _, ok := job.ParseKind(r.Target); !ok {
				return r, bad(field+".target", "use global, nzb, http, remote, debrid or torrent")
			}
			if len(r.Categories) > 0 {
				return r, bad(field+".categories", "the pause of a protocol is not scoped to categories")
			}
		}
	case ActionAltSpeed:
		if r.Value != nil || r.Percent != nil {
			return r, bad(field+".value", "only the bandwidth action takes a value; set the alternative limits in Settings, Downloads")
		}
		if len(r.Categories) > 0 {
			return r, bad(field+".categories", "the alternative speeds are not scoped to categories")
		}
	case ActionPauseSeeding:
		if r.Value != nil || r.Percent != nil {
			return r, bad(field+".value", "only the bandwidth action takes a value")
		}
		if len(r.Categories) > 0 {
			return r, bad(field+".categories", "pausing seeding is not scoped to categories")
		}
		if r.Until == "" {
			return r, bad(field+".until", "a pause_seeding rule needs an end, so uploading can go on again")
		}
	case ActionDisableServer:
		if r.Value != nil || r.Percent != nil {
			return r, bad(field+".value", "only the bandwidth action takes a value")
		}
		if len(r.Categories) > 0 {
			return r, bad(field+".categories", "a disable_server rule holds for servers, not categories")
		}
		if r.Until == "" {
			return r, bad(field+".until", "a disable_server rule needs an end, so the server can be put back")
		}
		if r.Servers, err = normalizeServers(r.Servers, field+".servers"); err != nil {
			return r, err
		}
	case ActionRefreshPasswords:
		if r.Value != nil || r.Percent != nil {
			return r, bad(field+".value", "only the bandwidth action takes a value")
		}
		if len(r.Categories) > 0 {
			return r, bad(field+".categories", "refreshing the password lists is not scoped to categories")
		}
		if r.Until != "" {
			return r, bad(field+".until", "refreshing the password lists happens at one time, it has no end")
		}
	default:
		return r, bad(field+".action", "%q is not an action; use pause, resume, bandwidth, alt_speed, pause_seeding, pause_postprocessing, resume_postprocessing, disable_server or refresh_passwords", r.Action)
	}
	return r, nil
}

const (
	maxNameLen    = 60
	maxCategories = 20
)

// normalizeCategories trims names and drops empty ones and duplicates.
func normalizeCategories(in []string, field string) ([]string, error) {
	var out []string
	for _, c := range in {
		c = strings.TrimSpace(c)
		if c == "" || slices.Contains(out, c) {
			continue
		}
		if len([]rune(c)) > 64 {
			return nil, bad(field, "category names have at most 64 characters")
		}
		out = append(out, c)
	}
	if len(out) > maxCategories {
		return nil, bad(field, "at most %d categories", maxCategories)
	}
	return out, nil
}

// maxRuleServers bounds the servers one rule disables.
const maxRuleServers = 50

// normalizeServers trims IDs and drops empty ones and duplicates; a rule
// needs at least one.
func normalizeServers(in []string, field string) ([]string, error) {
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || slices.Contains(out, s) {
			continue
		}
		if len(s) > 64 {
			return nil, bad(field, "a server ID has at most 64 characters")
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, bad(field, "pick at least one server to disable")
	}
	if len(out) > maxRuleServers {
		return nil, bad(field, "at most %d servers", maxRuleServers)
	}
	return out, nil
}

// Firing is one rule reaching its time.
type Firing struct {
	At   time.Time
	Rule Rule
}

// wall is the wall-clock minute of t within its own zone.
func wall(t time.Time) int { return t.Hour()*60 + t.Minute() }

// instant resolves a wall-clock time on a date in loc to one instant, even
// on daylight-saving transition days. A time that does not exist (the spring
// gap) fires when the clocks jump, the first moment at or after it. A time
// that happens twice (the autumn overlap) fires at its first occurrence.
func instant(y int, mo time.Month, d, minutes int, loc *time.Location) time.Time {
	t := time.Date(y, mo, d, minutes/60, minutes%60, 0, 0, loc)
	onDate := func(x time.Time) bool { return x.Year() == y && x.Month() == mo && x.Day() == d }
	if onDate(t) && wall(t) == minutes {
		for _, back := range []time.Duration{time.Hour, 30 * time.Minute} {
			if e := t.Add(-back); onDate(e) && wall(e) == minutes {
				return e
			}
		}
		return t
	}
	// In a gap: walk forward from well before it to the first minute at or past the target.
	for x := t.Add(-3 * time.Hour); x.Before(t.Add(3 * time.Hour)); x = x.Add(time.Minute) {
		if onDate(x) && wall(x) >= minutes {
			return x
		}
	}
	return t
}

// Firings lists every firing with from < At <= to, oldest first.
func Firings(rules []Rule, loc *time.Location, from, to time.Time) []Firing {
	var out []Firing
	f, t := from.In(loc), to.In(loc)
	day := time.Date(f.Year(), f.Month(), f.Day(), 12, 0, 0, 0, loc).AddDate(0, 0, -1)
	last := time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, loc).AddDate(0, 0, 1)
	for ; !day.After(last); day = day.AddDate(0, 0, 1) {
		name := dayNames[(int(day.Weekday())+6)%7]
		for _, r := range rules {
			if !slices.Contains(r.Days, name) {
				continue
			}
			m, err := ParseClock(r.Time)
			if err != nil {
				continue
			}
			at := instant(day.Year(), day.Month(), day.Day(), m, loc)
			if at.After(from) && !at.After(to) {
				out = append(out, Firing{At: at, Rule: r})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Firing) int { return a.At.Compare(b.At) })
	return out
}

// Implied returns, per dimension, the last firing at or before now within
// the previous eight days: the state the schedule says is current.
func Implied(rules []Rule, loc *time.Location, now time.Time) map[string]Firing {
	out := map[string]Firing{}
	for _, f := range Firings(rules, loc, now.AddDate(0, 0, -8), now) {
		out[f.Rule.Dimension()] = f
	}
	return out
}

// Next returns the first firing after now.
func Next(rules []Rule, loc *time.Location, now time.Time) (Firing, bool) {
	fs := Firings(rules, loc, now, now.AddDate(0, 0, 8))
	if len(fs) == 0 {
		return Firing{}, false
	}
	return fs[0], true
}
