package schedule

import (
	"context"
	"testing"
)

func seedRule(id, from, until string) Rule {
	r := rule(id, ActionPauseSeeding, from)
	r.Until = until
	return r
}

func (h *harness) seedingPaused() bool {
	h.t.Helper()
	v, err := h.sets.SeedingPaused(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return v
}

// TestPauseSeedingRule: a pause_seeding rule validates (it needs an end and takes no value, percent,
// target or categories), stops uploading in its window, leaves the downloads alone and lets uploading
// go on at the end.
// Fails if: a bad rule is accepted, uploading is not paused in the window or not resumed after it, or
// the downloads' pause moves.
func TestPauseSeedingRule(t *testing.T) {
	bad := map[string]func(*Rule){
		"no end":     func(r *Rule) { r.Until = "" },
		"a value":    func(r *Rule) { v := int64(1); r.Value = &v },
		"a target":   func(r *Rule) { r.Target = "torrent" },
		"categories": func(r *Rule) { r.Categories = []string{"tv"} },
	}
	for name, mod := range bad {
		r := seedRule("x", "08:00", "09:00")
		mod(&r)
		if _, err := Normalize(r, "rules[0]"); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if r, err := Normalize(seedRule("x", "22:00", "07:00"), "rules[0]"); err != nil || r.Dimension() != DimSeeding {
		t.Fatalf("a good rule: dimension %q, %v", r.Dimension(), err)
	}
	h := newHarness(t, utc("2026-07-01T21:00:00Z"), Config{Timezone: "UTC", Rules: []Rule{seedRule("s", "22:00", "07:00")}})
	if h.seedingPaused() {
		t.Fatal("21:00: uploading is paused before the window")
	}
	h.goTo("2026-07-01T22:00:00Z")
	if !h.seedingPaused() {
		t.Error("22:00: uploading is not paused in the window")
	}
	if paused, _, _ := h.rec.snapshot(); paused {
		t.Error("22:00: the downloads are paused too")
	}
	h.goTo("2026-07-02T07:00:00Z")
	if h.seedingPaused() {
		t.Error("07:00: uploading is still paused after the window")
	}
}

// TestPauseSeedingRuleKeepsManualPause: a pause set by hand before the window stays after it (the rule
// does not take it over); a hand resume inside the window holds until the next boundary and is not
// undone; a hand pause inside the window outlives it.
// Fails if: the end of the window lifts a pause of the user's, or the schedule pauses again what the
// user resumed.
func TestPauseSeedingRuleKeepsManualPause(t *testing.T) {
	ctx := context.Background()
	cfg := Config{Timezone: "UTC", Rules: []Rule{seedRule("s", "22:00", "07:00")}}

	t.Run("before the window", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-01T21:00:00Z"), cfg)
		if err := h.sets.SetSeedingPaused(ctx, true); err != nil {
			t.Fatal(err)
		}
		h.goTo("2026-07-01T22:00:00Z")
		h.goTo("2026-07-02T07:00:00Z")
		if !h.seedingPaused() {
			t.Error("07:00: the pause of the user was lifted by the end of the window")
		}
	})
	t.Run("resumed by hand in the window", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-01T21:00:00Z"), cfg)
		h.goTo("2026-07-01T22:00:00Z")
		if !h.seedingPaused() {
			t.Fatal("22:00: not paused")
		}
		if err := h.sets.SetSeedingPaused(ctx, false); err != nil { // what PUT /status does
			t.Fatal(err)
		}
		if err := h.sets.ReleaseScheduledSeeding(ctx); err != nil {
			t.Fatal(err)
		}
		h.sched.Manual(DimSeeding)
		h.idleTo("2026-07-02T03:00:00Z")
		if h.seedingPaused() {
			t.Error("03:00: the schedule paused again what the user resumed")
		}
		h.goTo("2026-07-02T07:00:00Z")
		if h.seedingPaused() {
			t.Error("07:00: paused")
		}
	})
	t.Run("paused by hand in the window", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-01T21:00:00Z"), cfg)
		h.goTo("2026-07-01T22:00:00Z")
		if err := h.sets.ReleaseScheduledSeeding(ctx); err != nil { // the user pauses it themselves
			t.Fatal(err)
		}
		h.sched.Manual(DimSeeding)
		h.goTo("2026-07-02T07:00:00Z")
		if !h.seedingPaused() {
			t.Error("07:00: the pause the user took over was lifted")
		}
	})
}

// TestEffectiveWeekShowsPauseSeeding: the effective week lists the action with its window: the rule in
// force with its since and until, the next end, and the hours of the grid, whose own state stays that
// of the downloads.
// Fails if the rule is missing from in_force, next or the grid, or the grid state moves.
func TestEffectiveWeekShowsPauseSeeding(t *testing.T) {
	c, err := Validate(Config{Timezone: "UTC", Rules: []Rule{seedRule("s", "22:00", "07:00")}})
	if err != nil {
		t.Fatal(err)
	}
	now := utc("2026-07-01T23:00:00Z") // a Wednesday
	e := Resolve(c, now, now)
	if len(e.InForce) != 1 || e.InForce[0].Dimension != DimSeeding || e.InForce[0].Action != ActionPauseSeeding ||
		e.InForce[0].Until == nil || !e.InForce[0].Until.Equal(utc("2026-07-02T07:00:00Z")) {
		t.Fatalf("in force %+v, want the pause_seeding rule until 07:00", e.InForce)
	}
	if e.Next == nil || e.Next.Action != ActionPauseSeeding || e.Next.Kind != "end" {
		t.Errorf("next %+v, want the end of the rule", e.Next)
	}
	if !e.Current.SeedingPaused || e.Current.State != StateFull {
		t.Errorf("current %+v", e.Current)
	}
	wed := e.Grid[2]
	for h, want := range map[int]bool{12: false, 21: false, 22: true, 23: true} {
		if wed.Hours[h].SeedingPaused != want || wed.Hours[h].State != StateFull {
			t.Errorf("wednesday %02d:00 = %+v, want seeding_paused %v and full", h, wed.Hours[h], want)
		}
	}
}
