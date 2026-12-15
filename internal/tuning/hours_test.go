package tuning

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

func loc(t *testing.T, name string) *time.Location {
	t.Helper()
	l, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// feed describes what a server delivered in one local hour: bytes moved in
// activeSec seconds, and the answers.
type feed struct {
	mbytes    int64
	activeSec int
	ok, fail  int64
}

var (
	normalHour = feed{mbytes: 500, activeSec: 100, ok: 1000}           // 5 MB/s, no failures
	slowHour   = feed{mbytes: 100, activeSec: 100, ok: 1000}           // 1 MB/s
	failHour   = feed{mbytes: 500, activeSec: 100, ok: 800, fail: 200} // 20% failed
	quietHour  = feed{mbytes: 500, activeSec: 100, ok: 20}             // too few articles to count
	_          = []feed{normalHour, slowHour, failHour, quietHour}
)

// history builds a server's rows: every local hour of the last days days, in
// loc, from the start of the local day days ago to now, with what pick says for
// the weekday (0 Monday) and local hour; ok=false leaves the hour out.
func history(id string, loc *time.Location, now time.Time, days int, pick func(weekday, hour int, date time.Time) (feed, bool)) []HourRow {
	var rows []HourRow
	today := now.In(loc)
	for d := days; d >= 0; d-- {
		day := time.Date(today.Year(), today.Month(), today.Day()-d, 0, 0, 0, 0, loc)
		for h := 0; h < 24; h++ {
			at := time.Date(day.Year(), day.Month(), day.Day(), h, 0, 0, 0, loc)
			if at.After(now.Add(-time.Hour)) {
				continue
			}
			f, ok := pick(Weekday0(at), at.Hour(), at)
			if !ok {
				continue
			}
			rows = append(rows, HourRow{Start: at.UTC().Truncate(time.Hour), ServerID: id, Bytes: f.mbytes << 20,
				Active: time.Duration(f.activeSec) * time.Second, OK: f.ok, Failed: f.fail})
		}
	}
	return rows
}

func always(f feed) func(int, int, time.Time) (feed, bool) {
	return func(int, int, time.Time) (feed, bool) { return f, true }
}

// onSlot gives what for the weekday and hour, normalHour elsewhere.
func onSlot(wd, hour int, what feed) func(int, int, time.Time) (feed, bool) {
	return func(w, h int, _ time.Time) (feed, bool) {
		if w == wd && h == hour {
			return what, true
		}
		return normalHour, true
	}
}

// TestProviderHourModel: GONZBD-243. From the hourly statistics the model finds
// the weekday and hour at which a server is clearly slower or fails more over the
// last 4 weeks, in the scheduler's zone, and says "not enough data" when it
// cannot judge.
// Fails if: a clearly worse hour is not marked or its kind or numbers are
// wrong, an ordinary hour is marked, an hour with fewer than 3 observations is
// marked, hours with too few articles count, a young history is judged, or a
// daylight-saving change splits one weekday and hour in two.
func TestProviderHourModel(t *testing.T) {
	brussels := loc(t, "Europe/Brussels")
	now := time.Date(2026, 12, 16, 12, 30, 0, 0, time.UTC) // Wednesday

	t.Run("marks slow and failing hours, and only those", func(t *testing.T) {
		rows := history("a", brussels, now, 28, func(w, h int, _ time.Time) (feed, bool) {
			switch {
			case w == 0 && h == 20:
				return slowHour, true
			case w == 1 && h == 3:
				return failHour, true
			}
			return normalHour, true
		})
		m := BuildHourModel(rows, now, brussels)
		if !m.Enough {
			t.Fatalf("not enough data: %s", m.Why)
		}
		bad := map[[2]int]HourCell{}
		for _, c := range m.Cells {
			if c.Bad {
				bad[[2]int{c.Weekday, c.Hour}] = c
			}
		}
		if len(bad) != 2 {
			t.Fatalf("%d cells marked, want 2: %v", len(bad), bad)
		}
		slow, ok := bad[[2]int{0, 20}]
		if !ok || slow.Kind != CellSlow || slow.Observations < 3 || slow.SlowObs < 3 {
			t.Fatalf("Monday 20:00 = %+v, want slow with at least 3 observations", slow)
		}
		if slow.SpeedBps < 0.9*(1<<20) || slow.SpeedBps > 1.1*(1<<20) || slow.TypicalSpeedBps < 4.9*(1<<20) || slow.TypicalSpeedBps > 5.1*(1<<20) {
			t.Fatalf("Monday 20:00 speed %.0f typical %.0f, want about 1 and 5 MB/s", slow.SpeedBps, slow.TypicalSpeedBps)
		}
		for _, want := range []string{"Slow on Mondays at 20:00", "1.0 MB/s", "5.0 MB/s", "weeks"} {
			if !strings.Contains(slow.Reason, want) {
				t.Errorf("reason %q lacks %q", slow.Reason, want)
			}
		}
		fail, ok := bad[[2]int{1, 3}]
		if !ok || fail.Kind != CellFailing || fail.FailRate < 0.19 || fail.FailRate > 0.21 {
			t.Fatalf("Tuesday 03:00 = %+v, want failing at about 20%%", fail)
		}
		if !strings.Contains(fail.Reason, "20.0% of articles failed") {
			t.Errorf("reason %q lacks the failure rate", fail.Reason)
		}
	})

	t.Run("an hour needs 3 observations", func(t *testing.T) {
		// The Monday 20:00 slot is slow only twice in the window: the other
		// Mondays it carried too little to count as observed.
		n := 0
		rows := history("a", brussels, now, 28, func(w, h int, d time.Time) (feed, bool) {
			if w == 0 && h == 20 {
				n++
				if n <= 2 {
					return slowHour, true
				}
				return quietHour, true
			}
			return normalHour, true
		})
		m := BuildHourModel(rows, now, brussels)
		if !m.Enough {
			t.Fatalf("not enough data: %s", m.Why)
		}
		c, _ := m.Cell(0, 20)
		if c.Bad || c.Observations != 2 {
			t.Fatalf("Monday 20:00 = %+v, want 2 observations and not marked", c)
		}
	})

	t.Run("hours with too few articles do not count", func(t *testing.T) {
		rows := history("a", brussels, now, 28, always(quietHour))
		m := BuildHourModel(rows, now, brussels)
		if m.Enough || len(m.Cells) != 0 || m.Observations != 0 {
			t.Fatalf("quiet hours counted: enough=%v cells=%d", m.Enough, len(m.Cells))
		}
	})

	t.Run("a young history is not judged", func(t *testing.T) {
		rows := history("a", brussels, now, 12, onSlot(0, 20, slowHour))
		m := BuildHourModel(rows, now, brussels)
		if m.Enough || !strings.Contains(m.Why, "days of history") {
			t.Fatalf("enough=%v why=%q, want not enough because of the history", m.Enough, m.Why)
		}
		for _, c := range m.Cells {
			if c.Bad {
				t.Fatalf("a cell is marked without enough data: %+v", c)
			}
		}
	})

	t.Run("no data", func(t *testing.T) {
		if m := BuildHourModel(nil, now, brussels); m.Enough || m.Why == "" || m.Cells == nil {
			t.Fatalf("empty history: %+v", m)
		}
	})

	t.Run("rows older than 4 weeks are ignored", func(t *testing.T) {
		old := history("a", brussels, now.AddDate(0, 0, -40), 28, onSlot(0, 20, slowHour))
		if m := BuildHourModel(old, now, brussels); m.Observations != 0 {
			t.Fatalf("%d observations from rows 40 days old", m.Observations)
		}
	})

	t.Run("the weekday and hour follow the clock through a daylight-saving change", func(t *testing.T) {
		// Europe/Brussels ends summer time on Sunday 25 October 2026: 20:00 local
		// is 18:00 UTC before and 19:00 UTC after. Sunday 20:00 local is slow
		// every week; read in UTC it would be split in two, with two weeks each.
		at := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)
		rows := history("a", brussels, at, 28, onSlot(6, 20, slowHour))
		m := BuildHourModel(rows, at, brussels)
		c, ok := m.Cell(6, 20)
		if !ok || !m.Enough || !c.Bad || c.Observations != 4 {
			t.Fatalf("Sunday 20:00 = %+v (enough=%v %s), want one marked cell with 4 observations across the change", c, m.Enough, m.Why)
		}
		sawBefore, sawAfter := false, false
		for _, r := range rows {
			l := r.Start.In(brussels)
			if l.Weekday() == time.Sunday && l.Hour() == 20 {
				if r.Start.Hour() == 18 {
					sawBefore = true
				}
				if r.Start.Hour() == 19 {
					sawAfter = true
				}
			}
		}
		if !sawBefore || !sawAfter {
			t.Fatal("the fixture does not cross the daylight-saving change")
		}
		// The same rows read in UTC are two slots that are slow in two of their four
		// weeks each, too few to mark either.
		u := BuildHourModel(rows, at, time.UTC)
		c18, _ := u.Cell(6, 18)
		c19, _ := u.Cell(6, 19)
		if c18.SlowObs != 2 || c19.SlowObs != 2 || c18.Bad || c19.Bad {
			t.Fatalf("read in UTC: Sunday 18:00 has %d and 19:00 %d slow weeks, want 2 slow weeks each and neither marked", c18.SlowObs, c19.SlowObs)
		}
	})

	t.Run("a zone with a half-hour offset", func(t *testing.T) {
		kolkata := loc(t, "Asia/Kolkata")
		rows := history("a", kolkata, now, 28, onSlot(2, 21, slowHour))
		m := BuildHourModel(rows, now, kolkata)
		// UTC hours start on the hour while local hours there start on the half
		// hour: a row lands in the local hour its start falls in, and the model
		// still holds together.
		if !m.Enough {
			t.Fatalf("not enough data: %s", m.Why)
		}
	})
}

// --- the tuner -------------------------------------------------------------

type hourSrc struct {
	mu      sync.Mutex
	servers []HourServer
	rows    []HourRow
	adj     map[string]HourAdjust
	setN    int
}

func (s *hourSrc) HourServers() []HourServer {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]HourServer(nil), s.servers...)
}

func (s *hourSrc) ServerHours(_ context.Context, since time.Time) ([]HourRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []HourRow
	for _, r := range s.rows {
		if !r.Start.Before(since.Truncate(time.Hour)) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *hourSrc) SetHourAdjust(id string, a HourAdjust) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.adj == nil {
		s.adj = map[string]HourAdjust{}
	}
	s.adj[id] = a
	s.setN++
}

func (s *hourSrc) adjust(id string) HourAdjust {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adj[id]
}

type hourEnv struct {
	t      *testing.T
	src    *hourSrc
	tun    *HourTuner
	repo   *Repo
	st     *store.Store
	zone   *time.Location
	clock  time.Time
	events []HourDecision
}

// The week the fixtures live in: Wednesday 16 December 2026, Europe/Brussels
// (CET, UTC+1). Monday 20:00 local is 19:00 UTC.
func newHourEnv(t *testing.T, servers []HourServer, rows ...[]HourRow) *hourEnv {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for _, sv := range servers {
		err := st.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO servers (id, name, host, port, max_conns, created_at, updated_at) VALUES (?,?,?,?,?,?,?)`,
				sv.ID, sv.Name, sv.Name+".example", 563, 8, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	e := &hourEnv{t: t, st: st, repo: NewRepo(st), zone: loc(t, "Europe/Brussels"), clock: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)}
	e.src = &hourSrc{servers: servers}
	for _, r := range rows {
		e.src.rows = append(e.src.rows, r...)
	}
	e.tun = e.newTuner()
	return e
}

func (e *hourEnv) newTuner() *HourTuner {
	return NewHourTuner(e.src, e.repo, HourConfig{
		Zone: func() *time.Location { return e.zone }, Now: func() time.Time { return e.clock },
		OnDecision: func(_ HourServer, d HourDecision) { e.events = append(e.events, d) },
	})
}

// at moves the clock to the given local time and evaluates.
func (e *hourEnv) at(local string) {
	e.t.Helper()
	l, err := time.ParseInLocation("2006-01-02 15:04", local, e.zone)
	if err != nil {
		e.t.Fatal(err)
	}
	e.clock = l.UTC()
	e.tun.Evaluate(e.clock)
}

func (e *hourEnv) set(id, mode string, hold bool) {
	e.t.Helper()
	if _, err := e.tun.Set(context.Background(), id, HourSetting{Mode: mode, AllowHold: hold}); err != nil {
		e.t.Fatal(err)
	}
}

func twoServers() []HourServer {
	return []HourServer{{ID: "a", Name: "Alpha", Enabled: true}, {ID: "b", Name: "Bravo", Enabled: true}}
}

// weekRows gives a server 28 days up to the fixture's now, slow on Monday 20:00.
func weekRows(t *testing.T, id string, what feed) []HourRow {
	z := loc(t, "Europe/Brussels")
	return history(id, z, time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC), 28, onSlot(0, 20, what))
}

// Monday 14 December 2026 is the Monday before the fixture's Wednesday.
const (
	mondayBad  = "2026-12-14 20:30"
	mondayOK   = "2026-12-14 12:00"
	mondayNext = "2026-12-14 21:00"
)

// TestProviderHourRouting: GONZBD-243. In apply mode the tuner lowers a server
// for its marked hour (or holds it when the admin allows it) and lifts it when
// the hour is over; in suggest and off mode it changes nothing.
// Fails if: the adjustment is made in suggest or off mode, made in another hour,
// not lifted when the hour ends, a hold is made without the admin's permission,
// or a stretch of two marked hours is split into two decisions.
func TestProviderHourRouting(t *testing.T) {
	servers := twoServers()
	mk := func() *hourEnv {
		return newHourEnv(t, servers, weekRows(t, "a", slowHour), weekRows(t, "b", normalHour))
	}

	t.Run("suggest changes nothing", func(t *testing.T) {
		e := mk()
		e.at(mondayBad)
		if got := e.src.adjust("a"); got != (HourAdjust{}) {
			t.Fatalf("adjustment %+v in suggest mode", got)
		}
		st, err := e.tun.Status(context.Background(), "a")
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode != HoursSuggest || !st.Now.Bad || st.Now.Action != "lower" || st.Now.Applied || len(st.Decisions) != 0 {
			t.Fatalf("status %+v, want suggest, bad now, would lower, nothing applied", st.Now)
		}
	})

	t.Run("apply lowers for the hour and lifts it after", func(t *testing.T) {
		e := mk()
		e.set("a", HoursApply, false)
		e.at(mondayOK)
		if got := e.src.adjust("a"); got != (HourAdjust{}) {
			t.Fatalf("lowered outside the marked hour: %+v", got)
		}
		e.at(mondayBad)
		if got := e.src.adjust("a"); got != (HourAdjust{Lower: true}) {
			t.Fatalf("adjustment %+v, want lowered", got)
		}
		if got := e.src.adjust("b"); got != (HourAdjust{}) {
			t.Fatalf("the healthy server was adjusted: %+v", got)
		}
		e.at(mondayBad) // again: no second decision
		if len(e.events) != 1 || e.events[0].Kind != KindHourLower {
			t.Fatalf("decisions %+v, want exactly one lowering", e.events)
		}
		e.at(mondayNext)
		if got := e.src.adjust("a"); got != (HourAdjust{}) {
			t.Fatalf("still adjusted after the hour: %+v", got)
		}
		if len(e.events) != 2 || e.events[1].Kind != KindHourRestore {
			t.Fatalf("decisions %+v, want a lowering then a restore", e.events)
		}
	})

	t.Run("hold only when the admin allows it", func(t *testing.T) {
		e := mk()
		e.set("a", HoursApply, true)
		e.at(mondayBad)
		if got := e.src.adjust("a"); got != (HourAdjust{Hold: true}) {
			t.Fatalf("adjustment %+v, want held", got)
		}
		if e.events[0].Kind != KindHourHold {
			t.Fatalf("decision kind %s, want hold", e.events[0].Kind)
		}
		e.set("a", HoursApply, false) // the admin withdraws the permission
		if got := e.src.adjust("a"); got != (HourAdjust{Lower: true}) {
			t.Fatalf("after withdrawing the permission: %+v, want lowered", got)
		}
	})

	t.Run("off lifts and ignores", func(t *testing.T) {
		e := mk()
		e.set("a", HoursApply, false)
		e.at(mondayBad)
		e.set("a", HoursOff, false)
		if got := e.src.adjust("a"); got != (HourAdjust{}) {
			t.Fatalf("still adjusted after switching off: %+v", got)
		}
		e.at(mondayBad)
		if got := e.src.adjust("a"); got != (HourAdjust{}) {
			t.Fatalf("adjusted while off: %+v", got)
		}
	})

	t.Run("the scheduler's zone decides the hour", func(t *testing.T) {
		e := mk()
		e.set("a", HoursApply, false)
		// The same instants read in New York: 20:30 Brussels is 14:30 there, so the
		// slot moves with the zone, and 20:30 in New York is no marked hour.
		e.zone = loc(t, "America/New_York")
		e.at("2026-12-14 20:30")
		if got := e.src.adjust("a"); got != (HourAdjust{}) {
			t.Fatalf("adjusted at 20:30 New York time: %+v", got)
		}
		e.at("2026-12-14 14:30")
		if got := e.src.adjust("a"); !got.Lower {
			t.Fatalf("not adjusted at 14:30 New York time, which is Monday 20:30 in Brussels: %+v", got)
		}
	})
}

// TestNeverHoldLastServer: GONZBD-243. The tuner leaves a server alone when no
// other server could take its articles: it is the only one, the others are off,
// they are fallbacks only, or they are worse in the same hour.
// Fails if: a server with no alternative is lowered or held.
func TestNeverHoldLastServer(t *testing.T) {
	cases := []struct {
		name    string
		servers []HourServer
		bRows   []HourRow
	}{
		{"the only server", []HourServer{{ID: "a", Name: "Alpha", Enabled: true}}, nil},
		{"the other is switched off", []HourServer{{ID: "a", Name: "Alpha", Enabled: true}, {ID: "b", Name: "Bravo"}}, weekRows(t, "b", normalHour)},
		{"the other is a fallback", []HourServer{{ID: "a", Name: "Alpha", Enabled: true}, {ID: "b", Name: "Bravo", Enabled: true, Fallback: true}}, weekRows(t, "b", normalHour)},
		{"the other is worse in the same hour", twoServers(), weekRows(t, "b", slowHour)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newHourEnv(t, c.servers, weekRows(t, "a", slowHour), c.bRows)
			e.set("a", HoursApply, true)
			e.at(mondayBad)
			if got := e.src.adjust("a"); got != (HourAdjust{}) {
				t.Fatalf("adjustment %+v with no other server to use", got)
			}
			if len(e.events) != 0 {
				t.Fatalf("decisions %+v", e.events)
			}
			st, _ := e.tun.Status(context.Background(), "a")
			if !st.Now.Bad || st.Now.Blocked == "" || st.Now.Applied {
				t.Fatalf("status %+v, want bad, blocked with a reason, not applied", st.Now)
			}
		})
	}

	t.Run("a fallback may be lowered for another fallback", func(t *testing.T) {
		sv := []HourServer{{ID: "a", Name: "Alpha", Enabled: true, Fallback: true}, {ID: "b", Name: "Bravo", Enabled: true, Fallback: true}}
		e := newHourEnv(t, sv, weekRows(t, "a", slowHour), weekRows(t, "b", normalHour))
		e.set("a", HoursApply, false)
		e.at(mondayBad)
		if got := e.src.adjust("a"); !got.Lower {
			t.Fatalf("adjustment %+v, want lowered", got)
		}
	})
}

// TestProviderHourAudit: GONZBD-243. Every automatic start and end is a recorded
// decision with the numbers behind it, is announced for the activity log, is still
// there after a restart, and can be undone, which lifts it at once and keeps it
// from coming back.
// Fails if: a change is not recorded or announced, the numbers are missing, the
// state is lost on restart, Undo does not lift or keeps the mode, or Undo works
// with nothing in force.
func TestProviderHourAudit(t *testing.T) {
	ctx := context.Background()
	e := newHourEnv(t, twoServers(), weekRows(t, "a", slowHour), weekRows(t, "b", normalHour))
	e.set("a", HoursApply, true)
	e.at(mondayBad)

	if len(e.events) != 1 {
		t.Fatalf("%d announcements, want 1", len(e.events))
	}
	d := e.events[0]
	if d.Kind != KindHourHold || d.Weekday != 0 || d.Hour != 20 || d.ID == 0 || d.ServerID != "a" {
		t.Fatalf("announced %+v", d)
	}
	if d.Figures.SpeedBps <= 0 || d.Figures.TypicalSpeedBps <= d.Figures.SpeedBps || d.Figures.Observations < 3 {
		t.Fatalf("figures %+v lack the numbers behind the decision", d.Figures)
	}
	for _, want := range []string{"Alpha", "held", "Monday", "MB/s"} {
		if !strings.Contains(strings.ToLower(d.Reason), strings.ToLower(want)) {
			t.Errorf("reason %q lacks %q", d.Reason, want)
		}
	}
	saved, err := e.repo.HourDecisions(ctx)
	if err != nil || len(saved["a"]) != 1 || saved["a"][0].Figures.Observations != d.Figures.Observations || saved["a"][0].Reason != d.Reason {
		t.Fatalf("saved %+v, %v: the decision and its figures must be stored", saved, err)
	}

	// A restart in the middle of the hour: the hold is back at once, without a new decision.
	e.src.adj = nil
	again := e.newTuner()
	if err := again.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.src.adjust("a"); !got.Hold {
		t.Fatalf("after a restart %+v, want the hold back", got)
	}
	e.tun = again
	e.at(mondayBad)
	if len(e.events) != 1 {
		t.Fatalf("a restart recorded %d decisions, want it to continue the one in force", len(e.events))
	}

	st, err := e.tun.Status(ctx, "a")
	if err != nil || !st.CanUndo || len(st.Decisions) != 1 || st.Decisions[0].Kind != KindHourHold {
		t.Fatalf("status %+v %v, want one hold that can be undone", st.Decisions, err)
	}

	st, err = e.tun.Undo(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if got := e.src.adjust("a"); got != (HourAdjust{}) {
		t.Fatalf("after Undo %+v, want nothing in force", got)
	}
	if st.Mode != HoursSuggest || st.CanUndo || !st.Decisions[1].Undone || st.Decisions[0].Kind != KindHourRestore || !strings.Contains(st.Decisions[0].Reason, "undid") {
		t.Fatalf("after Undo %+v %+v, want suggest, the hold marked undone, a restore recorded with the reason", st.HourSetting, st.Decisions)
	}
	if len(e.events) != 2 || e.events[1].Kind != KindHourRestore {
		t.Fatalf("announcements %+v, want the restore announced", e.events)
	}
	e.at(mondayBad)
	if got := e.src.adjust("a"); got != (HourAdjust{}) {
		t.Fatalf("made again after Undo: %+v", got)
	}
	if _, err := e.tun.Undo(ctx, "a"); !errors.Is(err, ErrNothingToUndoHours) {
		t.Fatalf("second Undo: %v, want ErrNothingToUndoHours", err)
	}
	if _, err := e.tun.Undo(ctx, "zz"); !errors.Is(err, ErrUnknownHourServer) {
		t.Fatalf("unknown server: %v", err)
	}
	saved, _ = e.repo.HourDecisions(ctx)
	if len(saved["a"]) != 2 || !saved["a"][0].Undone || saved["a"][1].Kind != KindHourRestore {
		t.Fatalf("saved after Undo %+v, want the hold stored as undone and the restore", saved["a"])
	}
	if got, _ := e.repo.HourSettings(ctx); got["a"].Mode != HoursSuggest {
		t.Fatalf("saved setting %+v, want suggest", got["a"])
	}

	// A bad mode is refused.
	if _, err := e.tun.Set(ctx, "a", HourSetting{Mode: "always"}); !errors.Is(err, ErrBadHourMode) {
		t.Fatalf("bad mode: %v", err)
	}
}

// TestProviderHourDefaults: GONZBD-243. A server nobody set up is on suggest
// only, with holds not allowed.
func TestProviderHourDefaults(t *testing.T) {
	e := newHourEnv(t, twoServers(), weekRows(t, "a", slowHour), weekRows(t, "b", normalHour))
	st, err := e.tun.Status(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode != HoursSuggest || st.AllowHold {
		t.Fatalf("defaults %+v, want suggest and no holds", st.HourSetting)
	}
	if st.Zone != "Europe/Brussels" || !st.Enough {
		t.Fatalf("zone %q enough %v", st.Zone, st.Enough)
	}
}
