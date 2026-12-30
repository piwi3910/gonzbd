package schedule

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// protoRecorder is the job side of the protocol pauses: it notes which kinds were paused and resumed.
type protoRecorder struct {
	mu              sync.Mutex
	paused, resumed []job.Kind
}

func (p *protoRecorder) PauseProtocolRuns(_ context.Context, k []job.Kind) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.paused = append(p.paused, k...)
	return 0, nil
}

func (p *protoRecorder) ResumeProtocolRuns(_ context.Context, k []job.Kind) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resumed = append(p.resumed, k...)
	return 0, nil
}

func (p *protoRecorder) snapshot() (paused, resumed []job.Kind) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.paused), slices.Clone(p.resumed)
}

// pauseRule is a pause rule for one protocol over a window.
func pauseRule(id, tgt, from, until string) Rule {
	r := rule(id, ActionPause, from)
	r.Until, r.Target = until, tgt
	return r
}

// pausedNow lists the protocols the user-visible setting holds paused, in kind order.
func (h *harness) pausedNow() []job.Kind {
	h.t.Helper()
	cur, err := h.sets.ProtocolsPaused(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	var out []job.Kind
	for _, k := range job.AllKinds {
		if _, ok := cur[k]; ok {
			out = append(out, k)
		}
	}
	return out
}

// TestRuleTargetPauseResume: a pause or resume rule takes a protocol (a job kind) as its target,
// "global" and "" stay the rule for every download, and the dimension of a rule with a target is its
// own so it never competes with the global pause.
// Fails if: a kind is refused, an unknown protocol or a bandwidth target is accepted, a rule with a
// target and categories is accepted, or the dimension of the rule is the global downloads switch.
func TestRuleTargetPauseResume(t *testing.T) {
	for _, k := range job.AllKinds {
		for _, action := range []string{ActionPause, ActionResume} {
			r := rule("x", action, "08:00")
			r.Target = string(k)
			got, err := Normalize(r, "rules[0]")
			if err != nil {
				t.Errorf("%s %s: %v", action, k, err)
				continue
			}
			if got.Dimension() != DimProtocolPause(string(k)) || got.Dimension() == DimDownloads {
				t.Errorf("%s %s: dimension %q", action, k, got.Dimension())
			}
		}
	}
	r := rule("g", ActionPause, "08:00")
	r.Target = "global"
	if got, err := Normalize(r, "rules[0]"); err != nil || got.Target != "" || got.Dimension() != DimDownloads {
		t.Errorf("target global: %q, %q, %v; want the global pause", got.Target, got.Dimension(), err)
	}
	for name, mod := range map[string]func(*Rule){
		"unknown protocol":  func(r *Rule) { r.Target = "ftp" },
		"a bandwidth group": func(r *Rule) { r.Target = "usenet" },
		"categories":        func(r *Rule) { r.Target = "remote"; r.Categories = []string{"tv"} },
	} {
		r := rule("x", ActionPause, "08:00")
		mod(&r)
		if _, err := Normalize(r, "rules[0]"); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// TestRuleTargetInvalidForOtherActions: only the bandwidth, pause and resume actions take a target.
// Fails if a post-processing, alt_speed, disable_server or refresh_passwords rule keeps a target.
func TestRuleTargetInvalidForOtherActions(t *testing.T) {
	for _, action := range []string{ActionPausePostProcess, ActionResumePostProcess, ActionAltSpeed, ActionDisableServer, ActionRefreshPasswords} {
		r := rule("x", action, "08:00")
		r.Until, r.Target = "09:00", "remote"
		if action == ActionRefreshPasswords {
			r.Until = ""
		}
		if action == ActionDisableServer {
			r.Servers = []string{"s1"}
		}
		if _, err := Normalize(r, "rules[0]"); err == nil {
			t.Errorf("%s with a target was accepted", action)
		}
	}
}

// TestScheduledProtocolPause: while the window of a rule is open only its protocol is paused, the
// others and the global pause are untouched; at its end the schedule resumes what it paused. A
// protocol the user paused by hand is never resumed by a rule, before or during the window, and a
// hand change during the window is not undone at its end.
// Fails if: another protocol or the global pause moves, the protocol is not resumed at the end, a
// pause by hand is lifted by the window's end, a hand resume is paused again before the next
// boundary, or a hand pause set during the window is lifted at its end.
func TestScheduledProtocolPause(t *testing.T) {
	ctx := context.Background()
	window := Config{Timezone: "UTC", Rules: []Rule{pauseRule("off", "remote", "22:00", "07:00")}}
	kinds := func(k ...job.Kind) []job.Kind { return k }

	t.Run("pauses one protocol for the window and resumes it", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-01T21:00:00Z"), window)
		if got := h.pausedNow(); len(got) != 0 {
			t.Fatalf("21:00: paused %v, want none", got)
		}
		h.goTo("2026-07-01T22:00:00Z")
		if got := h.pausedNow(); !slices.Equal(got, kinds(job.KindRemote)) {
			t.Fatalf("22:00: paused %v, want only remote", got)
		}
		if p, _ := h.pj.snapshot(); !slices.Equal(p, kinds(job.KindRemote)) {
			t.Errorf("22:00: jobs paused for %v, want remote", p)
		}
		if paused, _, _ := h.rec.snapshot(); paused {
			t.Error("22:00: the global pause is set; a rule with a target must leave it alone")
		}
		h.goTo("2026-07-02T07:00:00Z")
		if got := h.pausedNow(); len(got) != 0 {
			t.Errorf("07:00: paused %v, want none", got)
		}
		if _, r := h.pj.snapshot(); !slices.Equal(r, kinds(job.KindRemote)) {
			t.Errorf("07:00: jobs resumed for %v, want remote", r)
		}
	})

	t.Run("a pause by hand before the window stays after it", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-01T21:00:00Z"), window)
		if err := h.sets.SetProtocolsPaused(ctx, map[job.Kind]time.Time{job.KindRemote: {}, job.KindTorrent: {}}); err != nil {
			t.Fatal(err)
		}
		h.goTo("2026-07-01T22:00:00Z")
		if p, _ := h.pj.snapshot(); len(p) != 0 {
			t.Errorf("22:00: the rule paused jobs of %v although remote was paused already", p)
		}
		h.goTo("2026-07-02T07:00:00Z")
		if got := h.pausedNow(); !slices.Equal(got, kinds(job.KindRemote, job.KindTorrent)) {
			t.Errorf("07:00: paused %v, want the pauses of the user (remote, torrent) kept", got)
		}
		if _, r := h.pj.snapshot(); len(r) != 0 {
			t.Errorf("07:00: jobs resumed for %v, want none", r)
		}
	})

	t.Run("a hand resume during the window holds until the end and is not undone", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-01T21:00:00Z"), window)
		h.goTo("2026-07-01T22:00:00Z")
		// What PUT /status does: the setting changes, the schedule's claim is released and it is told.
		if err := h.sets.SetProtocolsPaused(ctx, map[job.Kind]time.Time{}); err != nil {
			t.Fatal(err)
		}
		if err := h.sets.ReleaseScheduledPause(ctx, job.KindRemote); err != nil {
			t.Fatal(err)
		}
		h.sched.Manual(DimProtocolPause("remote"))
		h.idleTo("2026-07-02T03:00:00Z")
		if got := h.pausedNow(); len(got) != 0 {
			t.Errorf("03:00: paused %v, want the hand resume to hold", got)
		}
		if st, err := h.sched.State(ctx); err != nil || !slices.Contains(st.Overrides, DimProtocolPause("remote")) {
			t.Errorf("overrides %v (%v), want protocolpause.remote", st.Overrides, err)
		}
		h.goTo("2026-07-02T07:00:00Z")
		if got := h.pausedNow(); len(got) != 0 {
			t.Errorf("07:00: paused %v, want none", got)
		}
	})

	t.Run("a hand pause during the window is the user's and outlives it", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-01T21:00:00Z"), window)
		h.goTo("2026-07-01T22:00:00Z")
		// The user lifts the pause and sets it again, as two requests: the second makes it theirs.
		if err := h.sets.ReleaseScheduledPause(ctx, job.KindRemote); err != nil {
			t.Fatal(err)
		}
		h.sched.Manual(DimProtocolPause("remote"))
		h.goTo("2026-07-02T07:00:00Z")
		if got := h.pausedNow(); !slices.Equal(got, kinds(job.KindRemote)) {
			t.Errorf("07:00: paused %v, want the pause of the user kept", got)
		}
	})

	t.Run("the pause survives a restart inside the window and ends at its end", func(t *testing.T) {
		h := newHarness(t, utc("2026-07-02T01:00:00Z"), window) // starts inside the window
		if got := h.pausedNow(); !slices.Equal(got, kinds(job.KindRemote)) {
			t.Fatalf("01:00 at start: paused %v, want remote", got)
		}
		h.goTo("2026-07-02T07:00:00Z")
		if got := h.pausedNow(); len(got) != 0 {
			t.Errorf("07:00: paused %v, want none", got)
		}
	})
}

// TestRuleOverlapWithTargets: rules for one protocol overlap by the same rule as before (the later
// one in the list wins), rules for different protocols never compete, and the effective schedule
// names the loser.
// Fails if: the earlier rule wins, a rule for another protocol is shadowed by it, or the loser is
// missing from the rule in force.
func TestRuleOverlapWithTargets(t *testing.T) {
	cfg := Config{Timezone: "UTC", Rules: []Rule{
		pauseRule("night", "remote", "22:00", "07:00"),
		func() Rule { r := rule("lull", ActionResume, "01:00"); r.Until, r.Target = "03:00", "remote"; return r }(),
		pauseRule("tor", "torrent", "23:00", "05:00"),
	}}
	c, err := Validate(cfg)
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) Effective { return Resolve(c, utc(s), utc(s)) }
	in := func(e Effective, dim string) *InForce {
		for i := range e.InForce {
			if e.InForce[i].Dimension == dim {
				return &e.InForce[i]
			}
		}
		return nil
	}

	e := at("2026-07-02T02:00:00Z") // 02:00: the later resume rule wins over the pause
	r := in(e, DimProtocolPause("remote"))
	if r == nil || r.RuleID != "lull" || r.Action != ActionResume || !slices.Equal(r.Shadowed, []string{"night"}) {
		t.Fatalf("02:00 remote: %+v, want lull winning and night reported as the loser", r)
	}
	if tr := in(e, DimProtocolPause("torrent")); tr == nil || tr.RuleID != "tor" || len(tr.Shadowed) != 0 {
		t.Errorf("02:00 torrent: %+v, want tor in force with nothing shadowed", tr)
	}
	e = at("2026-07-02T04:00:00Z") // the resume rule ended: the pause holds again
	if r = in(e, DimProtocolPause("remote")); r == nil || r.RuleID != "night" || len(r.Shadowed) != 0 {
		t.Errorf("04:00 remote: %+v, want night back in force", r)
	}

	// The scheduler follows: paused at 22:00, resumed at 01:00, paused again at 03:00, resumed at 07:00.
	h := newHarness(t, utc("2026-07-01T21:00:00Z"), c)
	for _, step := range []struct {
		at   string
		want []job.Kind
	}{
		{"2026-07-01T22:00:00Z", []job.Kind{job.KindRemote}},
		{"2026-07-01T23:00:00Z", []job.Kind{job.KindRemote, job.KindTorrent}},
		{"2026-07-02T01:00:00Z", []job.Kind{job.KindTorrent}},
		{"2026-07-02T03:00:00Z", []job.Kind{job.KindRemote, job.KindTorrent}},
		{"2026-07-02T05:00:00Z", []job.Kind{job.KindRemote}},
		{"2026-07-02T07:00:00Z", nil},
	} {
		h.goTo(step.at)
		if got := h.pausedNow(); !slices.Equal(got, step.want) {
			t.Errorf("%s: paused %v, want %v", step.at, got, step.want)
		}
	}
}

// TestEffectiveWeekShowsTarget: the effective week names the protocol of each pause or resume rule:
// in the rule in force, in the next change and in the hours of the grid.
// Fails if the target is missing from any of the three, or the global state of the grid moves.
func TestEffectiveWeekShowsTarget(t *testing.T) {
	c, err := Validate(Config{Timezone: "UTC", Rules: []Rule{pauseRule("off", "remote", "22:00", "07:00")}})
	if err != nil {
		t.Fatal(err)
	}
	now := utc("2026-07-01T23:00:00Z") // a Wednesday
	e := Resolve(c, now, now)
	if len(e.InForce) != 1 || e.InForce[0].Target != "remote" || e.InForce[0].Action != ActionPause {
		t.Fatalf("in force %+v, want the pause of remote", e.InForce)
	}
	if e.Next == nil || e.Next.Target != "remote" || e.Next.Kind != "end" {
		t.Errorf("next %+v, want the end of the remote pause", e.Next)
	}
	if len(e.Current.Protocols) != 1 || e.Current.Protocols[0] != (ProtocolCell{Target: "remote", State: StatePaused, RuleID: "off", RuleName: "Rule 1"}) {
		t.Errorf("current protocols %+v", e.Current.Protocols)
	}
	wed := e.Grid[2]
	for h, want := range map[int]bool{12: false, 21: false, 22: true, 23: true} {
		got := len(wed.Hours[h].Protocols) == 1 && wed.Hours[h].Protocols[0].Target == "remote"
		if got != want {
			t.Errorf("wednesday %02d:00 shows the remote pause = %v, want %v", h, got, want)
		}
		if wed.Hours[h].State != StateFull {
			t.Errorf("wednesday %02d:00 global state %q, want full: the pause is for one protocol", h, wed.Hours[h].State)
		}
	}
	// The JSON a client reads carries the field.
	b, err := json.Marshal(e.InForce[0])
	if err != nil || !strings.Contains(string(b), `"target":"remote"`) {
		t.Errorf("in_force JSON %s (%v) lacks the target", b, err)
	}
}

// TestRulesWithoutTargetUnchanged: a pause rule with no target is the global pause as before: its
// dimension, the scheduler's effect, the effective week and the stored protocol pauses.
// Fails if a rule without a target touches the protocol pauses, leaves the global pause unset, or
// lists protocols in the effective week.
func TestRulesWithoutTargetUnchanged(t *testing.T) {
	c := Config{Timezone: "UTC", Rules: []Rule{rule("p", ActionPause, "22:00"), rule("r", ActionResume, "07:00")}}
	if d := c.Rules[0].Dimension(); d != DimDownloads {
		t.Fatalf("dimension %q, want downloads", d)
	}
	h := newHarness(t, utc("2026-07-01T21:00:00Z"), c)
	h.goTo("2026-07-01T22:00:00Z")
	if paused, _, _ := h.rec.snapshot(); !paused {
		t.Error("22:00: the global pause is not set")
	}
	if got := h.pausedNow(); len(got) != 0 {
		t.Errorf("22:00: protocols paused %v, want none", got)
	}
	if p, r := h.pj.snapshot(); len(p)+len(r) != 0 {
		t.Errorf("the jobs of a protocol moved: %v %v", p, r)
	}
	v, err := Validate(c)
	if err != nil {
		t.Fatal(err)
	}
	e := Resolve(v, utc("2026-07-01T23:00:00Z"), utc("2026-07-01T23:00:00Z"))
	if len(e.Current.Protocols) != 0 || len(e.InForce) != 1 || e.InForce[0].Target != "" || e.Current.State != StatePaused {
		t.Errorf("effective %+v, want the global pause alone", e.InForce)
	}
}
