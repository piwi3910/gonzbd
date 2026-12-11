package tuning

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

const mb = 1 << 20

// replyBusy is how long a connection is busy with one reply in the fakes.
const replyBusy = 100 * time.Millisecond

// fakeServer is a synthetic provider: its goodput is a function of the
// connections in force.
type fakeServer struct {
	info   ServerInfo
	model  func(limit int) float64 // bytes per second
	limit  int
	bytes  float64
	ok     int64
	failed int64
	errPct float64 // share of articles that fail, 0..1
	queued int

	// waitShare is the share of a reply busy time spent waiting for it to
	// start (0 = the source reports no reply timing).
	waitShare float64
	// missPerSec is how many "no such article" replies the server gives per second.
	missPerSec float64
	missF      float64
	missing    int64
	replies    int64
	repF       float64
	wait, xfer time.Duration
}

type fakeSource struct {
	mu      sync.Mutex
	servers []*fakeServer
	applied map[string][]int
}

func (f *fakeSource) Servers() []ServerInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]ServerInfo, 0, len(f.servers))
	for _, s := range f.servers {
		out = append(out, s.info)
	}
	return out
}

func (f *fakeSource) Counters(id string) (Counters, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range f.servers {
		if s.info.ID == id {
			return Counters{Bytes: int64(s.bytes), OK: s.ok, Failed: s.failed, Missing: s.missing, Replies: s.replies, Wait: s.wait, Xfer: s.xfer}, true
		}
	}
	return Counters{}, false
}

func (f *fakeSource) Apply(id string, limit int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range f.servers {
		if s.info.ID == id {
			s.limit = limit
		}
	}
	if f.applied == nil {
		f.applied = map[string][]int{}
	}
	f.applied[id] = append(f.applied[id], limit)
}

// advance moves the model forward by dt at the limits in force.
func (f *fakeSource) advance(dt time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range f.servers {
		if s.limit == 0 {
			continue
		}
		b := s.model(s.limit) * dt.Seconds()
		s.bytes += b
		n := int64(b / (0.5 * mb))
		fail := int64(float64(n) * s.errPct)
		s.ok += n - fail
		s.failed += fail
		s.missF += s.missPerSec * dt.Seconds()
		s.missing = int64(s.missF)
		if s.waitShare > 0 {
			s.repF += b / (0.5 * mb)
			n := int64(s.repF) - s.replies
			s.replies += n
			s.wait += time.Duration(float64(n) * s.waitShare * float64(replyBusy))
			s.xfer += time.Duration(float64(n) * (1 - s.waitShare) * float64(replyBusy))
		}
	}
}

type memStore struct {
	mu   sync.Mutex
	decs []Decision
	ov   map[string][2]int
}

func (m *memStore) Load(context.Context) (map[string]Persisted, error) { return nil, nil }
func (m *memStore) SaveState(_ context.Context, id string, o, tuned int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ov == nil {
		m.ov = map[string][2]int{}
	}
	m.ov[id] = [2]int{o, tuned}
	return nil
}
func (m *memStore) SaveDecision(_ context.Context, d Decision) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decs = append(m.decs, d)
	return nil
}

// harness drives a Tuner with a fake clock. The model advances one sample
// tick (window / 5) per step, and the queue reports what each server holds.
type harness struct {
	t     *testing.T
	src   *fakeSource
	tun   *Tuner
	store *memStore
	now   time.Time
	tick  time.Duration
	// perSample is the changes the tuner applied per Sample, in order.
	changes []int
}

func newHarness(t *testing.T, cfg Config, servers ...*fakeServer) *harness {
	t.Helper()
	src := &fakeSource{servers: servers}
	h := &harness{t: t, src: src, store: &memStore{}, now: time.Unix(1_700_000_000, 0)}
	cfg.Now = func() time.Time { return h.now }
	cfg.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	h.tun = New(src, h.pressure, h.store, cfg)
	h.tick = h.tun.cfg.Window / time.Duration(h.tun.cfg.Samples)
	for _, s := range servers {
		s.limit = h.tun.Initial(s.info)
	}
	return h
}

func (h *harness) pressure() Pressure {
	q := map[string]int{}
	for _, s := range h.src.servers {
		q[s.info.ID] = s.queued
	}
	return Pressure{Queued: q}
}

func (h *harness) run(ticks int) {
	for range ticks {
		h.now = h.now.Add(h.tick)
		h.src.advance(h.tick)
		before := 0
		for _, v := range h.src.applied {
			before += len(v)
		}
		h.tun.Sample(h.now)
		after := 0
		for _, v := range h.src.applied {
			after += len(v)
		}
		h.changes = append(h.changes, after-before)
	}
}

func saturating(at int, perConn float64) func(int) float64 {
	return func(n int) float64 { return float64(min(n, at)) * perConn }
}

func server(id string, fallback bool, ceiling int, model func(int) float64) *fakeServer {
	return &fakeServer{
		info:   ServerInfo{ID: id, Name: id, Fallback: fallback, Ceiling: ceiling, Depth: 2},
		model:  model,
		queued: 1_000_000,
	}
}

func (h *harness) decisionsOf(id string) []Decision {
	st, ok := h.tun.Status(id)
	if !ok {
		h.t.Fatalf("no status for %s", id)
	}
	d := st.Decisions
	for i, j := 0, len(d)-1; i < j; i, j = i+1, j-1 {
		d[i], d[j] = d[j], d[i]
	}
	return d // oldest first
}

// assertSpacing fails when two changes of any server fall within one window.
func (h *harness) assertSpacing() {
	h.t.Helper()
	h.store.mu.Lock()
	defer h.store.mu.Unlock()
	var last time.Time
	prev := ""
	for _, d := range h.store.decs {
		if d.Kind == KindStart {
			continue
		}
		// A ramp step is judged over the short ramp window, and so is the
		// decision that evaluates it; everything else over the full window.
		win := h.tun.cfg.Window
		if d.Kind == KindRamp || prev == KindRamp {
			win = h.tun.cfg.RampWindow
		}
		if !last.IsZero() && d.At.Sub(last) < win {
			h.t.Fatalf("two changes %v apart (window %v): %+v", d.At.Sub(last), win, d)
		}
		last, prev = d.At, d.Kind
	}
}

// TestAdaptiveTuning fails if connections change in unmeasured jumps, exceed
// the ceiling, lack a reason, change more than once per window, fail to settle
// near the useful level, or tune from windows without enough queued work.
func TestAdaptiveTuning(t *testing.T) {
	t.Run("converges to the useful level", func(t *testing.T) {
		// Fails if the tuner overshoots the ceiling, skips the recorded reason, or does not settle near 6.
		s := server("a", false, 20, saturating(6, 4*mb))
		h := newHarness(t, Config{}, s)
		h.run(500)

		if got := s.limit; got < 6 || got > 7 {
			t.Fatalf("settled at %d connections, want 6 or 7 (saturation at 6, ceiling 20)", got)
		}
		ds := h.decisionsOf("a")
		if len(ds) < 3 || ds[0].Kind != KindStart || ds[0].To != 4 {
			t.Fatalf("decisions = %+v, want a start at 4 first", ds)
		}
		peak := 0
		for _, d := range ds {
			if d.Reason == "" || d.Kind == "" {
				t.Errorf("decision without reason or kind: %+v", d)
			}
			if d.To > 20 || d.To < 1 {
				t.Errorf("decision outside 1..ceiling: %+v", d)
			}
			peak = max(peak, d.To)
			if d.Kind == KindRamp && d.From > 4 && !strings.Contains(d.Reason, "raised goodput") {
				t.Errorf("ramp decision without the measured gain: %+v", d)
			}
			if d.Kind != KindStart && (d.To > 2*d.From || d.From > 2*d.To) {
				t.Errorf("unmeasured jump: %+v", d)
			}
			if d.Kind == KindProbe && d.To-d.From > 4 {
				t.Errorf("probe step above the maximum: %+v", d)
			}
		}
		for _, n := range h.src.applied["a"] {
			if n > 20 {
				t.Errorf("applied %d connections, above the ceiling 20", n)
			}
		}
		if peak > 16 {
			t.Errorf("peak %d connections: slow start overshot", peak)
		}
		h.assertSpacing()
		// Once settled it changes rarely: probes are held for many windows.
		last := ds[len(ds)-1]
		if h.now.Sub(last.At) < 0 {
			t.Fatal("clock went backwards")
		}
		persisted := 0
		h.store.mu.Lock()
		persisted = len(h.store.decs)
		h.store.mu.Unlock()
		if persisted != len(ds) {
			t.Errorf("persisted %d decisions, in memory %d", persisted, len(ds))
		}
	})

	t.Run("stays at the ceiling when more connections keep helping", func(t *testing.T) {
		// Fails if the tuner exceeds the configured ceiling even when throughput is still linear.
		s := server("a", false, 10, func(n int) float64 { return float64(n) * 2 * mb })
		h := newHarness(t, Config{}, s)
		h.run(300)
		if s.limit != 10 {
			t.Fatalf("limit = %d, want the ceiling 10", s.limit)
		}
		for _, n := range h.src.applied["a"] {
			if n > 10 {
				t.Fatalf("applied %d above the ceiling", n)
			}
		}
		h.assertSpacing()
	})

	t.Run("idle periods make no decisions", func(t *testing.T) {
		// Fails if windows without enough queued work drive any change.
		s := server("a", false, 20, saturating(6, 4*mb))
		s.queued = 0
		h := newHarness(t, Config{}, s)
		h.run(200)
		if ds := h.decisionsOf("a"); len(ds) != 1 || ds[0].Kind != KindStart {
			t.Fatalf("decisions = %+v, want only the start", ds)
		}
		// Less queued than the slots in use (4 connections x depth 2) is idle too.
		s.queued = 8
		h.run(100)
		if ds := h.decisionsOf("a"); len(ds) != 1 {
			t.Fatalf("a short queue produced decisions: %+v", ds)
		}
		// Work arrives: tuning starts.
		s.queued = 1_000_000
		h.run(60)
		if ds := h.decisionsOf("a"); len(ds) < 2 {
			t.Fatalf("no decision once work was queued: %+v", ds)
		}
		// A queue that dips for part of one window discards that window.
		s.queued = 0
		h.run(12) // let any window that started with work end
		before := len(h.decisionsOf("a"))
		for range 40 {
			s.queued = 1_000_000
			h.run(2)
			s.queued = 0
			h.run(1)
			s.queued = 1_000_000
			h.run(2)
		}
		if after := len(h.decisionsOf("a")); after != before {
			t.Fatalf("%d decisions from windows with a dip in the queue", after-before)
		}
	})

	t.Run("hysteresis allows one change per window", func(t *testing.T) {
		// Fails if the tuner changes more than one connection count in any sampling window.
		a := server("a", false, 30, saturating(12, 3*mb))
		b := server("b", false, 30, saturating(20, 3*mb))
		h := newHarness(t, Config{}, a, b)
		h.run(600)
		for i, n := range h.changes {
			if n > 1 {
				t.Fatalf("sample %d applied %d changes", i, n)
			}
		}
		h.assertSpacing()
	})

	t.Run("backs off on errors", func(t *testing.T) {
		// Fails if a window with more than 2% failed articles does not reduce connections with an error reason.
		s := server("a", false, 20, func(n int) float64 { return float64(n) * 2 * mb })
		h := newHarness(t, Config{}, s)
		h.run(30)
		if s.limit <= 4 {
			t.Fatalf("limit = %d, want it to have grown", s.limit)
		}
		before := s.limit
		s.errPct = 0.10
		h.run(30)
		if s.limit >= before {
			t.Fatalf("limit = %d after errors, want below %d", s.limit, before)
		}
		var found bool
		for _, d := range h.decisionsOf("a") {
			if d.Kind == KindBackoff && strings.Contains(d.Reason, "failed") {
				found = true
			}
		}
		if !found {
			t.Fatalf("no backoff decision with a reason: %+v", h.decisionsOf("a"))
		}
		h.assertSpacing()
	})

	t.Run("learned provider cap lowers the tuned value", func(t *testing.T) {
		// Fails if a ceiling lowered below the tuned count is not followed with a recorded decision.
		s := server("a", false, 20, func(n int) float64 { return float64(n) * 2 * mb })
		h := newHarness(t, Config{}, s)
		h.run(30)
		s.info.Ceiling = 5
		h.run(30)
		if s.limit > 5 {
			t.Fatalf("limit = %d above the lowered ceiling 5", s.limit)
		}
		var found bool
		for _, d := range h.decisionsOf("a") {
			if d.Kind == KindCeiling {
				found = true
			}
		}
		if !found {
			t.Fatal("no ceiling decision recorded")
		}
	})

	t.Run("a binding bandwidth limit stops stepping up", func(t *testing.T) {
		// Fails if the tuner raises connections while a global bandwidth limit throttles every server.
		s := server("a", false, 20, func(int) float64 { return 10 * mb })
		h := newHarness(t, Config{}, s)
		h.tun.press = func() Pressure {
			return Pressure{Queued: map[string]int{"a": 1_000_000}, BandwidthLimit: 10 * mb}
		}
		h.run(200)
		if ds := h.decisionsOf("a"); len(ds) != 1 {
			t.Fatalf("decisions under a binding bandwidth limit: %+v", ds)
		}
	})

	t.Run("the slot budget bounds the connections", func(t *testing.T) {
		// Fails if connections x depth exceed the configured slot budget.
		s := server("a", false, 40, func(n int) float64 { return float64(n) * 2 * mb })
		h := newHarness(t, Config{MaxSlots: 20}, s) // depth 2 => 10 connections
		h.run(300)
		if s.limit > 10 {
			t.Fatalf("limit = %d, want at most 10 (20 slots / depth 2)", s.limit)
		}
	})

	t.Run("account allowance is shared", func(t *testing.T) {
		// Fails if entries of one account together exceed its shared allowance.
		a := server("a", false, 20, func(n int) float64 { return float64(n) * 2 * mb })
		b := server("b", false, 20, func(n int) float64 { return float64(n) * 2 * mb })
		a.info.Account, a.info.AccountMax = "acct", 10
		b.info.Account, b.info.AccountMax = "acct", 10
		h := newHarness(t, Config{}, a, b)
		for range 400 {
			h.run(1)
			if a.limit+b.limit > 10 && h.now.Sub(time.Unix(1_700_000_000, 0)) > time.Minute {
				t.Fatalf("account total %d+%d above 10", a.limit, b.limit)
			}
		}
	})
}

// TestTuningCoordination fails if two providers change in one window, or a
// fallback is raised while a primary serves the work.
func TestTuningCoordination(t *testing.T) {
	p1 := server("p1", false, 20, saturating(6, 3*mb))
	p2 := server("p2", false, 20, saturating(10, 3*mb))
	fb := server("fb", true, 20, saturating(3, 3*mb))
	h := newHarness(t, Config{}, p1, p2, fb)

	h.run(400)
	for i, n := range h.changes {
		if n > 1 {
			t.Fatalf("sample %d changed %d providers in one window", i, n)
		}
	}
	h.assertSpacing()
	// The fallback stays at its start while the primaries serve.
	for _, d := range h.decisionsOf("fb") {
		if d.To > d.From && d.Kind != KindStart {
			t.Fatalf("fallback raised while primaries serve: %+v", d)
		}
	}
	if fb.limit != 2 {
		t.Fatalf("fallback at %d connections, want its start 2", fb.limit)
	}
	// Both primaries were tuned toward their own useful level.
	if p1.limit < 6 || p1.limit > 8 || p2.limit < 10 || p2.limit > 12 {
		t.Fatalf("primaries at %d and %d, want about 6 and 10", p1.limit, p2.limit)
	}
	// Both were tuned in turn: neither starved.
	if len(h.decisionsOf("p1")) < 3 || len(h.decisionsOf("p2")) < 3 {
		t.Fatalf("a primary was starved: p1 %d, p2 %d decisions", len(h.decisionsOf("p1")), len(h.decisionsOf("p2")))
	}

	// With the primaries silent (not serving), the fallback may be raised.
	p1.model = func(int) float64 { return 0 }
	p2.model = func(int) float64 { return 0 }
	h.run(200)
	if fb.limit <= 2 {
		t.Fatalf("fallback stayed at %d although no primary serves", fb.limit)
	}
	h.assertSpacing()
}

// TestTuningOverride fails if a manual override does not pin the connection
// count, is exceeded or ignored by the tuner, or cannot be released.
func TestTuningOverride(t *testing.T) {
	a := server("a", false, 20, func(n int) float64 { return float64(n) * 2 * mb })
	b := server("b", false, 20, func(n int) float64 { return float64(n) * 2 * mb })
	h := newHarness(t, Config{}, a, b)
	h.run(10) // let the tuner see both servers

	ctx := context.Background()
	seven := 7
	st, err := h.tun.SetOverride(ctx, "a", &seven)
	if err != nil {
		t.Fatal(err)
	}
	if st.Override == nil || *st.Override != 7 || st.Tuned != 7 || st.State != "pinned" || a.limit != 7 {
		t.Fatalf("status %+v, limit %d, want pinned at 7", st, a.limit)
	}
	if st.Decisions[0].Kind != KindOverride || st.Decisions[0].Reason == "" {
		t.Fatalf("override not recorded: %+v", st.Decisions[0])
	}
	for _, bad := range []int{0, 21, -3} {
		if _, err := h.tun.SetOverride(ctx, "a", &bad); err == nil {
			t.Fatalf("override %d accepted", bad)
		}
	}
	if _, err := h.tun.SetOverride(ctx, "nope", &seven); err == nil {
		t.Fatal("unknown server accepted")
	}

	pre := len(h.decisionsOf("a"))
	h.run(300)
	if a.limit != 7 {
		t.Fatalf("tuner moved a pinned server to %d", a.limit)
	}
	for _, d := range h.decisionsOf("a")[pre:] {
		if d.Kind != KindOverride {
			t.Fatalf("tuner decided for a pinned server: %+v", d)
		}
	}
	if b.limit <= 4 {
		t.Fatalf("the other server was not tuned: %d", b.limit)
	}
	if o := h.store.ov["a"]; o != [2]int{7, 7} {
		t.Fatalf("persisted state = %v, want override 7 tuned 7", o)
	}

	st, err = h.tun.SetOverride(ctx, "a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if st.Override != nil || st.Decisions[0].Kind != KindClear {
		t.Fatalf("override not cleared: %+v", st)
	}
	h.run(300)
	if a.limit <= 7 {
		t.Fatalf("tuning did not resume after the override (limit %d)", a.limit)
	}
	snap := h.tun.Snapshot()
	if len(snap.Servers) != 2 || snap.Servers[0].ServerID != "a" || snap.Servers[0].LastDecision == nil {
		t.Fatalf("snapshot = %+v", snap)
	}
}

// TestInitialRestoresState fails if the value tuned or pinned before a
// restart is not the starting point afterwards, or exceeds the ceiling.
func TestInitialRestoresState(t *testing.T) {
	src := &fakeSource{}
	st := &loadStore{p: map[string]Persisted{
		"a": {Tuned: 9, Decisions: []Decision{{ServerID: "a", To: 9, Kind: KindProbe, Reason: "earlier"}}},
		"b": {Override: 3, Tuned: 3},
		"c": {Tuned: 30},
	}}
	tun := New(src, nil, st, Config{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err := tun.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{"a": 9, "b": 3, "c": 12, "d": 4} {
		if got := tun.Initial(ServerInfo{ID: id, Name: id, Ceiling: 12, Depth: 1}); got != want {
			t.Errorf("Initial(%s) = %d, want %d", id, got, want)
		}
	}
	if got := tun.Initial(ServerInfo{ID: "e", Ceiling: 12, Fallback: true}); got != 2 {
		t.Errorf("fallback start = %d, want 2", got)
	}
	if got := tun.Initial(ServerInfo{ID: "f", Ceiling: 3}); got != 3 {
		t.Errorf("start above the ceiling: %d", got)
	}
	s, _ := tun.Status("a")
	if len(s.Decisions) != 1 || s.Decisions[0].Reason != "earlier" {
		t.Fatalf("decisions not restored: %+v", s.Decisions)
	}
}

type loadStore struct {
	memStore
	p map[string]Persisted
}

func (l *loadStore) Load(context.Context) (map[string]Persisted, error) { return l.p, nil }

// fine makes the harness sample at the real cadence of a ramping tuner
// (RampWindow / Samples) instead of Window / Samples.
func (h *harness) fine() *harness {
	h.tick = min(h.tun.cfg.Window, h.tun.cfg.RampWindow) / time.Duration(h.tun.cfg.Samples)
	return h
}

// reach runs until s holds at least want connections and returns the
// simulated time that took (or the limit duration when it never did).
func (h *harness) reach(s *fakeServer, want int, within time.Duration) time.Duration {
	start := h.now
	for h.now.Sub(start) < within {
		h.run(1)
		if s.limit >= want {
			break
		}
	}
	return h.now.Sub(start)
}

// TestColdStartRamp fails if a cold-started tuner does not reach the useful
// level of a latency-bound server within a few short windows, keeps doubling
// past the knee of a CPU-bound one, makes decisions from bandwidth-bound
// windows, exceeds a ceiling, slot budget or account allowance while ramping,
// or ramps again after a measured value was persisted.
func TestColdStartRamp(t *testing.T) {
	t.Run("latency bound reaches the useful level in a few short windows", func(t *testing.T) {
		// Fails if the ramp is slower than a few RampWindows: the old 10 s window needs 2.5x longer.
		s := server("a", false, 40, saturating(20, 2*mb))
		h := newHarness(t, Config{}, s).fine()
		took := h.reach(s, 16, 2*time.Minute) // 80% of the useful level 20
		if took > 15*time.Second {
			t.Fatalf("reached %d connections after %v, want 16 within 15 s", s.limit, took)
		}
		ds := h.decisionsOf("a")
		ramps := 0
		for _, d := range ds {
			if d.Kind == KindRamp {
				ramps++
				if d.Reason == "" {
					t.Errorf("ramp without reason: %+v", d)
				}
			}
		}
		if ramps < 2 {
			t.Fatalf("decisions %+v, want at least two ramp steps", ds)
		}
		if last := ds[len(ds)-1]; !strings.Contains(last.Reason, "raised goodput") {
			t.Errorf("ramp reason %q does not show the measured gain", last.Reason)
		}
		t.Logf("latency bound: %d connections after %v", s.limit, took)

		// The legacy behaviour (one 10 s window) for comparison.
		old := server("a", false, 40, saturating(20, 2*mb))
		ho := newHarness(t, Config{RampWindow: 10 * time.Second}, old).fine()
		oldTook := ho.reach(old, 16, 2*time.Minute)
		t.Logf("single 10 s window: %d connections after %v", old.limit, oldTook)
		if oldTook < 2*took {
			t.Errorf("short windows took %v, single window %v: expected at least twice as fast", took, oldTook)
		}
		h.assertSpacing()
	})

	t.Run("cpu bound server stops doubling at the knee", func(t *testing.T) {
		// Fails if the ramp keeps doubling although goodput no longer follows the connections.
		s := server("a", false, 64, saturating(8, 4*mb))
		h := newHarness(t, Config{}, s).fine()
		h.run(int(60 * time.Second / h.tick))
		if s.limit < 8 || s.limit > 9 {
			t.Fatalf("settled at %d connections, want 8 (knee)", s.limit)
		}
		for _, d := range h.decisionsOf("a") {
			if d.To > 16 {
				t.Errorf("went to %d connections past the knee: %+v", d.To, d)
			}
		}
		h.assertSpacing()
	})

	t.Run("a partial gain ends the ramp but is kept", func(t *testing.T) {
		// Fails if a step that gains less than 60% of proportional (but at least 5%) is undone or ramping continues.
		s := server("a", false, 64, saturating(6, 4*mb))
		h := newHarness(t, Config{}, s).fine()
		h.run(int(20 * time.Second / h.tick))
		ds := h.decisionsOf("a")
		for _, d := range ds {
			if d.Kind == KindRamp && d.From >= 8 {
				t.Errorf("ramp continued after a sub-proportional step: %+v", d)
			}
		}
		found := false
		for _, d := range ds {
			if d.Kind == KindProbe && strings.Contains(d.Reason, "ramp ended at the knee") {
				found = true
			}
		}
		if !found {
			t.Errorf("no decision records the end of the ramp: %+v", ds)
		}
	})

	t.Run("bandwidth bound windows make no decisions", func(t *testing.T) {
		// Fails if a global bandwidth limit that binds still drives ramp steps.
		s := server("a", false, 40, saturating(20, 2*mb))
		h := newHarness(t, Config{}, s).fine()
		h.tun.press = func() Pressure {
			p := h.pressure()
			p.BandwidthLimit = 8 * mb // the server delivers 8 MB/s at the start
			return p
		}
		h.run(int(90 * time.Second / h.tick))
		if ds := h.decisionsOf("a"); len(ds) != 1 || ds[0].Kind != KindStart {
			t.Fatalf("decisions = %+v, want only the start", ds)
		}
	})

	t.Run("ceiling, slot budget and account allowance hold while ramping", func(t *testing.T) {
		// Fails if a doubling step overshoots any cap instead of clamping to it.
		lin := func(n int) float64 { return float64(n) * 2 * mb }
		c := server("c", false, 10, lin)
		hc := newHarness(t, Config{}, c).fine()
		hc.run(int(90 * time.Second / hc.tick))
		if c.limit != 10 {
			t.Errorf("ceiling case ended at %d, want 10", c.limit)
		}
		for _, n := range hc.src.applied["c"] {
			if n > 10 {
				t.Errorf("applied %d above the ceiling 10", n)
			}
		}

		b := server("b", false, 40, lin) // depth 2
		hb := newHarness(t, Config{MaxSlots: 24}, b).fine()
		hb.run(int(90 * time.Second / hb.tick))
		if b.limit*2 > 24 || b.limit < 11 {
			t.Errorf("budget case ended at %d connections (%d slots), want 11 or 12 within 24 slots", b.limit, b.limit*2)
		}

		x := server("x", false, 40, lin)
		y := server("y", false, 40, lin)
		x.info.Account, x.info.AccountMax = "acct", 12
		y.info.Account, y.info.AccountMax = "acct", 12
		ha := newHarness(t, Config{}, x, y).fine()
		ha.run(int(120 * time.Second / ha.tick))
		if x.limit+y.limit > 12 {
			t.Errorf("account allowance 12 exceeded: %d + %d", x.limit, y.limit)
		}
	})

	t.Run("a fallback is not ramped while a primary serves", func(t *testing.T) {
		// Fails if the ramp raises a fallback server next to a serving primary.
		p := server("p", false, 40, saturating(20, 2*mb))
		fb := server("fb", true, 40, saturating(20, 2*mb))
		h := newHarness(t, Config{}, p, fb).fine()
		h.run(int(60 * time.Second / h.tick))
		for _, d := range h.decisionsOf("fb") {
			if d.To > d.From && d.Kind != KindStart {
				t.Fatalf("fallback raised while the primary serves: %+v", d)
			}
		}
		if p.limit < 16 {
			t.Errorf("primary at %d connections", p.limit)
		}
	})

	t.Run("a persisted measured value does not ramp again", func(t *testing.T) {
		// Fails if a restart with a tuned value starts doubling from it.
		src := &fakeSource{}
		st := &loadStore{p: map[string]Persisted{
			"a": {Tuned: 9, Decisions: []Decision{{ServerID: "a", To: 9, Kind: KindProbe, Reason: "earlier"}}},
			"b": {Tuned: 4, Decisions: []Decision{{ServerID: "b", To: 4, Kind: KindStart, Reason: "start"}}},
		}}
		tun := New(src, nil, st, Config{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
		if err := tun.Load(context.Background()); err != nil {
			t.Fatal(err)
		}
		if s := tun.servers["a"]; s.slow {
			t.Error("a server with a probe on record ramps again")
		}
		if s := tun.servers["b"]; !s.slow {
			t.Error("a server that never left its start does not ramp")
		}
	})
}

// latencyBound is a provider whose goodput grows with connections up to a knee
// and whose replies spend most of their time waiting.
func latencyBound(ceiling, knee int, share float64) *fakeServer {
	s := server("a", false, ceiling, saturating(knee, 1*mb))
	s.waitShare = share
	return s
}

// fineHarness steps the tuner every 200 ms, as Run does at a cold start.
func fineHarness(t *testing.T, cfg Config, s *fakeServer) *harness {
	h := newHarness(t, cfg, s)
	h.tick = h.tun.cfg.ColdWindow / time.Duration(h.tun.cfg.Samples)
	return h
}

// TestLatencyAwareColdStart fails if a latency-bound cold start does not reach
// the connection count its measured waiting calls for within about a second,
// exceeds the ceiling, ignores a provider refusal, or changes how a nearby
// (bandwidth-bound) server ramps.
func TestLatencyAwareColdStart(t *testing.T) {
	t.Run("jumps to the knee within a second", func(t *testing.T) {
		// Fails if goodput that scales with connections still ramps over 3 s windows.
		s := latencyBound(20, 12, 0.9)
		h := fineHarness(t, Config{}, s)
		start := h.now
		var at time.Duration
		for range 15 {
			h.run(1)
			if s.limit > 4 && at == 0 {
				at = h.now.Sub(start)
			}
		}
		if at == 0 || at > 1500*time.Millisecond {
			t.Fatalf("limit reached %d after %v, want a jump within about 1 s (decisions %+v)", s.limit, at, h.decisionsOf("a"))
		}
		d := h.decisionsOf("a")[1]
		if d.Kind != KindLatency || d.To < 12 || d.To > 20 || !strings.Contains(d.Reason, "waited 90%") {
			t.Fatalf("decision = %+v, want a latency jump to 12..20 with the measured wait", d)
		}
		for _, n := range h.src.applied["a"] {
			if n > 20 {
				t.Fatalf("applied %d, above the ceiling 20", n)
			}
		}
	})

	t.Run("is clamped to the ceiling and the account allowance", func(t *testing.T) {
		// Fails if the jump ignores the connections the ceiling or a shared account leave.
		s := latencyBound(6, 6, 0.97)
		h := fineHarness(t, Config{}, s)
		h.run(10)
		if s.limit != 6 {
			t.Fatalf("limit = %d, want the ceiling 6", s.limit)
		}
		o := latencyBound(20, 20, 0.97)
		o.info.Account, o.info.AccountMax = "acct", 9
		h = fineHarness(t, Config{}, o)
		h.run(10)
		if o.limit != 9 {
			t.Fatalf("limit = %d, want the account allowance 9", o.limit)
		}
	})

	t.Run("a refusal lowers the limit after the jump", func(t *testing.T) {
		// Fails if a provider refusal after a jump leaves the tuner above the learned cap.
		s := latencyBound(20, 20, 0.9)
		h := fineHarness(t, Config{}, s)
		h.run(10)
		if s.limit < 16 {
			t.Fatalf("limit = %d before the refusal, want near the knee", s.limit)
		}
		s.info.Ceiling = 7
		h.run(15)
		if s.limit > 7 {
			t.Fatalf("limit = %d after a refusal, want at most 7", s.limit)
		}
		found := false
		for _, d := range h.decisionsOf("a") {
			found = found || d.Kind == KindCeiling
		}
		if !found {
			t.Fatal("no ceiling decision recorded")
		}
	})

	t.Run("a jump that does not pay off is undone", func(t *testing.T) {
		// Fails if the proportional-gain check is dropped for the jump: the replies
		// look latency-bound but goodput is flat (a shared bottleneck).
		s := latencyBound(20, 4, 0.9)
		h := fineHarness(t, Config{}, s)
		h.run(40)
		var jumped, back bool
		for _, d := range h.decisionsOf("a") {
			jumped = jumped || d.Kind == KindLatency
			back = back || (d.Kind == KindBack && d.To == 4)
		}
		if !jumped || !back {
			t.Fatalf("jumped=%v back=%v: %+v", jumped, back, h.decisionsOf("a"))
		}
	})

	t.Run("a bandwidth-bound server ramps as before", func(t *testing.T) {
		// Fails if a nearby server (replies start at once) jumps instead of doubling per ramp window.
		s := latencyBound(20, 20, 0.1)
		h := fineHarness(t, Config{}, s)
		h.run(14) // 2.8 s: still inside the first ramp window
		if s.limit != 4 {
			t.Fatalf("limit = %d inside the first ramp window, want 4", s.limit)
		}
		h.run(10)
		for _, d := range h.decisionsOf("a")[1:] {
			if d.Kind == KindLatency {
				t.Fatalf("latency jump for a bandwidth-bound server: %+v", d)
			}
		}
		if s.limit != 8 {
			t.Fatalf("limit = %d after the first ramp window, want 8", s.limit)
		}
	})
}

// TestFallbackCarryingMissingArticles fails if a fallback whose queue backs up
// with articles a serving primary lacks is not raised to its ceiling within
// about two seconds of the backlog, if that jump is not recorded with its
// reason, or if a fallback next to a primary that has everything is raised.
func TestFallbackCarryingMissingArticles(t *testing.T) {
	t.Run("raised when the primary lacks articles", func(t *testing.T) {
		p := server("p", false, 20, saturating(20, 2*mb))
		p.missPerSec = 5
		fb := server("fb", true, 20, saturating(20, 0.2*mb))
		h := newHarness(t, Config{}, p, fb).fine()
		h.run(int(30 * time.Second / h.tick))
		if fb.limit != 20 {
			t.Fatalf("fallback at %d connections, want the ceiling 20 while it carries missing articles", fb.limit)
		}
		var jump *Decision
		for _, d := range h.decisionsOf("fb") {
			if d.To > d.From && d.Kind != KindStart && jump == nil {
				jump = &d
			}
		}
		if jump == nil || jump.From != 2 || jump.To != 20 || jump.At.Sub(time.Unix(1_700_000_000, 0)) > 3*time.Second {
			t.Fatalf("first raise of the fallback = %+v, want 2 to 20 within 3 s", jump)
		}
		h.assertSpacing()
	})
	t.Run("not raised when the primary has everything", func(t *testing.T) {
		p := server("p", false, 20, saturating(20, 2*mb))
		fb := server("fb", true, 20, saturating(20, 0.2*mb))
		h := newHarness(t, Config{}, p, fb).fine()
		h.run(int(30 * time.Second / h.tick))
		if fb.limit != 2 {
			t.Fatalf("fallback at %d connections, want its start 2", fb.limit)
		}
	})
}
