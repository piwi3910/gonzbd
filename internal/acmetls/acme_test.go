package acmetls_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/acmetls"
	"github.com/piwi3910/gonzo/internal/acmetls/acmetest"
)

// rig is a fake authority, a solver answering through a local server, and a manager on a temporary state dir.
type rig struct {
	t      *testing.T
	ca     *acmetest.Server
	solver *acmetls.HTTP01
	chal   *httptest.Server
	state  string
	clock  *testClock
	mu     sync.Mutex
	events []acmetls.Event
	// domains override the names of cfg when set; logs holds what a logger from logger() wrote.
	domains []string
	logs    bytes.Buffer
}

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *testClock) Add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{t: t, solver: acmetls.NewHTTP01(), state: t.TempDir(), clock: &testClock{t: time.Now().Truncate(time.Second)}}
	r.chal = httptest.NewServer(r.solver)
	t.Cleanup(r.chal.Close)
	r.ca = acmetest.New(strings.TrimPrefix(r.chal.URL, "http://"))
	r.ca.SetClock(r.clock.Now)
	t.Cleanup(r.ca.Close)
	return r
}

func (r *rig) cfg() acmetls.Config {
	return acmetls.Config{
		Enabled: true, Domains: []string{"gonzo.test"}, Email: "admin@example.com", Directory: r.ca.DirectoryURL(),
		AcceptTerms: true, HTTPSListen: "127.0.0.1:8443",
	}.Normalize()
}

func (r *rig) manager() *acmetls.Manager {
	m := acmetls.NewManager(acmetls.Options{
		Store: acmetls.NewStore(r.state), Solver: r.solver, Now: r.clock.Now, RetryWait: time.Millisecond,
		Report: func(e acmetls.Event) { r.mu.Lock(); r.events = append(r.events, e); r.mu.Unlock() },
	})
	m.SetConfig(r.cfg())
	return m
}

func (r *rig) eventCodes() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, e := range r.events {
		out = append(out, e.Code)
	}
	return out
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().String()
}

func TestACMEIssueHTTP01(t *testing.T) {
	r := newRig(t)
	httpsAddr, chalAddr := freeAddr(t), freeAddr(t)
	// the fake authority fetches the challenge from the dedicated challenge listener
	r.ca.Close()
	r.ca = acmetest.New(chalAddr)
	t.Cleanup(r.ca.Close)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mgr := acmetls.NewManager(acmetls.Options{Store: acmetls.NewStore(r.state), Solver: r.solver, Logger: nil})
	web := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "hello over TLS") })
	svc := &acmetls.Service{
		Manager: mgr, HTTP01: r.solver, Context: ctx, Logger: discardLogger(),
		Serve: func(ctx context.Context, ln net.Listener, cfg *tls.Config) error {
			srv := &http.Server{Handler: web, TLSConfig: cfg, ReadHeaderTimeout: time.Second}
			go func() { <-ctx.Done(); _ = srv.Close() }()
			return srv.ServeTLS(ln, "", "")
		},
	}
	defer svc.Close()
	c := r.cfg()
	c.HTTPSListen, c.ChallengeListen = httpsAddr, chalAddr
	svc.Apply(c)

	waitFor(t, func() bool { return svc.Status().State == "ready" })
	pool := x509.NewCertPool()
	pool.AddCert(r.ca.Root())
	hc := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "gonzo.test"}}, Timeout: 5 * time.Second}
	resp, err := hc.Get("https://" + httpsAddr + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if string(b) != "hello over TLS" || resp.TLS == nil || resp.TLS.PeerCertificates[0].DNSNames[0] != "gonzo.test" {
		t.Fatalf("body %q, tls %+v", b, resp.TLS)
	}
	if got := r.ca.Issued(); got != 1 {
		t.Fatalf("issued %d certificates, want 1", got)
	}
	// the answer is gone once the challenge is done
	if resp, err := http.Get("http://" + chalAddr + acmetls.ChallengePath + "token"); err == nil {
		_ = resp.Body.Close()
		if resp.StatusCode != 404 {
			t.Fatalf("an unknown token answered %d", resp.StatusCode)
		}
	}
}

func TestACMEStoreUnderStateDir(t *testing.T) {
	r := newRig(t)
	other := t.TempDir() // the temporary directory: nothing may be written there
	t.Setenv("TMPDIR", other)
	m := r.manager()
	if next := m.Step(context.Background()); next.IsZero() {
		t.Fatal("no renewal time after issuing")
	}
	if r.ca.Issued() != 1 {
		t.Fatalf("issued %d", r.ca.Issued())
	}
	var files []string
	err := filepath.WalkDir(r.state, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, _ := d.Info()
		rel, _ := filepath.Rel(r.state, p)
		if d.IsDir() {
			if rel == "." {
				return nil // the temporary directory the test made
			}
			if fi.Mode().Perm() != 0o700 {
				t.Errorf("%s has mode %v, want 0700", rel, fi.Mode().Perm())
			}
			return nil
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("%s has mode %v, want 0600", rel, fi.Mode().Perm())
		}
		files = append(files, filepath.Base(p))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"account.key", "cert.key", "cert.pem"} {
		found := false
		for _, f := range files {
			found = found || f == want
		}
		if !found {
			t.Errorf("%s was not stored; have %v", want, files)
		}
	}
	for _, f := range files {
		if strings.HasPrefix(f, ".tmp-") {
			t.Errorf("temporary file %s left behind", f)
		}
	}
	if ents, _ := os.ReadDir(other); len(ents) != 0 {
		t.Fatalf("something was written to the temporary directory: %v", ents)
	}
}

func TestACMERenewalWindow(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	m := r.manager()
	start := r.clock.Now()
	renewAt := m.Step(ctx)
	want := start.Add(90 * 24 * time.Hour).Add(-30 * 24 * time.Hour) // 30 days before expiry, whatever the constant says
	if d := renewAt.Sub(want); d < -2*time.Second || d > 2*time.Second {
		t.Fatalf("renewal due %v, want 30 days before expiry (%v)", renewAt, want)
	}
	if r.ca.Orders() != 1 {
		t.Fatalf("orders %d", r.ca.Orders())
	}
	// a day before the window opens: nothing is asked of the authority
	r.clock.Add(renewAt.Sub(start) - 24*time.Hour)
	reqs := r.ca.Requests()
	m.Step(ctx)
	if r.ca.Requests() != reqs {
		t.Fatal("the authority was contacted before the renewal window")
	}
	// a restart keeps the certificate: still nothing to do
	m2 := r.manager()
	if next := m2.Step(ctx); next.Sub(renewAt) > 2*time.Second || next.Sub(renewAt) < -2*time.Second {
		t.Fatalf("after a restart the renewal is due %v, want %v", next, renewAt)
	}
	if r.ca.Requests() != reqs {
		t.Fatal("a restart contacted the authority although the certificate was good")
	}
	// the window opens
	r.clock.Add(24 * time.Hour)
	m2.Step(ctx)
	if r.ca.Orders() != 2 {
		t.Fatalf("orders %d, want a renewal at 30 days before expiry", r.ca.Orders())
	}
	if got := r.eventCodes(); len(got) != 2 || got[0] != acmetls.EventIssued || got[1] != acmetls.EventRenewed {
		t.Fatalf("events %v", got)
	}
}

func TestACMEBackoff(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.ca.FailOrders(500, "urn:ietf:params:acme:error:serverInternal", 0)
	m := r.manager()
	next := m.Step(ctx)
	first := r.ca.Requests()
	if got := next.Sub(r.clock.Now()); got != 15*time.Minute {
		t.Fatalf("first retry in %v, want 15m", got)
	}
	// the next minutes cost the authority nothing
	for range 3 {
		r.clock.Add(4 * time.Minute)
		m.Step(ctx)
	}
	if r.ca.Requests() != first {
		t.Fatalf("the authority was contacted during the backoff (%d requests, %d before)", r.ca.Requests(), first)
	}
	// a restart does not forget it
	m2 := r.manager()
	m2.Step(ctx)
	if r.ca.Requests() != first {
		t.Fatal("a restart retried at once")
	}
	// the second failure waits twice as long
	r.clock.Add(4 * time.Minute)
	next = m2.Step(ctx)
	if r.ca.Orders() != 0 || r.ca.Requests() == first {
		t.Fatalf("no retry after the backoff (requests %d)", r.ca.Requests())
	}
	if got := next.Sub(r.clock.Now()); got != 30*time.Minute {
		t.Fatalf("second retry in %v, want 30m", got)
	}
	if st := m2.Status(); st.State != "failed" || st.Failures != 2 || st.LastError == nil || st.LastError.Code != acmetls.CodeOrder {
		t.Fatalf("status %+v", st)
	}
	// the delay is capped
	if got := acmetls.DefaultBackoff(30); got != 12*time.Hour {
		t.Fatalf("cap %v", got)
	}
	// recovery clears it
	r.ca.FailOrders(0, "", 0)
	r.clock.Add(31 * time.Minute)
	m2.Step(ctx)
	if st := m2.Status(); st.State != "ready" || st.Failures != 0 {
		t.Fatalf("status after recovery %+v", st)
	}
}

func TestACMEBackoffHonoursRetryAfter(t *testing.T) {
	r := newRig(t)
	r.ca.FailOrders(429, "urn:ietf:params:acme:error:rateLimited", 7200)
	m := r.manager()
	next := m.Step(context.Background())
	if got := next.Sub(r.clock.Now()); got != 2*time.Hour {
		t.Fatalf("retry in %v, want the 2h the authority asked for", got)
	}
	if st := m.Status(); st.LastError == nil || st.LastError.Code != acmetls.CodeRateLimited {
		t.Fatalf("status %+v", st)
	}
}

func TestACMEBackoffResetsOnNewSetting(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.ca.FailValidation(true)
	m := r.manager()
	m.Step(ctx)
	orders := r.ca.Orders()
	c := r.cfg()
	c.Domains = []string{"other.test"}
	m.SetConfig(c)
	m.Step(ctx)
	if r.ca.Orders() != orders+1 {
		t.Fatal("a changed setting did not retry at once")
	}
}

func TestACMEFailureReportsOnce(t *testing.T) {
	r := newRig(t)
	r.ca.FailValidation(true)
	m := r.manager()
	m.Step(context.Background())
	if len(r.events) != 1 {
		t.Fatalf("%d events for one failed attempt", len(r.events))
	}
	e := r.events[0]
	if e.Code != acmetls.EventIssueFailed || !e.Failed || e.Params["reason"] != acmetls.CodeChallenge || e.Params["attempt"] != 1 {
		t.Fatalf("event %+v", e)
	}
	if _, ok := e.Params["retry_at"]; !ok {
		t.Fatal("no retry_at")
	}
	if st := m.Status(); st.State != "failed" {
		t.Fatalf("state %s", st.State)
	}
}

func TestACMEOffDoesNothing(t *testing.T) {
	r := newRig(t)
	httpsAddr, chalAddr := freeAddr(t), freeAddr(t)
	served := false
	mounted := false
	mgr := acmetls.NewManager(acmetls.Options{Store: acmetls.NewStore(r.state), Solver: r.solver, Now: r.clock.Now})
	svc := &acmetls.Service{
		Manager: mgr, HTTP01: r.solver, Logger: discardLogger(),
		Serve: func(context.Context, net.Listener, *tls.Config) error { served = true; return nil },
		Mount: func(h http.Handler) { mounted = mounted || h != nil },
	}
	// the default, and a setting that is filled in but switched off
	c := r.cfg()
	c.Enabled, c.HTTPSListen, c.ChallengeListen = false, httpsAddr, chalAddr
	for _, cfg := range []acmetls.Config{{}, c} {
		svc.Apply(cfg)
		if next := mgr.Step(context.Background()); !next.IsZero() {
			t.Fatalf("an off manager wants to run at %v", next)
		}
	}
	svc.Close()
	time.Sleep(50 * time.Millisecond)
	if r.ca.Requests() != 0 {
		t.Fatalf("%d requests reached the authority", r.ca.Requests())
	}
	if served || mounted {
		t.Fatalf("served %v, mounted %v", served, mounted)
	}
	for _, a := range []string{httpsAddr, chalAddr} {
		ln, err := net.Listen("tcp", a)
		if err != nil {
			t.Fatalf("%s is in use: %v", a, err)
		}
		_ = ln.Close()
	}
	if st := svc.Status(); st.State != "off" {
		t.Fatalf("state %q", st.State)
	}
	if _, err := os.Stat(filepath.Join(r.state, acmetls.Dir)); err == nil {
		t.Fatal("an off setting created the acme folder")
	}
	if _, err := mgr.GetCertificate(nil); err == nil {
		t.Fatal("a certificate is served while off")
	}
}

func TestACMEConfigValidate(t *testing.T) {
	ok := acmetls.Config{Enabled: true, Domains: []string{"Gonzo.Example.com."}, AcceptTerms: true}.Normalize()
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	if ok.Domains[0] != "gonzo.example.com" || ok.HTTPSListen != ":8443" || ok.DirectoryURL() != acmetls.ProductionURL {
		t.Fatalf("%+v", ok)
	}
	bad := map[string]func(*acmetls.Config){
		"accept_terms":     func(c *acmetls.Config) { c.AcceptTerms = false },
		"domains":          func(c *acmetls.Config) { c.Domains = nil },
		"email":            func(c *acmetls.Config) { c.Email = "not an address" },
		"directory":        func(c *acmetls.Config) { c.Directory = "http://ca.example.com/dir" },
		"https_listen":     func(c *acmetls.Config) { c.HTTPSListen = "8443" },
		"challenge_listen": func(c *acmetls.Config) { c.ChallengeListen = c.HTTPSListen },
	}
	for field, mut := range bad {
		c := ok
		mut(&c)
		if err := c.Normalize().Validate(); err == nil || err.Field != field {
			t.Errorf("%s: %v", field, err)
		}
	}
	for _, d := range []string{"*.example.com", "10.0.0.1", "localhost", "a_b.example.com", "-a.example.com"} {
		c := ok
		c.Domains = []string{d}
		if err := c.Normalize().Validate(); err == nil || err.Field != "domains" {
			t.Errorf("domain %q accepted", d)
		}
	}
	// staging by name, a local test server over http
	c := ok
	c.Directory = "staging"
	if c.Normalize().DirectoryURL() != acmetls.StagingURL || c.Normalize().Validate() != nil {
		t.Fatal("staging")
	}
	c.Directory = "http://127.0.0.1:14000/dir"
	if c.Normalize().Validate() != nil {
		t.Fatal("local test server")
	}
}

func TestHTTP01Handler(t *testing.T) {
	h := acmetls.NewHTTP01()
	_ = h.Present(context.Background(), acmetls.Challenge{Token: "abc", Value: "abc.thumb"})
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	if w := get(acmetls.ChallengePath + "abc"); w.Code != 200 || w.Body.String() != "abc.thumb" {
		t.Fatalf("%d %q", w.Code, w.Body.String())
	}
	if w := get(acmetls.ChallengePath + "nope"); w.Code != 404 {
		t.Fatalf("%d", w.Code)
	}
	_ = h.CleanUp(context.Background(), acmetls.Challenge{Token: "abc"})
	if w := get(acmetls.ChallengePath + "abc"); w.Code != 404 {
		t.Fatalf("after clean up: %d", w.Code)
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out")
}
