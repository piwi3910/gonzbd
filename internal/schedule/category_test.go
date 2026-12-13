package schedule

import (
	"context"
	"slices"
	"testing"
	"time"
)

// eventually polls cond until it holds or a few seconds pass.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// never fails if cond holds at any point within a short while.
func never(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(80 * time.Millisecond)
	for time.Now().Before(deadline) {
		if cond() {
			t.Fatalf("%s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// stepTo moves the clock to at once the scheduler is idle (it has armed its
// timer for the moment it last looked at the clock) and waits until it is
// idle again.
func (h *harness) stepTo(at string) {
	h.t.Helper()
	h.quiesce()
	h.clock.advance(utc(at))
	h.quiesce()
}

// quiesce waits until the scheduler has stopped re-arming its timer.
func (h *harness) quiesce() {
	n, still := -1, 0
	for still < 15 {
		time.Sleep(2 * time.Millisecond)
		if c := h.clock.callCount(); c == n {
			still++
		} else {
			n, still = c, 0
		}
	}
}

func catRule(id, name, from, until, action string, v int64, ignoreForce bool, cats ...string) Rule {
	r := window(id, name, from, until, action, v)
	r.Categories = cats
	r.IgnoreForce = &ignoreForce
	return r
}

// TestCategoryPauseRule: GONZBD-144. A pause rule scoped to categories holds
// back those categories only and leaves the global pause alone, a Force-
// priority job gets through when the rule lets it, a manual resume outranks
// the rule until the next boundary, and the hold ends with the rule.
// Fails if: the pause turns into a global pause, matches other categories,
// ignores IgnoreForce, survives a manual resume, or outlives the window.
func TestCategoryPauseRule(t *testing.T) {
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		catRule("kids", "Kids evening", "18:00", "22:00", ActionPause, 0, true, "TV", "anime"),
		catRule("films", "Films evening", "18:00", "22:00", ActionPause, 0, false, "movies"),
	}}
	h := newHarness(t, utc("2026-12-09T17:00:00Z"), cfg)
	ctx := context.Background()
	if len(h.scopes.get().Holds) != 0 {
		t.Fatalf("holds before the window: %+v", h.scopes.get().Holds)
	}

	h.goTo("2026-12-09T18:00:00Z")
	sc := h.scopes.get()
	if len(sc.Holds) != 3 || sc.Holds["tv"].RuleID != "kids" || sc.Holds["anime"].RuleID != "kids" || sc.Holds["movies"].RuleID != "films" {
		t.Fatalf("holds = %+v, want tv and anime held by kids and movies by films", sc.Holds)
	}
	if !sc.Holds["tv"].IgnoreForce || sc.Holds["movies"].IgnoreForce {
		t.Fatalf("IgnoreForce not carried: %+v", sc.Holds)
	}
	if paused, _, _ := h.rec.snapshot(); paused {
		t.Fatal("a category pause paused every download")
	}
	if _, ok := h.sched.HoldFor("documentaries"); ok {
		t.Fatal("another category is held")
	}
	if hd, ok := h.sched.HoldFor("Anime"); !ok || hd.RuleName != "Kids evening" {
		t.Fatalf("HoldFor(Anime) = %+v %v", hd, ok)
	}
	// Force-priority: through the rule that allows it, blocked by the one that does not.
	if _, blocked := h.sched.ForceBlocked(ctx, "tv"); blocked {
		t.Fatal("a forced job is blocked by a rule that lets it through")
	}
	if rule, blocked := h.sched.ForceBlocked(ctx, "movies"); !blocked || rule.ID != "films" {
		t.Fatalf("ForceBlocked(movies) = %+v %v", rule, blocked)
	}
	if _, blocked := h.sched.ForceBlocked(ctx, "documentaries"); blocked {
		t.Fatal("a forced job of another category is blocked")
	}

	// A manual resume of downloads outranks the rule until its next boundary.
	h.sched.Manual(DimDownloads)
	if got := h.scopes.get().Holds; len(got) != 0 {
		t.Fatalf("holds after a manual change: %+v", got)
	}
	h.idleTo("2026-12-09T19:00:00Z")
	if got := h.scopes.get().Holds; len(got) != 0 {
		t.Fatalf("a manual change was undone before the next boundary: %+v", got)
	}

	// The window ends: nothing is held, the next day it starts again.
	h.goTo("2026-12-09T22:00:00Z")
	if got := h.scopes.get().Holds; len(got) != 0 {
		t.Fatalf("holds after the window: %+v", got)
	}
	h.goTo("2026-12-10T18:00:00Z")
	if got := h.scopes.get().Holds; len(got) != 3 {
		t.Fatalf("the rule did not hold again the next day: %+v", got)
	}
}

// TestCategoryPauseRuleLaterRuleWins: for one category the rule later in the
// list wins, so a category resume ends a category pause.
func TestCategoryPauseRuleLaterRuleWins(t *testing.T) {
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		catRule("p", "Pause tv", "10:00", "", ActionPause, 0, true, "tv"),
		catRule("r", "Resume tv", "12:00", "", ActionResume, 0, true, "tv"),
	}}
	h := newHarness(t, utc("2026-12-09T11:00:00Z"), cfg)
	if len(h.scopes.get().Holds) != 1 {
		t.Fatalf("holds at 11:00: %+v", h.scopes.get().Holds)
	}
	h.goTo("2026-12-09T12:00:00Z")
	if len(h.scopes.get().Holds) != 0 {
		t.Fatalf("holds at 12:00: %+v", h.scopes.get().Holds)
	}
}

// TestCategoryBandwidthRule: GONZBD-144. A bandwidth rule scoped to categories
// caps those categories together and leaves the global limit to the others;
// the cap ends with its window and a global limit and a category cap hold at
// once.
// Fails if: the cap changes the global limit, is not shared by the rule's
// categories, ignores the schedule's boundaries, or a cap of 0 (no cap) is
// applied as a limit.
func TestCategoryBandwidthRule(t *testing.T) {
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		window("g", "Daytime", "08:00", "20:00", ActionBandwidth, 100*mb),
		catRule("c", "Series cap", "09:00", "17:00", ActionBandwidth, 5*mb, true, "tv", "anime"),
		catRule("z", "Films uncapped", "09:00", "17:00", ActionBandwidth, 0, true, "movies"),
	}}
	h := newHarness(t, utc("2026-12-09T07:00:00Z"), cfg)
	if _, limit, _ := h.rec.snapshot(); limit != 0 || len(h.scopes.get().Limits) != 0 {
		t.Fatalf("before the windows: global %d, scoped %+v", limit, h.scopes.get().Limits)
	}

	h.goTo("2026-12-09T09:00:00Z")
	if _, limit, _ := h.rec.snapshot(); limit != 100*mb {
		t.Fatalf("the global limit is %d, want the daytime 100 MB/s", limit)
	}
	sc := h.scopes.get()
	if len(sc.Limits) != 2 || sc.Limits["tv"].BytesPerSec != 5*mb || sc.Limits["anime"].RuleID != "c" || sc.Limits["tv"].RuleID != sc.Limits["anime"].RuleID {
		t.Fatalf("limits = %+v, want tv and anime sharing the 5 MB/s rule", sc.Limits)
	}
	if _, ok := sc.Limits["movies"]; ok {
		t.Fatal("a cap of 0 was applied as a limit")
	}
	if l, ok := h.sched.LimitFor("TV"); !ok || l.RuleName != "Series cap" {
		t.Fatalf("LimitFor(TV) = %+v %v", l, ok)
	}

	h.goTo("2026-12-09T17:00:00Z")
	if len(h.scopes.get().Limits) != 0 {
		t.Fatalf("caps after the window: %+v", h.scopes.get().Limits)
	}
	if _, limit, _ := h.rec.snapshot(); limit != 100*mb {
		t.Fatalf("global limit %d after the category window", limit)
	}
}

// TestEffectiveWeekWithCategories: GONZBD-144. The resolved week, the rules
// in force and the next change include category rules labelled with their
// categories, the global state is untouched by them, and the precedence
// manual > timed > rule still holds.
// Fails if: category rules are missing from the grid, the rules in force or
// the next change, are not labelled, paint the global state, or a manual
// change no longer outranks them.
func TestEffectiveWeekWithCategories(t *testing.T) {
	loc := mustLoc(t, "Europe/Brussels")
	cfg := Config{Timezone: "Europe/Brussels", Rules: []Rule{
		window("night", "Night pause", "23:00", "07:00", ActionPause, 0),
		catRule("kids", "Kids evening", "18:00", "21:00", ActionPause, 0, true, "tv", "anime"),
		catRule("cap", "Series cap", "12:00", "14:00", ActionBandwidth, 5*mb, true, "tv"),
	}}
	now := time.Date(2026, 12, 9, 17, 30, 0, 0, loc) // Wednesday
	eff := Resolve(cfg, now, now)

	// The week grid: Wednesday 19:00 carries the category pause, 13:00 the cap, 15:00 nothing.
	wed := eff.Grid[2]
	if wed.Day != "wed" {
		t.Fatalf("row 2 is %s", wed.Day)
	}
	scoped := func(h int) []ScopedCell { return wed.Hours[h].Scoped }
	if s := scoped(19); len(s) != 1 || s[0].State != StatePaused || s[0].RuleID != "kids" || !slices.Equal(s[0].Categories, []string{"tv", "anime"}) {
		t.Fatalf("19:00 scoped = %+v", s)
	}
	if s := scoped(13); len(s) != 1 || s[0].State != StateLimited || s[0].Limit != 5*mb || s[0].Categories[0] != "tv" {
		t.Fatalf("13:00 scoped = %+v", s)
	}
	if s := scoped(15); len(s) != 0 {
		t.Fatalf("15:00 scoped = %+v", s)
	}
	// Category rules never paint the global state: 19:00 stays full speed, 23:30 paused.
	if wed.Hours[19].State != StateFull || wed.Hours[19].RuleID == "kids" {
		t.Fatalf("19:00 global cell = %+v", wed.Hours[19])
	}
	if wed.Hours[23].State != StatePaused || wed.Hours[23].RuleID != "night" {
		t.Fatalf("23:00 global cell = %+v", wed.Hours[23])
	}

	// Now: 17:30, no category rule yet; the next change is the category rule starting at 18:00.
	if len(eff.Current.Scoped) != 0 || eff.Current.State != StateFull {
		t.Fatalf("current = %+v", eff.Current)
	}
	if eff.Next == nil || eff.Next.RuleID != "kids" || eff.Next.Kind != "start" || !slices.Equal(eff.Next.Categories, []string{"tv", "anime"}) ||
		eff.Next.At.In(loc).Hour() != 18 || eff.Next.EndsAt == nil || eff.Next.EndsAt.In(loc).Hour() != 21 {
		t.Fatalf("next = %+v", eff.Next)
	}

	// 19:00: the rule in force lists the category rule with its categories, and the next change is its end.
	later := time.Date(2026, 12, 9, 19, 0, 0, 0, loc)
	eff = Resolve(cfg, later, later)
	var in *InForce
	for i := range eff.InForce {
		if eff.InForce[i].RuleID == "kids" {
			in = &eff.InForce[i]
		}
	}
	if in == nil || !slices.Equal(in.Categories, []string{"tv", "anime"}) || in.Action != ActionPause || in.Until == nil || in.Until.In(loc).Hour() != 21 {
		t.Fatalf("in force = %+v", eff.InForce)
	}
	if len(eff.Current.Scoped) != 1 || eff.Current.Scoped[0].RuleName != "Kids evening" {
		t.Fatalf("current scoped = %+v", eff.Current.Scoped)
	}
	if eff.Next == nil || eff.Next.Kind != "end" || eff.Next.RuleID != "kids" || eff.Next.At.In(loc).Hour() != 21 {
		t.Fatalf("next after 19:00 = %+v", eff.Next)
	}

	// Precedence is unchanged: a manual change is listed as an override of the schedule, and with it
	// the category pause no longer holds (see TestCategoryPauseRule); a global rule still wins its dimension.
	h := newHarness(t, time.Date(2026, 12, 9, 19, 0, 0, 0, loc).UTC(), cfg)
	h.sched.Manual(DimDownloads)
	e, err := h.sched.Effective(context.Background(), later)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(e.Overrides, DimDownloads) || len(e.Current.Scoped) != 1 {
		t.Fatalf("effective with a manual override = %+v", e)
	}
	if len(h.scopes.get().Holds) != 0 {
		t.Fatalf("a manual change did not outrank the category pause: %+v", h.scopes.get().Holds)
	}
}

// TestVacationMode: GONZBD-145. Vacation mode puts everything at full speed,
// above every rule-based and timed pause and limit and above category rules,
// until the end of its last day, then switches itself off, tells the activity
// log through its hook and hands over to the rules again. A manual pause made
// during vacation still wins.
// Fails if: vacation leaves a rule's pause or limit, a timed pause or a
// category hold in force, overrides a manual pause, does not end by itself,
// ends without saying so, or leaves the rules unapplied afterwards.
func TestVacationMode(t *testing.T) {
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		window("night", "Night pause", "22:00", "06:00", ActionPause, 0),
		window("day", "Day limit", "06:00", "22:00", ActionBandwidth, 5*mb),
		catRule("kids", "Kids", "10:00", "20:00", ActionPause, 0, true, "tv"),
	}}
	h := newHarness(t, utc("2026-12-09T12:00:00Z"), cfg)
	ctx := context.Background()
	if _, limit, _ := h.rec.snapshot(); limit != 5*mb || len(h.scopes.get().Holds) != 1 {
		t.Fatalf("before vacation: limit %d, holds %+v", limit, h.scopes.get().Holds)
	}
	// A timed pause set by hand before vacation is overridden by it.
	if err := h.sets.SetPausedUntil(ctx, utc("2026-12-09T13:00:00Z")); err != nil {
		t.Fatal(err)
	}
	h.rec.PauseDownloads(true)
	h.sched.Manual(DimDownloads)

	if _, err := h.sched.SetOverrides(ctx, Overrides{Vacation: Vacation{Enabled: true, Until: "2026-12-11"}, WorkerPriority: DefaultOverrides().WorkerPriority}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "vacation to apply", func() bool {
		paused, limit, _ := h.rec.snapshot()
		return !paused && limit == 0 && len(h.scopes.get().Holds) == 0
	})
	if _, ok, _ := h.sets.PausedUntil(ctx); ok {
		t.Fatal("the timed pause survived vacation mode")
	}
	if _, blocked := h.sched.ForceBlocked(ctx, "tv"); blocked {
		t.Fatal("a rule blocks forcing during vacation")
	}
	if e, _ := h.sched.Effective(ctx, h.clock.Now()); e.Vacation == nil || e.Vacation.Until != "2026-12-11" {
		t.Fatalf("effective vacation = %+v", e.Vacation)
	}
	if o, _ := h.sched.Overrides(ctx); !o.Vacation.Active || o.Vacation.EndsAt == nil || !o.Vacation.EndsAt.Equal(utc("2026-12-12T00:00:00Z")) {
		t.Fatalf("overrides = %+v", o.Vacation)
	}

	// The night pause and the next morning's limit start; vacation holds against both.
	h.stepTo("2026-12-09T22:30:00Z")
	never(t, "a rule paused downloads during vacation", func() bool { p, _, _ := h.rec.snapshot(); return p })
	h.stepTo("2026-12-10T07:00:00Z")
	never(t, "a rule limited the speed during vacation", func() bool { _, l, _ := h.rec.snapshot(); return l != 0 })

	// A manual pause during vacation wins over it.
	h.sched.Manual(DimDownloads)
	h.rec.PauseDownloads(true)
	h.stepTo("2026-12-10T22:00:00Z")
	never(t, "vacation overrode a manual pause", func() bool { p, _, _ := h.rec.snapshot(); return !p })

	// The last day passes: it switches itself off, says so, and the rules take over (night pause, limit).
	h.stepTo("2026-12-12T00:00:00Z")
	select {
	case until := <-h.ended:
		if until != "2026-12-11" {
			t.Fatalf("ended reported %q", until)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("vacation mode ended without telling the activity log")
	}
	o, err := h.repo.Overrides(ctx)
	if err != nil || o.Vacation.Enabled || o.Vacation.Until != "" {
		t.Fatalf("vacation still stored after its end: %+v %v", o.Vacation, err)
	}
	eventually(t, "the rules to take over", func() bool { p, _, _ := h.rec.snapshot(); return p })
	// 2026-12-12 00:00 is inside the night pause window.
	h.stepTo("2026-12-12T08:00:00Z")
	eventually(t, "the day limit", func() bool { p, l, _ := h.rec.snapshot(); return !p && l == 5*mb })
}

// TestVacationEndsWhileDown: a vacation whose last day passed while gonzbd was
// down is switched off at start, and says so.
func TestVacationEndsWhileDown(t *testing.T) {
	h := newHarness(t, utc("2026-12-09T12:00:00Z"), Config{Timezone: "UTC"})
	ctx := context.Background()
	if err := h.repo.SaveOverrides(ctx, Overrides{Vacation: Vacation{Enabled: true, Until: "2026-12-05"}, WorkerPriority: DefaultOverrides().WorkerPriority}); err != nil {
		t.Fatal(err)
	}
	if err := h.sched.LoadOverrides(ctx); err != nil { // what a start does
		t.Fatal(err)
	}
	h.sched.Reapply(DimDownloads)
	select {
	case until := <-h.ended:
		if until != "2026-12-05" {
			t.Fatalf("ended reported %q", until)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("an expired vacation was not switched off")
	}
}

// TestLowDiskPause: GONZBD-145. The free-space threshold is stored, read back
// after a restart, applied from a cached copy the engine can poll, and
// refused when it is not a size.
// Fails if: the threshold is lost, the cache lags the stored value, or a
// negative or absurd threshold is accepted.
func TestLowDiskPause(t *testing.T) {
	h := newHarness(t, utc("2026-12-09T12:00:00Z"), Config{Timezone: "UTC"})
	ctx := context.Background()
	if h.sched.DiskFloor() != 0 {
		t.Fatalf("default floor %d, want off", h.sched.DiskFloor())
	}
	o := DefaultOverrides()
	o.LowDisk.MinFreeBytes = 50 << 30
	got, err := h.sched.SetOverrides(ctx, o)
	if err != nil || got.LowDisk.MinFreeBytes != 50<<30 {
		t.Fatalf("stored %+v, %v", got.LowDisk, err)
	}
	if h.sched.DiskFloor() != 50<<30 {
		t.Fatalf("cached floor %d", h.sched.DiskFloor())
	}
	// A fresh scheduler on the same store (a restart) reads it back before it runs.
	s2 := New(Options{Repo: h.repo, Apply: h.rec})
	if err := s2.LoadOverrides(ctx); err != nil || s2.DiskFloor() != 50<<30 {
		t.Fatalf("after a restart the floor is %d (%v)", s2.DiskFloor(), err)
	}
	for _, bad := range []int64{-1, 1 << 60} {
		o.LowDisk.MinFreeBytes = bad
		if _, err := h.sched.SetOverrides(ctx, o); err == nil {
			t.Fatalf("threshold %d accepted", bad)
		}
	}
	if h.sched.DiskFloor() != 50<<30 {
		t.Fatal("a refused threshold changed the stored one")
	}
	o.LowDisk.MinFreeBytes = 0
	if _, err := h.sched.SetOverrides(ctx, o); err != nil || h.sched.DiskFloor() != 0 {
		t.Fatalf("switching the check off: %v, floor %d", err, h.sched.DiskFloor())
	}
}

// TestWorkerPriorityWindowClock: the window is read in the schedule's zone,
// is open at its start and closed at its end, runs overnight when until is
// before from, and is closed while switched off.
func TestWorkerPriorityWindowClock(t *testing.T) {
	loc := mustLoc(t, "Europe/Brussels")
	w := DefaultOverrides().WorkerPriority
	if w.Nice != 15 || w.From != "08:00" || w.Until != "23:00" || w.Enabled {
		t.Fatalf("defaults = %+v", w)
	}
	w.Enabled = true
	at := func(h, m int) time.Time { return time.Date(2026, 7, 1, h, m, 0, 0, loc) }
	for _, c := range []struct {
		h, m int
		in   bool
	}{{7, 59, false}, {8, 0, true}, {12, 0, true}, {22, 59, true}, {23, 0, false}, {3, 0, false}} {
		if n, in := w.NiceAt(at(c.h, c.m), loc); in != c.in || (in && n != 15) {
			t.Errorf("%02d:%02d: nice %d in %v, want in %v", c.h, c.m, n, in, c.in)
		}
	}
	if _, in := w.NiceAt(time.Date(2026, 7, 1, 7, 0, 0, 0, time.UTC), loc); !in {
		t.Error("07:00 UTC is 09:00 in Brussels, inside the window")
	}
	night := WorkerPriority{Enabled: true, Nice: 10, From: "22:00", Until: "06:00"}
	for _, c := range []struct {
		h  int
		in bool
	}{{21, false}, {22, true}, {2, true}, {5, true}, {6, false}} {
		if _, in := night.NiceAt(at(c.h, 0), loc); in != c.in {
			t.Errorf("overnight %02d:00: in %v, want %v", c.h, in, c.in)
		}
	}
	w.Enabled = false
	if _, in := w.NiceAt(at(12, 0), loc); in {
		t.Error("a switched-off window is open")
	}
}

// TestOverridesValidation: bad overrides are refused with the field named.
func TestOverridesValidation(t *testing.T) {
	now := utc("2026-12-09T12:00:00Z")
	base := DefaultOverrides()
	cases := map[string]struct {
		mod   func(*Overrides)
		field string
	}{
		"no date":        {func(o *Overrides) { o.Vacation = Vacation{Enabled: true} }, "vacation.until"},
		"bad date":       {func(o *Overrides) { o.Vacation = Vacation{Enabled: true, Until: "next week"} }, "vacation.until"},
		"past date":      {func(o *Overrides) { o.Vacation = Vacation{Enabled: true, Until: "2026-12-08"} }, "vacation.until"},
		"too far":        {func(o *Overrides) { o.Vacation = Vacation{Enabled: true, Until: "2030-01-01"} }, "vacation.until"},
		"nice 0":         {func(o *Overrides) { o.WorkerPriority.Nice = 0 }, "worker_priority.nice"},
		"nice 20":        {func(o *Overrides) { o.WorkerPriority.Nice = 20 }, "worker_priority.nice"},
		"bad from":       {func(o *Overrides) { o.WorkerPriority.From = "8am" }, "worker_priority.from"},
		"equal ends":     {func(o *Overrides) { o.WorkerPriority.Until = o.WorkerPriority.From }, "worker_priority.until"},
		"negative floor": {func(o *Overrides) { o.LowDisk.MinFreeBytes = -5 }, "low_disk.min_free_bytes"},
	}
	for name, c := range cases {
		o := base
		c.mod(&o)
		_, err := o.Validate(now, time.UTC)
		var ve *ValidationError
		if err == nil || !asValidation(err, &ve) || ve.Field != c.field {
			t.Errorf("%s: err %v, want a %s error", name, err, c.field)
		}
	}
	// Today is a valid last day; a disabled vacation keeps no date.
	o := base
	o.Vacation = Vacation{Enabled: true, Until: "2026-12-09"}
	if _, err := o.Validate(now, time.UTC); err != nil {
		t.Errorf("today as the last day: %v", err)
	}
	o.Vacation = Vacation{Enabled: false, Until: "2026-12-20"}
	if got, err := o.Validate(now, time.UTC); err != nil || got.Vacation.Until != "" {
		t.Errorf("disabled vacation: %+v %v", got.Vacation, err)
	}
}

func asValidation(err error, target **ValidationError) bool {
	ve, ok := err.(*ValidationError) //nolint:errorlint // Validate returns it unwrapped
	if ok {
		*target = ve
	}
	return ok
}
