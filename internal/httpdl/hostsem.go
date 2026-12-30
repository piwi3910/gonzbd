package httpdl

import (
	"context"
	"sync"
)

// hostSem limits the connections open to one host, across every job (GONZBD-224). The limit can
// change while jobs run: a waiter re-reads it when a slot frees or the limit moves.
type hostSem struct {
	mu   sync.Mutex
	cap  int
	used int
	peak int           // the most connections that were in use at once (read by the tests)
	ch   chan struct{} // closed and replaced on every release or change of the limit
}

func newHostSem(n int) *hostSem { return &hostSem{cap: max(n, 1), ch: make(chan struct{})} }

func (s *hostSem) setCap(n int) {
	n = max(n, 1)
	s.mu.Lock()
	if s.cap != n {
		s.cap = n
		close(s.ch)
		s.ch = make(chan struct{})
	}
	s.mu.Unlock()
}

// acquire waits for a free connection; it fails only when ctx ends.
func (s *hostSem) acquire(ctx context.Context) error {
	for {
		s.mu.Lock()
		if s.used < s.cap {
			s.used++
			s.peak = max(s.peak, s.used)
			s.mu.Unlock()
			return nil
		}
		ch := s.ch
		s.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (s *hostSem) release() {
	s.mu.Lock()
	s.used--
	close(s.ch)
	s.ch = make(chan struct{})
	s.mu.Unlock()
}

// tryAcquire takes a free connection if there is one and never waits.
func (s *hostSem) tryAcquire() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.used >= s.cap {
		return false
	}
	s.used++
	s.peak = max(s.peak, s.used)
	return true
}
