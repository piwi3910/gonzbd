package clientimport

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// DefaultTTL is how long a preview stays applicable.
const DefaultTTL = 15 * time.Minute

// NewToken returns a fresh random token or id.
func NewToken() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Pending holds previews until they are applied, cancelled or expire. It is
// safe for concurrent use.
type Pending[T any] struct {
	ttl time.Duration
	now func() time.Time
	mu  sync.Mutex
	m   map[string]*pendingEntry[T]
}

type pendingEntry[T any] struct {
	v     T
	until time.Time
	timer *time.Timer
}

// NewPending returns a store whose entries live ttl; zero means DefaultTTL.
func NewPending[T any](ttl time.Duration) *Pending[T] {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &Pending[T]{ttl: ttl, now: time.Now, m: map[string]*pendingEntry[T]{}}
}

// SetClock replaces the clock; for tests.
func (p *Pending[T]) SetClock(now func() time.Time) { p.now = now }

// TTL is how long an entry lives.
func (p *Pending[T]) TTL() time.Duration { return p.ttl }

// Put stores v under a new token and returns the token and when it expires.
func (p *Pending[T]) Put(v T) (string, time.Time) {
	token := NewToken()
	exp := p.now().Add(p.ttl)
	e := &pendingEntry[T]{v: v, until: exp}
	e.timer = time.AfterFunc(p.ttl, func() { p.Drop(token) })
	p.mu.Lock()
	p.m[token] = e
	p.mu.Unlock()
	return token, exp
}

// Get returns the entry for token unless it expired.
func (p *Pending[T]) Get(token string) (T, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.m[token]
	if ok && !p.now().Before(e.until) {
		e.timer.Stop()
		delete(p.m, token)
		ok = false
	}
	if !ok {
		var zero T
		return zero, false
	}
	return e.v, true
}

// Drop discards token's entry and reports whether it was there.
func (p *Pending[T]) Drop(token string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.m[token]
	if ok {
		e.timer.Stop()
		delete(p.m, token)
	}
	return ok
}

// Len is the number of entries waiting.
func (p *Pending[T]) Len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.m)
}
