package engine

import (
	"context"
	"sync"
	"sync/atomic"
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
	// waiting counts, per rank, the acquireRank calls that are blocked.
	waiting map[int64]int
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
	return s.acquireRank(ctx, n, 0)
}

// acquireRank is acquire for a caller with a rank, the urgency of its job:
// lower is more urgent. A free unit goes to the most urgent waiter, so when
// several jobs share a server's connections the job ahead in the queue gets
// them first and the jobs behind it only the ones it leaves idle. Callers of
// equal rank do not hold each other back; plain acquire has rank 0 for all.
func (s *sem) acquireRank(ctx context.Context, n, rank int64) (int64, error) {
	queued := false
	leave := func() {
		if queued {
			s.mu.Lock()
			if s.waiting[rank]--; s.waiting[rank] <= 0 {
				delete(s.waiting, rank)
			}
			s.broadcastLocked() // a more urgent waiter that left frees the ones behind it
			s.mu.Unlock()
		}
	}
	for {
		s.mu.Lock()
		got := min(n, max(s.cap, 1))
		if (s.used+got <= s.cap || s.used == 0) && !s.urgentWaitingLocked(rank) {
			s.used += got
			if queued {
				if s.waiting[rank]--; s.waiting[rank] <= 0 {
					delete(s.waiting, rank)
				}
			}
			s.mu.Unlock()
			return got, nil
		}
		if !queued {
			if s.waiting == nil {
				s.waiting = map[int64]int{}
			}
			s.waiting[rank]++
			queued = true
		}
		ch := s.ch
		s.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			leave()
			return 0, ctx.Err()
		}
	}
}

// urgentWaitingLocked reports whether a caller more urgent than rank waits.
func (s *sem) urgentWaitingLocked(rank int64) bool {
	for r := range s.waiting {
		if r < rank {
			return true
		}
	}
	return false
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
	// waitedAt is when a caller last had to wait for tokens (unix nanoseconds).
	// Only the job limit reads it, to see that the limit holds the job back.
	waitedAt atomic.Int64
	// taken counts the bytes callers took, less the ones credited back. The share of the global
	// limit the torrents may use is worked out from how fast the others take (torrentLimits).
	taken atomic.Int64
	// inflow counts every token added to the balance since the start: by time, a credit or a
	// refund. A caller in debt is through when the inflow since its charge covers the debt it
	// stood behind; it does not wait for the charges that came after it.
	inflow float64
}

const (
	limiterStep  = 100 * time.Millisecond
	limiterBurst = 0.05 // seconds of credit that may accumulate
)

// limited reports whether a rate is set.
func (l *limiter) limited() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.rate > 0
}

func (l *limiter) setRate(bps int64) {
	l.mu.Lock()
	if float64(max(bps, 0)) == l.rate {
		l.mu.Unlock() // the same rate again keeps the balance, debt included
		return
	}
	l.refillLocked(time.Now())
	l.rate = float64(max(bps, 0))
	if l.rate == 0 {
		l.tokens = 0
	}
	l.mu.Unlock()
}

func (l *limiter) refillLocked(now time.Time) {
	if l.rate > 0 && !l.last.IsZero() {
		// Time accrues credit up to the burst. A balance above it (a refund)
		// is left as it is: clipping it would take back the refund.
		if burst := l.rate * limiterBurst; l.tokens < burst {
			l.addLocked(l.rate*now.Sub(l.last).Seconds(), burst)
		}
	}
	l.last = now
}

// addLocked adds x tokens, capped at ceil, and counts what was added in the inflow.
func (l *limiter) addLocked(x, ceil float64) {
	before := l.tokens
	l.tokens = min(l.tokens+x, max(ceil, before))
	if d := l.tokens - before; d > 0 {
		l.inflow += d
	}
}

// limitWaitNs is the time callers waited for a limiter, summed over all
// limiters; the tuner differences it (Pressure.LimitWaitNanos).
var limitWaitNs atomic.Int64

// take charges n bytes and blocks until the bucket is out of debt.
func (l *limiter) take(ctx context.Context, n int64) error {
	_, err := l.takeCharged(ctx, n)
	return err
}

// takeCharged is take that also reports whether n was charged: without a rate
// nothing is, and there is nothing to credit back. A charged caller whose wait
// is cancelled is still charged.
func (l *limiter) takeCharged(ctx context.Context, n int64) (bool, error) {
	l.mu.Lock()
	l.refillLocked(time.Now())
	if l.rate == 0 {
		l.mu.Unlock()
		return false, nil
	}
	l.tokens -= float64(n)
	l.taken.Add(n)
	// The caller is through once the inflow has covered the debt up to and including its own
	// charge. Waiting for the balance itself to be out of debt made it wait for every charge
	// that came after it as well: with many callers charging, the debt never ended and nobody
	// went through (the limit stopped the downloads instead of pacing them).
	owed, start := -l.tokens, l.inflow
	if owed > 0 {
		l.waitedAt.Store(time.Now().UnixNano())
	}
	l.mu.Unlock()
	for {
		l.mu.Lock()
		l.refillLocked(time.Now())
		left := owed - (l.inflow - start)
		if l.rate == 0 || left <= 0 {
			l.mu.Unlock()
			return true, nil
		}
		wait := min(time.Duration(left/l.rate*float64(time.Second)), limiterStep)
		l.waitedAt.Store(time.Now().UnixNano())
		l.mu.Unlock()
		t := time.NewTimer(max(wait, time.Millisecond))
		select {
		case <-t.C:
			limitWaitNs.Add(int64(max(wait, time.Millisecond)))
		case <-ctx.Done():
			t.Stop()
			return true, ctx.Err()
		}
	}
}

// credit returns n bytes (negative: charges more) after the real size of a
// charged article is known.
func (l *limiter) credit(n int64) {
	l.mu.Lock()
	l.taken.Add(-n)
	if l.rate > 0 {
		if n >= 0 {
			l.addLocked(float64(n), l.rate*limiterBurst)
		} else {
			l.tokens += float64(n)
		}
	}
	l.mu.Unlock()
}

// refund returns the whole charge of a caller whose bytes never came: unlike
// credit it is not clipped at the burst. The caller waited for those tokens
// already; clipping them would lose that wait, and an article that is charged
// again on the server that delivers it would cost the cap twice (GONZBD-263).
func (l *limiter) refund(n int64) {
	l.mu.Lock()
	l.taken.Add(-n)
	if l.rate > 0 {
		l.refillLocked(time.Now())
		l.tokens += float64(n)
		l.inflow += float64(n)
	}
	l.mu.Unlock()
}

// maxDebtSeconds bounds the debt the torrents can put on the global limit: two seconds of it.
const maxDebtSeconds = 2

// charge deducts n bytes that were received outside the limiter, the torrents' (the library moves
// those bytes itself), without waiting: the callers that take from the limiter wait for them. The
// debt is bounded at two seconds of the rate, so a burst of the library cannot stop the others for
// long.
func (l *limiter) charge(n int64) {
	l.mu.Lock()
	if l.rate > 0 && n > 0 {
		l.refillLocked(time.Now())
		l.tokens = max(l.tokens-float64(n), -l.rate*maxDebtSeconds)
	}
	l.mu.Unlock()
}
