package nntp

import "sync"

// AccountLimiter is a counting semaphore of connections shared by the pools of
// one provider account, so several server entries (hostnames, ports) of the
// same account never exceed the connections the provider allows.
type AccountLimiter struct {
	mu    sync.Mutex
	max   int
	used  int
	wake  chan struct{} // closed and replaced whenever a slot is released
	pools []*Pool       // pools sharing the allowance, for idle reclamation
}

// NewAccountLimiter returns a limiter allowing n concurrent connections
// (at least 1).
func NewAccountLimiter(n int) *AccountLimiter {
	return &AccountLimiter{max: max(n, 1), wake: make(chan struct{})}
}

// SetMax changes the allowance (at least 1). Lowering it below the connections
// in use does not close any; new connections wait until enough are released.
func (l *AccountLimiter) SetMax(n int) {
	l.mu.Lock()
	l.max = max(n, 1)
	l.pokeLocked()
	l.mu.Unlock()
}

// tryAcquire takes one connection slot if any is free.
func (l *AccountLimiter) tryAcquire() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.used >= l.max {
		return false
	}
	l.used++
	return true
}

func (l *AccountLimiter) release() {
	l.mu.Lock()
	l.used--
	l.pokeLocked()
	l.mu.Unlock()
}

// poke wakes pools waiting for the allowance; a sibling's connection going
// idle makes it reclaimable.
func (l *AccountLimiter) poke() {
	l.mu.Lock()
	l.pokeLocked()
	l.mu.Unlock()
}

func (l *AccountLimiter) pokeLocked() {
	close(l.wake)
	l.wake = make(chan struct{})
}

// changed returns a channel closed by the next release. Take it before the
// tryAcquire whose failure you intend to wait out, so no release is missed.
func (l *AccountLimiter) changed() <-chan struct{} {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.wake
}

func (l *AccountLimiter) register(p *Pool) {
	l.mu.Lock()
	l.pools = append(l.pools, p)
	l.mu.Unlock()
}

func (l *AccountLimiter) unregister(p *Pool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, q := range l.pools {
		if q == p {
			l.pools = append(l.pools[:i], l.pools[i+1:]...)
			return
		}
	}
}

// reclaimIdle closes one idle connection of another pool sharing the
// allowance, so a pool that needs a connection is not starved by connections
// that sit idle until their timeout. It reports whether a slot was freed.
func (l *AccountLimiter) reclaimIdle(except *Pool) bool {
	l.mu.Lock()
	pools := append([]*Pool(nil), l.pools...)
	l.mu.Unlock()
	for _, p := range pools {
		if p != except && p.closeOneIdle() {
			return true
		}
	}
	return false
}
