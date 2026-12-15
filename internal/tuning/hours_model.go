package tuning

import (
	"fmt"
	"slices"
	"time"
)

// Provider hours (GONZBD-243): what a server does at each weekday and hour,
// learned from the per-server hourly statistics.
//
// The model looks at the last HourWindow of hourly rows. A row is a UTC hour;
// it is placed in the weekday and hour of the schedule's time zone, so a
// daylight-saving change moves it with the clock on the wall. One occurrence of
// a weekday and hour (say Monday 20:00 on one date) is an observation, and it
// counts only when the server answered at least HourMinRequests articles in it.
//
// A cell (weekday and hour) is marked worse when it has at least
// HourMinObservations observations and, over them together and in at least
// HourMinObservations of them one by one, either
//
//   - slow: the speed while the server was moving bytes was at most
//     HourSlowRatio of the server's typical speed, or
//   - failing: the share of articles that failed (an error other than "not
//     found") was at least HourFailGap points above, and at least
//     HourFailFactor times, the server's typical share.
//
// The typical speed and share are the medians over the server's cells that have
// at least HourMinObservations observations; they need HourMinCells such cells
// and HourMinHistory of history, otherwise the model says there is not enough
// data and marks nothing.
const (
	HourWindow          = 28 * 24 * time.Hour
	HourMinHistory      = 21 * 24 * time.Hour
	HourMinObservations = 3
	HourMinRequests     = 50
	HourMinActive       = 10 * time.Second
	HourMinCells        = 6
	HourSlowRatio       = 0.5
	HourFailGap         = 0.05
	HourFailFactor      = 2.0
)

// HourRow is what one server delivered in one UTC hour.
type HourRow struct {
	Start    time.Time
	ServerID string
	Bytes    int64
	// Active is the time the server was moving bytes.
	Active              time.Duration
	OK, Missing, Failed int64
}

// Cell kinds.
const (
	CellSlow    = "slow"
	CellFailing = "failing"
	CellBoth    = "slow_failing"
)

// HourFigures are the numbers behind a cell.
type HourFigures struct {
	Weekday      int     `json:"weekday"` // 0 Monday .. 6 Sunday
	Hour         int     `json:"hour"`
	Observations int     `json:"observations"`
	Requests     int64   `json:"requests"`
	SpeedBps     float64 `json:"speed_bps"` // 0 when too little was transferred to say
	FailRate     float64 `json:"fail_rate"`
	// TypicalSpeedBps and TypicalFailRate are what the server does in its other
	// hours (the medians), the yardstick of the cell.
	TypicalSpeedBps float64 `json:"typical_speed_bps"`
	TypicalFailRate float64 `json:"typical_fail_rate"`
	// SlowObs and FailObs are the observations that were worse one by one.
	SlowObs int `json:"slow_observations"`
	FailObs int `json:"fail_observations"`
}

// HourCell is one weekday and hour of a server.
type HourCell struct {
	HourFigures
	Bad  bool   `json:"bad"`
	Kind string `json:"kind,omitempty"`
	// Reason is the sentence behind a marked cell, with the numbers.
	Reason string `json:"reason,omitempty"`
}

// HourModel is what is learned about one server.
type HourModel struct {
	// Enough is set when there is data enough to judge; Why says what is
	// missing otherwise.
	Enough bool   `json:"enough_data"`
	Why    string `json:"not_enough_reason,omitempty"`
	// DataDays is how far back the server's first hour in the window lies.
	DataDays float64 `json:"data_days"`
	// Hours is the number of observed hours (observations over all cells).
	Observations    int     `json:"observations"`
	TypicalSpeedBps float64 `json:"typical_speed_bps"`
	TypicalFailRate float64 `json:"typical_fail_rate"`
	// Cells are the cells that have at least one observation, Monday 00:00 first.
	Cells []HourCell `json:"cells"`
}

// Cell returns the cell at weekday (0 Monday) and hour, if it has data.
func (m HourModel) Cell(weekday, hour int) (HourCell, bool) {
	for _, c := range m.Cells {
		if c.Weekday == weekday && c.Hour == hour {
			return c, true
		}
	}
	return HourCell{}, false
}

// Weekday0 is the weekday of t with Monday as 0, the order of the schedule.
func Weekday0(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }

type obsKey struct {
	date string
	hour int
}

type obs struct {
	bytes               int64
	active              time.Duration
	ok, missing, failed int64
}

func (o obs) requests() int64 { return o.ok + o.missing + o.failed }

func (o obs) speed() (float64, bool) {
	if o.active < HourMinActive || o.bytes <= 0 {
		return 0, false
	}
	return float64(o.bytes) / o.active.Seconds(), true
}

func (o obs) failRate() float64 {
	if n := o.requests(); n > 0 {
		return float64(o.failed) / float64(n)
	}
	return 0
}

// BuildHourModel learns one server's hours from its rows, as of now, in loc.
// Rows older than HourWindow are ignored.
func BuildHourModel(rows []HourRow, now time.Time, loc *time.Location) HourModel {
	if loc == nil {
		loc = time.UTC
	}
	from := now.Add(-HourWindow)
	by := map[obsKey]*obs{}
	var first time.Time
	for _, r := range rows {
		if r.Start.Before(from) || r.Start.After(now) {
			continue
		}
		if first.IsZero() || r.Start.Before(first) {
			first = r.Start
		}
		l := r.Start.In(loc)
		k := obsKey{l.Format(time.DateOnly), l.Hour()}
		o := by[k]
		if o == nil {
			o = &obs{}
			by[k] = o
		}
		o.bytes += r.Bytes
		o.active += r.Active
		o.ok += r.OK
		o.missing += r.Missing
		o.failed += r.Failed
	}
	type cellAcc struct {
		wd, hour int
		obs      []obs
	}
	cells := map[[2]int]*cellAcc{}
	for k, o := range by {
		if o.requests() < HourMinRequests {
			continue
		}
		d, err := time.ParseInLocation(time.DateOnly, k.date, loc)
		if err != nil {
			continue
		}
		key := [2]int{Weekday0(d), k.hour}
		c := cells[key]
		if c == nil {
			c = &cellAcc{wd: key[0], hour: key[1]}
			cells[key] = c
		}
		c.obs = append(c.obs, *o)
	}
	m := HourModel{Cells: []HourCell{}}
	if !first.IsZero() {
		m.DataDays = now.Sub(first).Hours() / 24
	}
	var accs []*cellAcc
	for _, c := range cells {
		accs = append(accs, c)
		m.Observations += len(c.obs)
	}
	slices.SortFunc(accs, func(a, b *cellAcc) int { return (a.wd*24 + a.hour) - (b.wd*24 + b.hour) })

	// A cell's totals.
	type cellTot struct {
		acc  *cellAcc
		tot  obs
		spd  float64
		spOK bool
	}
	var tots []cellTot
	var speeds, fails []float64
	for _, c := range accs {
		var t obs
		for _, o := range c.obs {
			t.bytes += o.bytes
			t.active += o.active
			t.ok += o.ok
			t.missing += o.missing
			t.failed += o.failed
		}
		ct := cellTot{acc: c, tot: t}
		ct.spd, ct.spOK = t.speed()
		tots = append(tots, ct)
		if len(c.obs) >= HourMinObservations {
			if ct.spOK {
				speeds = append(speeds, ct.spd)
			}
			fails = append(fails, t.failRate())
		}
	}
	m.TypicalSpeedBps, m.TypicalFailRate = median(speeds), median(fails)
	switch {
	case first.IsZero():
		m.Why = "nothing has been downloaded from this server in the last 4 weeks"
	case now.Sub(first) < HourMinHistory:
		m.Why = fmt.Sprintf("only %.0f days of history so far; %d days are needed", now.Sub(first).Hours()/24, int(HourMinHistory.Hours()/24))
	case len(fails) < HourMinCells:
		m.Why = fmt.Sprintf("only %d weekday and hour combinations have %d or more observations; %d are needed", len(fails), HourMinObservations, HourMinCells)
	case len(speeds) < HourMinCells:
		m.Why = fmt.Sprintf("only %d weekday and hour combinations have enough transfer time to tell a speed; %d are needed", len(speeds), HourMinCells)
	default:
		m.Enough = true
	}
	for _, ct := range tots {
		c := ct.acc
		f := HourFigures{
			Weekday: c.wd, Hour: c.hour, Observations: len(c.obs), Requests: ct.tot.requests(),
			FailRate: ct.tot.failRate(), TypicalSpeedBps: m.TypicalSpeedBps, TypicalFailRate: m.TypicalFailRate,
		}
		if ct.spOK {
			f.SpeedBps = ct.spd
		}
		for _, o := range c.obs {
			if sp, ok := o.speed(); ok && m.TypicalSpeedBps > 0 && sp <= HourSlowRatio*m.TypicalSpeedBps {
				f.SlowObs++
			}
			if worseFail(o.failRate(), m.TypicalFailRate) {
				f.FailObs++
			}
		}
		cell := HourCell{HourFigures: f}
		if m.Enough && f.Observations >= HourMinObservations {
			slow := ct.spOK && m.TypicalSpeedBps > 0 && f.SpeedBps <= HourSlowRatio*m.TypicalSpeedBps && f.SlowObs >= HourMinObservations
			fail := worseFail(f.FailRate, m.TypicalFailRate) && f.FailObs >= HourMinObservations
			switch {
			case slow && fail:
				cell.Bad, cell.Kind = true, CellBoth
			case slow:
				cell.Bad, cell.Kind = true, CellSlow
			case fail:
				cell.Bad, cell.Kind = true, CellFailing
			}
			if cell.Bad {
				cell.Reason = hourReason(cell)
			}
		}
		m.Cells = append(m.Cells, cell)
	}
	return m
}

// worseFail reports whether a failure share is clearly above the typical one.
func worseFail(rate, typical float64) bool {
	return rate >= typical+HourFailGap && rate >= HourFailFactor*typical
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := slices.Clone(v)
	slices.Sort(s)
	if n := len(s); n%2 == 1 {
		return s[n/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

var weekdayNames = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

// WeekdayName is the English name of weekday 0..6 (Monday first).
func WeekdayName(wd int) string {
	if wd < 0 || wd > 6 {
		return ""
	}
	return weekdayNames[wd]
}

func hourReason(c HourCell) string {
	when := fmt.Sprintf("%ss at %02d:00", WeekdayName(c.Weekday), c.Hour)
	switch c.Kind {
	case CellSlow:
		return fmt.Sprintf("Slow on %s: %s against a typical %s, in %d of %d observed weeks", when, rate(c.SpeedBps), rate(c.TypicalSpeedBps), c.SlowObs, c.Observations)
	case CellFailing:
		return fmt.Sprintf("Failing on %s: %.1f%% of articles failed against a typical %.1f%%, in %d of %d observed weeks", when, c.FailRate*100, c.TypicalFailRate*100, c.FailObs, c.Observations)
	default:
		return fmt.Sprintf("Slow and failing on %s: %s against a typical %s, and %.1f%% of articles failed against a typical %.1f%%, over %d observed weeks", when, rate(c.SpeedBps), rate(c.TypicalSpeedBps), c.FailRate*100, c.TypicalFailRate*100, c.Observations)
	}
}
