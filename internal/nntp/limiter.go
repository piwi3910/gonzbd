package nntp

import (
	"sync"
	"time"
)

// AccountLimiter is a counting semaphore of connections shared by the pools of
// one provider account, so several server entries (hostnames, ports) of the
// same account never exceed the connections the provider allows.
type AccountLimiter struct {
	mu    sync.Mutex
	max   int
	used  int
	wake  chan struct{} // closed and replaced whenever a slot is released
	pools []*Pool       // pools sharing the allowance, for idle reclamation

	// parent, when set, is a wider allowance this one sits inside: a slot of
	// this limiter is also a slot of the parent (GONZBD-247: the endpoints of
	// one server share the server's ceiling, which sits inside its account's
	// allowance). children are the limiters inside this one.
	parent   *AccountLimiter
	children []*AccountLimiter

	// learned is an allowance below max learned from a provider that refused a
	// connection for capacity: the provider counts the connections of every
	// endpoint and server on the account, so it is kept on the outermost limiter
	// and holds for all of them. 0 means none; it expires at learnedUntil.
	learned      int
	learnedUntil time.Time
	peak         int       // most slots taken at once by connections that were established
	learnedAt    time.Time // when the cap was last learned or confirmed by a refusal

	// closed holds when recently closed connections gave up their slots: the
	// provider drops them only once it reads the close, so for a moment it
	// still counts them (see lingering).
	closed []time.Time
	holds  int // refusals in a row that were put down to closed connections
	heldAt time.Time
	settle int // refused dials waiting for the others to land
}

const (
	// closeLinger is how long after our close a provider may still count the
	// connection. A refusal in that window says nothing about the true limit.
	closeLinger = time.Second
	// probeAfter is how long a learned cap goes without a refusal before one
	// more connection is tried, so a cap learned too low heals long before it
	// expires.
	probeAfter = time.Minute
	// maxHolds is how many refusals in a row recent closes may explain.
	maxHolds = 3
)

// NewAccountLimiter returns a limiter allowing n concurrent connections
// (at least 1).
func NewAccountLimiter(n int) *AccountLimiter {
	return &AccountLimiter{max: max(n, 1), wake: make(chan struct{})}
}

// NewChildLimiter returns a limiter allowing n concurrent connections that all
// count against parent too: a connection is taken only when both have room.
// A nil parent gives an ordinary limiter.
func NewChildLimiter(parent *AccountLimiter, n int) *AccountLimiter {
	l := NewAccountLimiter(n)
	if parent != nil {
		l.parent = parent
		parent.mu.Lock()
		parent.children = append(parent.children, l)
		parent.mu.Unlock()
	}
	return l
}

// Detach removes a child limiter from its parent when its server goes away.
func (l *AccountLimiter) Detach() {
	p := l.parent
	if p == nil {
		return
	}
	p.mu.Lock()
	for i, c := range p.children {
		if c == l {
			p.children = append(p.children[:i], p.children[i+1:]...)
			break
		}
	}
	p.mu.Unlock()
}

// Used is how many connection slots are taken.
func (l *AccountLimiter) Used() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.used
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
	if l.used >= l.effMaxLocked() {
		l.mu.Unlock()
		return false
	}
	l.used++
	l.mu.Unlock()
	if l.parent != nil && !l.parent.tryAcquire() {
		l.mu.Lock()
		l.used--
		l.mu.Unlock()
		return false
	}
	return true
}

// TryTake takes one connection slot if one is free and never waits: a caller
// that must not compete with downloads (the speed test) uses it and gives the
// slot back with Give.
func (l *AccountLimiter) TryTake() bool { return l.tryAcquire() }

// Give returns a slot taken with TryTake.
func (l *AccountLimiter) Give() { l.release() }

func (l *AccountLimiter) release() {
	l.mu.Lock()
	l.used--
	l.pokeLocked()
	l.mu.Unlock()
	if l.parent != nil {
		l.parent.release()
	}
}

// poke wakes pools waiting for the allowance; a sibling's connection going
// idle makes it reclaimable.
func (l *AccountLimiter) poke() {
	l.mu.Lock()
	l.pokeLocked()
	l.mu.Unlock()
	if l.parent != nil {
		l.parent.poke()
	}
}

func (l *AccountLimiter) pokeLocked() {
	close(l.wake)
	l.wake = make(chan struct{})
	// A release on the parent is room for the children waiting on it.
	for _, c := range l.children {
		c.pokeChild()
	}
}

// pokeChild wakes the waiters of a child limiter without touching its
// parent. The parent's lock is held; a child never locks its parent while
// holding its own, so the order parent then child cannot deadlock.
func (l *AccountLimiter) pokeChild() {
	l.mu.Lock()
	close(l.wake)
	l.wake = make(chan struct{})
	l.mu.Unlock()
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
	if l.parent != nil {
		l.parent.register(p)
	}
}

func (l *AccountLimiter) unregister(p *Pool) {
	l.mu.Lock()
	for i, q := range l.pools {
		if q == p {
			l.pools = append(l.pools[:i], l.pools[i+1:]...)
			break
		}
	}
	l.mu.Unlock()
	if l.parent != nil {
		l.parent.unregister(p)
	}
}

// reclaimIdle closes one idle connection of another pool sharing the
// allowance, so a pool that needs a connection is not starved by connections
// that sit idle until their timeout. It reports whether a slot was freed.
func (l *AccountLimiter) reclaimIdle(except *Pool) bool {
	l.mu.Lock()
	pools := append([]*Pool(nil), l.pools...)
	room := l.used < l.max
	l.mu.Unlock()
	for _, p := range pools {
		if p != except && p.closeOneIdle() {
			return true
		}
	}
	// Starved by the wider allowance, not by this one: idle connections of the
	// servers sharing it are the ones to give way.
	return room && l.parent != nil && l.parent.reclaimIdle(except)
}

// effMaxLocked is the allowance in force: max, lowered by a learned limit
// while it lasts. l.mu held.
func (l *AccountLimiter) effMaxLocked() int {
	if l.learned > 0 && time.Now().Before(l.learnedUntil) {
		n := l.learned
		if time.Since(l.learnedAt) >= probeAfter {
			n++ // probe: a refusal steps back down, a success raises the cap
		}
		return min(n, l.max)
	}
	l.learned = 0
	return l.max
}

func (l *AccountLimiter) root() *AccountLimiter {
	for l.parent != nil {
		l = l.parent
	}
	return l
}

// Cap is the most connections the allowance admits now, learned limit included.
func (l *AccountLimiter) Cap() int {
	own := l.capOwn()
	r := l.root()
	r.mu.Lock()
	defer r.mu.Unlock()
	return min(r.effMaxLocked(), own)
}

func (l *AccountLimiter) capOwn() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.max
}

// liveTotal counts the connections established under the outermost allowance:
// its taken slots less the dials in progress, and how many dials are in
// progress.
func (l *AccountLimiter) liveTotal() (established, dialing int) {
	r := l.root()
	r.mu.Lock()
	pools := append([]*Pool(nil), r.pools...)
	used := r.used
	r.mu.Unlock()
	for _, p := range pools {
		p.mu.Lock()
		dialing += p.dialing
		p.mu.Unlock()
	}
	return used - dialing, dialing
}

// settling counts the refused dials waiting for the others to land (see
// Pool.settleDials), which must not wait for one another.
func (l *AccountLimiter) settling(d int) {
	r := l.root()
	r.mu.Lock()
	r.settle += d
	r.mu.Unlock()
}

// othersDialing is how many dials are in progress that are not themselves
// refused and waiting.
func (l *AccountLimiter) othersDialing() int {
	_, dialing := l.liveTotal()
	r := l.root()
	r.mu.Lock()
	defer r.mu.Unlock()
	return max(dialing-r.settle, 0)
}

// opened notes that a connection was established: the provider let the
// allowance reach this many, which is what a later refusal is measured against.
func (l *AccountLimiter) opened() {
	r := l.root()
	r.mu.Lock()
	r.peak = max(r.peak, r.used)
	if r.learned > 0 && r.used > r.learned && time.Now().Before(r.learnedUntil) {
		// The probe past the learned cap was accepted: it was too low.
		r.learned = min(r.used, r.max)
		r.learnedAt = time.Now()
	}
	r.mu.Unlock()
}

// noteClosed records that an established connection was closed and its slot is
// about to be returned.
func (l *AccountLimiter) noteClosed() {
	r := l.root()
	now := time.Now()
	r.mu.Lock()
	r.pruneClosedLocked(now)
	r.closed = append(r.closed, now)
	r.mu.Unlock()
}

func (l *AccountLimiter) pruneClosedLocked(now time.Time) {
	i := 0
	for i < len(l.closed) && now.Sub(l.closed[i]) > closeLinger {
		i++
	}
	l.closed = l.closed[i:]
}

// learn records that the provider refused a connection. The cap steps down by
// one from what it was (or to the most connections seen open together, if that
// is lower), but never below the connections established now. It holds for ttl
// for every endpoint and server on the allowance. lowered reports a cap now
// below what it was.
func (l *AccountLimiter) learn(ttl time.Duration) (lowered bool, ok bool) {
	established, _ := l.liveTotal()
	r := l.root()
	r.mu.Lock()
	defer r.mu.Unlock()
	cur := r.effMaxLocked()
	n := min(r.peak, cur-1)
	// The refusal came while the established connections were open, so the
	// provider allows at least that many, unless it allows fewer than it did.
	n = max(n, min(established, cur))
	// Connections we just closed may still be counted by the provider. If
	// counting them explains the refusal (established plus those reach the
	// cap), it shows nothing about the limit: hold the cap. A few holds in a
	// row are allowed; past that the closes are not the explanation (steady
	// churn always has some) and the refusal is believed.
	now := time.Now()
	r.pruneClosedLocked(now)
	if now.Sub(r.heldAt) > closeLinger {
		r.holds = 0
	}
	// This holds for a cap of 1 too: with nothing established, the one slot
	// is still taken at the provider by the connection we closed a moment ago.
	if n < cur && established+len(r.closed) >= cur && r.holds < maxHolds {
		r.holds++
		r.heldAt = now
		return false, true
	}
	r.holds = 0
	if n < 1 {
		// Nothing established yet to measure against: if other connections or
		// dials hold slots, wait for them; alone, the refusal is a real error.
		return false, r.used > 1
	}
	if n >= cur {
		// Refused with the cap's worth of connections open: the provider holds
		// ones we no longer count. Keep the cap and wait.
		r.learnedUntil = time.Now().Add(ttl)
		r.learnedAt = time.Now()
		return false, cur > 1
	}
	r.learned, r.peak = n, n
	r.learnedUntil = time.Now().Add(ttl)
	r.learnedAt = time.Now()
	return true, true
}
