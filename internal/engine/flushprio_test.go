package engine

import (
	"testing"
	"time"
)

func TestFlushPrioWaitsForFlush(t *testing.T) {
	var f flushPrio
	if got := f.wait(0, time.Second); got != 0 {
		t.Fatalf("no flush running: epoch %d", got)
	}
	f.begin()
	released := make(chan struct{})
	go func() {
		f.wait(0, 5*time.Second)
		close(released)
	}()
	select {
	case <-released:
		t.Fatal("writer ran during a final flush")
	case <-time.After(100 * time.Millisecond):
	}
	f.end()
	select {
	case <-released:
	case <-time.After(2 * time.Second):
		t.Fatal("writer still held after the flush ended")
	}
}

func TestFlushPrioCapped(t *testing.T) {
	var f flushPrio
	f.begin()
	defer f.end()
	t0 := time.Now()
	skip := f.wait(0, 50*time.Millisecond)
	if time.Since(t0) < 50*time.Millisecond || skip == 0 {
		t.Fatalf("cap not applied: waited %v, skip %d", time.Since(t0), skip)
	}
	// Once the cap expired, the same flush does not hold the writer again.
	t0 = time.Now()
	f.wait(skip, time.Second)
	if time.Since(t0) > 20*time.Millisecond {
		t.Fatalf("held again by the same flush: %v", time.Since(t0))
	}
}
