package nntp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/metrics"
)

var _ dl.StreamFetcher = (*Pool)(nil)

// ErrPoolClosed is returned by Body after Close.
var ErrPoolClosed = errors.New("nntp: pool closed")

// ErrPipelineBreak is matched (errors.Is) by the error of a request that was
// one of several outstanding on a connection that was then reset or closed.
// It points at pipelining the server does not take, not at a failed server:
// callers requeue the request without counting a failure.
var ErrPipelineBreak = errors.New("nntp: pipelined connection lost")

type pipelineBreakError struct{ err error }

func (e *pipelineBreakError) Error() string        { return e.err.Error() }
func (e *pipelineBreakError) Unwrap() error        { return e.err }
func (e *pipelineBreakError) Is(target error) bool { return target == ErrPipelineBreak }

// IsOwnClose reports whether err is no fault of the server: Gonzo closed the
// pool, a pipelined connection was lost (see ErrPipelineBreak), or the
// connection picked for the request was closed before the request could be
// sent on it (errConnDead: the pool's own bookkeeping raced the pick, nothing
// reached the server).
func IsOwnClose(err error) bool {
	return errors.Is(err, ErrPoolClosed) || errors.Is(err, ErrPipelineBreak) || errors.Is(err, errConnDead)
}

const (
	defaultIdleTimeout = 2 * time.Minute
	// maxAttempts bounds transparent re-issues of a request that never ran,
	// beyond one for each connection the pool may hold: every re-issue means
	// a dead connection was found and removed, so a pool of idle connections
	// that all died together (a restart, an idle timeout on the path) costs
	// one re-issue per connection before a fresh one is dialled.
	maxAttempts = 3
	// breaksBeforeFallback is how many pipelined connections must break in a
	// row before pipelining is switched off for the server.
	breaksBeforeFallback = 2
	// A server that resets pipelined connections now and then never gives two
	// breaks in a row, since every good reply on another connection ends the
	// streak. So breaks also count over a window: resetBreaks pipelined
	// connections lost at distinct moments (a stall that drops all of them at
	// once counts as one) within resetBreakWindow switch pipelining off.
	// defaultPipelineRetest is how long a pool runs without pipelining before
	// it tries the configured depth again; three more resets switch it off
	// again for another round.
	defaultPipelineRetest = 24 * time.Hour
	resetBreaks           = 3
	resetBreakWindow      = 5 * time.Minute
)

// PoolOptions tunes a Pool.
type PoolOptions struct {
	// MaxConns is the ceiling of connections for this server entry. It is a
	// ceiling, not a target: connections are dialled only when needed.
	MaxConns int
	// PipelineRetest is how long the pool runs at depth 1 after a pipelining
	// fallback before it tries the configured depth again; zero means 24 hours.
	PipelineRetest time.Duration
	// PipelineDepth is the most outstanding requests per connection; values
	// <= 1 mean no pipelining.
	PipelineDepth int
	// Account, when set, is shared by the pools of one provider account.
	Account *AccountLimiter
	// IdleTimeout closes connections unused for this long. 0 means 2m.
	IdleTimeout time.Duration
	Logger      *slog.Logger
	// DisableStats makes the telemetry counters of Stats no-ops (used to
	// measure the cost of collection).
	DisableStats bool
}

// PoolStats is a snapshot of a Pool.
type PoolStats struct {
	Active        int // connections with requests outstanding
	Idle          int // connections with none
	InFlight      int // requests outstanding across all connections
	PipelineDepth int // effective depth (1 after a pipelining fallback)
	// PipelineConfigured is the depth the pool was set up with, the ceiling of
	// PipelineDepth. PipelineReason says why the effective depth is lower,
	// "" while it is not; PipelineSince is when it went down.
	PipelineConfigured int
	PipelineReason     string
	PipelineSince      time.Time
	Dials              int64 // connection attempts made
	Ceiling            int   // connection ceiling (MaxConns or a learned lower limit)
	Limit              int   // effective limit set with SetLimit; 0 means none

	// Telemetry, cumulative since the pool was created (GONZBD-81).
	NetBytes int64 // article body bytes received (dot-unstuffed), the network payload
	Requests int64 // BODY requests answered, including "no such article"
	Errors   int64 // requests that ended in an error other than "no such article"
	Reissues int64 // requests transparently re-issued because their idle connection was dead
	// Latency is the time from sending a BODY command to having its whole
	// reply, per answered request. With pipelining it includes the time the
	// request waited behind earlier ones on the same connection.
	Latency metrics.HistSnapshot
}

// Pool multiplexes concurrent Body calls onto a bounded set of connections to
// one server. It is safe for concurrent use.
type Pool struct {
	cfg Config
	o   PoolOptions
	log *slog.Logger

	depth       atomic.Int32 // effective pipeline depth
	dials       atomic.Int64
	netBytes    atomic.Int64
	requests    atomic.Int64
	errs        atomic.Int64
	reissues    atomic.Int64
	latency     *metrics.Hist
	replies     atomic.Int64 // replies timed for Timing
	waitNs      atomic.Int64
	xferNs      atomic.Int64
	multiBreaks atomic.Int32
	breakMu     sync.Mutex
	breakTimes  []time.Time
	fell        atomic.Bool  // pipelining was switched off
	retestAt    atomic.Int64 // unix nanoseconds when to try the configured depth again; 0 = never
	pipeReason  string       // guarded by breakMu
	pipeSince   time.Time    // guarded by breakMu
	// noBody: the server answered 500 to BODY repeatedly, so ARTICLE is asked
	// instead; body500 counts the 500 replies to BODY since the last success.
	noBody  atomic.Bool
	body500 atomic.Int32

	mu      sync.Mutex
	conns   []*pconn
	dialing int
	closed  bool
	// learned is a connection ceiling below MaxConns learned from a server
	// that refused a connection for capacity while others were open; 0 means
	// none. It expires at learnedUntil so the pool can probe again later.
	learned      int
	learnedUntil time.Time
	// limit is the effective connection limit set by the adaptive tuner; 0
	// means none. It never exceeds the ceiling: it only lowers it.
	limit int
	wake  chan struct{} // closed and replaced when capacity may have appeared
}

// NewPool creates a pool; it dials lazily on the first Body call.
func NewPool(c Config, o PoolOptions) *Pool {
	o.MaxConns = max(o.MaxConns, 1)
	if o.IdleTimeout <= 0 {
		o.IdleTimeout = defaultIdleTimeout
	}
	p := &Pool{cfg: c, o: o, log: o.Logger, wake: make(chan struct{}), latency: metrics.NewHist(metrics.LatencyBounds)}
	if p.log == nil {
		p.log = slog.Default()
	}
	if o.PipelineRetest <= 0 {
		p.o.PipelineRetest = defaultPipelineRetest
	}
	p.depth.Store(int32(max(o.PipelineDepth, 1))) //nolint:gosec // small configured depth
	if o.Account != nil {
		o.Account.register(p)
	}
	return p
}

// notifyLocked wakes every caller waiting for capacity. p.mu held.
func (p *Pool) notifyLocked() {
	close(p.wake)
	p.wake = make(chan struct{})
}

// Body fetches an article body (see Conn.Body). Callers block, honouring ctx,
// while every connection and pipeline slot is busy. Transient errors are
// returned for the caller to retry, except that a request that provably never
// ran (its idle connection was already dead) is re-issued on a fresh one.
func (p *Pool) Body(ctx context.Context, messageID string, dst []byte) ([]byte, error) {
	res, err := p.fetch(ctx, messageID, dst, nil)
	if err != nil {
		return dst, err
	}
	return res.body, nil
}

// BodyStream fetches an article and hands its raw body to d as it arrives
// (see dl.StreamFetcher). d runs on the connection's reader goroutine and
// must not block for long. It returns nil once d has seen the end of the
// article; what d made of the content is d's to report.
func (p *Pool) BodyStream(ctx context.Context, messageID string, d dl.BodyDecoder) error {
	_, err := p.fetch(ctx, messageID, nil, d)
	return err
}

// fetch runs one request: into dst, or through dec when that is set.
func (p *Pool) fetch(ctx context.Context, messageID string, dst []byte, dec dl.BodyDecoder) (result, error) {
	res, _, err := p.fetchIssued(ctx, messageID, dst, dec)
	return res, err
}

// fetchIssued is fetch that also says whether the request was sent: false
// means the pool failed before it had a connection (dial, TLS, login, closed
// or cancelled), so nothing reached a server and nothing was fed to dec, and
// the caller may ask another endpoint.
func (p *Pool) fetchIssued(ctx context.Context, messageID string, dst []byte, dec dl.BodyDecoder) (res result, issued bool, err error) {
	if err := validID(messageID); err != nil {
		return result{}, false, err
	}
	cmd := cmdBody
	if p.bodyUnsupported() {
		cmd = cmdArticle
	}
	bodyTries := 0
	for {
		var iss bool
		res, iss, err = p.fetchOnce(ctx, cmd, messageID, dst, dec)
		issued = issued || iss
		var e *Error
		if !errors.As(err, &e) || !e.isCmd500() {
			if err == nil {
				if cmd == cmdBody {
					p.noteBodyOK()
				} else if p.body500.Load() >= bodyUnsupportedAfter && !p.noBody.Swap(true) {
					p.log.Info("server answers 500 to BODY; asking ARTICLE instead", "host", p.cfg.Host)
				}
			}
			return res, issued, err
		}
		if cmd == cmdArticle {
			return res, issued, err
		}
		p.body500.Add(1)
		if bodyTries++; bodyTries >= bodyAttempts {
			cmd = cmdArticle
		}
		// The 500 carried no body: a fresh request on the same server.
	}
}

// fetchOnce sends one request with verb cmd, re-issuing it on a fresh
// connection while it provably never ran.
func (p *Pool) fetchOnce(ctx context.Context, cmd, messageID string, dst []byte, dec dl.BodyDecoder) (res result, issued bool, err error) {
	start := len(dst)
	if cmd == cmdArticle && dec != nil {
		dec = &headerSkipper{d: dec}
	}
	for range maxAttempts + p.o.MaxConns {
		if err := ctx.Err(); err != nil {
			return result{}, issued, err
		}
		pc, err := p.acquire(ctx)
		if err != nil {
			return result{}, issued, err
		}
		var t0 time.Time
		if !p.o.DisableStats {
			t0 = time.Now()
		}
		res = pc.do(ctx.Done(), ctx.Err, cmd, messageID, dst, dec)
		if res.err != nil && pc.pipeBreak.Load() && isConnLoss(res.err) && !IsOwnClose(res.err) {
			// A pipelined connection was lost with several requests on it: the
			// server's way of saying it does not take them, not a failure of
			// the server. The request goes back, and the pool falls back to
			// depth 1 when it keeps happening.
			res.err = &pipelineBreakError{err: res.err}
		}
		if res.err != nil && errors.Is(res.err, net.ErrClosed) && (pc.ours.Load() || p.isClosed()) {
			// The reader met the socket we closed ourselves (the pool was
			// closed under the request): say so, it is not the server's doing.
			res.err = ErrPoolClosed
		}
		if res.retry {
			if !p.o.DisableStats {
				p.reissues.Add(1)
			}
			continue
		}
		issued = true // the request ran: a server may have seen it
		if !p.o.DisableStats {
			p.note(t0, res)
		}
		break
	}
	if res.err == nil && cmd == cmdArticle && dec == nil {
		res.body, res.err = stripHeaders(res.body, start)
	}
	return res, issued, res.err
}

// note records the telemetry of one finished request.
func (p *Pool) note(t0 time.Time, res result) {
	switch {
	case res.err == nil:
		p.netBytes.Add(int64(len(res.body)) + res.n)
	case errors.Is(res.err, ErrArticleNotFound):
	case IsOwnClose(res.err):
		return // our own close or a lost pipelined connection: no error of the server, no latency
	default:
		p.errs.Add(1)
		return // cancelled, broken or refused: no meaningful latency
	}
	p.requests.Add(1)
	p.latency.Observe(time.Since(t0))
}

// acquire reserves a pipeline slot, dialling a connection when every existing
// one is full and the ceilings allow.
func (p *Pool) acquire(ctx context.Context) (*pconn, error) {
	p.retestPipelining()
	for {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return nil, ErrPoolClosed
		}
		wake := p.wake
		var limWake <-chan struct{}
		if p.o.Account != nil {
			limWake = p.o.Account.changed()
		}
		depth := int(p.depth.Load())
		var best *pconn
		for _, pc := range p.conns {
			if !pc.retire && pc.inflight < depth && (best == nil || pc.inflight < best.inflight) {
				best = pc
			}
		}
		if best != nil {
			best.inflight++
			p.mu.Unlock()
			return best, nil
		}
		starved := false
		if p.liveLocked()+p.dialing < p.ceilingLocked() {
			if p.o.Account == nil || p.o.Account.tryAcquire() {
				p.dialing++
				p.mu.Unlock()
				pc, err := p.dial(ctx)
				if errors.Is(err, errAtCapacity) {
					continue // wait for one of the open connections
				}
				return pc, err
			}
			starved = true
		}
		p.mu.Unlock()
		if starved && p.o.Account.reclaimIdle(p) {
			continue
		}
		select {
		case <-wake:
		case <-limWake:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// dial opens a connection for a caller that already holds a dialing slot and
// an account slot, and returns it with one request slot reserved.
func (p *Pool) dial(ctx context.Context) (*pconn, error) {
	p.dials.Add(1)
	c, err := Dial(ctx, p.cfg)
	// A provider counts the connections of the whole account, so with a shared
	// allowance the cap is learned there, from the connections of every pool.
	sharedCap := false
	if err != nil && p.o.Account != nil && isCapacityRefusal(err) {
		// Dials that raced this one may already be accepted and only slow to
		// finish their handshake: the provider counts them before we do. Let
		// them land so the refusal is measured against the connections that
		// exist, not the few that had finished when it arrived (a burst of
		// dials would otherwise learn a cap far below the provider's).
		p.settleDials(ctx)
		if lowered, ok := p.o.Account.learn(learnedCeilingTTL); ok {
			if lowered {
				p.log.Warn("server refused another connection; using fewer", "host", p.cfg.Host, "connections", p.o.Account.Cap(), "reply", err.Error())
			}
			sharedCap = true
			if !lowered {
				// The refusal changed nothing (closes we made may still be
				// counted, or others are dialing): give the provider a moment
				// before dialing again, or the dialers spin through the holds
				// within microseconds and the cap erodes below the true limit.
				pause(ctx, refusalBackoff)
			}
		}
	}
	if err == nil && p.o.Account != nil {
		p.o.Account.opened()
	}
	p.mu.Lock()
	p.dialing--
	if sharedCap {
		err = errAtCapacity
	} else if err != nil && !p.closed && p.o.Account == nil && isCapacityRefusal(err) && p.liveLocked() > 0 {
		// The server has room for the connections already open but not one
		// more: settle at that count instead of failing the request.
		n := p.liveLocked()
		if p.learned == 0 || n < p.learned {
			p.log.Warn("server refused another connection; using fewer", "host", p.cfg.Host, "connections", n, "reply", err.Error())
		}
		p.learned = n
		p.learnedUntil = time.Now().Add(learnedCeilingTTL)
		err = errAtCapacity
	}
	if err != nil || p.closed {
		p.notifyLocked()
		p.mu.Unlock()
		if p.o.Account != nil {
			p.o.Account.release()
		}
		if err == nil {
			_ = c.Close()
			err = ErrPoolClosed
		}
		return nil, err
	}
	pc := newPconn(p, c)
	pc.inflight = 1
	pc.timer = time.AfterFunc(time.Hour, func() { p.expireIdle(pc) })
	pc.timer.Stop()
	if len(p.conns) == 0 {
		// A fresh start: ask BODY again, whatever the server said before.
		p.noBody.Store(false)
		p.body500.Store(0)
	}
	p.conns = append(p.conns, pc)
	p.notifyLocked()
	p.mu.Unlock()
	go pc.readLoop()
	return pc, nil
}

// settleDials waits, for a bounded time, until no other dial of the account is
// in progress.
func (p *Pool) settleDials(ctx context.Context) {
	p.o.Account.settling(1)
	defer p.o.Account.settling(-1)
	deadline := time.Now().Add(dialSettle)
	for p.o.Account.othersDialing() > 0 && time.Now().Before(deadline) && ctx.Err() == nil {
		time.Sleep(2 * time.Millisecond)
	}
}

// dialSettle bounds settleDials.
const dialSettle = 300 * time.Millisecond

// refusalBackoff is how long a dialer waits after a capacity refusal that did
// not lower the cap, so closes the provider has not yet read can clear.
const refusalBackoff = 25 * time.Millisecond

// pause waits for d or until ctx is done.
func pause(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Done():
	}
}

// learnedCeilingTTL is how long a learned connection ceiling holds before
// the pool may try one more connection again.
const learnedCeilingTTL = 5 * time.Minute

// errAtCapacity tells acquire that a dial was refused for capacity while
// other connections are open, so the request should wait for one of them.
var errAtCapacity = errors.New("nntp: server at connection capacity")

// isCapacityRefusal reports a connection refused with a "too many
// connections"-style reply (400 or 502 at greeting), not an auth failure.
func isCapacityRefusal(err error) bool {
	var e *Error
	return errors.As(err, &e) && !e.Auth && (e.Code == 400 || e.Code == 502)
}

// capLocked is the connection ceiling: MaxConns, lowered by a learned
// capacity limit while it lasts. Callers hold p.mu.
func (p *Pool) capLocked() int {
	if p.o.Account != nil {
		return min(p.o.MaxConns, p.o.Account.Cap())
	}
	if p.learned > 0 && time.Now().Before(p.learnedUntil) {
		return min(p.learned, p.o.MaxConns)
	}
	p.learned = 0
	return p.o.MaxConns
}

// ceilingLocked is the number of connections the pool may hold now: the
// ceiling, lowered by the tuner's effective limit. Callers hold p.mu.
func (p *Pool) ceilingLocked() int {
	c := p.capLocked()
	if p.limit > 0 {
		c = min(c, p.limit)
	}
	return c
}

// liveLocked counts the connections that still accept requests, that is all
// but those retiring after a limit reduction. Callers hold p.mu.
func (p *Pool) liveLocked() int {
	n := 0
	for _, pc := range p.conns {
		if !pc.retire {
			n++
		}
	}
	return n
}

// SetLimit sets the effective connection limit, at most the pool's ceiling
// (MaxConns); n <= 0 removes it. Lowering closes idle connections now and
// lets busy ones finish their requests and then close; raising lets the
// pool dial more lazily. The tuner uses it to decide actual usage while
// MaxConns stays the ceiling.
func (p *Pool) SetLimit(n int) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.limit = max(n, 0)
	var victims []*pconn
	if excess := p.liveLocked() - p.ceilingLocked(); excess > 0 {
		// Idle connections first, then the least busy ones.
		live := make([]*pconn, 0, len(p.conns))
		for _, pc := range p.conns {
			if !pc.retire {
				live = append(live, pc)
			}
		}
		sort.SliceStable(live, func(i, j int) bool { return live[i].inflight < live[j].inflight })
		for _, pc := range live[:excess] {
			if pc.inflight == 0 {
				if p.removeLocked(pc) {
					victims = append(victims, pc)
				}
			} else {
				pc.retire = true
			}
		}
	}
	p.notifyLocked()
	p.mu.Unlock()
	for _, pc := range victims {
		pc.die(errIdleClosed, false)
	}
	if p.o.Account != nil {
		p.o.Account.poke()
	}
}

// Shed retires up to n live connections: idle ones close now, the least busy
// of the others finish their requests and close. It reports how many it
// retired. A server with several endpoints uses it to bring the connections
// of all of them down to a lowered limit.
func (p *Pool) Shed(n int) int {
	p.mu.Lock()
	if p.closed || n <= 0 {
		p.mu.Unlock()
		return 0
	}
	live := make([]*pconn, 0, len(p.conns))
	for _, pc := range p.conns {
		if !pc.retire {
			live = append(live, pc)
		}
	}
	sort.SliceStable(live, func(i, j int) bool { return live[i].inflight < live[j].inflight })
	n = min(n, len(live))
	var victims []*pconn
	for _, pc := range live[:n] {
		if pc.inflight == 0 {
			if p.removeLocked(pc) {
				victims = append(victims, pc)
			}
		} else {
			pc.retire = true
		}
	}
	p.notifyLocked()
	p.mu.Unlock()
	for _, pc := range victims {
		pc.die(errIdleClosed, false)
	}
	return n
}

// Live is the number of connections that still accept requests.
func (p *Pool) Live() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.liveLocked()
}

// release frees one pipeline slot on pc and starts its idle clock when that
// was the last one.
func (p *Pool) release(pc *pconn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pc.inflight--
	if pc.inflight == 0 && pc.retire && !p.closed && p.removeLocked(pc) {
		// Retired by a limit reduction: close it now that it is idle.
		go pc.die(errIdleClosed, false)
		return
	}
	if pc.inflight == 0 && !p.closed {
		pc.idleSince = time.Now()
		pc.timer.Reset(p.o.IdleTimeout)
		if p.o.Account != nil {
			defer p.o.Account.poke()
		}
	}
	p.notifyLocked()
}

func (p *Pool) expireIdle(pc *pconn) {
	p.mu.Lock()
	if pc.inflight != 0 || time.Since(pc.idleSince) < p.o.IdleTimeout || !p.removeLocked(pc) {
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()
	pc.die(errIdleClosed, false)
}

// closeOneIdle closes one idle connection and reports whether there was one.
func (p *Pool) closeOneIdle() bool {
	p.mu.Lock()
	var victim *pconn
	for _, pc := range p.conns {
		if pc.inflight == 0 && (victim == nil || pc.idleSince.Before(victim.idleSince)) {
			victim = pc
		}
	}
	if victim == nil || !p.removeLocked(victim) {
		p.mu.Unlock()
		return false
	}
	p.mu.Unlock()
	victim.die(errIdleClosed, false)
	return true
}

// remove takes pc out of the pool (idempotent). Its account slot is returned
// when the connection has been closed.
func (p *Pool) remove(pc *pconn) {
	p.mu.Lock()
	p.removeLocked(pc)
	p.mu.Unlock()
}

func (p *Pool) removeLocked(pc *pconn) bool {
	for i, c := range p.conns {
		if c != pc {
			continue
		}
		p.conns = append(p.conns[:i], p.conns[i+1:]...)
		pc.timer.Stop()
		// The account slot stays taken until the connection is closed (see
		// pconn.die): a pool in another endpoint of the same server may dial
		// the moment a slot is free, and the provider must never see more
		// connections than the ceiling.
		p.notifyLocked()
		return true
	}
	return false
}

// noteBreak records a connection failure that is not an orderly close. A
// connection that breaks with several requests pipelined, repeatedly, or a
// server that answers with protocol garbage, switches pipelining off.
func (p *Pool) noteBreak(outstanding int, err error) {
	if p.depth.Load() <= 1 {
		return
	}
	switch {
	case errors.Is(err, ErrProtocol):
		p.disablePipelining(err.Error())
	case outstanding > 1:
		if isConnLoss(err) && p.windowBreak(time.Now()) {
			p.disablePipelining(fmt.Sprintf("%d pipelined connections were reset within %s: %v", resetBreaks, resetBreakWindow, err))
			return
		}
		if p.multiBreaks.Add(1) >= breaksBeforeFallback {
			p.disablePipelining(fmt.Sprintf("connection broke with %d requests outstanding, %d times in a row: %v",
				outstanding, breaksBeforeFallback, err))
		}
	}
}

// windowBreak records a lost pipelined connection at now and reports whether
// resetBreaks distinct moments (a second apart at least) lie within the window.
func (p *Pool) windowBreak(now time.Time) bool {
	p.breakMu.Lock()
	defer p.breakMu.Unlock()
	keep := p.breakTimes[:0]
	for _, t := range p.breakTimes {
		if now.Sub(t) <= resetBreakWindow {
			keep = append(keep, t)
		}
	}
	p.breakTimes = keep
	if n := len(keep); n == 0 || now.Sub(keep[n-1]) >= time.Second {
		p.breakTimes = append(p.breakTimes, now)
	}
	return len(p.breakTimes) >= resetBreaks
}

// pipeliningWorked resets the broken-connection streak.
func (p *Pool) pipeliningWorked() { p.multiBreaks.Store(0) }

func (p *Pool) disablePipelining(reason string) {
	if !p.fell.CompareAndSwap(false, true) {
		return
	}
	p.breakMu.Lock()
	p.pipeReason, p.pipeSince = reason, time.Now()
	p.breakMu.Unlock()
	p.depth.Store(1)
	p.retestAt.Store(time.Now().Add(p.o.PipelineRetest).UnixNano())
	p.log.Warn("pipelining disabled for " + p.cfg.Host + ": " + reason)
}

// retestPipelining gives the configured depth another chance once the pool ran
// long enough without it. The trial is the traffic itself: it ends in the same
// fallback when connections are reset again.
func (p *Pool) retestPipelining() {
	if at := p.retestAt.Load(); at == 0 || time.Now().UnixNano() < at {
		return
	}
	if !p.retestAt.CompareAndSwap(p.retestAt.Load(), 0) {
		return
	}
	p.breakMu.Lock()
	p.breakTimes = p.breakTimes[:0]
	p.breakMu.Unlock()
	p.multiBreaks.Store(0)
	p.depth.Store(int32(max(p.o.PipelineDepth, 1))) //nolint:gosec // small configured depth
	p.fell.Store(false)
	p.log.Info("trying pipelining again for " + p.cfg.Host)
}

// Stats returns a snapshot of the pool.
func (p *Pool) Stats() PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.breakMu.Lock()
	reason, since := p.pipeReason, p.pipeSince
	p.breakMu.Unlock()
	if !p.fell.Load() {
		reason, since = "", time.Time{}
	}
	st := PoolStats{PipelineDepth: int(p.depth.Load()), PipelineConfigured: max(p.o.PipelineDepth, 1), PipelineReason: reason, PipelineSince: since, Dials: p.dials.Load(), Ceiling: p.capLocked(), Limit: p.limit,
		NetBytes: p.netBytes.Load(), Requests: p.requests.Load(), Errors: p.errs.Load(), Reissues: p.reissues.Load(),
		Latency: p.latency.Snapshot()}
	for _, pc := range p.conns {
		st.InFlight += pc.inflight
		if pc.inflight > 0 {
			st.Active++
		} else {
			st.Idle++
		}
	}
	return st
}

// Timing returns the cumulative reply timing of the pool: over replies bodies
// received, wait is the time connections had a request outstanding while
// nothing was arriving (the round trip and the server's think time, not the
// time a reply queued behind earlier ones that were still arriving), and xfer
// the time the bodies were arriving. The tuner uses it to tell a latency-bound
// server from a bandwidth-bound one. It is lock-free and zero when stats are
// disabled.
func (p *Pool) Timing() (replies int64, wait, xfer time.Duration) {
	return p.replies.Load(), time.Duration(p.waitNs.Load()), time.Duration(p.xferNs.Load())
}

// ActiveConns reports the open connections, busy or idle, for statistics.
func (p *Pool) ActiveConns() int {
	st := p.Stats()
	return st.Active + st.Idle
}

// Close closes every connection and fails waiting and later Body calls.
func (p *Pool) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	if p.o.Account != nil {
		p.o.Account.unregister(p)
	}
	conns := append([]*pconn(nil), p.conns...)
	p.notifyLocked()
	p.mu.Unlock()
	for _, pc := range conns {
		pc.die(ErrPoolClosed, false)
	}
	return nil
}

// isClosed reports whether Close was called on the pool.
func (p *Pool) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}
