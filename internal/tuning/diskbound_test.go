package tuning

import (
	"math/rand"
	"testing"
)

// diskSim drives one server whose downloads are limited by the disk: in every
// sample tick the writers are held for a share of the time (stall), and the
// bytes fall by that share. The server itself saturates at 8 connections.
type diskSim struct {
	*harness
	stall   func(tick int) float64 // share of writer time held by the disk
	report  bool                   // the pressure reports the stall time
	stallNs int64
	limitNs int64
	runEvs  int64
	tickNo  int
	perTick func(tick int) // hook before each tick
}

func newDiskSim(t *testing.T, s *fakeServer, report bool, stall func(int) float64) *diskSim {
	d := &diskSim{stall: stall, report: report}
	d.harness = newHarness(t, Config{}, s)
	d.tun.press = func() Pressure {
		p := d.pressure()
		if d.report {
			p.StallNanos, p.LimitWaitNanos, p.RunEvents = d.stallNs, d.limitNs, d.runEvs
		}
		return p
	}
	return d
}

func (d *diskSim) run(ticks int) {
	s := d.src.servers[0]
	full := s.model
	defer func() { s.model = full }()
	for range ticks {
		if d.perTick != nil {
			d.perTick(d.tickNo)
		}
		f := d.stall(d.tickNo)
		s.model = func(n int) float64 { return full(n) * (1 - f) }
		d.stallNs += int64(f * float64(s.limit) * float64(d.tick))
		d.harness.run(1)
		d.tickNo++
	}
}

// churn counts the decisions that move connections on measurement alone.
func churn(h *harness) (n int) {
	h.store.mu.Lock()
	defer h.store.mu.Unlock()
	for _, d := range h.store.decs {
		switch d.Kind {
		case KindProbe, KindBack, KindTrim:
			n++
		}
	}
	return n
}

// noisyStall is a stall share that swings between windows like a pool of hard
// disks flushing in bursts: mostly over 30 % of the writer time.
func noisyStall(seed int64) func(int) float64 {
	r := rand.New(rand.NewSource(seed)) //nolint:gosec // deterministic test data
	vals := make([]float64, 4000)
	for i := range vals {
		vals[i] = []float64{0.3, 0.5, 0.7, 0.9}[r.Intn(4)]
	}
	return func(i int) float64 { return vals[i] }
}

// TestDiskBoundWindowsDoNotTune fails when windows in which the disk held the
// writers back still drive probes, step-backs and trims: the goodput of such a
// window is set by the disk, so the connection count says nothing about it.
func TestDiskBoundWindowsDoNotTune(t *testing.T) {
	const ticks = 1800 // one hour at 2 s
	run := func(report bool) int {
		s := server("a", false, 20, saturating(8, 4*mb))
		d := newDiskSim(t, s, report, noisyStall(1))
		d.run(ticks)
		return churn(d.harness)
	}
	blind, aware := run(false), run(true)
	t.Logf("hour of disk-bound windows: %d probe/step_back/trim decisions without the disk figure, %d with it", blind, aware)
	if aware > 2 {
		t.Fatalf("%d probe/step_back/trim decisions from disk-bound windows, want at most 2", aware)
	}
}

// TestJobAndLimitWindowsDoNotTune fails when a window in which a job started
// or ended, or a speed limit held the writers, drives a connection decision.
func TestJobAndLimitWindowsDoNotTune(t *testing.T) {
	for _, tc := range []string{"job", "limit"} {
		t.Run(tc, func(t *testing.T) {
			s := server("a", false, 20, saturating(8, 4*mb))
			d := newDiskSim(t, s, true, func(int) float64 { return 0 })
			d.perTick = func(i int) {
				switch tc {
				case "job":
					d.runEvs++ // a job starts or ends in every window
				case "limit":
					d.limitNs += int64(0.5 * float64(s.limit) * float64(d.tick))
				}
			}
			d.run(900)
			if n := churn(d.harness); n > 0 {
				t.Fatalf("%d connection decisions from %s windows, want none: %+v", n, tc, d.decisionsOf("a"))
			}
		})
	}
}

// TestErrorBackoffSurvivesDiskBoundWindows fails when the disk-bound guard
// hides real server errors: a high error rate still backs off.
func TestErrorBackoffSurvivesDiskBoundWindows(t *testing.T) {
	for _, stall := range []float64{0, 0.6} {
		s := server("a", false, 20, saturating(8, 4*mb))
		s.errPct = 0.3
		d := newDiskSim(t, s, true, func(int) float64 { return stall })
		d.run(200)
		found := false
		for _, dec := range d.decisionsOf("a") {
			found = found || dec.Kind == KindBackoff
		}
		if !found {
			t.Errorf("stall %.1f: no backoff at 30%% article errors: %+v", stall, d.decisionsOf("a"))
		}
	}
}
