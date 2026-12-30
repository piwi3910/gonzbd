package nntp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/metrics"
	"github.com/piwi3910/gonzo/internal/redact"
)

// Endpoint modes: how a server with several endpoints spreads its connections.
const (
	// ModeFailover puts every connection on the most preferred healthy
	// endpoint; the others wait their turn.
	ModeFailover = "failover"
	// ModeBalance spreads the connections over the healthy endpoints, weighted
	// by what each measured to deliver.
	ModeBalance = "balance"
)

// Endpoint is one address of a server: the same account, the same articles,
// another way in (a regional front end, an alternative port).
type Endpoint struct {
	ID    string
	Label string
	Host  string
	Port  int
	TLS   bool
}

// Name is how the endpoint is shown: its label, else host and port.
func (e Endpoint) Name() string {
	if e.Label != "" {
		return e.Label
	}
	return fmt.Sprintf("%s:%d", e.Host, e.Port)
}

// EndpointError carries the endpoint that produced an error, so the replies of
// a server can be told apart per endpoint. It reads and unwraps as the error it
// holds.
type EndpointError struct {
	EndpointID string
	Err        error
}

func (e *EndpointError) Error() string { return e.Err.Error() }
func (e *EndpointError) Unwrap() error { return e.Err }

// EndpointOf returns the id of the endpoint that gave err, "" when it is not
// known.
func EndpointOf(err error) string {
	var ee *EndpointError
	if errors.As(err, &ee) {
		return ee.EndpointID
	}
	return ""
}

// Health policy defaults. They hold per endpoint.
const (
	// DefaultDownAfter is how many consecutive failures of the connection
	// itself, within DefaultFailWindow, mark an endpoint down. One timeout is
	// not enough: a stall on this machine (a NAS under load) times out
	// connections to every endpoint at once.
	DefaultDownAfter  = 3
	DefaultFailWindow = 30 * time.Second
	// DefaultEventEvery is the least time between two down/up activity
	// entries of one endpoint; the transitions in between are counted.
	DefaultEventEvery = 10 * time.Minute
	// DefaultProbeEvery is the wait before a down endpoint is probed; it
	// doubles with each failed probe up to DefaultProbeMax.
	DefaultProbeEvery = 15 * time.Second
	DefaultProbeMax   = 5 * time.Minute
	// DefaultFailbackProbes successful probes in a row, spanning at least
	// DefaultFailbackAfter, bring a down endpoint back. An endpoint that went
	// down again soon after coming back needs more of both (hysteresis).
	DefaultFailbackProbes = 3
	DefaultFailbackAfter  = time.Minute
	// DefaultFlapWindow: going down within this long of coming back counts as
	// flapping; staying up this long forgets it.
	DefaultFlapWindow = 10 * time.Minute

	maxFlaps       = 4
	weightRefresh  = 5 * time.Second
	probeDialLimit = 20 * time.Second
)

// EndpointOptions configures an EndpointSet.
type EndpointOptions struct {
	// Base is the connection config shared by every endpoint: credentials,
	// timeouts, proxy and address family. Host, Port and TLS come from the
	// endpoints.
	Base      Config
	Endpoints []Endpoint // in order of preference; the first is the primary
	// MaxConns is the connection ceiling of the whole server, all endpoints
	// together.
	MaxConns      int
	PipelineDepth int
	// Account is the allowance of the provider account the server shares with
	// other servers, or nil. The server's ceiling sits inside it.
	Account     *AccountLimiter
	IdleTimeout time.Duration
	Mode        string // ModeFailover (default) or ModeBalance
	// DistinctSpools makes a missing article be asked on the other endpoints
	// too, for endpoints that do not hold the same articles.
	DistinctSpools bool
	Logger         *slog.Logger
	DisableStats   bool

	// Health policy; zero values select the defaults above.
	DownAfter      int
	ProbeEvery     time.Duration
	ProbeMax       time.Duration
	FailbackProbes int
	FailbackAfter  time.Duration
	FlapWindow     time.Duration
	// FailWindow is the span in which DownAfter failures in a row count;
	// older failures are forgotten.
	FailWindow time.Duration
	// EventEvery limits OnEvent to one down/up pair per endpoint in this
	// time.
	EventEvery time.Duration
	// Group is shared by the sets of all servers: when other servers fail at
	// the same moment the cause is local, and no endpoint is marked down.
	Group *FaultGroup
	// Now is the clock; tests drive a fake one.
	Now func() time.Time
	// Probe checks that a connection to cfg can be made and signed in. The
	// default dials and closes one connection.
	Probe func(ctx context.Context, cfg Config) error
	// OnEvent is told when an endpoint goes down or comes back, once per
	// transition (never per article) and at most one pair per EventEvery.
	OnEvent func(EndpointEvent)
}

// EndpointEvent is a health transition of one endpoint.
type EndpointEvent struct {
	Endpoint Endpoint
	Down     bool
	Reason   string // already redacted
	// Using is the endpoint the server's connections go to after the change.
	Using Endpoint
	// Suppressed is how many earlier transitions of this endpoint were not
	// reported because they came within EventEvery of the last report.
	Suppressed int
}

// FaultGroup lets the endpoint sets of several servers see that they fail at
// the same moment. Failures on all of them point at this machine or its
// network, not at one provider, so none of them fails over because of it.
type FaultGroup struct {
	mu   sync.Mutex
	seen map[*EndpointSet][]time.Time
}

// NewFaultGroup returns an empty group.
func NewFaultGroup() *FaultGroup { return &FaultGroup{seen: map[*EndpointSet][]time.Time{}} }

func (g *FaultGroup) report(s *EndpointSet, now time.Time, window time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	ts := g.seen[s]
	i := 0
	for i < len(ts) && now.Sub(ts[i]) > window {
		i++
	}
	g.seen[s] = append(ts[i:], now)
}

// othersFailing reports whether any set but s had at least two failures in
// the window.
func (g *FaultGroup) othersFailing(s *EndpointSet, now time.Time, window time.Duration) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for o, ts := range g.seen {
		if o == s {
			continue
		}
		n := 0
		for _, t := range ts {
			if now.Sub(t) <= window {
				n++
			}
		}
		if n >= 2 {
			return true
		}
	}
	return false
}

func (g *FaultGroup) forget(s *EndpointSet) {
	g.mu.Lock()
	delete(g.seen, s)
	g.mu.Unlock()
}

// endpoint is the live state of one Endpoint.
type endpoint struct {
	Endpoint
	pool *Pool
	set  *EndpointSet

	inflight atomic.Int64
	ok       atomic.Int64
	missing  atomic.Int64
	failed   atomic.Int64
	bytes    atomic.Int64
	downs    atomic.Int64

	// Guarded by set.mu.
	fails       int
	failTimes   []time.Time // the failures in a row within FailWindow
	lastDownEv  time.Time   // when a down event was last reported
	mutedEvents int         // transitions not reported since
	downMuted   bool        // the current spell's down event was not reported
	down        bool
	downSince   time.Time
	downTotal   time.Duration // time spent down before the current spell
	lastErr     string
	nextProbe   time.Time
	probeLevel  int
	probeOK     int
	probeOKFrom time.Time
	upSince     time.Time
	flaps       int
	probeNs     int64 // last successful probe duration
	probing     bool
	suspect     atomic.Bool // fails > 0 or down: answered has something to undo

	// Weight state, guarded by set.mu.
	prevNet  int64
	prevXfer time.Duration
	prevReq  int64
	prevErr  int64
	speed    float64 // bytes per second of transfer time, smoothed
	errRate  float64 // smoothed
	hasSpeed bool
}

// EndpointSet is the fetcher of a server with several endpoints. It runs one
// Pool per endpoint, all inside one connection ceiling, and sends each request
// to the endpoint its mode and the endpoints' health pick. It implements
// dl.StreamFetcher.
type EndpointSet struct {
	o   EndpointOptions
	log *slog.Logger
	lim *AccountLimiter // the server's ceiling, inside the account's allowance

	mu       sync.Mutex
	eps      []*endpoint // in order of preference
	mode     string
	distinct bool
	weighted time.Time // when the weights were last refreshed
	top      float64   // the fastest endpoint's smoothed transfer speed, bytes per second
	closed   bool
	limit    int // tuner limit; 0 = none
}

var _ dl.StreamFetcher = (*EndpointSet)(nil)

// NewEndpointSet builds the set; connections are dialled lazily.
func NewEndpointSet(o EndpointOptions) *EndpointSet {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.DownAfter <= 0 {
		o.DownAfter = DefaultDownAfter
	}
	if o.FailWindow <= 0 {
		o.FailWindow = DefaultFailWindow
	}
	if o.EventEvery <= 0 {
		o.EventEvery = DefaultEventEvery
	}
	if o.ProbeEvery <= 0 {
		o.ProbeEvery = DefaultProbeEvery
	}
	if o.ProbeMax <= 0 {
		o.ProbeMax = DefaultProbeMax
	}
	if o.FailbackProbes <= 0 {
		o.FailbackProbes = DefaultFailbackProbes
	}
	if o.FailbackAfter <= 0 {
		o.FailbackAfter = DefaultFailbackAfter
	}
	if o.FlapWindow <= 0 {
		o.FlapWindow = DefaultFlapWindow
	}
	o.MaxConns = max(o.MaxConns, 1)
	s := &EndpointSet{o: o, log: o.Logger, mode: o.Mode, distinct: o.DistinctSpools}
	if s.log == nil {
		s.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if s.mode != ModeBalance {
		s.mode = ModeFailover
	}
	s.lim = NewChildLimiter(o.Account, o.MaxConns)
	for _, e := range o.Endpoints {
		cfg := o.Base
		cfg.Host, cfg.Port, cfg.TLS = e.Host, e.Port, e.TLS
		p := NewPool(cfg, PoolOptions{
			MaxConns: o.MaxConns, PipelineDepth: o.PipelineDepth, Account: s.lim,
			IdleTimeout: o.IdleTimeout, Logger: s.log.With("endpoint", e.Name()), DisableStats: o.DisableStats,
		})
		s.eps = append(s.eps, &endpoint{Endpoint: e, pool: p, set: s})
	}
	return s
}

// cfgOf is the connection config of endpoint e.
func (s *EndpointSet) cfgOf(e *endpoint) Config {
	cfg := s.o.Base
	cfg.Host, cfg.Port, cfg.TLS = e.Host, e.Port, e.TLS
	return cfg
}

// Body fetches an article body (see Pool.Body).
func (s *EndpointSet) Body(ctx context.Context, messageID string, dst []byte) ([]byte, error) {
	res, err := s.fetch(ctx, messageID, dst, nil)
	if err != nil {
		return dst, err
	}
	return res.body, nil
}

// Probe asks the server with STAT which of ids it has (see Pool.Probe), on the
// most preferred endpoint that is not down; another endpoint is tried when that
// one cannot be reached. Without it a server with several endpoints could not
// be sampled by the health check at all.
func (s *EndpointSet) Probe(ctx context.Context, ids []string) ([]bool, error) {
	var order []*endpoint
	s.mu.Lock()
	for _, e := range s.eps {
		if !e.down {
			order = append(order, e)
		}
	}
	if len(order) == 0 {
		order = append(order, s.eps...)
	}
	s.mu.Unlock()
	var found []bool
	var err error
	for _, e := range order {
		found, err = e.pool.Probe(ctx, ids)
		if err == nil || errors.Is(err, ErrNoSpareConnection) || ctx.Err() != nil || len(found) > 0 {
			return found, err
		}
	}
	return found, err
}

// BodyStream fetches an article through d (see Pool.BodyStream).
func (s *EndpointSet) BodyStream(ctx context.Context, messageID string, d dl.BodyDecoder) error {
	_, err := s.fetch(ctx, messageID, nil, d)
	return err
}

func (s *EndpointSet) fetch(ctx context.Context, id string, dst []byte, dec dl.BodyDecoder) (result, error) {
	cands := s.candidates()
	var last error
	for _, e := range cands {
		e.inflight.Add(1)
		res, issued, err := e.pool.fetchIssued(ctx, id, dst, dec)
		e.inflight.Add(-1)
		s.note(e, res, err)
		if err == nil {
			return res, nil
		}
		if ctx.Err() != nil {
			return res, err
		}
		last = &EndpointError{EndpointID: e.ID, Err: err}
		switch {
		case errors.Is(err, ErrArticleNotFound):
			// Same account, same spool: another endpoint would say the same,
			// unless the user said the endpoints hold different articles.
			if !s.distinctSpools() {
				return res, last
			}
		case !issued && endpointFailure(err):
			// Nothing reached a server: the next endpoint can have the request.
		default:
			return res, last
		}
	}
	return result{}, last
}

func (s *EndpointSet) distinctSpools() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.distinct
}

// endpointFailure reports whether err says the endpoint itself cannot be used:
// the connection failed, the TLS handshake or the login did not work. Replies
// that show the server answered (a missing article, a capacity refusal) do not.
func endpointFailure(err error) bool {
	switch {
	case err == nil, errors.Is(err, context.Canceled), errors.Is(err, ErrArticleNotFound), IsOwnClose(err):
		return false
	case IsAuthError(err), isTLSFailure(err):
		return true
	}
	return IsConnectionError(err)
}

func isTLSFailure(err error) bool {
	var cert x509.UnknownAuthorityError
	var host x509.HostnameError
	var inv x509.CertificateInvalidError
	var rec tls.RecordHeaderError
	var alert tls.AlertError
	var certErr *tls.CertificateVerificationError
	return errors.As(err, &cert) || errors.As(err, &host) || errors.As(err, &inv) || errors.As(err, &rec) ||
		errors.As(err, &alert) || errors.As(err, &certErr) || strings.Contains(err.Error(), "tls:")
}

// permanentFailure reports a failure that will not pass by itself: the
// endpoint goes down at once.
func permanentFailure(err error) bool { return IsAuthError(err) || isTLSFailure(err) }

// note updates the counters and the health of e after one request.
func (s *EndpointSet) note(e *endpoint, res result, err error) {
	switch {
	case err == nil:
		e.ok.Add(1)
		e.bytes.Add(int64(len(res.body)) + res.n)
		s.answered(e)
	case errors.Is(err, ErrArticleNotFound):
		e.missing.Add(1)
		s.answered(e)
	case errors.Is(err, context.Canceled) || IsOwnClose(err):
	default:
		e.failed.Add(1)
		if endpointFailure(err) {
			s.failure(e, err)
		}
	}
}

// answered records that e gave a real answer: its failure streak ends. An
// endpoint that is down stays down: one answer, often a request tried on it
// because every endpoint was down, is no proof; only the probes bring it back.
func (s *EndpointSet) answered(e *endpoint) {
	if !e.suspect.Load() {
		return // the common case: nothing to undo, no lock
	}
	s.mu.Lock()
	e.fails, e.failTimes = 0, e.failTimes[:0]
	e.suspect.Store(e.down)
	s.mu.Unlock()
}

func (s *EndpointSet) failure(e *endpoint, err error) {
	msg := redact.String(err.Error())
	s.mu.Lock()
	now := s.o.Now()
	keep := e.failTimes[:0]
	for _, t := range e.failTimes {
		if now.Sub(t) <= s.o.FailWindow {
			keep = append(keep, t)
		}
	}
	e.failTimes = append(keep, now)
	e.fails = len(e.failTimes)
	e.lastErr = msg
	e.suspect.Store(true)
	if g := s.o.Group; g != nil {
		g.report(s, now, s.o.FailWindow)
	}
	var ev *EndpointEvent
	if !e.down && (permanentFailure(err) || (e.fails >= s.o.DownAfter && !s.localFaultLocked(e, now))) {
		ev = s.downLocked(e, msg)
	}
	s.mu.Unlock()
	s.emit(ev)
}

// localFaultLocked reports whether the failures of e look like a problem of
// this machine or its network rather than of e: there is no other healthy
// endpoint to move to, every other healthy endpoint is failing too, or other
// servers fail at the same moment. Moving the connections would only close
// and reopen them. s.mu held.
func (s *EndpointSet) localFaultLocked(e *endpoint, now time.Time) bool {
	others := 0
	failing := 0
	for _, o := range s.eps {
		if o == e || o.down {
			continue
		}
		others++
		for _, t := range o.failTimes {
			if now.Sub(t) <= s.o.FailWindow {
				failing++
				break
			}
		}
	}
	if others == 0 || failing == others {
		return true
	}
	return s.o.Group != nil && s.o.Group.othersFailing(s, now, s.o.FailWindow)
}

// eventLocked decides whether the transition of e is reported: one down/up
// pair per EventEvery; the others are counted and go to the next report. s.mu
// held.
func (s *EndpointSet) eventLocked(e *endpoint, ev *EndpointEvent, now time.Time) *EndpointEvent {
	if ev.Down {
		if e.lastDownEv.IsZero() || now.Sub(e.lastDownEv) >= s.o.EventEvery {
			ev.Suppressed = e.mutedEvents
			e.mutedEvents, e.lastDownEv, e.downMuted = 0, now, false
			return ev
		}
		e.mutedEvents++
		e.downMuted = true
		return nil
	}
	if e.downMuted {
		e.mutedEvents++
		return nil
	}
	return ev
}

// downLocked marks e down. s.mu held.
func (s *EndpointSet) downLocked(e *endpoint, reason string) *EndpointEvent {
	now := s.o.Now()
	if !e.upSince.IsZero() && now.Sub(e.upSince) < s.o.FlapWindow {
		e.flaps = min(e.flaps+1, maxFlaps)
	} else {
		e.flaps = 0
	}
	e.down, e.downSince, e.lastErr = true, now, reason
	e.suspect.Store(true)
	e.probeLevel, e.probeOK, e.probeOKFrom = 0, 0, time.Time{}
	e.nextProbe = now.Add(s.o.ProbeEvery)
	e.downs.Add(1)
	ev := &EndpointEvent{Endpoint: e.Endpoint, Down: true, Reason: reason}
	ev.Using = s.usingLocked()
	ev = s.eventLocked(e, ev, now)
	if ev == nil {
		s.log.Debug("endpoint is down again, not reported", "endpoint", e.Name(), "host", e.Host, "port", e.Port, "reason", reason)
	} else {
		s.log.Warn("endpoint is down", "endpoint", e.Name(), "host", e.Host, "port", e.Port, "reason", reason)
	}
	return ev
}

// upLocked marks e up again. s.mu held.
func (s *EndpointSet) upLocked(e *endpoint, why string) *EndpointEvent {
	now := s.o.Now()
	e.downTotal += now.Sub(e.downSince)
	e.down, e.fails, e.upSince = false, 0, now
	e.failTimes = e.failTimes[:0]
	e.suspect.Store(false)
	e.probeOK, e.probeOKFrom = 0, time.Time{}
	ev := s.eventLocked(e, &EndpointEvent{Endpoint: e.Endpoint, Down: false, Reason: why, Using: s.usingLocked()}, now)
	if ev == nil {
		s.log.Debug("endpoint is back, not reported", "endpoint", e.Name(), "host", e.Host, "port", e.Port, "why", why)
	} else {
		s.log.Info("endpoint is back", "endpoint", e.Name(), "host", e.Host, "port", e.Port, "why", why)
	}
	return ev
}

func (s *EndpointSet) emit(ev *EndpointEvent) {
	if ev != nil && s.o.OnEvent != nil {
		s.o.OnEvent(*ev)
	}
}

// usingLocked is the endpoint new connections go to: the first healthy one in
// order (in balance mode, the first of the healthy ones).
func (s *EndpointSet) usingLocked() Endpoint {
	for _, e := range s.eps {
		if !e.down {
			return e.Endpoint
		}
	}
	if len(s.eps) > 0 {
		return s.eps[0].Endpoint
	}
	return Endpoint{}
}

// candidates is the endpoints a request may try, best first. The healthy
// endpoints come first, ordered by mode; endpoints thought to be down come
// last, so a server whose every endpoint is down still gets its requests tried.
func (s *EndpointSet) candidates() []*endpoint {
	s.mu.Lock()
	defer s.mu.Unlock()
	healthy := make([]*endpoint, 0, len(s.eps))
	var down []*endpoint
	for _, e := range s.eps {
		if e.down {
			down = append(down, e)
		} else {
			healthy = append(healthy, e)
		}
	}
	if s.mode == ModeBalance && len(healthy) > 1 {
		s.refreshWeightsLocked()
		best := 0
		bestScore := -1.0
		for i, e := range healthy {
			// The endpoint furthest below its share of the load goes first.
			score := (float64(e.inflight.Load()) + 1) / weightOf(e, s.top)
			if bestScore < 0 || score < bestScore {
				best, bestScore = i, score
			}
		}
		healthy[0], healthy[best] = healthy[best], healthy[0]
		// The rest stay in order of preference for a retry.
	}
	return append(healthy, down...)
}

// weightOf is the share of the load e should get: its measured speed relative
// to the best endpoint's, lowered by its error rate. Without measurements all
// endpoints weigh the same.
func weightOf(e *endpoint, top float64) float64 {
	w := 1.0
	if e.hasSpeed && top > 0 {
		w = max(e.speed/top, 0.05)
	}
	return max(w*(1-min(e.errRate*5, 0.9)), 0.02)
}

// refreshWeightsLocked updates every endpoint's smoothed speed and error rate
// from what its pool did since the last refresh. s.mu held.
func (s *EndpointSet) refreshWeightsLocked() {
	now := s.o.Now()
	if now.Sub(s.weighted) < weightRefresh {
		return
	}
	s.weighted = now
	var top float64
	for _, e := range s.eps {
		st := e.pool.Stats()
		_, _, xfer := e.pool.Timing()
		dNet, dX := st.NetBytes-e.prevNet, xfer-e.prevXfer
		dReq, dErr := st.Requests-e.prevReq, st.Errors-e.prevErr
		e.prevNet, e.prevXfer, e.prevReq, e.prevErr = st.NetBytes, xfer, st.Requests, st.Errors
		if dX > 10*time.Millisecond && dNet > 0 {
			sp := float64(dNet) / dX.Seconds()
			if e.hasSpeed {
				e.speed = 0.5*e.speed + 0.5*sp
			} else {
				e.speed, e.hasSpeed = sp, true
			}
		}
		if n := dReq + dErr; n > 0 {
			e.errRate = 0.5*e.errRate + 0.5*float64(dErr)/float64(n)
		}
		top = max(top, e.speed)
	}
	s.top = top
}

// share is e's measured transfer speed as a share of the fastest endpoint's
// (0 until measured). s.mu held.
func (s *EndpointSet) share(e *endpoint) float64 {
	if !e.hasSpeed || s.top <= 0 {
		return 0
	}
	return e.speed / s.top
}

// Tick runs the probes that are due at the clock's now: every down endpoint
// is probed on its own schedule, and comes back only after enough probes in a
// row succeeded (see the Default constants). Run calls it every second; tests
// call it with a fake clock.
func (s *EndpointSet) Tick(ctx context.Context) {
	now := s.o.Now()
	s.mu.Lock()
	var due []*endpoint
	var summary []*EndpointEvent
	for _, e := range s.eps {
		// A down state whose own entry was held back by the rate limit is
		// reported once the window is over, if the endpoint is still down.
		if e.down && e.downMuted && now.Sub(e.lastDownEv) >= s.o.EventEvery {
			ev := &EndpointEvent{Endpoint: e.Endpoint, Down: true, Reason: e.lastErr, Using: s.usingLocked(), Suppressed: e.mutedEvents}
			e.mutedEvents, e.lastDownEv, e.downMuted = 0, now, false
			summary = append(summary, ev)
		}
		if e.down && !e.probing && !now.Before(e.nextProbe) {
			e.probing = true
			due = append(due, e)
		}
	}
	s.mu.Unlock()
	for _, ev := range summary {
		s.emit(ev)
	}
	for _, e := range due {
		s.probe(ctx, e)
	}
}

// Run ticks until ctx ends.
func (s *EndpointSet) Run(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.Tick(ctx)
		}
	}
}

// probe checks one down endpoint. The probe is a connection like any other:
// it takes a slot of the server's ceiling (closing an idle connection of
// another endpoint if it must) and skips the round when there is none.
func (s *EndpointSet) probe(ctx context.Context, e *endpoint) {
	defer func() {
		s.mu.Lock()
		e.probing = false
		s.mu.Unlock()
	}()
	if !s.slotForProbe() {
		s.mu.Lock()
		e.nextProbe = s.o.Now().Add(s.o.ProbeEvery)
		s.mu.Unlock()
		return
	}
	pctx, cancel := context.WithTimeout(ctx, probeDialLimit)
	t0 := time.Now()
	err := s.probeFn()(pctx, s.cfgOf(e))
	took := time.Since(t0)
	cancel()
	s.lim.release()
	if ctx.Err() != nil {
		return
	}

	s.mu.Lock()
	now := s.o.Now()
	var ev *EndpointEvent
	if err != nil {
		e.probeOK, e.probeOKFrom = 0, time.Time{}
		e.probeLevel = min(e.probeLevel+1, 20)
		e.nextProbe = now.Add(min(s.o.ProbeEvery<<e.probeLevel, s.o.ProbeMax))
		e.lastErr = redact.String(err.Error())
	} else {
		if e.probeOK == 0 {
			e.probeOKFrom = now
		}
		e.probeOK++
		e.probeNs = int64(took)
		e.probeLevel = 0
		e.nextProbe = now.Add(s.o.ProbeEvery)
		// An endpoint that flapped must prove itself for longer.
		needN := s.o.FailbackProbes + 2*e.flaps
		needT := s.o.FailbackAfter * time.Duration(1+e.flaps)
		if e.probeOK >= needN && now.Sub(e.probeOKFrom) >= needT {
			ev = s.upLocked(e, fmt.Sprintf("%d probes in a row succeeded over %s", e.probeOK, now.Sub(e.probeOKFrom).Round(time.Second)))
		}
	}
	s.mu.Unlock()
	s.emit(ev)
}

func (s *EndpointSet) probeFn() func(context.Context, Config) error {
	if s.o.Probe != nil {
		return s.o.Probe
	}
	return func(ctx context.Context, cfg Config) error {
		c, err := Dial(ctx, cfg)
		if err != nil {
			return err
		}
		return c.Close()
	}
}

// slotForProbe takes a connection slot for a probe.
func (s *EndpointSet) slotForProbe() bool {
	if s.lim.tryAcquire() {
		return true
	}
	if s.lim.reclaimIdle(nil) {
		return s.lim.tryAcquire()
	}
	return false
}

// SetOrder puts the endpoints in the order of ids; ids not listed keep their
// relative order after the listed ones, unknown ids are ignored.
func (s *EndpointSet) SetOrder(ids []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	byID := make(map[string]*endpoint, len(s.eps))
	for _, e := range s.eps {
		byID[e.ID] = e
	}
	out := make([]*endpoint, 0, len(s.eps))
	seen := map[string]bool{}
	for _, id := range ids {
		if e := byID[id]; e != nil && !seen[id] {
			out = append(out, e)
			seen[id] = true
		}
	}
	for _, e := range s.eps {
		if !seen[e.ID] {
			out = append(out, e)
		}
	}
	s.eps = out
}

// SetMode switches between ModeFailover and ModeBalance.
func (s *EndpointSet) SetMode(mode string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mode = ModeFailover
	if mode == ModeBalance {
		s.mode = ModeBalance
	}
}

// SetDistinctSpools says whether a missing article is asked on the other
// endpoints too.
func (s *EndpointSet) SetDistinctSpools(v bool) {
	s.mu.Lock()
	s.distinct = v
	s.mu.Unlock()
}

// SetLimit sets the effective connection limit of the whole server (the
// ceiling stays MaxConns); n <= 0 removes it. Connections beyond it close,
// idle ones now and busy ones when they finish, the least preferred endpoint's
// first.
func (s *EndpointSet) SetLimit(n int) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.limit = max(n, 0)
	lim := s.o.MaxConns
	if n > 0 {
		lim = min(n, s.o.MaxConns)
	}
	eps := append([]*endpoint(nil), s.eps...)
	s.mu.Unlock()
	s.lim.SetMax(lim)
	for _, e := range eps {
		e.pool.SetLimit(n)
	}
	excess := 0
	for _, e := range eps {
		excess += e.pool.Live()
	}
	excess -= lim
	for i := len(eps) - 1; i >= 0 && excess > 0; i-- {
		excess -= eps[i].pool.Shed(excess)
	}
}

// Stats is the sum of the endpoints' pool statistics.
func (s *EndpointSet) Stats() PoolStats {
	s.mu.Lock()
	eps := append([]*endpoint(nil), s.eps...)
	s.mu.Unlock()
	var out PoolStats
	hists := make([]metrics.HistSnapshot, 0, len(eps))
	for i, e := range eps {
		st := e.pool.Stats()
		out.Active += st.Active
		out.Idle += st.Idle
		out.InFlight += st.InFlight
		out.Dials += st.Dials
		out.NetBytes += st.NetBytes
		out.Requests += st.Requests
		out.Errors += st.Errors
		out.Reissues += st.Reissues
		if i == 0 || st.PipelineDepth < out.PipelineDepth {
			out.PipelineDepth = st.PipelineDepth
		}
		out.PipelineConfigured = max(out.PipelineConfigured, st.PipelineConfigured)
		if out.PipelineReason == "" && st.PipelineReason != "" {
			out.PipelineReason, out.PipelineSince = st.PipelineReason, st.PipelineSince
		}
		hists = append(hists, st.Latency)
	}
	out.Latency = mergeHists(hists)
	out.Ceiling = s.o.MaxConns
	if len(eps) == 1 {
		out.Ceiling = eps[0].pool.Stats().Ceiling
	}
	s.mu.Lock()
	out.Limit = s.limit
	s.mu.Unlock()
	return out
}

func mergeHists(hs []metrics.HistSnapshot) metrics.HistSnapshot {
	var out metrics.HistSnapshot
	for _, h := range hs {
		if out.Bounds == nil {
			out = metrics.HistSnapshot{Bounds: h.Bounds, Counts: append([]uint64(nil), h.Counts...), Sum: h.Sum, Count: h.Count}
			continue
		}
		if len(h.Counts) == len(out.Counts) {
			for i, c := range h.Counts {
				out.Counts[i] += c
			}
		}
		out.Sum += h.Sum
		out.Count += h.Count
	}
	return out
}

// Timing is the sum of the endpoints' reply timing (see Pool.Timing).
func (s *EndpointSet) Timing() (replies int64, wait, xfer time.Duration) {
	s.mu.Lock()
	eps := append([]*endpoint(nil), s.eps...)
	s.mu.Unlock()
	for _, e := range eps {
		r, w, x := e.pool.Timing()
		replies += r
		wait += w
		xfer += x
	}
	return replies, wait, xfer
}

// ActiveConns reports the open connections of all endpoints.
func (s *EndpointSet) ActiveConns() int {
	st := s.Stats()
	return st.Active + st.Idle
}

// Close closes every endpoint's connections.
func (s *EndpointSet) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	eps := append([]*endpoint(nil), s.eps...)
	s.mu.Unlock()
	if s.o.Group != nil {
		s.o.Group.forget(s)
	}
	var wg sync.WaitGroup
	for _, e := range eps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = e.pool.Close()
		}()
	}
	wg.Wait()
	s.lim.Detach()
	return nil
}

// EndpointStatus is what the set knows about one endpoint.
type EndpointStatus struct {
	Endpoint
	Position int
	// Using is set while the endpoint takes new requests: in failover the
	// first healthy one, in balance every healthy one.
	Using   bool
	Healthy bool
	// Down describes the spell the endpoint is in; zero when healthy.
	DownSince   time.Time
	NextProbe   time.Time
	LastError   string
	Failures    int
	ProbesOK    int
	Flaps       int
	Conns       int // open connections
	InFlight    int
	OK          int64
	Missing     int64
	Failed      int64
	Bytes       int64 // article body bytes received
	LatencyP95  float64
	LatencyMean float64 // seconds
	// Speed is the smoothed share (0..1) of the fastest endpoint's transfer
	// speed, Weight the share of the load balance mode gives it.
	Speed  float64
	Weight float64
	// ProbeMs is how long the last successful probe took.
	ProbeMs int64
	// PipelineConfigured is the depth set for the server (the ceiling),
	// PipelineDepth the one in use on this endpoint; they differ after a
	// pipelining fallback, whose evidence PipelineReason is.
	PipelineConfigured int
	PipelineDepth      int
	PipelineReason     string
	PipelineSince      time.Time
}

// Endpoints returns the status of every endpoint in order of preference.
func (s *EndpointSet) Endpoints() []EndpointStatus {
	s.mu.Lock()
	eps := append([]*endpoint(nil), s.eps...)
	mode := s.mode
	out := make([]EndpointStatus, 0, len(eps))
	usedOne := false
	for i, e := range eps {
		st := EndpointStatus{Endpoint: e.Endpoint, Position: i, Healthy: !e.down, Failures: e.fails, ProbesOK: e.probeOK,
			Flaps: e.flaps, LastError: e.lastErr, Weight: weightOf(e, s.top), Speed: s.share(e), ProbeMs: e.probeNs / int64(time.Millisecond)}
		if e.down {
			st.DownSince, st.NextProbe = e.downSince, e.nextProbe
		}
		switch {
		case e.down:
		case mode == ModeBalance:
			st.Using = true
		case !usedOne:
			st.Using, usedOne = true, true
		}
		out = append(out, st)
	}
	s.mu.Unlock()
	if !usedOne && mode != ModeBalance && len(out) > 0 {
		out[0].Using = true // every endpoint is down: the preferred one is tried
	}
	for i, e := range eps {
		ps := e.pool.Stats()
		out[i].Conns, out[i].InFlight = ps.Active+ps.Idle, ps.InFlight
		out[i].PipelineConfigured, out[i].PipelineDepth = ps.PipelineConfigured, ps.PipelineDepth
		out[i].PipelineReason, out[i].PipelineSince = ps.PipelineReason, ps.PipelineSince
		out[i].OK, out[i].Missing, out[i].Failed, out[i].Bytes = e.ok.Load(), e.missing.Load(), e.failed.Load(), e.bytes.Load()
		if ps.Latency.Count > 0 {
			out[i].LatencyP95 = ps.Latency.Quantile(0.95) * 1000
			out[i].LatencyMean = ps.Latency.Mean()
		}
	}
	return out
}

// EndpointCounters are the cumulative figures the tuner reads for one
// endpoint.
type EndpointCounters struct {
	ID      string
	OK      int64
	Missing int64
	Failed  int64
	Bytes   int64
	// Replies, Wait and Xfer are the reply timing of the endpoint's pool: Xfer
	// is the time bodies were arriving, so Bytes over Xfer is the speed of one
	// connection while it transfers.
	Replies    int64
	Wait, Xfer time.Duration
	Downs      int64
	DownFor    time.Duration // total time spent down, including the current spell
	Healthy    bool
	ProbeMs    int64
}

// Counters returns the tuner's figures for every endpoint in order of
// preference.
func (s *EndpointSet) Counters() []EndpointCounters {
	s.mu.Lock()
	eps := append([]*endpoint(nil), s.eps...)
	now := s.o.Now()
	out := make([]EndpointCounters, 0, len(eps))
	for _, e := range eps {
		c := EndpointCounters{ID: e.ID, Downs: e.downs.Load(), Healthy: !e.down, DownFor: e.downTotal, ProbeMs: e.probeNs / int64(time.Millisecond)}
		if e.down {
			c.DownFor += now.Sub(e.downSince)
		}
		out = append(out, c)
	}
	s.mu.Unlock()
	for i, e := range eps {
		out[i].OK, out[i].Missing, out[i].Failed, out[i].Bytes = e.ok.Load(), e.missing.Load(), e.failed.Load(), e.bytes.Load()
		out[i].Replies, out[i].Wait, out[i].Xfer = e.pool.Timing()
	}
	return out
}

// RestoreCounters sets the article counters of endpoint id, from what was
// persisted before a restart.
func (s *EndpointSet) RestoreCounters(id string, bytes, ok, missing, failed int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.eps {
		if e.ID == id {
			e.bytes.Store(bytes)
			e.ok.Store(ok)
			e.missing.Store(missing)
			e.failed.Store(failed)
		}
	}
}

// EndpointIDs lists the endpoint ids in order of preference.
func (s *EndpointSet) EndpointIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, len(s.eps))
	for i, e := range s.eps {
		ids[i] = e.ID
	}
	return ids
}
