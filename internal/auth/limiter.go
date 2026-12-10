package auth

import (
	"sync"
	"time"
)

const (
	maxFailures   = 5
	failureWindow = 5 * time.Minute
	blockDuration = 5 * time.Minute
)

// limiter blocks an IP for blockDuration after maxFailures failed logins
// within failureWindow. State is in memory: a restart clears it.
type limiter struct {
	now func() time.Time
	mu  sync.Mutex
	ips map[string]*attempts
}

type attempts struct {
	failures     []time.Time
	blockedUntil time.Time
}

func newLimiter(now func() time.Time) *limiter {
	return &limiter{now: now, ips: map[string]*attempts{}}
}

// blockedFor returns how long ip stays blocked, or 0.
func (l *limiter) blockedFor(ip string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.ips[ip]
	if a == nil {
		return 0
	}
	if d := a.blockedUntil.Sub(l.now()); d > 0 {
		return d
	}
	return 0
}

func (l *limiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.prune(now)
	a := l.ips[ip]
	if a == nil {
		a = &attempts{}
		l.ips[ip] = a
	}
	a.failures = append(a.failures, now)
	if len(a.failures) >= maxFailures {
		a.blockedUntil = now.Add(blockDuration)
		a.failures = nil
	}
}

func (l *limiter) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.ips, ip)
}

// prune drops entries with no recent failures and no active block, bounding
// memory under a spray of source addresses.
func (l *limiter) prune(now time.Time) {
	for ip, a := range l.ips {
		kept := a.failures[:0]
		for _, t := range a.failures {
			if now.Sub(t) < failureWindow {
				kept = append(kept, t)
			}
		}
		a.failures = kept
		if len(kept) == 0 && !now.Before(a.blockedUntil) {
			delete(l.ips, ip)
		}
	}
}
