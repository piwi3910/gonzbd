package engine

import "testing"

// TestPressureReportsLimits fails if the snapshot the tuner samples does not
// reflect the pause state, the global bandwidth limit and the memory budget.
func TestPressureReportsLimits(t *testing.T) {
	v := newEnv(t)
	e := v.engine(nil)
	if p := e.Pressure(); p.Paused || p.BandwidthLimit != 0 || p.MemoryBudget != 16<<20 || len(p.Queued) != 0 {
		t.Fatalf("idle pressure = %+v", p)
	}
	e.PauseDownloads(true)
	e.SetBandwidthLimit(5 << 20)
	if p := e.Pressure(); !p.Paused || p.BandwidthLimit != 5<<20 {
		t.Fatalf("pressure = %+v, want paused with a 5 MiB/s limit", p)
	}
}
