package nntp

import "testing"

// TestAccountLimiterSetMax fails if changing a shared allowance does not take
// effect for pools already holding the limiter: lowering must refuse new
// connections until enough are released, raising must admit them at once.
func TestAccountLimiterSetMax(t *testing.T) {
	l := NewAccountLimiter(3)
	for range 3 {
		if !l.tryAcquire() {
			t.Fatal("could not take a slot within the allowance")
		}
	}
	l.SetMax(2)
	if l.tryAcquire() {
		t.Fatal("took a slot above the lowered allowance")
	}
	l.release()
	if l.tryAcquire() {
		t.Fatal("2 in use with an allowance of 2 must refuse a third")
	}
	l.release()
	if !l.tryAcquire() {
		t.Fatal("a slot below the allowance was refused")
	}
	l.SetMax(5)
	for range 2 {
		if !l.tryAcquire() {
			t.Fatal("raising the allowance did not admit new connections")
		}
	}
	l.SetMax(0)
	if l.max != 1 {
		t.Fatalf("allowance = %d, want it clamped to 1", l.max)
	}
}
