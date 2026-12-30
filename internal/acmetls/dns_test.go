package acmetls_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"

	"github.com/piwi3910/gonzo/internal/acmetls"
	"github.com/piwi3910/gonzo/internal/acmetls/acmetest"
)

const fakeCFToken = acmetest.CloudflareToken

// dnsRig is the HTTP-01 rig with a DNS-01 manager whose provider is the fake Cloudflare.
type dnsRig struct {
	*rig
	cf    *acmetest.Cloudflare
	token string
}

func newDNSRig(t *testing.T, domains ...string) *dnsRig {
	t.Helper()
	r := newRig(t)
	cf := acmetest.NewCloudflare(t, "gonzo.test")
	r.ca.SetDNS(cf.TXT)
	d := &dnsRig{rig: r, cf: cf, token: fakeCFToken}
	return d.with(domains)
}

func (d *dnsRig) with(domains []string) *dnsRig {
	d.domains = domains
	return d
}

func (d *dnsRig) cfg() acmetls.Config {
	c := d.rig.cfg()
	if len(d.domains) > 0 {
		c.Domains = d.domains
	}
	c.Challenge, c.DNSProvider, c.DNSSecret = acmetls.ChallengeDNS01, acmetls.ProviderCloudflare, d.token
	return c.Normalize()
}

func (d *dnsRig) manager() *acmetls.Manager {
	m := acmetls.NewManager(acmetls.Options{
		Store: acmetls.NewStore(d.state), Solver: d.solver, Now: d.clock.Now, RetryWait: time.Millisecond, Logger: d.logger(),
		Report: func(e acmetls.Event) { d.mu.Lock(); d.events = append(d.events, e); d.mu.Unlock() },
		DNS: func(c acmetls.Config) (acmetls.Solver, error) {
			cf := acmetls.NewCloudflare(c.DNSSecret, c.DNSZone, nil)
			cf.API = d.cf.URL
			return acmetls.NewDNS01(cf, 0), nil
		},
	})
	m.SetConfig(d.cfg())
	return m
}

// TestACMEIssueDNS01 fails if a certificate is not issued through DNS-01 against the fake provider and
// the fake authority, if a wildcard name is not on it, or if the records of the name and
// its wildcard (one challenge name) are not both made.
func TestACMEIssueDNS01(t *testing.T) {
	d := newDNSRig(t, "gonzo.test", "*.gonzo.test")
	m := d.manager()
	next := m.Step(context.Background())
	st := m.Status()
	if st.State != "ready" || st.LastError != nil {
		t.Fatalf("status %+v", st)
	}
	if st.Issuer != "Gonzo test CA" {
		t.Fatalf("issuer %q", st.Issuer)
	}
	if !slices.Equal(sorted(st.Domains), []string{"*.gonzo.test", "gonzo.test"}) {
		t.Fatalf("names on the certificate: %v", st.Domains)
	}
	if want := st.NotAfter.Add(-acmetls.RenewBefore); !next.Equal(want) {
		t.Fatalf("next step %v, want %v", next, want)
	}
	if d.ca.Issued() != 1 || d.cf.Adds() != 2 {
		t.Fatalf("issued %d, records added %d", d.ca.Issued(), d.cf.Adds())
	}
	if got := d.eventCodes(); !slices.Equal(got, []string{acmetls.EventIssued}) {
		t.Fatalf("events %v", got)
	}
}

func sorted(s []string) []string { c := slices.Clone(s); slices.Sort(c); return c }

// TestACMEDNS01Cleanup fails if a TXT record made for a challenge is still there after the certificate
// was issued or after the authority refused the challenge, or if one provider call leaves the other
// record of a pair behind.
func TestACMEDNS01Cleanup(t *testing.T) {
	d := newDNSRig(t, "gonzo.test", "*.gonzo.test")
	m := d.manager()
	m.Step(context.Background())
	if m.Status().State != "ready" {
		t.Fatalf("status %+v", m.Status())
	}
	if n := d.cf.Count(); n != 0 || d.cf.Adds() != d.cf.Removes() {
		t.Fatalf("after success: %d records left, %d added, %d removed", n, d.cf.Adds(), d.cf.Removes())
	}

	// the authority refuses the challenge
	d2 := newDNSRig(t, "gonzo.test", "*.gonzo.test")
	d2.ca.FailValidation(true)
	m2 := d2.manager()
	m2.Step(context.Background())
	st := m2.Status()
	if st.State != "failed" || st.LastError == nil || st.LastError.Code != acmetls.CodeChallenge {
		t.Fatalf("status %+v", st)
	}
	if d2.cf.Adds() == 0 {
		t.Fatal("no record was ever added")
	}
	if n := d2.cf.Count(); n != 0 || d2.cf.Adds() != d2.cf.Removes() {
		t.Fatalf("after failure: %d records left, %d added, %d removed", n, d2.cf.Adds(), d2.cf.Removes())
	}

	// the run is cut short while the record is spreading: it is removed on the way out
	d3 := newDNSRig(t, "gonzo.test")
	cf := acmetls.NewCloudflare(fakeCFToken, "", nil)
	cf.API = d3.cf.URL
	sol := acmetls.NewDNS01(cf, time.Hour)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	c := acmetls.Challenge{Type: acmetls.ChallengeDNS01, Domain: "gonzo.test", Value: "v1"}
	if err := sol.Present(ctx, c); err == nil {
		t.Fatal("Present returned before the wait ended")
	}
	if n := d3.cf.Count(); n != 0 {
		t.Fatalf("%d records left after a cut-short wait", n)
	}
	// a record that is gone already is not an error
	if err := sol.CleanUp(context.Background(), c); err != nil {
		t.Fatal(err)
	}
}

// TestACMEDNSProviderError fails if a provider that refuses is not reported as a code with parameters,
// or if the credential (also when the provider's own answer quotes it) shows up in the status, the
// event, the retry state on disk or the log.
func TestACMEDNSProviderError(t *testing.T) {
	d := newDNSRig(t, "gonzo.test")
	d.cf.Fail = func(r *http.Request) (int, string) {
		if r.Method == http.MethodPost {
			return 403, `{"success":false,"errors":[{"code":10000,"message":"Authentication error for token ` + fakeCFToken + `"}]}`
		}
		return 0, ""
	}
	m := d.manager()
	m.Step(context.Background())
	st := m.Status()
	if st.State != "failed" || st.LastError == nil || st.LastError.Code != acmetls.CodeDNSProvider {
		t.Fatalf("status %+v", st)
	}
	p := st.LastError.Params
	if p["provider"] != "cloudflare" || p["op"] != "add" || p["status"] != "403" || p["reason"] != acmetls.CodeDNSProvider {
		t.Fatalf("params %v", p)
	}
	d.mu.Lock()
	ev := d.events[len(d.events)-1]
	d.mu.Unlock()
	if !ev.Failed || ev.Code != acmetls.EventIssueFailed {
		t.Fatalf("event %+v", ev)
	}
	stJSON, _ := json.Marshal(st)
	evJSON, _ := json.Marshal(ev)
	for what, b := range map[string]string{"status": string(stJSON), "event": string(evJSON), "log": d.logs.String(), "state on disk": readTree(t, d.state)} {
		if strings.Contains(b, fakeCFToken) || strings.Contains(b, "0123456789abcdef") {
			t.Errorf("the %s holds the credential: %s", what, b)
		}
	}
	if d.ca.Issued() != 0 {
		t.Fatal("a certificate was issued")
	}

	// a wrong token and an unreachable provider are provider errors too, and say so
	d.token = "another-token"
	m = d.manager()
	d.clock.Add(24 * time.Hour)
	m.Step(context.Background())
	if st := m.Status(); st.LastError == nil || st.LastError.Code != acmetls.CodeDNSProvider || st.LastError.Params["status"] != "403" {
		t.Fatalf("wrong token: %+v", st)
	}
	d.cf.Close()
	d.token = fakeCFToken
	m = d.manager()
	d.clock.Add(24 * time.Hour)
	m.Step(context.Background())
	if st := m.Status(); st.LastError == nil || st.LastError.Code != acmetls.CodeDNSProvider {
		t.Fatalf("unreachable: %+v", st)
	}
}

// TestACMEDNSSolverWithoutProvider fails if DNS-01 with no factory is not reported as no_solver.
func TestACMEDNSSolverWithoutProvider(t *testing.T) {
	d := newDNSRig(t, "gonzo.test")
	m := acmetls.NewManager(acmetls.Options{Store: acmetls.NewStore(d.state), Solver: d.solver, Now: d.clock.Now})
	m.SetConfig(d.cfg())
	m.Step(context.Background())
	if st := m.Status(); st.LastError == nil || st.LastError.Code != acmetls.CodeNoSolver {
		t.Fatalf("status %+v", st)
	}
}

// ---- RFC 2136 ----

const tsigKeyName = "gonzo-key."

// the TSIG secrets are made here, so no literal looks like a credential
var (
	tsigSecret  = base64.StdEncoding.EncodeToString([]byte("fake tsig key for the tests"))
	wrongSecret = base64.StdEncoding.EncodeToString([]byte("another fake key, not the right one"))
)

// fakeNS is a name server that takes TSIG-signed updates for one zone.
type fakeNS struct {
	addr string
	srv  *dns.Server

	mu      sync.Mutex
	records map[string]bool // name|value
	updates int
}

func newFakeNS(t *testing.T, zone, secret string) *fakeNS {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ns := &fakeNS{addr: ln.Addr().String(), records: map[string]bool{}}
	h := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		resp := new(dns.Msg)
		resp.SetReply(r)
		if w.TsigStatus() != nil || r.IsTsig() == nil {
			resp.Rcode = dns.RcodeNotAuth
			_ = w.WriteMsg(resp)
			return
		}
		if r.Opcode != dns.OpcodeUpdate || len(r.Question) != 1 || r.Question[0].Name != dns.Fqdn(zone) {
			resp.Rcode = dns.RcodeNotZone
			_ = w.WriteMsg(resp)
			return
		}
		ns.mu.Lock()
		for _, rr := range r.Ns {
			txt, ok := rr.(*dns.TXT)
			if !ok {
				continue
			}
			key := strings.TrimSuffix(txt.Hdr.Name, ".") + "|" + strings.Join(txt.Txt, "")
			switch txt.Hdr.Class {
			case dns.ClassINET:
				ns.records[key] = true
			case dns.ClassNONE:
				delete(ns.records, key)
			}
		}
		ns.updates++
		ns.mu.Unlock()
		resp.SetTsig(tsigKeyName, dns.HmacSHA256, 300, time.Now().Unix())
		_ = w.WriteMsg(resp)
	})
	ns.srv = &dns.Server{Listener: ln, Net: "tcp", Handler: h, TsigSecret: map[string]string{tsigKeyName: secret},
		MsgAcceptFunc: func(dns.Header) dns.MsgAcceptAction { return dns.MsgAccept }}
	started := make(chan struct{})
	ns.srv.NotifyStartedFunc = func() { close(started) }
	go func() { _ = ns.srv.ActivateAndServe() }()
	<-started
	t.Cleanup(func() { _ = ns.srv.Shutdown() })
	return ns
}

func (n *fakeNS) txt(name string) []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	var out []string
	for k := range n.records {
		if nm, v, _ := strings.Cut(k, "|"); nm == name {
			out = append(out, v)
		}
	}
	return out
}

func TestACMERFC2136(t *testing.T) {
	ns := newFakeNS(t, "gonzo.test", tsigSecret)
	prov := func(secret string) *acmetls.RFC2136 {
		return acmetls.NewRFC2136(acmetls.RFC2136Config{Server: ns.addr, Zone: "gonzo.test", KeyName: "gonzo-key", Algorithm: "hmac-sha256", Secret: secret})
	}
	ctx := context.Background()
	sol := acmetls.NewDNS01(prov(tsigSecret), 0)
	a := acmetls.Challenge{Domain: "gonzo.test", Value: "value-a"}
	b := acmetls.Challenge{Domain: "*.gonzo.test", Value: "value-b"}
	if err := sol.Present(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := sol.Present(ctx, b); err != nil {
		t.Fatal(err)
	}
	if got := sorted(ns.txt("_acme-challenge.gonzo.test")); !slices.Equal(got, []string{"value-a", "value-b"}) {
		t.Fatalf("records %v", got)
	}
	if err := sol.CleanUp(ctx, a); err != nil {
		t.Fatal(err)
	}
	if got := ns.txt("_acme-challenge.gonzo.test"); !slices.Equal(got, []string{"value-b"}) {
		t.Fatalf("after one clean up: %v", got)
	}
	_ = sol.CleanUp(ctx, b)
	if got := ns.txt("_acme-challenge.gonzo.test"); len(got) != 0 {
		t.Fatalf("left over: %v", got)
	}

	// a wrong secret is refused, without the secret in the error
	wrong := wrongSecret
	err := acmetls.NewDNS01(prov(wrong), 0).Present(ctx, a)
	var pe *acmetls.ProviderError
	if err == nil || !errorsAs(err, &pe) || pe.Provider != "rfc2136" {
		t.Fatalf("error %v", err)
	}
	if strings.Contains(err.Error(), wrong) || strings.Contains(pe.Detail, wrong) {
		t.Fatalf("the secret is in the error: %v", err)
	}
	// nothing listens: a provider error too
	dead := acmetls.NewRFC2136(acmetls.RFC2136Config{Server: freeAddr(t), Zone: "gonzo.test", KeyName: "gonzo-key", Secret: tsigSecret})
	if err := acmetls.NewDNS01(dead, 0).Present(ctx, a); err == nil || !errorsAs(err, &pe) {
		t.Fatalf("error %v", err)
	}
}

// TestACMEDNS01Defaults pins what the setting fills in and refuses.
func TestACMEDNS01Config(t *testing.T) {
	base := acmetls.Config{Enabled: true, AcceptTerms: true, Domains: []string{"example.com", "*.example.com"},
		Challenge: "dns-01", DNSProvider: "cloudflare", DNSSecret: "tok"}.Normalize()
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
	if c := (acmetls.Config{}).Normalize(); c.Challenge != acmetls.ChallengeHTTP01 {
		t.Fatalf("default challenge %q", c.Challenge)
	}
	bad := map[string]func(*acmetls.Config){
		"challenge":    func(c *acmetls.Config) { c.Challenge = "tls-alpn-01" },
		"dns_provider": func(c *acmetls.Config) { c.DNSProvider = "route53" },
		"dns_secret":   func(c *acmetls.Config) { c.DNSSecret = "" },
		"domains":      func(c *acmetls.Config) { c.Domains = []string{"a.*.example.com"} },
	}
	for field, mut := range bad {
		c := base
		mut(&c)
		if err := c.Normalize().Validate(); err == nil || err.Field != field || err.Code == "" {
			t.Errorf("%s: %+v", field, err)
		}
	}
	rfc := acmetls.Config{Enabled: true, AcceptTerms: true, Domains: []string{"example.com"}, Challenge: "dns-01",
		DNSProvider: "rfc2136", DNSServer: "ns.example.com", DNSZone: "example.com", DNSKeyName: "k", DNSSecret: tsigSecret}.Normalize()
	if err := rfc.Validate(); err != nil || rfc.DNSKeyAlgorithm != "hmac-sha256" {
		t.Fatalf("%v %+v", err, rfc)
	}
	for field, mut := range map[string]func(*acmetls.Config){
		"dns_server":        func(c *acmetls.Config) { c.DNSServer = "" },
		"dns_zone":          func(c *acmetls.Config) { c.DNSZone = "" },
		"dns_key_name":      func(c *acmetls.Config) { c.DNSKeyName = "" },
		"dns_key_algorithm": func(c *acmetls.Config) { c.DNSKeyAlgorithm = "md5" },
		"dns_secret":        func(c *acmetls.Config) { c.DNSSecret = "not base64!" },
	} {
		c := rfc
		mut(&c)
		if err := c.Normalize().Validate(); err == nil || err.Field != field {
			t.Errorf("%s: %+v", field, err)
		}
	}
	// a wildcard stays refused for HTTP-01
	h := acmetls.Config{Enabled: true, AcceptTerms: true, Domains: []string{"*.example.com"}}.Normalize()
	if err := h.Validate(); err == nil || err.Field != "domains" {
		t.Fatalf("%+v", err)
	}
	// and a DNS setting that is switched off may be incomplete
	off := acmetls.Config{Challenge: "dns-01", DNSProvider: "rfc2136"}.Normalize()
	if err := off.Validate(); err != nil {
		t.Fatal(err)
	}
}
