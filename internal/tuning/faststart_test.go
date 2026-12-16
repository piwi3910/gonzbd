package tuning

import (
	"math"
	"testing"
	"time"
)

// TestStartAtCeiling fails if a server starts below its ceiling when the
// configured start is above it (the production setting): a download that lasts
// seconds must not spend them at 4 connections, and the ramp that raises the
// count from there has nothing to do. A fallback keeps its own start. The
// tuner may still trim a count that the goodput does not need, never below
// the knee.
func TestStartAtCeiling(t *testing.T) {
	p := server("a", false, 20, saturating(8, 10*mb))
	f := server("f", true, 20, saturating(8, 10*mb))
	f.queued = 0
	h := newHarness(t, Config{Start: math.MaxInt32}, p, f)
	if p.limit != 20 {
		t.Fatalf("primary starts at %d connections, want its ceiling 20", p.limit)
	}
	if f.limit != 2 {
		t.Fatalf("fallback starts at %d connections, want 2", f.limit)
	}
	ds := h.decisionsOf("a")
	if len(ds) != 1 || ds[0].Kind != KindStart || ds[0].To != 20 {
		t.Fatalf("decisions %+v, want one start at 20", ds)
	}
	h.tun.mu.Lock()
	ramp := h.tun.servers["a"].slow
	h.tun.mu.Unlock()
	if ramp {
		t.Fatal("a server at its ceiling is ramping")
	}
	h.run(int(5 * time.Minute / h.tick))
	if p.limit < 8 {
		t.Fatalf("settled at %d connections, below the 8 that saturate it", p.limit)
	}
}
