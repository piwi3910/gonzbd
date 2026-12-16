package stages

import "testing"

// The repair's working memory is a fixed budget until the damage is so wide that
// the chunk would drop under repairMinChunk, from where it grows with the damage.
func TestRepairLimit(t *testing.T) {
	if got := repairLimit(56); got != repairMemory {
		t.Errorf("repairLimit(56) = %d, want the %d budget", got, repairMemory)
	}
	if got := repairLimit(0); got != repairMemory {
		t.Errorf("repairLimit(0) = %d, want the %d budget", got, repairMemory)
	}
	bad := 1000
	if got, want := repairLimit(bad), int64(bad+3)*repairMinChunk; got != want {
		t.Errorf("repairLimit(%d) = %d, want %d (no chunk under %d bytes)", bad, got, want, repairMinChunk)
	}
}
