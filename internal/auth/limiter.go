package auth

import (
	"strings"
	"sync"
	"time"
)

const (
	maxFailures   = 5
	failureWindow = 5 * time.Minute
	blockDuration = 5 * time.Minute
	maxBlock      = time.Hour // ceiling of the per-account backoff
	maxAccounts   = 10000     // bound on tracked account names (known or not)

	beginWindow = time.Minute
	maxBegins   = 30 // unauthenticated passkey challenges per address per beginWindow
)

// limiter slows password, two-factor and recovery-code guessing, in memory (a
// restart clears it). It counts failures twice:
//
//   - per address: blockDuration after maxFailures within failureWindow. A
//     success never clears it, so signing in to one's own account does not buy
//     more guesses at another; it only decays with time.
//   - per account (the lower-cased name, whether or not it exists, so a block
//     does not reveal which names are real): the same threshold, but each
//     further block doubles up to maxBlock, and only a successful sign-in to
//     that account clears it. This is what stops guessing spread over many
//     addresses, or behind one proxy address.
type limiter struct {
	now    func() time.Time
	mu     sync.Mutex
	ips    map[string]*attempts
	accts  map[string]*attempts
	begins map[string][]time.Time
}

type attempts struct {
	failures     []time.Time
	blockedUntil time.Time
	strikes      int // blocks served so far, for the backoff
}

func newLimiter(now func() time.Time) *limiter {
	return &limiter{now: now, ips: map[string]*attempts{}, accts: map[string]*attempts{}, begins: map[string][]time.Time{}}
}

func acctKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func blocked(m map[string]*attempts, key string, now time.Time) time.Duration {
	a := m[key]
	if a == nil {
		return 0
	}
	if d := a.blockedUntil.Sub(now); d > 0 {
		return d
	}
	return 0
}

// blockedFor returns how long ip stays blocked, or 0.
func (l *limiter) blockedFor(ip string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return blocked(l.ips, ip, l.now())
}

// accountBlockedFor returns how long sign-ins to the account stay blocked, or 0.
func (l *limiter) accountBlockedFor(name string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return blocked(l.accts, acctKey(name), l.now())
}

func (l *limiter) record(m map[string]*attempts, key string, now time.Time, backoff bool) {
	a := m[key]
	if a == nil {
		a = &attempts{}
		m[key] = a
	}
	a.failures = append(a.failures, now)
	if len(a.failures) >= maxFailures {
		d := blockDuration
		if backoff {
			for i := 0; i < a.strikes && d < maxBlock; i++ {
				d *= 2
			}
			d = min(d, maxBlock)
			a.strikes++
		}
		a.blockedUntil = now.Add(d)
		a.failures = nil
	}
}

// fail counts a failed sign-in against the address.
func (l *limiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.prune(now)
	l.record(l.ips, ip, now, false)
}

// failAccount counts a failed password, two-factor or recovery-code check
// against the account.
func (l *limiter) failAccount(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.prune(now)
	key := acctKey(name)
	if _, ok := l.accts[key]; !ok && len(l.accts) >= maxAccounts {
		l.evictAccount(now)
	}
	l.record(l.accts, key, now, true)
}

// resetAccount clears the failures and the backoff of one account, after a
// successful sign-in to it. It touches nothing else.
func (l *limiter) resetAccount(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.accts, acctKey(name))
}

// allowBegin counts an unauthenticated passkey challenge request from ip and
// reports whether it is within the allowance.
func (l *limiter) allowBegin(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	kept := l.begins[ip][:0]
	for _, t := range l.begins[ip] {
		if now.Sub(t) < beginWindow {
			kept = append(kept, t)
		}
	}
	if len(kept) >= maxBegins {
		l.begins[ip] = kept
		return false
	}
	l.begins[ip] = append(kept, now)
	if len(l.begins) > maxAccounts {
		for k, ts := range l.begins {
			if len(ts) == 0 || now.Sub(ts[len(ts)-1]) >= beginWindow {
				delete(l.begins, k)
			}
		}
	}
	return true
}

// evictAccount drops the idle account entry with the oldest failure; entries
// under an active block are kept.
func (l *limiter) evictAccount(now time.Time) {
	victim, at := "", time.Time{}
	for k, a := range l.accts {
		if now.Before(a.blockedUntil) || len(a.failures) == 0 {
			continue
		}
		if victim == "" || a.failures[len(a.failures)-1].Before(at) {
			victim, at = k, a.failures[len(a.failures)-1]
		}
	}
	if victim != "" {
		delete(l.accts, victim)
	}
}

// prune drops entries with no recent failures and no active block, bounding
// memory under a spray of source addresses.
func (l *limiter) prune(now time.Time) {
	for _, m := range []map[string]*attempts{l.ips, l.accts} {
		for k, a := range m {
			kept := a.failures[:0]
			for _, t := range a.failures {
				if now.Sub(t) < failureWindow {
					kept = append(kept, t)
				}
			}
			a.failures = kept
			// An account keeps its backoff strikes for a while after a block ends.
			if len(kept) == 0 && now.Sub(a.blockedUntil) >= maxBlock {
				delete(m, k)
			}
		}
	}
}
