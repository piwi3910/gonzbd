package acmetls

import (
	"cmp"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme"

	"github.com/piwi3910/gonzo/internal/redact"
)

// RenewBefore is how long before expiry renewal starts: Let's Encrypt certificates last 90 days, so a
// renewal has 30 days of retries before the certificate in use runs out.
const RenewBefore = 30 * 24 * time.Hour

// AttemptTimeout bounds one issue or renewal attempt, challenge included.
const AttemptTimeout = 5 * time.Minute

// Failure codes: the reason of an Event and of Status.LastError, never a sentence.
const (
	CodeDirectory   = "directory_unreachable" // the directory could not be read
	CodeAccount     = "account_failed"        // the account could not be registered
	CodeOrder       = "order_failed"          // the order was refused
	CodeChallenge   = "challenge_failed"      // the authority could not validate a name
	CodeFinalize    = "finalize_failed"       // the certificate was not issued
	CodeStore       = "store_failed"          // the certificate could not be stored
	CodeRateLimited = "rate_limited"          // the authority asked to come back later
	CodeNoSolver    = "no_solver"             // no solver answers a challenge the authority offers
	CodeDNSProvider = "dns_provider_failed"   // the DNS provider refused or could not be reached (GONZBD-351)
)

// Event codes.
const (
	EventIssued      = "acme.issued"
	EventRenewed     = "acme.renewed"
	EventIssueFailed = "acme.issue_failed"
	EventRenewFailed = "acme.renew_failed"
)

// Event is what the manager reports: one per finished attempt, as a code with parameters for the
// client to word.
type Event struct {
	// Code is one of the Event constants.
	Code string
	// Failed says the attempt failed.
	Failed bool
	// Params: domains ([]string), attempt (the failures in a row), reason (a failure code),
	// retry_at (RFC 3339), not_after (RFC 3339), problem and detail (the authority's own words).
	Params map[string]any
}

// Problem is the last failure as a code with parameters.
type Problem struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// Status is what the settings screen shows.
type Status struct {
	// State is off, pending (on, no certificate yet), issuing, ready (a certificate is served) or
	// failed (the last attempt failed; a certificate may still be served).
	State string `json:"state"`
	// Domains are the names on the certificate in use.
	Domains []string `json:"domains"`
	// Issuer is the name of the authority that issued the certificate in use; empty without one.
	Issuer string `json:"issuer"`
	// NotAfter is when the certificate in use expires; zero without one.
	NotAfter time.Time `json:"not_after"`
	// RenewAt is when renewal starts; zero without a certificate.
	RenewAt time.Time `json:"renew_at"`
	// NextAttempt is when the next attempt may start, set after a failure.
	NextAttempt time.Time `json:"next_attempt"`
	// Failures counts the failed attempts in a row.
	Failures int `json:"failures"`
	// LastError is why the last attempt failed; nil while the last attempt succeeded.
	LastError *Problem `json:"last_error,omitempty"`
}

// Options configure a Manager.
type Options struct {
	Store *Store
	// Solver answers HTTP-01.
	Solver Solver
	// DNS builds the solver for DNS-01 from the setting (GONZBD-351); nil means DNS-01 is not available.
	DNS func(Config) (Solver, error)
	// HTTPClient talks to the authority; nil is a client with sane timeouts. Tests pass one that
	// trusts their fake authority.
	HTTPClient *http.Client
	Logger     *slog.Logger
	// Report receives one Event per finished attempt; it must not block.
	Report func(Event)
	// Now is the clock; nil is time.Now.
	Now func() time.Time
	// Backoff returns the wait after the n-th failure in a row (n starts at 1); nil is DefaultBackoff.
	Backoff func(n int) time.Duration
	// RetryWait is the pause before the client repeats a request that the authority answered with a
	// server error or a stale nonce, up to three times; zero is two seconds. A rate limit is never
	// repeated within an attempt: the backoff below it takes over.
	RetryWait time.Duration
	// RenewBefore overrides the renewal window (tests); zero is RenewBefore.
	RenewBefore time.Duration
}

// DefaultBackoff waits 15 minutes after the first failure, doubling up to 12 hours: the authority
// sees at most a handful of attempts a day however long the fault lasts.
func DefaultBackoff(n int) time.Duration {
	d := 15 * time.Minute
	for i := 1; i < n && d < 12*time.Hour; i++ {
		d *= 2
	}
	return min(d, 12*time.Hour)
}

// Manager gets the certificate and keeps it renewed. It contacts the authority only from Step, only
// while the setting is on, and never from a TLS handshake.
type Manager struct {
	o    Options
	wake chan struct{}

	mu      sync.Mutex
	cfg     Config
	cur     *Issued
	curDir  string // the directory cur was issued by
	issuing bool
}

// NewManager returns a manager with the setting off.
func NewManager(o Options) *Manager {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Backoff == nil {
		o.Backoff = DefaultBackoff
	}
	if o.RetryWait <= 0 {
		o.RetryWait = 2 * time.Second
	}
	if o.RenewBefore <= 0 {
		o.RenewBefore = RenewBefore
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Manager{o: o, wake: make(chan struct{}, 1)}
}

// SetConfig applies a new setting and wakes Run.
func (m *Manager) SetConfig(c Config) {
	m.mu.Lock()
	m.cfg = c.Normalize()
	m.mu.Unlock()
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// GetCertificate is tls.Config.GetCertificate: it serves what Step stored and never asks the authority.
func (m *Manager) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	m.mu.Lock()
	cur := m.cur
	m.mu.Unlock()
	if cur == nil {
		return nil, errors.New("no certificate yet")
	}
	return cur.TLS(), nil
}

// fingerprint names the setting a retry state belongs to: a change of names, authority or DNS access (the
// credential included, as part of a hash) ends a backoff, so a corrected token is tried at once.
func fingerprint(c Config, dirURL string) string {
	d := slices.Clone(c.Domains)
	slices.Sort(d)
	sum := sha256.Sum256([]byte(dirURL + "|" + strings.Join(d, ",") + "|" + c.Email + "|" + c.Challenge + "|" + c.DNSProvider + "|" + c.DNSServer + "|" + c.DNSZone + "|" + c.DNSKeyName + "|" + c.DNSSecret))
	return hex.EncodeToString(sum[:8])
}

func sameNames(leaf *x509.Certificate, domains []string) bool {
	have := slices.Clone(leaf.DNSNames)
	want := slices.Clone(domains)
	slices.Sort(have)
	slices.Sort(want)
	return slices.Equal(have, want)
}

// load makes the stored certificate the one in use, unless one of this directory already is.
func (m *Manager) load(cfg Config) *Issued {
	dir := cfg.DirectoryURL()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur != nil && m.curDir == dir {
		return m.cur
	}
	m.cur, m.curDir = nil, ""
	if m.o.Store == nil {
		return nil
	}
	c, err := m.o.Store.LoadCert(dir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			m.o.Logger.Warn("stored certificate is unusable, it is requested again", "err", err)
		}
		return nil
	}
	m.cur, m.curDir = c, dir
	return c
}

// Status reports the state for the settings screen.
func (m *Manager) Status() Status {
	m.mu.Lock()
	cfg, cur, issuing := m.cfg, m.cur, m.issuing
	m.mu.Unlock()
	st := Status{State: "off", Domains: []string{}}
	if !cfg.Enabled {
		return st
	}
	dir := cfg.DirectoryURL()
	if cur == nil {
		cur = m.load(cfg)
	}
	st.State = "pending"
	if cur != nil {
		st.State, st.Domains = "ready", slices.Clone(cur.Leaf.DNSNames)
		st.NotAfter = cur.Leaf.NotAfter
		st.Issuer = cmp.Or(cur.Leaf.Issuer.CommonName, strings.Join(cur.Leaf.Issuer.Organization, ", "))
		st.RenewAt = cur.Leaf.NotAfter.Add(-m.o.RenewBefore)
	}
	if rs := m.state(cfg, dir); rs.Failures > 0 {
		st.State, st.Failures, st.NextAttempt = "failed", rs.Failures, rs.NextAttempt
		st.LastError = &Problem{Code: rs.Code, Params: rs.Params}
	}
	if issuing {
		st.State = "issuing"
	}
	return st
}

// state is the retry state for the current setting; one for another setting counts as none.
func (m *Manager) state(cfg Config, dir string) RetryState {
	if m.o.Store == nil {
		return RetryState{}
	}
	rs := m.o.Store.LoadState(dir)
	if rs.Fingerprint != fingerprint(cfg, dir) {
		return RetryState{}
	}
	return rs
}

// Run steps until ctx ends: it sleeps until the next renewal or retry, or until the setting changes.
func (m *Manager) Run(ctx context.Context) {
	for {
		next := m.Step(ctx)
		var tick <-chan time.Time
		if !next.IsZero() {
			t := time.NewTimer(max(next.Sub(m.o.Now()), time.Second))
			defer t.Stop()
			tick = t.C
		}
		select {
		case <-ctx.Done():
			return
		case <-m.wake:
		case <-tick:
		}
	}
}

// Step does what is due now (at most one attempt) and returns when the next step is due; the zero time
// means nothing is due until the setting changes. With the setting off it does nothing at all.
func (m *Manager) Step(ctx context.Context) time.Time {
	m.mu.Lock()
	cfg := m.cfg
	m.mu.Unlock()
	if !cfg.Enabled || cfg.Validate() != nil || m.o.Store == nil {
		return time.Time{}
	}
	dir := cfg.DirectoryURL()
	now := m.o.Now()
	cur := m.load(cfg)
	have := cur != nil && sameNames(cur.Leaf, cfg.Domains) && now.Before(cur.Leaf.NotAfter)
	due := now // no usable certificate: due at once
	if have {
		due = cur.Leaf.NotAfter.Add(-m.o.RenewBefore)
	}
	rs := m.state(cfg, dir)
	if rs.Failures > 0 && now.Before(rs.NextAttempt) {
		return later(due, rs.NextAttempt)
	}
	if now.Before(due) {
		return due
	}
	return m.attempt(ctx, cfg, dir, rs, have)
}

// later is the later of the renewal time and the end of the backoff.
func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// solver returns the solver for the setting's challenge.
func (m *Manager) solver(cfg Config) (Solver, error) {
	if cfg.DNS01() {
		if m.o.DNS == nil {
			return nil, errors.New("DNS-01 is not available")
		}
		return m.o.DNS(cfg)
	}
	if m.o.Solver == nil {
		return nil, errors.New("no solver")
	}
	return m.o.Solver, nil
}

func (m *Manager) attempt(ctx context.Context, cfg Config, dir string, rs RetryState, renewal bool) time.Time {
	m.mu.Lock()
	m.issuing = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.issuing = false
		m.mu.Unlock()
	}()
	actx, cancel := context.WithTimeout(ctx, AttemptTimeout)
	defer cancel()
	iss, err := m.issue(actx, cfg, dir)
	now := m.o.Now()
	if err == nil || iss != nil { // a certificate that could not be stored is still used
		m.mu.Lock()
		m.cur, m.curDir = iss, dir
		m.mu.Unlock()
	}
	if err == nil {
		_ = m.o.Store.SaveState(dir, RetryState{})
		code := EventIssued
		if renewal {
			code = EventRenewed
		}
		m.report(Event{Code: code, Params: map[string]any{
			"domains": cfg.Domains, "not_after": iss.Leaf.NotAfter.UTC().Format(time.RFC3339),
		}})
		return iss.Leaf.NotAfter.Add(-m.o.RenewBefore)
	}
	if ctx.Err() != nil {
		return time.Time{} // shutting down: not a failure of the authority
	}
	return m.failed(cfg, dir, rs, now, renewal, err)
}

// stageError carries the failure code of the stage that failed.
type stageError struct {
	code string
	err  error
}

func (e *stageError) Error() string { return e.err.Error() }
func (e *stageError) Unwrap() error { return e.err }

func (m *Manager) failed(cfg Config, dir string, rs RetryState, now time.Time, renewal bool, err error) time.Time {
	code, params := classify(err)
	n := rs.Failures + 1
	wait := m.o.Backoff(n)
	var ae *acme.Error
	if errors.As(err, &ae) && ae.Header != nil {
		if s, e := strconv.Atoi(ae.Header.Get("Retry-After")); e == nil && time.Duration(s)*time.Second > wait {
			wait = min(time.Duration(s)*time.Second, 7*24*time.Hour)
		}
	}
	next := now.Add(wait)
	params["domains"] = cfg.Domains
	params["attempt"] = n
	params["retry_at"] = next.UTC().Format(time.RFC3339)
	_ = m.o.Store.SaveState(dir, RetryState{
		Failures: n, NextAttempt: next, Fingerprint: fingerprint(cfg, dir), Code: code, Params: params,
	})
	ev := EventIssueFailed
	if renewal {
		ev = EventRenewFailed
	}
	m.o.Logger.Warn("certificate request failed", "reason", code, "attempt", n, "retry_at", next, "err", err)
	m.report(Event{Code: ev, Failed: true, Params: params})
	return next
}

func (m *Manager) report(e Event) {
	if m.o.Report != nil {
		m.o.Report(e)
	}
}

// classify turns an error into a failure code and the parameters that go with it.
func classify(err error) (string, map[string]any) {
	code := CodeOrder
	var se *stageError
	if errors.As(err, &se) {
		code = se.code
	}
	params := map[string]any{"reason": code}
	var ae *acme.Error
	if errors.As(err, &ae) {
		if p := ae.ProblemType; p != "" {
			params["problem"] = p[strings.LastIndex(p, ":")+1:]
			if strings.HasSuffix(p, ":rateLimited") || ae.StatusCode == http.StatusTooManyRequests {
				code = CodeRateLimited
				params["reason"] = code
			}
		}
	}
	var pe *ProviderError
	if errors.As(err, &pe) {
		params["provider"], params["op"] = pe.Provider, pe.Op
		if pe.Status != "" {
			params["status"] = pe.Status
		}
		params["detail"] = pe.Detail
		return code, params
	}
	params["detail"] = detail(err)
	return code, params
}

// detail is the error as text for the user's eyes: scrubbed of keys and credentials, and short.
func detail(err error) string {
	s := redact.String(err.Error())
	if len(s) > 300 {
		s = s[:297] + "..."
	}
	return s
}

// issue gets a new certificate for cfg. On a failure to store it, the certificate is returned with the error.
func (m *Manager) issue(ctx context.Context, cfg Config, dir string) (*Issued, error) {
	st := func(code string, err error) error { return &stageError{code, err} }
	solver, err := m.solver(cfg)
	if err != nil {
		return nil, st(CodeNoSolver, err)
	}
	key, err := m.o.Store.AccountKey(dir)
	if err != nil {
		return nil, st(CodeStore, err)
	}
	client := &acme.Client{Key: key, DirectoryURL: dir, HTTPClient: m.o.HTTPClient, UserAgent: "gonzo",
		// the library retries until the context ends; a few quick repeats, then our own backoff
		RetryBackoff: func(n int, _ *http.Request, res *http.Response) time.Duration {
			if n > 3 || res != nil && res.StatusCode == http.StatusTooManyRequests {
				return 0
			}
			return time.Duration(n) * m.o.RetryWait
		}}
	if _, err := client.Discover(ctx); err != nil {
		return nil, st(CodeDirectory, err)
	}
	acct := &acme.Account{}
	if cfg.Email != "" {
		acct.Contact = []string{"mailto:" + cfg.Email}
	}
	if _, err := client.Register(ctx, acct, func(string) bool { return cfg.AcceptTerms }); err != nil && !errors.Is(err, acme.ErrAccountAlreadyExists) {
		return nil, st(CodeAccount, err)
	}
	order, err := client.AuthorizeOrder(ctx, acme.DomainIDs(cfg.Domains...))
	if err != nil {
		return nil, st(CodeOrder, err)
	}
	if order.Status == acme.StatusPending {
		for _, zurl := range order.AuthzURLs {
			if err := m.authorize(ctx, client, solver, zurl); err != nil {
				return nil, err
			}
		}
		if order, err = client.WaitOrder(ctx, order.URI); err != nil {
			return nil, st(CodeChallenge, err)
		}
	} else if order.Status != acme.StatusReady {
		return nil, st(CodeOrder, fmt.Errorf("the order is %s", order.Status))
	}
	ckey, err := NewKey()
	if err != nil {
		return nil, st(CodeFinalize, err)
	}
	csr, err := x509.CreateCertificateRequest(randReader, &x509.CertificateRequest{
		Subject: pkix.Name{CommonName: cfg.Domains[0]}, DNSNames: cfg.Domains,
	}, ckey)
	if err != nil {
		return nil, st(CodeFinalize, err)
	}
	chain, _, err := client.CreateCertFromOrder(ctx, order, csr, true)
	if err != nil {
		return nil, st(CodeFinalize, err)
	}
	leaf, err := x509.ParseCertificate(chain[0])
	if err != nil || !sameNames(leaf, cfg.Domains) {
		return nil, st(CodeFinalize, errors.New("the issued certificate does not hold the requested names"))
	}
	iss := &Issued{Chain: chain, Key: ckey, Leaf: leaf}
	if err := m.o.Store.SaveCert(dir, chain, ckey); err != nil {
		return iss, st(CodeStore, err)
	}
	return iss, nil
}

// authorize proves one name through the solver.
func (m *Manager) authorize(ctx context.Context, client *acme.Client, solver Solver, zurl string) error {
	z, err := client.GetAuthorization(ctx, zurl)
	if err != nil {
		return &stageError{CodeOrder, err}
	}
	if z.Status != acme.StatusPending {
		return nil
	}
	var chal *acme.Challenge
	for _, c := range z.Challenges {
		if c.Type == solver.Type() {
			chal = c
		}
	}
	if chal == nil {
		return &stageError{CodeNoSolver, fmt.Errorf("the authority offers no %s challenge for %s", solver.Type(), z.Identifier.Value)}
	}
	var value string
	switch chal.Type {
	case ChallengeHTTP01:
		value, err = client.HTTP01ChallengeResponse(chal.Token)
	case ChallengeDNS01:
		value, err = client.DNS01ChallengeRecord(chal.Token)
	default:
		err = fmt.Errorf("unsupported challenge type %s", chal.Type)
	}
	if err != nil {
		return &stageError{CodeNoSolver, err}
	}
	c := Challenge{Type: chal.Type, Domain: z.Identifier.Value, Token: chal.Token, Value: value}
	if err := solver.Present(ctx, c); err != nil {
		return &stageError{presentCode(err), err}
	}
	defer func() {
		if err := solver.CleanUp(context.WithoutCancel(ctx), c); err != nil {
			m.o.Logger.Warn("the challenge record could not be removed", "domain", c.Domain, "err", err)
		}
	}()
	if _, err := client.Accept(ctx, chal); err != nil {
		return &stageError{CodeChallenge, err}
	}
	if _, err := client.WaitAuthorization(ctx, z.URI); err != nil {
		return &stageError{CodeChallenge, err}
	}
	return nil
}

// presentCode is the failure code of a solver that could not publish its answer.
func presentCode(err error) string {
	var pe *ProviderError
	if errors.As(err, &pe) {
		return CodeDNSProvider
	}
	return CodeChallenge
}

// ListenError is a bind failure, as a Problem for the status.
func ListenError(addr string, err error) Problem {
	var op *net.OpError
	reason := err.Error()
	if errors.As(err, &op) && op.Err != nil {
		reason = op.Err.Error()
	}
	return Problem{Code: "listen_failed", Params: map[string]any{"address": addr, "detail": detail(errors.New(reason))}}
}
