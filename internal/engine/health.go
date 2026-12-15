package engine

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/redact"
)

// Defaults of the per-server circuit breaker (GONZBD-107).
const (
	defaultDownAfter = 3                // consecutive connection failures that mark a server down
	defaultDownBase  = 2 * time.Second  // first cool-off
	defaultDownMax   = 60 * time.Second // cool-off cap
	defaultGiveUp    = 10 * time.Minute // down this long: stop holding articles for it

	// An optional server (GONZBD-179) that goes down is skipped for a longer
	// back-off, and nothing waits for it.
	defaultOptionalBase = time.Minute
	defaultOptionalMax  = 15 * time.Minute
)

// role is what a server entry is configured to be.
type role uint8

const (
	roleNormal role = iota
	roleRequired
	roleOptional
)

func roleOf(s dl.Server) role {
	switch {
	case s.Required:
		return roleRequired
	case s.Optional:
		return roleOptional
	}
	return roleNormal
}

// health tracks, per server entry, consecutive connection-level failures
// (dial refused, timeout, reset, EOF; never "no such article" and never an
// NNTP reply). After downAfter of them in a row the server is down: while
// another eligible server is up, no worker takes articles for it except one
// probe article per cool-off, and queued articles are routed to the other
// servers. The cool-off doubles with each failed probe up to a cap; any
// answer from the server (an article or "not found") resets everything.
//
// Down never fails an article by itself. When no other server is up there
// is nothing to fail over to, so the server is not gated at all and the
// ordinary per-article retry policy applies.
type health struct {
	mu              sync.Mutex
	now             func() time.Time
	log             *slog.Logger
	after           int
	base            time.Duration
	max             time.Duration
	giveUp          time.Duration
	optBase, optMax time.Duration
	m               map[string]*srvHealth

	bad atomic.Int64  // entries in m: zero is the healthy fast path
	gen atomic.Uint64 // bumped on every down/up transition
}

type srvHealth struct {
	name     string
	fails    int
	down     bool
	level    int
	until    time.Time // end of the current cool-off
	since    time.Time
	lastErr  string // redacted text of the latest connection failure
	authErr  bool   // the latest failure was a refused login
	role     role
	released bool // an optional server's skip window ended and the routes were rebuilt
	probing  bool
	probeSeg *segState
}

func newHealth(log *slog.Logger, after int, base, maxCool, giveUp time.Duration) *health {
	if giveUp <= 0 {
		giveUp = defaultGiveUp
	}
	if after <= 0 {
		after = defaultDownAfter
	}
	if base <= 0 {
		base = defaultDownBase
	}
	if maxCool <= 0 {
		maxCool = defaultDownMax
	}
	return &health{now: time.Now, log: log, after: after, base: base, max: max(maxCool, base), giveUp: giveUp,
		optBase: defaultOptionalBase, optMax: defaultOptionalMax, m: map[string]*srvHealth{}}
}

func (h *health) cool(level int) time.Duration {
	return min(h.base<<min(level, 20), h.max)
}

// coolFor is the cool-off of e at a back-off level: the ordinary one, or the
// longer one of an optional server.
func (h *health) coolFor(e *srvHealth, level int) time.Duration {
	if e.role == roleOptional {
		return min(h.optBase<<min(level, 20), max(h.optMax, h.optBase))
	}
	return h.cool(level)
}

// failed records one connection-level failure of server id; err is kept,
// redacted, as the reason shown to the operator.
func (h *health) failed(id, name string, err error) { h.failedAs(id, name, err, roleNormal) }

// failedAs is failed for a server entry of the given role.
func (h *health) failedAs(id, name string, err error, r role) {
	var msg string
	if err != nil {
		msg = redact.String(err.Error())
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.m[id]
	if e == nil {
		e = &srvHealth{}
		h.m[id] = e
		h.bad.Add(1)
	}
	e.fails++
	e.name = name
	e.role = r
	e.lastErr = msg
	e.authErr = err != nil && nntp.IsAuthError(err)
	e.probing, e.probeSeg = false, nil
	if e.fails < h.after {
		return
	}
	now := h.now()
	switch {
	case !e.down:
		e.down, e.level, e.since, e.released = true, 0, now, false
		e.until = now.Add(h.coolFor(e, 0))
		h.gen.Add(1)
		h.log.Warn("server marked down after consecutive connection failures",
			"server", name, "server_id", id, "failures", e.fails, "retry_in", h.coolFor(e, 0).String(), "role", r)
	case !now.Before(e.until):
		e.level++
		e.until = now.Add(h.coolFor(e, e.level))
		if e.role == roleOptional {
			e.released = false // skipped again for the longer back-off
			h.gen.Add(1)
		}
	}
}

// ok records that server id answered (an article or a definitive "not
// found"): its failure streak ends and a down server is up again.
func (h *health) ok(id, name string) {
	if h.bad.Load() == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.m[id]
	if e == nil {
		return
	}
	delete(h.m, id)
	h.bad.Add(-1)
	if e.down {
		h.gen.Add(1)
		h.log.Info("server is back up", "server", name, "server_id", id, "down_for", h.now().Sub(e.since).Round(time.Millisecond).String())
	}
}

func (h *health) isDown(id string) bool {
	if h.bad.Load() == 0 {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.m[id]
	return e != nil && e.down
}

// gated reports whether workers of server id must hold back: it is down and
// at least one other server of snap is not.
func (h *health) gated(id string, snap []dl.Server) bool {
	if h.bad.Load() == 0 {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.m[id]
	if e == nil || !e.down {
		return false
	}
	if e.role == roleRequired {
		return true // never given up on: downloads wait for it
	}
	if h.now().Sub(e.since) > h.giveUp {
		// Down for too long to keep articles waiting for it: its workers
		// run again under the ordinary retry policy, which fails the
		// articles no other server has.
		return false
	}
	for _, s := range snap {
		if s.ID == id {
			continue
		}
		if e := h.m[s.ID]; e == nil || !e.down {
			return true
		}
	}
	return false
}

// admit lets the caller, a worker of a gated server id, take work: only once
// the cool-off is over and for one probe article at a time. The caller must
// follow with setProbe, or endProbe when it found no article.
func (h *health) admit(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.m[id]
	if e == nil || !e.down {
		return true
	}
	if e.probing || h.now().Before(e.until) {
		return false
	}
	e.probing = true
	return true
}

func (h *health) setProbe(id string, s *segState) {
	h.mu.Lock()
	if e := h.m[id]; e != nil && e.probing {
		e.probeSeg = s
	}
	h.mu.Unlock()
}

func (h *health) endProbe(id string) {
	h.mu.Lock()
	if e := h.m[id]; e != nil {
		e.probing, e.probeSeg = false, nil
	}
	h.mu.Unlock()
}

// release frees the probe slot held for s, if any: the article ended
// without a verdict on the server (cancelled, rerouted).
func (h *health) release(s *segState) {
	if h.bad.Load() == 0 {
		return
	}
	h.mu.Lock()
	for _, e := range h.m {
		if e.probeSeg == s {
			e.probing, e.probeSeg = false, nil
		}
	}
	h.mu.Unlock()
}

// outage describes the servers that have been down for a long time, for the
// explanation of a failed job; empty when there are none.
func (h *health) outage() string {
	s, _ := h.outageKind()
	return s
}

// outageKind is outage and whether every server that is down refused its
// login.
func (h *health) outageKind() (text string, auth bool) {
	if h.bad.Load() == 0 {
		return "", false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	var parts []string
	nAuth := 0
	for id, e := range h.m {
		if !e.down {
			continue
		}
		n := e.name
		if n == "" {
			n = id
		}
		if e.authErr {
			parts = append(parts, fmt.Sprintf("server %s refused the login for %s", n, h.now().Sub(e.since).Round(time.Second)))
			nAuth++
		} else {
			parts = append(parts, fmt.Sprintf("server %s unreachable for %s", n, h.now().Sub(e.since).Round(time.Second)))
		}
	}
	slices.Sort(parts)
	return strings.Join(parts, "; "), nAuth > 0 && nAuth == len(parts)
}

// ServerHealth is the engine's view of one server entry that has recently
// failed to connect.
type ServerHealth struct {
	ID       string
	Down     bool
	Failures int       // consecutive connection failures
	Since    time.Time // when the server was marked down; zero while up
	// NextRetry is the end of the current cool-off, when the next probe
	// article may go to the server; zero while up.
	NextRetry time.Time
	LastError string // redacted text of the latest connection failure
	// Optional and Required echo the role of the entry. Skipped is set while an
	// optional server is in its back-off: nothing is asked of it until NextRetry.
	Optional, Required, Skipped bool
}

// snapshot lists the servers that failed to connect recently.
func (h *health) snapshot() []ServerHealth {
	if h.bad.Load() == 0 {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]ServerHealth, 0, len(h.m))
	for id, e := range h.m {
		sh := ServerHealth{ID: id, Down: e.down, Failures: e.fails, LastError: e.lastErr,
			Optional: e.role == roleOptional, Required: e.role == roleRequired}
		if e.down {
			sh.Since, sh.NextRetry = e.since, e.until
			sh.Skipped = e.role == roleOptional && h.now().Before(e.until)
		}
		out = append(out, sh)
	}
	return out
}

// optSkipped reports whether server id is an optional server in its back-off:
// nothing is routed to it and its workers wait. It holds only while another
// server of snap is not itself skipped, so a sole optional server still works.
func (h *health) optSkipped(id string, snap []dl.Server) bool {
	if h.bad.Load() == 0 {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.skippedLocked(id) {
		return false
	}
	for _, s := range snap {
		if s.ID != id && !h.skippedLocked(s.ID) {
			return true
		}
	}
	return false
}

func (h *health) skippedLocked(id string) bool {
	e := h.m[id]
	return e != nil && e.role == roleOptional && e.down && h.now().Before(e.until)
}

// expire notices optional servers whose back-off ended: the segments routed
// around them are routed again (the generation moves), and the server's next
// probe decides whether it is skipped for longer.
func (h *health) expire() {
	if h.bad.Load() == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	for _, e := range h.m {
		if e.role == roleOptional && e.down && !e.released && !now.Before(e.until) {
			e.released = true
			h.gen.Add(1)
		}
	}
}

// requiredDown describes the required servers that are unreachable, "" when
// none is: downloads are held until they answer again.
func (h *health) requiredDown() (reason string, ids map[string]bool) {
	if h.bad.Load() == 0 {
		return "", nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	var parts []string
	for id, e := range h.m {
		if e.role != roleRequired || !e.down {
			continue
		}
		n := e.name
		if n == "" {
			n = id
		}
		p := "required server " + n + " is unreachable"
		if e.lastErr != "" {
			p += " (" + e.lastErr + ")"
		}
		parts = append(parts, p)
		if ids == nil {
			ids = map[string]bool{}
		}
		ids[id] = true
	}
	slices.Sort(parts)
	if len(parts) == 0 {
		return "", nil
	}
	return strings.Join(parts, "; ") + "; downloads resume when it answers", ids
}
