package schedule

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// fakeServers is the servers' enabled flags, as the servers package keeps them.
type fakeServers struct {
	mu sync.Mutex
	on map[string]bool
}

func (f *fakeServers) Enabled(_ context.Context, id string) (bool, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.on[id]
	return v, ok, nil
}

func (f *fakeServers) SetEnabled(_ context.Context, id string, on bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.on[id]; !ok {
		return errors.New("no such server")
	}
	f.on[id] = on
	return nil
}

func (f *fakeServers) state(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.on[id]
}

type serverRig struct {
	*harness
	st *store.Store
}

func newServerRig(t *testing.T, st *store.Store, now time.Time, cfg Config, srv ServerSwitch, speed func() int64) *serverRig {
	t.Helper()
	ctx := context.Background()
	repo := NewRepo(st)
	if cfg.Rules != nil {
		if _, err := repo.Save(ctx, cfg); err != nil {
			t.Fatal(err)
		}
	}
	h := &harness{t: t, clock: &fakeClock{now: now}, rec: &recorder{}, sets: settings.New(st), done: make(chan struct{}), repo: repo}
	h.sched = New(Options{Repo: repo, Apply: h.rec, Settings: h.sets, Clock: h.clock, Servers: srv, LineSpeed: speed})
	rctx, cancel := context.WithCancel(ctx)
	h.stop = cancel
	go func() { defer close(h.done); _ = h.sched.Run(rctx) }()
	t.Cleanup(func() { cancel(); <-h.done })
	h.settle(1)
	return &serverRig{harness: h, st: st}
}

func openStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func disableRule(id, from, until string, servers ...string) Rule {
	r := Rule{ID: id, Name: "Backup window", Days: dayNames, Time: from, Until: until, Action: ActionDisableServer, Servers: servers}
	return r
}

// Fails if a disable_server rule does not turn its servers off for the window
// and back on at its end, turns on a server that was off before the window,
// turns off again a server the user switched on in the window, or forgets the
// state it must restore across a restart of the scheduler.
func TestScheduleDisableServer(t *testing.T) {
	ctx := context.Background()
	st := openStore(t)
	srv := &fakeServers{on: map[string]bool{"s1": true, "s2": false, "s3": true}}
	cfg := Config{Timezone: "UTC", Rules: []Rule{disableRule("w", "01:00", "05:00", "s1", "s2", "s3", "gone")}}
	r := newServerRig(t, st, utc("2026-12-09T00:00:00Z"), cfg, srv, nil)

	if !srv.state("s1") || srv.state("s2") || !srv.state("s3") {
		t.Fatalf("before the window the servers changed: %v", srv.on)
	}

	r.goTo("2026-12-09T01:00:00Z")
	if srv.state("s1") || srv.state("s3") {
		t.Fatalf("in the window s1 and s3 must be off: %v", srv.on)
	}
	holds, err := r.repo.ServerHolds(ctx)
	if err != nil || len(holds) != 2 || !holds["s1"].PrevEnabled || holds["s2"].ServerID != "" {
		t.Fatalf("holds %+v (%v): want s1 and s3 only, s2 was off already", holds, err)
	}

	// The user switches s3 on during the window: the schedule leaves it be.
	if err := srv.SetEnabled(ctx, "s3", true); err != nil {
		t.Fatal(err)
	}

	// A restart in the middle of the window: nothing is undone, nothing is forgotten.
	r.stop()
	<-r.done
	r2 := newServerRig(t, st, utc("2026-12-09T03:00:00Z"), Config{}, srv, nil)
	if srv.state("s1") || !srv.state("s3") {
		t.Fatalf("after a restart in the window: %v, want s1 off and s3 as the user left it", srv.on)
	}

	r2.goTo("2026-12-09T05:00:00Z")
	if !srv.state("s1") {
		t.Fatal("s1 was enabled before the window and must be enabled again at its end")
	}
	if srv.state("s2") {
		t.Fatal("s2 was off before the window and must stay off")
	}
	if !srv.state("s3") {
		t.Fatal("s3 was switched on by the user and must stay on")
	}
	if holds, _ := r2.repo.ServerHolds(ctx); len(holds) != 0 {
		t.Fatalf("holds remain after the window: %+v", holds)
	}
	// The next day it happens again.
	r2.goTo("2026-12-10T01:00:00Z")
	if srv.state("s1") {
		t.Fatal("the rule did not hold again the next day")
	}
}

// Fails if a rule is saved that cannot be restored (no end, no server), mixes in
// fields of other actions, or an old rule changes meaning.
func TestScheduleDisableServerValidation(t *testing.T) {
	ok := disableRule("a", "01:00", "05:00", " s1 ", "s1", "s2")
	got, err := Normalize(ok, "rules[0]")
	if err != nil || len(got.Servers) != 2 {
		t.Fatalf("a valid rule: %+v %v", got, err)
	}
	if got.Global() {
		t.Fatal("a disable_server rule must not be a global rule: it changes no switch")
	}
	for name, mut := range map[string]func(*Rule){
		"no end":     func(r *Rule) { r.Until = "" },
		"no servers": func(r *Rule) { r.Servers = nil },
		"categories": func(r *Rule) { r.Categories = []string{"tv"} },
		"a value":    func(r *Rule) { v := int64(1); r.Value = &v },
		"a percent":  func(r *Rule) { p := 10; r.Percent = &p },
		"too many": func(r *Rule) {
			r.Servers = make([]string, 0)
			for i := range 60 {
				r.Servers = append(r.Servers, string(rune('a'+i%26))+string(rune('a'+i/26)))
			}
		},
		"servers on pause": func(r *Rule) { r.Action = ActionPause },
	} {
		r := ok
		r.Servers = []string{"s1"}
		mut(&r)
		if _, err := Normalize(r, "rules[0]"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// Fails if a percent rule applies the wrong share, does anything before a line
// speed is measured, or is not applied again when the figure arrives.
func TestSchedulePercentLimit(t *testing.T) {
	pct := 40
	st := openStore(t)
	speed := int64(0)
	var mu sync.Mutex
	get := func() int64 { mu.Lock(); defer mu.Unlock(); return speed }
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		{ID: "p", Days: dayNames, Time: "08:00", Until: "20:00", Action: ActionBandwidth, Percent: &pct},
	}}
	r := newServerRig(t, st, utc("2026-12-09T12:00:00Z"), cfg, nil, get)
	if _, limit, _ := r.rec.snapshot(); limit != 0 {
		t.Fatalf("limit %d before any line speed is measured, want none", limit)
	}
	if p, err := r.sets.BandwidthPercent(context.Background()); err != nil || p != 40 {
		t.Fatalf("stored percent %d (%v), want 40: the rule is in force even while it does nothing", p, err)
	}
	mu.Lock()
	speed = 100_000_000
	mu.Unlock()
	r.sched.Reapply(DimBandwidth)
	// The scheduler applies the rule on its own goroutine after the wake-up: wait
	// for it, not for a fixed time that a busy runner overruns.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, limit, _ := r.rec.snapshot(); limit == 40_000_000 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, limit, _ := r.rec.snapshot(); limit != 40_000_000 {
		t.Fatalf("limit %d, want 40 MB/s (40%% of 100 MB/s)", limit)
	}
}

// Fails if the week grid does not list a disable_server rule, with its
// servers, in every hour of its window (the overnight part included), or
// changes the hour's own state because of it.
func TestEffectiveWeekDisabledServers(t *testing.T) {
	cfg := Config{Timezone: "UTC", Rules: []Rule{disableRule("w", "23:00", "02:00", "s1", "s2")}}
	now := utc("2026-12-09T12:00:00Z") // Wednesday
	eff := Resolve(cfg, now, now)
	wed, thu := eff.Grid[2], eff.Grid[3]
	for _, h := range []int{23} {
		ds := wed.Hours[h].DisabledServers
		if len(ds) != 1 || ds[0].RuleID != "w" || !slices.Equal(ds[0].Servers, []string{"s1", "s2"}) {
			t.Fatalf("wed %d:00 disabled = %+v", h, ds)
		}
	}
	if len(thu.Hours[1].DisabledServers) != 1 {
		t.Fatalf("thu 01:00 disabled = %+v, want the overnight part", thu.Hours[1].DisabledServers)
	}
	if len(wed.Hours[12].DisabledServers) != 0 || len(thu.Hours[2].DisabledServers) != 0 {
		t.Fatal("hours outside the window list the rule")
	}
	if wed.Hours[23].State != StateFull {
		t.Fatalf("state = %s, a server rule must not change it", wed.Hours[23].State)
	}
}
