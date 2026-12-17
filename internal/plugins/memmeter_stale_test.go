package plugins

import (
	"testing"
	"time"
)

var staleSink [][]byte

// TestMemMeterStopsAfterHeapShrank: garbage that was on the heap when the call began and is
// collected during the call must not raise the bar the call has to clear before the meter
// forces its first collection.
func TestMemMeterStopsAfterHeapShrank(t *testing.T) {
	const limit = 16 << 20
	staleSink = nil
	for range 64 {
		staleSink = append(staleSink, make([]byte, 4<<20)) // 256 MB of garbage-to-be
	}
	m := newMemMeter()
	staleSink = nil // the garbage is dropped while the call runs; a natural collection frees it

	var keep [][]byte
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		keep = append(keep, make([]byte, 1<<20))
		for i := range keep[len(keep)-1] {
			keep[len(keep)-1][i] = 1
		}
		if m.exceeded(limit) {
			if held := len(keep); held > 128 {
				t.Fatalf("meter fired only after the call held %d MB for a %d MB limit", held, limit>>20)
			}
			return
		}
	}
	t.Fatalf("meter never fired; call held %d MB", len(keep))
}
