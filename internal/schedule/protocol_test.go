package schedule

import (
	"context"
	"errors"
	"testing"

	"github.com/piwi3910/gonzo/internal/settings"
)

func target(id, clock, tgt string, v int64) Rule {
	r := bw(id, clock, v)
	r.Target = tgt
	r.Until = "20:00" // a window, so that nothing of the day before holds at 07:00
	return r
}

// TestScheduleProtocolLimit covers GONZBD-251: a rule sets the limit of one protocol group or of the
// BitTorrent upload and nothing else, ends back at unlimited, and a rule switches the alternative
// speeds on for its window.
// Fails if: a rule with a target changes the global limit or another target, a limit is not applied
// at its boundary or not lifted at the end of its window, the alternative speeds are not on inside
// the window of an alt_speed rule (or stay on after it), the effective limit does not use the
// alternative values while they are on, or a rule with a bad target, a percent, categories or a value
// on the alternative action is accepted.
func TestScheduleProtocolLimit(t *testing.T) {
	ctx := context.Background()
	altOn := Rule{ID: "alt", Days: dayNames, Time: "10:00", Until: "12:00", Action: ActionAltSpeed}
	usenet := target("u", "08:00", settings.TargetUsenet, 2_000_000)
	usenet.Until = "18:00"
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		bw("global", "00:00", 9_000_000),
		usenet,
		target("d", "09:00", settings.TargetDirect, 1_000_000),
		target("t", "08:00", settings.TargetTorrent, 700_000),
		target("up", "08:00", settings.TargetTorrentUp, 300_000),
		altOn,
	}}
	h := newHarness(t, utc("2026-07-01T07:00:00Z"), cfg)
	limits := func() (settings.SpeedState, int64) {
		t.Helper()
		s, err := h.sets.SpeedState(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, global, _ := h.rec.snapshot()
		return s, global
	}

	s, global := limits()
	if global != 9_000_000 || s.Limits.Usenet != 0 || s.Limits.Direct != 0 || s.Limits.Torrent != 0 || s.AltActive {
		t.Fatalf("07:00: global %d, state %+v, want only the global limit set", global, s)
	}
	if err := h.sets.SetAltLimit(ctx, settings.TargetGlobal, 500_000); err != nil {
		t.Fatal(err)
	}
	if err := h.sets.SetAltLimit(ctx, settings.TargetTorrent, 100_000); err != nil {
		t.Fatal(err)
	}

	h.goTo("2026-07-01T08:00:00Z")
	s, global = limits()
	if s.Limits.Usenet != 2_000_000 || s.Limits.Torrent != 700_000 || s.Limits.TorrentUp != 300_000 || s.Limits.Direct != 0 {
		t.Errorf("08:00: limits %+v, want usenet 2000000, torrent 700000, torrent_up 300000, direct none", s.Limits)
	}
	if global != 9_000_000 || s.Limits.Global != 9_000_000 {
		t.Errorf("08:00: the global limit is %d (stored %d), a rule with a target must not change it", global, s.Limits.Global)
	}

	h.goTo("2026-07-01T09:00:00Z")
	if s, _ = limits(); s.Limits.Direct != 1_000_000 || s.Limits.Usenet != 2_000_000 {
		t.Errorf("09:00: limits %+v, want direct 1000000 and usenet still 2000000", s.Limits)
	}

	h.goTo("2026-07-01T10:00:00Z")
	s, _ = limits()
	if !s.AltActive {
		t.Fatal("10:00: the alternative speeds are not on inside the window of the alt_speed rule")
	}
	eff := s.Effective()
	if eff.Global != 500_000 || eff.Torrent != 100_000 || eff.Usenet != 500_000 || eff.Direct != 500_000 || eff.TorrentUp != 300_000 {
		t.Errorf("10:00: effective %+v, want the global alternative 500000 over everything and torrent 100000", eff)
	}

	h.goTo("2026-07-01T12:00:00Z")
	if s, _ = limits(); s.AltActive || s.Effective().Torrent != 700_000 {
		t.Errorf("12:00: alt %v, effective %+v, want the normal limits back", s.AltActive, s.Effective())
	}

	h.goTo("2026-07-01T18:00:00Z") // the end of the usenet window: back to unlimited
	if s, _ = limits(); s.Limits.Usenet != 0 || s.Limits.Direct != 1_000_000 {
		t.Errorf("18:00: limits %+v, want usenet lifted and direct kept", s.Limits)
	}

	// A hand change of one limit holds until its own rule starts again, the other limits go on.
	h.sched.Manual(DimProtocolLimit(settings.TargetDirect))
	if err := h.sets.SetTargetLimit(ctx, settings.TargetDirect, 42); err != nil {
		t.Fatal(err)
	}
	st, err := h.sched.State(ctx)
	if err != nil || len(st.Overrides) != 1 || st.Overrides[0] != "bandwidth.direct" {
		t.Errorf("overrides %v (%v), want bandwidth.direct", st.Overrides, err)
	}

	bad := map[string]Rule{
		"unknown target": func() Rule { r := target("x", "08:00", "ftp", 1); return r }(),
		"percent on target": func() Rule {
			r := target("x", "08:00", settings.TargetUsenet, 0)
			r.Value = nil
			p := 50
			r.Percent = &p
			return r
		}(),
		"categories": func() Rule {
			r := target("x", "08:00", settings.TargetUsenet, 1)
			r.Categories = []string{"tv"}
			return r
		}(),
		"value on alt_speed": func() Rule { r := altOn; v := int64(5); r.Value = &v; return r }(),
		"target on pause":    func() Rule { r := rule("x", ActionPause, "08:00"); r.Target = settings.TargetUsenet; return r }(),
	}
	for name, r := range bad {
		if _, err := Normalize(r, "rules[0]"); err == nil {
			t.Errorf("%s was accepted", name)
		} else {
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Errorf("%s: %v is not a ValidationError", name, err)
			}
		}
	}
	if r, err := Normalize(target("g", "08:00", settings.TargetGlobal, 5), "rules[0]"); err != nil || r.Target != "" {
		t.Errorf("target global = %q (%v), want the empty target of the global limit", r.Target, err)
	}
}

// TestScheduleBandwidthTargetNewProtocols covers GONZBD-306: a bandwidth rule with target debrid, http
// or remote validates, sets the limit of that protocol and nothing else at its boundary, lifts it when
// its window ends, records that a rule set it, and the alternative speeds still replace it while they
// are on.
// Fails if: one of the three targets is refused, a rule changes another target or the global limit,
// the limit is not lifted at the end of the window, it is not reported as set by a rule, or an
// alternative value does not override it.
func TestScheduleBandwidthTargetNewProtocols(t *testing.T) {
	ctx := context.Background()
	for _, tgt := range []string{settings.TargetDebrid, settings.TargetHTTP, settings.TargetRemote} {
		if r, err := Normalize(target("v", "08:00", tgt, 1), "rules[0]"); err != nil || r.Dimension() != "bandwidth."+tgt {
			t.Fatalf("target %s: dimension %q, %v", tgt, r.Dimension(), err)
		}
	}
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		target("d", "08:00", settings.TargetDebrid, 300_000),
		target("h", "08:00", settings.TargetHTTP, 200_000),
		target("r", "09:00", settings.TargetRemote, 100_000),
		{ID: "alt", Days: dayNames, Time: "10:00", Until: "11:00", Action: ActionAltSpeed},
	}}
	h := newHarness(t, utc("2026-07-01T07:00:00Z"), cfg)
	state := func() settings.SpeedState {
		t.Helper()
		s, err := h.sets.SpeedState(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if err := h.sets.SetAltLimit(ctx, settings.TargetHTTP, 50_000); err != nil {
		t.Fatal(err)
	}

	h.goTo("2026-07-01T08:00:00Z")
	s := state()
	if s.Limits.Debrid != 300_000 || s.Limits.HTTP != 200_000 || s.Limits.Remote != 0 || s.Limits.Direct != 0 || s.Limits.Global != 0 {
		t.Errorf("08:00: limits %+v, want debrid 300000, http 200000 and nothing else", s.Limits)
	}
	if src := s.EffectiveSources(); src[settings.TargetDebrid] != settings.SourceRule || src[settings.TargetRemote] != settings.SourceNone {
		t.Errorf("08:00: sources %v, want debrid set by a rule and remote none", src)
	}
	h.goTo("2026-07-01T09:00:00Z")
	if s = state(); s.Limits.Remote != 100_000 || s.Limits.HTTP != 200_000 {
		t.Errorf("09:00: limits %+v, want remote 100000 and http kept", s.Limits)
	}
	h.goTo("2026-07-01T10:00:00Z")
	if eff := state().Effective(); eff.HTTP != 50_000 || eff.Debrid != 300_000 {
		t.Errorf("10:00: effective %+v, want the alternative http limit 50000 over the rule's and debrid 300000", eff)
	}
	if src := state().EffectiveSources(); src[settings.TargetHTTP] != settings.SourceAlt {
		t.Errorf("10:00: http source %q, want alt", src[settings.TargetHTTP])
	}
	h.goTo("2026-07-01T20:00:00Z") // every window has ended
	if s = state(); s.Limits.Debrid != 0 || s.Limits.HTTP != 0 || s.Limits.Remote != 0 || s.AltActive {
		t.Errorf("20:00: limits %+v alt %v, want every limit lifted", s.Limits, s.AltActive)
	}
}
