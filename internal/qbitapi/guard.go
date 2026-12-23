package qbitapi

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

// credential is who a request is: the API's own login or a key, with the scope that limits it.
type credential struct {
	// kind is "login" for the user name and password of Settings, "key" for a main or per-app key.
	kind    string
	scope   apikeys.Scope
	keyID   string
	ownerID int64
	// label words the credential for the audit log: a name and a prefix, never the secret.
	label string
	// secret is the key of a "key" login, kept in memory with the session so that a key that is revoked
	// or replaced ends the sessions it opened at once. It is never logged or returned.
	secret string
	// gen is the generation of the API's own credentials a "login" session was opened under.
	gen uint64
}

// limitKey names the credential in the rate limiter.
func (c credential) limitKey() string {
	if c.keyID != "" {
		return "key:" + c.keyID
	}
	return c.kind + ":" + string(c.scope)
}

// session is a signed-in client of /api/v2/auth/login.
type session struct {
	cred    credential
	expires time.Time
}

const (
	sessionTTL  = time.Hour // as qBittorrent's default web UI session timeout
	maxSessions = 1000
)

// sessions are kept in memory: a restart signs every client out, and a client signs in again when
// it is answered 403.
type sessions struct {
	now func() time.Time
	mu  sync.Mutex
	m   map[string]*session
}

func newSessions(now func() time.Time) *sessions {
	return &sessions{now: now, m: map[string]*session{}}
}

// open starts a session and returns its SID.
func (s *sessions) open(c credential) (string, error) {
	var b [18]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	sid := hex.EncodeToString(b[:])
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.m) >= maxSessions {
		s.prune(now)
	}
	s.m[sid] = &session{cred: c, expires: now.Add(sessionTTL)}
	return sid, nil
}

// drop ends a session.
func (s *sessions) drop(sid string) {
	s.mu.Lock()
	delete(s.m, sid)
	s.mu.Unlock()
}

// get returns the credential of a live session and extends it.
func (s *sessions) get(sid string) (credential, bool) {
	if sid == "" {
		return credential{}, false
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	se := s.m[sid]
	if se == nil {
		return credential{}, false
	}
	if now.After(se.expires) {
		delete(s.m, sid)
		return credential{}, false
	}
	se.expires = now.Add(sessionTTL)
	return se.cred, true
}

// prune drops the expired sessions and, if the set is still full, the quarter that expires first.
func (s *sessions) prune(now time.Time) {
	for k, se := range s.m {
		if now.After(se.expires) {
			delete(s.m, k)
		}
	}
	if len(s.m) < maxSessions {
		return
	}
	n := len(s.m) / 4
	for k := range s.m {
		delete(s.m, k)
		if n--; n <= 0 {
			return
		}
	}
}

// Login limits: a client address that fails maxFails logins in a row is refused any login for banFor.
const (
	maxFails = 5
	banFor   = 5 * time.Minute
)

// loginLimiter bans an address after repeated failed logins, as qBittorrent does (it bans for an
// hour after five); the ban is shorter here because the address of a proxy may be shared.
type loginLimiter struct {
	now func() time.Time
	mu  sync.Mutex
	m   map[string]*failState
}

type failState struct {
	fails int
	until time.Time
	last  time.Time
}

const maxTracked = 10000

func newLoginLimiter(now func() time.Time) *loginLimiter {
	return &loginLimiter{now: now, m: map[string]*failState{}}
}

// blockedFor says how long ip is banned, 0 when it is not.
func (l *loginLimiter) blockedFor(ip string) time.Duration {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if f := l.m[ip]; f != nil && now.Before(f.until) {
		return f.until.Sub(now)
	}
	return 0
}

// fail records a failed login of ip and reports whether it is banned now.
func (l *loginLimiter) fail(ip string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.m[ip]
	if f == nil {
		if len(l.m) >= maxTracked {
			for k, v := range l.m {
				if now.Sub(v.last) > banFor {
					delete(l.m, k)
				}
			}
			if len(l.m) >= maxTracked {
				clear(l.m)
			}
		}
		f = &failState{}
		l.m[ip] = f
	}
	if now.Sub(f.last) > banFor && !now.Before(f.until) {
		f.fails = 0 // old failures are forgotten
	}
	f.last = now
	f.fails++
	if f.fails >= maxFails {
		f.until = now.Add(banFor)
		f.fails = 0
		return true
	}
	return false
}

// ok forgets the failures of ip.
func (l *loginLimiter) ok(ip string) {
	l.mu.Lock()
	delete(l.m, ip)
	l.mu.Unlock()
}

// Default request limit of one credential, as on the native API: 20 requests a second, bursts of 60.
const (
	DefaultRate  = 20
	DefaultBurst = 60
)

// rateLimiter is a set of token buckets, one per credential.
type rateLimiter struct {
	now   func() time.Time
	rate  float64
	burst float64
	mu    sync.Mutex
	m     map[string]*bucket
}

type bucket struct {
	tokens float64
	at     time.Time
}

func newRateLimiter(now func() time.Time, rate, burst float64) *rateLimiter {
	return &rateLimiter{now: now, rate: rate, burst: burst, m: map[string]*bucket{}}
}

// take spends one token of key, or says how long until one is there.
func (r *rateLimiter) take(key string) (bool, time.Duration) {
	now := r.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	b := r.m[key]
	if b == nil {
		if len(r.m) >= maxTracked {
			clear(r.m)
		}
		b = &bucket{tokens: r.burst, at: now}
		r.m[key] = b
	}
	if d := now.Sub(b.at); d > 0 {
		b.tokens = math.Min(r.burst, b.tokens+d.Seconds()*r.rate)
		b.at = now
	}
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) / r.rate * float64(time.Second))
}
