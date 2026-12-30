package remotedl

import (
	"context"
	"sync"
)

// sem limits the transfers open to one source at once, across every job. The limit can change while jobs
// run: a waiter re-reads it when a slot frees or the limit moves.
type sem struct {
	mu   sync.Mutex
	cap  int
	used int
	peak int
	ch   chan struct{} // closed and replaced on every release or change of the limit
}

func newSem(n int) *sem { return &sem{cap: max(n, 1), ch: make(chan struct{})} }

func (s *sem) setCap(n int) {
	n = max(n, 1)
	s.mu.Lock()
	if s.cap != n {
		s.cap = n
		close(s.ch)
		s.ch = make(chan struct{})
	}
	s.mu.Unlock()
}

// acquire waits for a free slot; it fails only when ctx ends.
func (s *sem) acquire(ctx context.Context) error {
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

func (s *sem) release() {
	s.mu.Lock()
	s.used--
	close(s.ch)
	s.ch = make(chan struct{})
	s.mu.Unlock()
}

func (s *sem) peakUsed() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.peak
}

// tryAcquire takes a free slot if there is one and never waits.
func (s *sem) tryAcquire() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.used >= s.cap {
		return false
	}
	s.used++
	s.peak = max(s.peak, s.used)
	return true
}
