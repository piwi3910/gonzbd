package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

const mb = int64(1_000_000)

func window(id, name, from, until, action string, v int64, days ...string) Rule {
	r := rule(id, action, from, days...)
	r.Name, r.Until = name, until
	if action == ActionBandwidth {
		r.Value = &v
	}
	return r
}

// designWeek is the schedule of the design board: five rules in Asia/Dubai,
// the last one switched off.
func designWeek() Config {
	off := false
	binge := window("binge", "Weekend binge", "10:00", "18:00", ActionBandwidth, 0, "sat", "sun")
	binge.Enabled = &off
	return Config{Timezone: "Asia/Dubai", Rules: []Rule{
		window("night", "Night window", "23:00", "07:00", ActionBandwidth, 0),
		window("work", "Workday", "07:00", "18:00", ActionBandwidth, 100*mb, "mon", "tue", "wed", "thu", "fri"),
		window("eve", "Evenings", "18:00", "23:00", ActionBandwidth, 40*mb),
		window("bak", "Backups run", "02:00", "04:00", ActionPausePostProcess, 0, "sun"),
		binge,
	}}
}

func TestEffectiveSchedule(t *testing.T) {
	// Fails if the resolved week is wrong: a window crossing midnight, overlap precedence (later rule wins), a
	// disabled rule leaking in, the hour with a change inside it, the rule in force now, or the next change.
	dubai := mustLoc(t, "Asia/Dubai")
	cfg := designWeek()
	now := time.Date(2026, 12, 12, 13, 58, 0, 0, dubai) // Saturday
	eff := Resolve(cfg, now, now)

	if eff.WeekStart != "2026-12-07" || len(eff.Grid) != 7 || eff.Grid[0].Day != "mon" || eff.Grid[6].Date != "2026-12-13" {
		t.Fatalf("week = %s, %d rows, first %q", eff.WeekStart, len(eff.Grid), eff.Grid[0].Day)
	}
	for _, d := range eff.Grid {
		if len(d.Hours) != 24 {
			t.Fatalf("%s has %d hours", d.Day, len(d.Hours))
		}
	}
	type want struct {
		name      string
		day, hour int
		state     string
		limit     int64
		ruleID    string
	}
	for _, c := range []want{
		{"night window runs past midnight", 1, 3, StateFull, 0, "night"},
		{"night window of the evening before, same week", 0, 3, StateFull, 0, "night"},
		{"workday", 2, 9, StateLimited, 100 * mb, "work"},
		{"evenings", 4, 20, StateLimited, 40 * mb, "eve"},
		{"the disabled weekend rule does not apply", 5, 13, StateFull, 0, ""},
		{"paused post-processing shows when nothing limits", 6, 3, StatePausePP, 0, "bak"},
		{"23:00 the night window takes over from evenings", 0, 23, StateFull, 0, "night"},
	} {
		got := eff.Grid[c.day].Hours[c.hour]
		if got.State != c.state || got.Limit != c.limit || got.RuleID != c.ruleID || got.Mixed {
			t.Errorf("%s: %+v, want state %s limit %d rule %q", c.name, got, c.state, c.limit, c.ruleID)
		}
	}

	// Saturday 13:58 with the weekend rule off: no bandwidth rule holds, the next change is Evenings at 18:00.
	if len(eff.InForce) != 0 || eff.Current.State != StateFull || eff.Current.RuleID != "" {
		t.Fatalf("now: current %+v, in force %+v", eff.Current, eff.InForce)
	}
	if eff.Next == nil || eff.Next.Kind != "start" || eff.Next.RuleID != "eve" || eff.Next.Dimension != DimBandwidth ||
		!eff.Next.At.Equal(time.Date(2026, 12, 12, 18, 0, 0, 0, dubai)) ||
		eff.Next.EndsAt == nil || !eff.Next.EndsAt.Equal(time.Date(2026, 12, 12, 23, 0, 0, 0, dubai)) {
		t.Fatalf("next = %+v", eff.Next)
	}

	// Switched on, the weekend rule is in force now, and later in the list than Workday it wins its hours.
	cfg.Rules[4].Enabled = nil
	eff = Resolve(cfg, now, now)
	if len(eff.InForce) != 1 || eff.InForce[0].RuleID != "binge" || eff.InForce[0].Until == nil ||
		!eff.InForce[0].Until.Equal(time.Date(2026, 12, 12, 18, 0, 0, 0, dubai)) {
		t.Fatalf("in force = %+v", eff.InForce)
	}
	if c := eff.Grid[5].Hours[13]; c.RuleID != "binge" || c.State != StateFull {
		t.Fatalf("saturday 13:00 = %+v, want the weekend rule", c)
	}

	// Overlap: two rules for one dimension, the later one in the list wins where they overlap.
	over := Config{Timezone: "UTC", Rules: []Rule{
		window("a", "A", "08:00", "12:00", ActionBandwidth, 10*mb),
		window("b", "B", "10:00", "11:00", ActionBandwidth, 20*mb),
	}}
	noon := time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)
	g := Resolve(over, noon, noon).Grid[2].Hours
	if g[9].RuleID != "a" || g[10].RuleID != "b" || g[11].RuleID != "a" || g[12].RuleID != "" {
		t.Fatalf("overlap: %q %q %q %q", g[9].RuleID, g[10].RuleID, g[11].RuleID, g[12].RuleID)
	}

	// An hour with a change inside shows the state that holds longest and says it is mixed.
	mixed := Config{Timezone: "UTC", Rules: []Rule{window("m", "M", "07:45", "09:00", ActionPause, 0)}}
	m := Resolve(mixed, noon, noon).Grid[2].Hours
	if m[7].State != StateFull || !m[7].Mixed || m[8].State != StatePaused || m[8].Mixed {
		t.Fatalf("mixed hour: %+v / %+v", m[7], m[8])
	}
}

func TestEffectiveScheduleAcrossDaylightSaving(t *testing.T) {
	// Fails if a week with a spring-forward day loses or duplicates cells, or a window straddling the missing hour breaks.
	brussels := mustLoc(t, "Europe/Brussels")
	cfg := Config{Timezone: "Europe/Brussels", Rules: []Rule{window("p", "Maintenance", "01:00", "04:00", ActionPause, 0, "sun")}}
	now := time.Date(2026, 3, 25, 12, 0, 0, 0, brussels)
	eff := Resolve(cfg, now, now) // the week of Sunday 29 March, when 02:00 becomes 03:00
	sun := eff.Grid[6]
	if sun.Date != "2026-03-29" || len(sun.Hours) != 24 {
		t.Fatalf("sunday = %s, %d hours", sun.Date, len(sun.Hours))
	}
	h := sun.Hours
	if h[0].State != StateFull || h[1].State != StatePaused || h[3].State != StatePaused || h[4].State != StateFull {
		t.Fatalf("sunday hours 0,1,3,4 = %s %s %s %s", h[0].State, h[1].State, h[3].State, h[4].State)
	}
}

func TestLegacyRulesKeepTheirMeaning(t *testing.T) {
	// Fails if rules saved before windows existed (a start time, no end) stop holding until the next rule of their kind.
	cfg := Config{Timezone: "UTC", Rules: []Rule{rule("p", ActionPause, "22:00"), rule("r", ActionResume, "07:00")}}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	g := Resolve(cfg, now, now).Grid[2].Hours
	for h, want := range map[int]string{3: StatePaused, 6: StatePaused, 7: StateFull, 21: StateFull, 22: StatePaused, 23: StatePaused} {
		if g[h].State != want {
			t.Errorf("hour %d = %s, want %s", h, g[h].State, want)
		}
	}
	raw := `{"days":["mon"],"time":"07:30","action":"pause"}`
	var r Rule
	if err := json.Unmarshal([]byte(raw), &r); err != nil || r.Time != "07:30" || !r.IsEnabled() || !r.ForcedIgnore() {
		t.Fatalf("legacy JSON read as %+v (%v)", r, err)
	}
	out, _ := json.Marshal(r)
	var back map[string]any
	_ = json.Unmarshal(out, &back)
	if back["from"] != "07:30" || back["time"] != "07:30" || back["enabled"] != true || back["ignore_force"] != true || back["until"] != "" {
		t.Fatalf("rule written as %s", out)
	}
}

func TestCategoryRulesDoNotChangeTheGlobalState(t *testing.T) {
	// Fails if a rule scoped to categories pauses or limits everything: it holds for the jobs of its categories only.
	r := window("c", "Movies only", "00:00", "23:00", ActionPause, 0)
	r.Categories = []string{"movies"}
	cfg := Config{Timezone: "UTC", Rules: []Rule{r}}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	eff := Resolve(cfg, now, now)
	if eff.Current.State != StateFull || eff.Next == nil || eff.Next.Categories[0] != "movies" {
		t.Fatalf("category rule leaked into the global state: %+v", eff)
	}
	for _, in := range eff.InForce {
		if len(in.Categories) == 0 {
			t.Fatalf("a global rule is in force: %+v", in)
		}
	}
}

func TestRuleValidationForWindows(t *testing.T) {
	// Fails if a window with equal ends, a bad until, an over-long name or too many categories is stored.
	cats := make([]string, 21)
	for i := range cats {
		cats[i] = "c" + string(rune('a'+i))
	}
	for name, c := range map[string]struct {
		r     Rule
		field string
	}{
		"equal ends":    {Rule{Days: dayNames, Time: "07:00", Until: "07:00", Action: ActionPause}, "rules[0].until"},
		"bad until":     {Rule{Days: dayNames, Time: "07:00", Until: "7pm", Action: ActionPause}, "rules[0].until"},
		"long name":     {Rule{Days: dayNames, Time: "07:00", Name: string(make([]rune, 61)), Action: ActionPause}, "rules[0].name"},
		"too many cats": {Rule{Days: dayNames, Time: "07:00", Action: ActionPause, Categories: cats}, "rules[0].categories"},
	} {
		_, err := Validate(Config{Rules: []Rule{c.r}})
		var ve *ValidationError
		if !errors.As(err, &ve) || ve.Field != c.field {
			t.Errorf("%s: err=%v, want field %s", name, err, c.field)
		}
	}
	got, err := Validate(Config{Rules: []Rule{{Days: dayNames, Time: "07:00", Action: ActionPause, Categories: []string{" tv ", "tv", ""}}}})
	if err != nil || len(got.Rules[0].Categories) != 1 || got.Rules[0].Categories[0] != "tv" {
		t.Fatalf("categories not normalised: %+v %v", got.Rules, err)
	}
}

// ---- precedence: manual > timed > rule ----

type rig struct {
	*harness
	st     *store.Store
	events *eventLog
}

type eventLog struct {
	mu sync.Mutex
	ev []Event
}

func (l *eventLog) add(e Event) {
	l.mu.Lock()
	l.ev = append(l.ev, e)
	l.mu.Unlock()
}

func (l *eventLog) kinds() (out []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, e := range l.ev {
		out = append(out, e.Kind+":"+e.Rule.ID)
	}
	return out
}

func newRig(t *testing.T, now time.Time, cfg Config) *rig {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	repo := NewRepo(st)
	if _, err := repo.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	log := &eventLog{}
	h := &harness{t: t, clock: &fakeClock{now: now}, rec: &recorder{}, sets: settings.New(st), done: make(chan struct{})}
	h.sched = New(Options{Repo: repo, Apply: h.rec, Settings: h.sets, Clock: h.clock, OnEvent: log.add})
	rctx, cancel := context.WithCancel(ctx)
	h.stop = cancel
	go func() { defer close(h.done); _ = h.sched.Run(rctx) }()
	t.Cleanup(func() { cancel(); <-h.done })
	h.settle(1)
	return &rig{harness: h, st: st, events: log}
}

func TestTimedChangesOutrankRulesAndRulesTakeOverAtTheirEnd(t *testing.T) {
	// Fails if a rule boundary undoes a timed limit, a manual resume is undone before the next boundary, or the rule
	// in force does not take over once a timed pause ends (precedence: manual > timed > rule).
	ctx := context.Background()
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		window("night", "Night", "22:00", "06:00", ActionPause, 0),
		window("cap", "Cap", "08:00", "20:00", ActionBandwidth, 5*mb),
	}}
	r := newRig(t, utc("2026-12-09T12:00:00Z"), cfg)
	if _, limit, _ := r.rec.snapshot(); limit != 5*mb {
		t.Fatalf("start-up limit = %d, want the rule's", limit)
	}
	if src, _ := r.sets.LimitSource(ctx); src != settings.LimitRule {
		t.Fatalf("limit source = %q, want rule", src)
	}

	// A timed limit of 1 MB/s until 21:00, as PUT /status sets it (and marks the change manual).
	if err := r.sets.SetLimitUntil(ctx, mb, utc("2026-12-09T21:00:00Z")); err != nil {
		t.Fatal(err)
	}
	r.sched.Manual(DimBandwidth)
	r.rec.SetBandwidthLimit(mb)
	r.goTo("2026-12-09T20:00:00Z") // the Cap window ends; the timed limit stays
	if _, limit, _ := r.rec.snapshot(); limit != mb {
		t.Fatalf("a rule boundary changed the timed limit: %d", limit)
	}
	r.goTo("2026-12-09T22:00:00Z") // the pause rule starts and no timed pause runs
	if paused, _, _ := r.rec.snapshot(); !paused {
		t.Fatal("the pause rule did not apply")
	}

	// The user resumes by hand: that holds until the next boundary.
	r.sched.Manual(DimDownloads)
	if err := r.sets.SetDownloadsPaused(ctx, false); err != nil {
		t.Fatal(err)
	}
	r.rec.PauseDownloads(false)
	r.idleTo("2026-12-09T23:30:00Z")
	if paused, _, _ := r.rec.snapshot(); paused {
		t.Fatal("manual resume was undone before the next boundary")
	}

	// A timed pause ends while the pause rule is in force: Reapply hands the dimension back to the rule.
	if err := r.sets.SetPausedUntil(ctx, utc("2026-12-10T00:30:00Z")); err != nil {
		t.Fatal(err)
	}
	r.rec.PauseDownloads(true)
	if err := r.sets.SetDownloadsPaused(ctx, false); err != nil { // what the timer does at expiry
		t.Fatal(err)
	}
	r.rec.PauseDownloads(false)
	n := r.clock.callCount()
	r.sched.Reapply(DimDownloads)
	r.settle(n + 1)
	if paused, _, _ := r.rec.snapshot(); !paused {
		t.Fatal("after the timed pause the rule in force (pause) did not take over")
	}
}

func TestRuleBoundaryWaitsForTimedPause(t *testing.T) {
	// Fails if a rule starting during a timed pause lifts it early.
	ctx := context.Background()
	cfg := Config{Timezone: "UTC", Rules: []Rule{window("day", "Day", "08:00", "20:00", ActionResume, 0)}}
	r := newRig(t, utc("2026-12-09T07:00:00Z"), cfg)
	if err := r.sets.SetPausedUntil(ctx, utc("2026-12-09T09:00:00Z")); err != nil {
		t.Fatal(err)
	}
	r.sched.Manual(DimDownloads)
	r.rec.PauseDownloads(true)
	r.goTo("2026-12-09T08:00:00Z") // the resume rule starts mid timed pause
	if paused, _, _ := r.rec.snapshot(); !paused {
		t.Fatal("a rule start lifted the timed pause")
	}
	if _, ok, _ := r.sets.PausedUntil(ctx); !ok {
		t.Fatal("the timed pause was dropped")
	}
}

func TestScheduleEventsAndRestartRemembersEndedRule(t *testing.T) {
	// Fails if rule start and end are not reported, or a rule that ended while gonzbd was down keeps its pause after a restart.
	ctx := context.Background()
	cfg := Config{Timezone: "UTC", Rules: []Rule{window("p", "Pause", "22:00", "23:00", ActionPause, 0)}}
	r := newRig(t, utc("2026-12-09T21:00:00Z"), cfg)
	r.goTo("2026-12-09T22:00:00Z")
	if got := r.events.kinds(); len(got) != 1 || got[0] != "rule_started:p" {
		t.Fatalf("events after the start = %v", got)
	}
	r.goTo("2026-12-09T23:00:00Z")
	if got := r.events.kinds(); len(got) != 2 || got[1] != "rule_ended:p" {
		t.Fatalf("events after the end = %v", got)
	}
	if paused, _, _ := r.rec.snapshot(); paused {
		t.Fatal("the pause did not end with its window")
	}

	// Paused at 22:00 the next day; the process stops, the window ends while it is down.
	r.goTo("2026-12-10T22:00:00Z")
	if paused, _, _ := r.rec.snapshot(); !paused {
		t.Fatal("not paused at the second start")
	}
	r.stop()
	<-r.done
	rec2 := &recorder{}
	s2 := New(Options{Repo: NewRepo(r.st), Apply: rec2, Settings: r.sets, Clock: &fakeClock{now: utc("2026-12-11T01:00:00Z")}})
	rctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); _ = s2.Run(rctx) }()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, _, n := rec2.snapshot(); n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the restart did not end the pause of a rule that ended while down")
		}
		time.Sleep(time.Millisecond)
	}
	if paused, _, _ := rec2.snapshot(); paused {
		t.Fatal("restart left downloads paused")
	}
}

func TestForceBlockedOnlyByRulesThatDoNotIgnoreForce(t *testing.T) {
	// Fails if ignore_force is not honoured: a pause rule that lets forced jobs through must not block them, one that does not must.
	ctx := context.Background()
	strict := window("p", "Strict", "08:00", "20:00", ActionPause, 0)
	off := false
	strict.IgnoreForce = &off
	r := newRig(t, utc("2026-12-09T12:00:00Z"), Config{Timezone: "UTC", Rules: []Rule{strict}})
	if rule, blocked := r.sched.ForceBlocked(ctx, ""); !blocked || rule.ID != "p" {
		t.Fatalf("ForceBlocked = %q %v, want rule p", rule.ID, blocked)
	}
	r.sched.Manual(DimDownloads) // a manual resume outranks the rule
	if _, blocked := r.sched.ForceBlocked(ctx, ""); blocked {
		t.Fatal("blocked although the rule is overridden by hand")
	}

	lenient := window("q", "Lenient", "08:00", "20:00", ActionPause, 0)
	r2 := newRig(t, utc("2026-12-09T12:00:00Z"), Config{Timezone: "UTC", Rules: []Rule{lenient}})
	if _, blocked := r2.sched.ForceBlocked(ctx, ""); blocked {
		t.Fatal("a rule that lets forced jobs through blocked one")
	}
}
