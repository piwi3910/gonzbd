// Package schedule runs time-of-day rules that pause or resume downloads,
// limit bandwidth and pause post-processing (GONZBD-90).
//
// Rules fire at a weekday and wall-clock time in one IANA time zone. The
// evaluation is a pure function of the rules, the zone and the clock, so a
// test can walk it across a daylight-saving transition. Scheduler applies
// the result and lets manual actions override it until the next boundary.
package schedule

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the container image may carry no zoneinfo database
)

// Actions a rule can take.
const (
	ActionPause             = "pause"
	ActionResume            = "resume"
	ActionBandwidth         = "bandwidth"
	ActionPausePostProcess  = "pause_postprocessing"
	ActionResumePostProcess = "resume_postprocessing"
)

// Dimensions are the independent switches a rule drives. A manual change of
// one dimension never disturbs another.
const (
	DimDownloads      = "downloads"
	DimBandwidth      = "bandwidth"
	DimPostProcessing = "postprocessing"
)

// dayNames are the weekdays in rule order, Monday first.
var dayNames = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// Rule is one schedule entry.
type Rule struct {
	ID     string   `json:"id"`
	Days   []string `json:"days"`
	Time   string   `json:"time"` // HH:MM in the schedule's time zone
	Action string   `json:"action"`
	// Value is the bandwidth limit in bytes per second (0 = unlimited) for
	// the bandwidth action, and nil for every other action.
	Value *int64 `json:"value,omitempty"`
}

// Dimension returns the switch the rule drives.
func (r Rule) Dimension() string {
	switch r.Action {
	case ActionPause, ActionResume:
		return DimDownloads
	case ActionBandwidth:
		return DimBandwidth
	default:
		return DimPostProcessing
	}
}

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
	if _, err := ParseClock(r.Time); err != nil {
		return r, bad(field+".time", "%s", err.Error())
	}
	switch r.Action {
	case ActionBandwidth:
		if r.Value == nil || *r.Value < 0 {
			return r, bad(field+".value", "a bandwidth rule needs a limit in bytes per second (0 means unlimited)")
		}
	case ActionPause, ActionResume, ActionPausePostProcess, ActionResumePostProcess:
		if r.Value != nil {
			return r, bad(field+".value", "only the bandwidth action takes a value")
		}
	default:
		return r, bad(field+".action", "%q is not an action; use pause, resume, bandwidth, pause_postprocessing or resume_postprocessing", r.Action)
	}
	return r, nil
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
