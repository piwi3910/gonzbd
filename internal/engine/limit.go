package engine

import (
	"context"
	"sync"
	"time"
)

// sem is a counting semaphore with a capacity that can change at runtime. It
// backs the memory budget (units are bytes) and the per-server request slots
// (units are requests).
type sem struct {
	mu   sync.Mutex
	cap  int64
	used int64
	ch   chan struct{} // closed and replaced on every release or capacity change
}

func newSem(capacity int64) *sem {
	return &sem{cap: capacity, ch: make(chan struct{})}
}

// usage returns the units held and the capacity.
func (s *sem) usage() (used, capacity int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.used, s.cap
}

func (s *sem) setCap(n int64) {
	s.mu.Lock()
	if s.cap != n {
		s.cap = n
		s.broadcastLocked()
	}
	s.mu.Unlock()
}

func (s *sem) broadcastLocked() {
	close(s.ch)
	s.ch = make(chan struct{})
}

// acquire blocks until n units are free and returns the units actually taken:
// a request larger than the capacity is clamped to it, so it can never wait
// forever. It returns 0 and the context error if ctx ends first.
func (s *sem) acquire(ctx context.Context, n int64) (int64, error) {
	for {
		s.mu.Lock()
		got := min(n, max(s.cap, 1))
		if s.used+got <= s.cap || s.used == 0 {
			s.used += got
			s.mu.Unlock()
			return got, nil
		}
		ch := s.ch
		s.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
}

func (s *sem) release(n int64) {
	s.mu.Lock()
	s.used -= n
	s.broadcastLocked()
	s.mu.Unlock()
}

// limiter is a token bucket on decoded bytes that allows debt: take deducts
// first and then waits until the balance is non-negative again. Waiting in
// short steps that re-read the rate means SetBandwidthLimit applies within
// one step, however long the debt was when the limit changed.
type limiter struct {
	mu     sync.Mutex
	rate   float64 // bytes per second; 0 = unlimited
	tokens float64
	last   time.Time
}

const (
	limiterStep  = 100 * time.Millisecond
	limiterBurst = 0.05 // seconds of credit that may accumulate
)

func (l *limiter) setRate(bps int64) {
	l.mu.Lock()
	l.refillLocked(time.Now())
	l.rate = float64(max(bps, 0))
	if l.rate == 0 {
		l.tokens = 0
	}
	l.mu.Unlock()
}

func (l *limiter) refillLocked(now time.Time) {
	if l.rate > 0 && !l.last.IsZero() {
		l.tokens += l.rate * now.Sub(l.last).Seconds()
		l.tokens = min(l.tokens, l.rate*limiterBurst)
	}
	l.last = now
}

// take charges n bytes and blocks until the bucket is out of debt.
func (l *limiter) take(ctx context.Context, n int64) error {
	l.mu.Lock()
	l.refillLocked(time.Now())
	if l.rate == 0 {
		l.mu.Unlock()
		return nil
	}
	l.tokens -= float64(n)
	l.mu.Unlock()
	for {
		l.mu.Lock()
		l.refillLocked(time.Now())
		if l.rate == 0 || l.tokens >= 0 {
			l.mu.Unlock()
			return nil
		}
		wait := min(time.Duration(-l.tokens/l.rate*float64(time.Second)), limiterStep)
		l.mu.Unlock()
		t := time.NewTimer(max(wait, time.Millisecond))
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		}
	}
}

// credit returns n bytes (negative: charges more) after the real size of a
// charged article is known.
func (l *limiter) credit(n int64) {
	l.mu.Lock()
	if l.rate > 0 {
		l.tokens += float64(n)
		l.tokens = min(l.tokens, l.rate*limiterBurst)
	}
	l.mu.Unlock()
}
