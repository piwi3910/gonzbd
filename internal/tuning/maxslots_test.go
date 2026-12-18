package tuning

import "testing"

// TestSetMaxSlotsLiftsTheCap shows what the fixed 256 MiB budget did on
// production (GONZBD-259): the tuner's slot budget is the memory budget at 1
// MiB a slot, so 55 connections at pipeline depth 8 (440 requests in flight)
// were held to 256 / 8 = 32 connections, however much the provider could
// carry. Raising the cap with the automatic budget lets them all open.
// Fails if the cap is not read at run time or still binds at 440 slots.
func TestSetMaxSlotsLiftsTheCap(t *testing.T) {
	s := server("a", false, 55, func(n int) float64 { return float64(n) * 2 * mb })
	s.info.Depth = 8
	h := newHarness(t, Config{MaxSlots: 256}, s)
	h.run(600)
	if s.limit > 32 {
		t.Fatalf("limit = %d under 256 slots, want at most 32 (256 / depth 8)", s.limit)
	}
	capped := s.limit
	h.tun.SetMaxSlots(440)
	h.run(900)
	if s.limit != 55 {
		t.Fatalf("limit = %d after the cap rose to 440 slots, want the ceiling 55 (was %d)", s.limit, capped)
	}
}
