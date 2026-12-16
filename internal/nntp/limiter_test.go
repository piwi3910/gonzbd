package nntp

import (
	"testing"
	"time"
)

// openN takes n slots as established connections.
func openN(t *testing.T, l *AccountLimiter, n int) {
	t.Helper()
	for range n {
		if !l.tryAcquire() {
			t.Fatal("could not take a slot")
		}
		l.opened()
	}
}

// TestLearnIgnoresRefusalsCausedByOurOwnCloses fails if a refusal that arrives
// while the provider still counts connections we just closed (it drops them
// only when it reads the close) steps the learned cap below the provider's
// real limit of 5.
func TestLearnIgnoresRefusalsCausedByOurOwnCloses(t *testing.T) {
	l := NewAccountLimiter(12)
	openN(t, l, 5)
	l.learn(time.Minute) // refused at 5 open: the provider allows 5
	if c := l.Cap(); c != 5 {
		t.Fatalf("cap after the first refusal = %d, want 5", c)
	}
	// Two connections are closed (idle reclaim) and two dialled in their place;
	// the provider has not read the closes yet, so it refuses the dials.
	for range 2 {
		l.noteClosed()
		l.release()
	}
	for range 2 {
		l.learn(time.Minute)
	}
	if c := l.Cap(); c != 5 {
		t.Fatalf("cap after refusals during our own closes = %d, want 5", c)
	}
}

// TestLearnedCapHealsByProbing fails if a cap learned too low stays low until
// it expires: after a quiet minute one more connection is tried, and when the
// provider accepts it the cap rises to it.
func TestLearnedCapHealsByProbing(t *testing.T) {
	l := NewAccountLimiter(12)
	openN(t, l, 4)
	l.learn(5 * time.Minute) // under-learned: the provider would allow 5
	low := l.Cap()
	if low >= 5 {
		t.Fatalf("setup: cap = %d, want below 5", low)
	}
	l.mu.Lock()
	l.learnedAt = time.Now().Add(-2 * probeAfter)
	l.mu.Unlock()
	if c := l.Cap(); c != low+1 {
		t.Fatalf("cap after a quiet period = %d, want a probe at %d", c, low+1)
	}
	if !l.tryAcquire() {
		t.Fatal("the probe connection was not admitted")
	}
	l.opened() // the provider accepted it
	l.mu.Lock()
	learned := l.learned
	l.mu.Unlock()
	if learned != low+1 {
		t.Fatalf("learned cap after a successful probe = %d, want %d", learned, low+1)
	}
}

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

// TestLearnBelievesRepeatedRefusals fails if recent closes can explain
// refusals forever: with 5 open and a provider that really allows 4, the cap
// must still come down after a few refusals even though a connection was
// closed a moment ago.
func TestLearnBelievesRepeatedRefusals(t *testing.T) {
	l := NewAccountLimiter(12)
	openN(t, l, 5)
	l.learn(time.Minute)
	l.noteClosed()
	l.release()
	for range maxHolds + 1 {
		l.learn(time.Minute)
	}
	if c := l.Cap(); c != 4 {
		t.Fatalf("cap after repeated refusals = %d, want 4", c)
	}
}

// TestLearnHoldsAtOneConnectionAfterOurClose fails if a refusal at a cap of 1
// is believed while the only slot is still counted by the provider because we
// closed that connection a moment ago: the caller would get the refusal as a
// failed article instead of waiting a moment for the provider to read the close.
func TestLearnHoldsAtOneConnectionAfterOurClose(t *testing.T) {
	l := NewAccountLimiter(1)
	openN(t, l, 1)
	l.noteClosed()
	l.release()
	lowered, ok := l.learn(time.Minute)
	if lowered || !ok {
		t.Fatalf("learn after our own close = lowered %v, ok %v, want a hold (false, true)", lowered, ok)
	}
}

// TestOthersDialingIgnoresRefusedWaiters fails if dials that were refused and
// wait for the others to land count as dials in progress, which would make
// them wait for one another for the whole settle time.
func TestOthersDialingIgnoresRefusedWaiters(t *testing.T) {
	l := NewAccountLimiter(4)
	p := NewPool(Config{}, PoolOptions{MaxConns: 4, Account: l})
	defer func() { _ = p.Close() }()
	p.mu.Lock()
	p.dialing = 3
	p.mu.Unlock()
	l.mu.Lock()
	l.used = 3
	l.mu.Unlock()
	if n := l.othersDialing(); n != 3 {
		t.Fatalf("others dialing = %d, want 3", n)
	}
	l.settling(2) // two of them were refused and wait
	if n := l.othersDialing(); n != 1 {
		t.Fatalf("others dialing with two waiting = %d, want 1", n)
	}
	l.settling(-2)
	p.mu.Lock()
	p.dialing = 0
	p.mu.Unlock()
}
