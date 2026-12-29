package schedule

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

func mustLoc(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func rule(id, action, clock string, days ...string) Rule {
	if len(days) == 0 {
		days = dayNames
	}
	return Rule{ID: id, Days: days, Time: clock, Action: action}
}

func bw(id, clock string, v int64, days ...string) Rule {
	r := rule(id, ActionBandwidth, clock, days...)
	r.Value = &v
	return r
}

// downloadsPausedAt reports the downloads state the schedule implies at t.
func downloadsPausedAt(rules []Rule, loc *time.Location, at time.Time) (paused, ok bool) {
	f, ok := Implied(rules, loc, at)[DimDownloads]
	return f.Rule.Action == ActionPause, ok
}

func TestSchedules(t *testing.T) {
	// Fails if rules are read in UTC (or the host zone) instead of the configured zone, across summer and winter offsets.
	t.Run("rules apply at their configured times in the configured zone", func(t *testing.T) {
		rules := []Rule{rule("p", ActionPause, "23:00"), rule("r", ActionResume, "07:00")}
		brussels := mustLoc(t, "Europe/Brussels")
		cases := []struct {
			at     string
			paused bool
		}{
			{"2026-07-01T20:59:00Z", false}, // 22:59 CEST
			{"2026-07-01T21:00:00Z", true},  // 23:00 CEST
			{"2026-07-02T04:59:00Z", true},  // 06:59 CEST
			{"2026-07-02T05:00:00Z", false}, // 07:00 CEST
			{"2026-01-15T21:59:00Z", false}, // 22:59 CET
			{"2026-01-15T22:00:00Z", true},  // 23:00 CET
			{"2026-01-16T05:59:00Z", true},  // 06:59 CET
			{"2026-01-16T06:00:00Z", false}, // 07:00 CET
		}
		for _, c := range cases {
			got, ok := downloadsPausedAt(rules, brussels, utc(c.at))
			if !ok || got != c.paused {
				t.Errorf("%s: paused=%v ok=%v, want %v", c.at, got, ok, c.paused)
			}
		}
		// Read in UTC the same instant gives another answer, so the zone matters.
		if got, _ := downloadsPausedAt(rules, time.UTC, utc("2026-07-01T21:30:00Z")); got {
			t.Fatal("UTC reading of 21:30Z is after the 07:00 resume, so not paused; the zone must decide")
		}
		if got, _ := downloadsPausedAt(rules, brussels, utc("2026-07-01T21:30:00Z")); !got {
			t.Fatal("Brussels reading of 21:30Z (23:30 CEST) must be paused")
		}
	})

	t.Run("weekday filter", func(t *testing.T) {
		// Fails if the day list is ignored: weekdays pause at 09:00, Saturday does not.
		rules := []Rule{rule("p", ActionPause, "09:00", "mon", "tue", "wed", "thu", "fri"), rule("r", ActionResume, "17:00", "mon", "tue", "wed", "thu", "fri")}
		// 2026-07-04 is a Saturday, 2026-07-03 a Friday.
		fs := Firings(rules, time.UTC, utc("2026-07-03T00:00:00Z"), utc("2026-07-06T00:00:00Z"))
		var got []string
		for _, f := range fs {
			got = append(got, f.At.Format("Mon 15:04"))
		}
		want := []string{"Fri 09:00", "Fri 17:00"}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("daylight saving: a time inside the spring gap fires when the clocks jump", func(t *testing.T) {
		// Fails if a 02:30 rule is skipped or fires at a wrong instant on the day 02:30 does not exist (2026-03-08 in New York).
		ny := mustLoc(t, "America/New_York")
		rules := []Rule{rule("r", ActionResume, "02:30")}
		fs := Firings(rules, ny, utc("2026-03-08T00:00:00Z"), utc("2026-03-09T00:00:00Z"))
		if len(fs) != 1 {
			t.Fatalf("%d firings on the spring-forward day, want 1", len(fs))
		}
		if want := utc("2026-03-08T07:00:00Z"); !fs[0].At.Equal(want) { // 03:00 EDT
			t.Fatalf("fired at %s, want %s", fs[0].At.UTC(), want)
		}
	})

	t.Run("daylight saving: a time in the autumn overlap fires once, at its first occurrence", func(t *testing.T) {
		// Fails if 01:30 fires twice or at the second occurrence on 2026-11-01 in New York.
		ny := mustLoc(t, "America/New_York")
		rules := []Rule{rule("p", ActionPause, "01:30")}
		fs := Firings(rules, ny, utc("2026-11-01T00:00:00Z"), utc("2026-11-02T06:00:00Z"))
		if len(fs) != 1 {
			t.Fatalf("%d firings on the fall-back day, want 1", len(fs))
		}
		if want := utc("2026-11-01T05:30:00Z"); !fs[0].At.Equal(want) { // 01:30 EDT
			t.Fatalf("fired at %s, want %s", fs[0].At.UTC(), want)
		}
	})

	t.Run("daylight saving: the wall-clock time keeps its meaning across the change", func(t *testing.T) {
		// Fails if a 08:00 rule is pinned to a fixed UTC offset: the day after the change it must move by an hour in UTC.
		ny := mustLoc(t, "America/New_York")
		rules := []Rule{rule("r", ActionResume, "08:00")}
		fs := Firings(rules, ny, utc("2026-03-07T00:00:00Z"), utc("2026-03-10T00:00:00Z"))
		var got []string
		for _, f := range fs {
			got = append(got, f.At.UTC().Format("01-02T15:04"))
		}
		want := []string{"03-07T13:00", "03-08T12:00", "03-09T12:00"} // EST then EDT
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("implied state looks back across days and wraps the week", func(t *testing.T) {
		// Fails if the state implied on Monday morning ignores Friday's last rule.
		rules := []Rule{rule("p", ActionPause, "18:00", "fri"), rule("r", ActionResume, "06:00", "mon")}
		// Sunday 2026-07-05 12:00 UTC: Friday's pause is the last boundary.
		if got, ok := downloadsPausedAt(rules, time.UTC, utc("2026-07-05T12:00:00Z")); !ok || !got {
			t.Fatalf("Sunday: paused=%v ok=%v, want paused", got, ok)
		}
		if got, _ := downloadsPausedAt(rules, time.UTC, utc("2026-07-06T06:00:00Z")); got {
			t.Fatal("Monday 06:00: want resumed")
		}
	})

	t.Run("validation names the field", func(t *testing.T) {
		// Fails if a bad rule is accepted or the error does not point at the field.
		v := int64(5)
		neg := int64(-1)
		cases := []struct {
			name  string
			cfg   Config
			field string
		}{
			{"zone", Config{Timezone: "Mars/Olympus"}, "timezone"},
			{"time", Config{Rules: []Rule{rule("a", ActionPause, "25:00")}}, "rules[0].from"},
			{"time format", Config{Rules: []Rule{rule("a", ActionPause, "7:00")}}, "rules[0].from"},
			{"days", Config{Rules: []Rule{{Days: nil, Time: "07:00", Action: ActionPause}}}, "rules[0].days"},
			{"day name", Config{Rules: []Rule{{Days: []string{"someday"}, Time: "07:00", Action: ActionPause}}}, "rules[0].days"},
			{"action", Config{Rules: []Rule{rule("a", ActionPause, "07:00"), rule("b", "explode", "07:00")}}, "rules[1].action"},
			{"bandwidth needs value", Config{Rules: []Rule{rule("a", ActionBandwidth, "07:00")}}, "rules[0].value"},
			{"negative bandwidth", Config{Rules: []Rule{{Days: dayNames, Time: "07:00", Action: ActionBandwidth, Value: &neg}}}, "rules[0].value"},
			{"value on pause", Config{Rules: []Rule{{Days: dayNames, Time: "07:00", Action: ActionPause, Value: &v}}}, "rules[0].value"},
		}
		for _, c := range cases {
			_, err := Validate(c.cfg)
			var ve *ValidationError
			if !errors.As(err, &ve) || ve.Field != c.field {
				t.Errorf("%s: err=%v, want field %s", c.name, err, c.field)
			}
		}
	})
}

// ---- scheduler ----

type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []fakeTimer
	calls  int
	seen   time.Time // what Now last returned: the moment a caller computed its delay from
}

type fakeTimer struct {
	at time.Time
	ch chan time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seen = c.now
	return c.now
}

func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	ch := make(chan time.Time, 1)
	// The delay is measured from the moment the caller read the clock, not
	// from the moment it armed the timer. A test that advances the clock
	// between the two (the scheduler is still evaluating) would otherwise push
	// the boundary out by the whole jump and the scheduler would sleep through
	// it. A timer already due fires at once.
	from := c.seen
	if from.IsZero() || from.After(c.now) {
		from = c.now
	}
	at := from.Add(d)
	if !at.After(c.now) {
		ch <- c.now
		return ch
	}
	c.timers = append(c.timers, fakeTimer{at, ch})
	return ch
}

// advance moves the clock to t and fires the timers that are due.
func (c *fakeClock) advance(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
	keep := c.timers[:0]
	for _, tm := range c.timers {
		if !tm.at.After(t) {
			tm.ch <- t
		} else {
			keep = append(keep, tm)
		}
	}
	c.timers = keep
}

func (c *fakeClock) callCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

type recorder struct {
	mu     sync.Mutex
	paused bool
	pp     bool
	limit  int64
	log    []string
}

func (r *recorder) PauseDownloads(p bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.paused = p
	r.log = append(r.log, map[bool]string{true: "pause", false: "resume"}[p])
}

func (r *recorder) PausePostProcessing(p bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pp = p
}

func (r *recorder) SetBandwidthLimit(n int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.limit = n
	r.log = append(r.log, "limit")
}

func (r *recorder) snapshot() (paused bool, limit int64, n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.paused, r.limit, len(r.log)
}

// scopeRecorder remembers the scopes the scheduler handed on.
type scopeRecorder struct {
	mu sync.Mutex
	sc Scopes
	n  int
}

func (r *scopeRecorder) SetScopes(sc Scopes) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sc = sc
	r.n++
}

func (r *scopeRecorder) get() Scopes {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sc
}

type harness struct {
	t      *testing.T
	clock  *fakeClock
	rec    *recorder
	scopes *scopeRecorder
	pj     *protoRecorder
	ended  chan string
	repo   *Repo
	sched  *Scheduler
	sets   *settings.Store
	stop   context.CancelFunc
	done   chan struct{}
}

func newHarness(t *testing.T, now time.Time, cfg Config) *harness {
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
	h := &harness{t: t, clock: &fakeClock{now: now}, rec: &recorder{}, sets: settings.New(st), done: make(chan struct{}),
		scopes: &scopeRecorder{}, pj: &protoRecorder{}, ended: make(chan string, 4), repo: repo}
	h.sched = New(Options{
		Repo: repo, Apply: h.rec, Settings: h.sets, Clock: h.clock, Scopes: h.scopes, Protocols: h.pj,
		OnVacationEnded: func(_ context.Context, until string) { h.ended <- until },
	})
	rctx, cancel := context.WithCancel(ctx)
	h.stop = cancel
	go func() { defer close(h.done); _ = h.sched.Run(rctx) }()
	t.Cleanup(func() { cancel(); <-h.done })
	if len(cfg.Rules) > 0 {
		h.settle(1)
	} else {
		time.Sleep(30 * time.Millisecond)
	}
	return h
}

// settle waits until the scheduler has waited on a timer n times in total.
func (h *harness) settle(n int) {
	h.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for h.clock.callCount() < n {
		if time.Now().After(deadline) {
			h.t.Fatalf("scheduler never reached timer wait %d", n)
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(5 * time.Millisecond)
}

// goTo advances the clock past a boundary and waits for the scheduler to
// handle it and wait again.
func (h *harness) goTo(at string) {
	h.t.Helper()
	n := h.clock.callCount()
	h.clock.advance(utc(at))
	h.settle(n + 1)
}

// idleTo advances the clock where no boundary lies and gives the scheduler
// time to (wrongly) act.
func (h *harness) idleTo(at string) {
	h.clock.advance(utc(at))
	time.Sleep(30 * time.Millisecond)
}

func TestSchedulerAppliesRulesAndOverrides(t *testing.T) {
	// Fails if the start-up state is not applied, a boundary is missed, or a manual action is undone before the next boundary.
	cfg := Config{Timezone: "Europe/Brussels", Rules: []Rule{
		rule("pause", ActionPause, "23:00"),
		rule("resume", ActionResume, "07:00"),
		bw("day", "08:00", 5_000_000),
		bw("night", "23:30", 0),
	}}
	// 2026-07-01 03:00 CEST = 01:00 UTC: after the 23:00 pause, before 07:00.
	h := newHarness(t, utc("2026-07-01T01:00:00Z"), cfg)

	if paused, limit, _ := h.rec.snapshot(); !paused || limit != 0 {
		t.Fatalf("start-up: paused=%v limit=%d, want paused with the night limit (unlimited)", paused, limit)
	}
	if v, _, _ := h.sets.Get(context.Background(), settings.KeyDownloadsPaused); v != "true" {
		t.Fatalf("pause flag not persisted: %q", v)
	}

	// 05:00 UTC = 07:00 CEST: resume.
	h.goTo("2026-07-01T05:00:00Z")
	if paused, _, _ := h.rec.snapshot(); paused {
		t.Fatal("07:00 resume did not apply")
	}
	// 06:00 UTC = 08:00 CEST: bandwidth rule.
	h.goTo("2026-07-01T06:00:00Z")
	if _, limit, _ := h.rec.snapshot(); limit != 5_000_000 {
		t.Fatalf("08:00 limit = %d", limit)
	}

	// A manual pause at 10:00 CEST holds through the day...
	h.idleTo("2026-07-01T08:00:00Z")
	h.sched.Manual(DimDownloads)
	h.rec.PauseDownloads(true)
	st, err := h.sched.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(st.Overrides, []string{DimDownloads}) {
		t.Fatalf("overrides = %v", st.Overrides)
	}
	if st.Next == nil || !st.Next.At.Equal(utc("2026-07-01T21:00:00Z")) {
		t.Fatalf("next = %+v, want the 23:00 CEST pause", st.Next)
	}
	// An unrelated bandwidth boundary does not end the downloads override.
	h.idleTo("2026-07-01T20:30:00Z") // 22:30 CEST: nothing fires (next is 23:00)
	if paused, _, _ := h.rec.snapshot(); !paused {
		t.Fatal("the schedule undid a manual pause before a boundary")
	}
	// ...until the 23:00 boundary, where the schedule takes over (pause again), ending the override.
	h.goTo("2026-07-01T21:00:00Z")
	st, _ = h.sched.State(context.Background())
	if len(st.Overrides) != 0 {
		t.Fatalf("override survived its boundary: %v", st.Overrides)
	}
	if paused, _, _ := h.rec.snapshot(); !paused {
		t.Fatal("23:00 pause did not apply")
	}

	// 05:00 UTC the next day: the schedule resumes again.
	h.goTo("2026-07-02T05:00:00Z")
	if paused, _, _ := h.rec.snapshot(); paused {
		t.Fatal("next morning's resume did not apply")
	}
}

func TestSchedulerManualResumeHoldsUntilNextBoundary(t *testing.T) {
	// Fails if a manual resume during the paused window is reverted by anything but the next rule.
	cfg := Config{Timezone: "UTC", Rules: []Rule{rule("pause", ActionPause, "22:00"), rule("resume", ActionResume, "07:00")}}
	h := newHarness(t, utc("2026-07-01T23:00:00Z"), cfg)
	if paused, _, _ := h.rec.snapshot(); !paused {
		t.Fatal("not paused at start-up")
	}
	h.sched.Manual(DimDownloads)
	h.rec.PauseDownloads(false)
	h.idleTo("2026-07-02T03:00:00Z") // no boundary yet
	if paused, _, _ := h.rec.snapshot(); paused {
		t.Fatal("manual resume was reverted before the next boundary")
	}
	h.goTo("2026-07-02T22:00:00Z") // 07:00 resumed, 22:00 paused again
	if paused, _, _ := h.rec.snapshot(); !paused {
		t.Fatal("the schedule did not take over at the next boundary")
	}
}

func TestSchedulerSetAppliesImpliedStateAtOnce(t *testing.T) {
	// Fails if saving a schedule leaves the current state un-applied until the next boundary.
	h := newHarness(t, utc("2026-07-01T10:00:00Z"), Config{Timezone: "UTC"})
	if paused, _, n := h.rec.snapshot(); paused || n != 0 {
		t.Fatalf("empty schedule changed something: paused=%v n=%d", paused, n)
	}
	_, err := h.sched.Set(context.Background(), Config{Timezone: "UTC", Rules: []Rule{rule("p", ActionPause, "09:00")}})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if paused, _, _ := h.rec.snapshot(); paused {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("new schedule was not applied")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestRepoRoundTrip(t *testing.T) {
	// Fails if rules lose their order, days, value or the zone through the database.
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	r := NewRepo(st)
	got, err := r.Get(ctx)
	if err != nil || len(got.Rules) != 0 || got.Timezone == "" {
		t.Fatalf("empty: %+v %v", got, err)
	}
	in := Config{Timezone: "Asia/Tokyo", Rules: []Rule{
		{Days: []string{"SUN", "mon"}, Time: "06:15", Action: ActionBandwidth, Value: ptr(int64(1234))},
		rule("", ActionPausePostProcess, "01:00", "sat"),
	}}
	saved, err := r.Save(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	got, err = r.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Timezone != "Asia/Tokyo" || len(got.Rules) != 2 || got.Rules[0].ID != saved.Rules[0].ID || got.Rules[1].ID == "" {
		t.Fatalf("got %+v", got)
	}
	if !slices.Equal(got.Rules[0].Days, []string{"mon", "sun"}) || got.Rules[0].Value == nil || *got.Rules[0].Value != 1234 || got.Rules[1].Value != nil {
		t.Fatalf("rule 0/1: %+v", got.Rules)
	}
}

func ptr[T any](v T) *T { return &v }

// TestFakeClockTimerCountsFromWhatWasRead: a timer armed after the clock moved
// on is still due when the delay, counted from the time the caller read, has
// passed. Fails if After counts from the moment it is called: a scheduler that
// is slow between reading the clock and arming its timer then sleeps through
// the boundary (the flake of TestVacationMode on a slow runner).
func TestFakeClockTimerCountsFromWhatWasRead(t *testing.T) {
	c := &fakeClock{now: utc("2026-12-12T00:00:00Z")}
	read := c.Now()
	c.advance(utc("2026-12-12T08:00:00Z"))
	select {
	case <-c.After(7 * time.Hour):
	default:
		t.Fatalf("a timer 7h after %s did not fire at 08:00", read)
	}
}
