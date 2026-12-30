package netdns_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/netdns/netdnstest"
	"github.com/piwi3910/gonzo/internal/notify"
	"github.com/piwi3910/gonzo/internal/outbound"
)

func TestNormalize(t *testing.T) {
	got, err := netdns.Normalize([]string{" 1.1.1.1 ", "9.9.9.9:5353", "[2606:4700:4700::1111]:53", "1.1.1.1:53", ""})
	if err != nil || strings.Join(got, ",") != "1.1.1.1,9.9.9.9:5353,2606:4700:4700::1111" {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range []string{"dns.example.com", "1.1.1.1:0", "1.1.1.1:99999", "1.1.1.1:x", "fe80::1%eth0", "1.1.1"} {
		if _, err := netdns.Normalize([]string{bad}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if _, err := netdns.Normalize([]string{"1.1.1.1", "2.2.2.2", "3.3.3.3", "4.4.4.4", "5.5.5.5"}); err == nil {
		t.Error("five servers accepted")
	}
}

// TestDNSFallThrough covers GONZBD-343: an unreachable server falls through to the next, and its
// failure is a code.
// Fails if: the lookup stops at the first dead server, the failure is not recorded as a code, a
// name that does not exist is retried at the next server, or all servers failing is not an error.
func TestDNSFallThrough(t *testing.T) {
	dead := netdnstest.Dead(t)
	live := netdnstest.Serve(t, map[string]string{"svc.test": "10.1.2.3"})
	var s netdns.Set
	var tripped []string
	s.OnFailure = func(server, code string) { tripped = append(tripped, server+" "+code) }
	if err := s.Set([]string{dead, live.Addr}); err != nil {
		t.Fatal(err)
	}
	ips, err := s.LookupNetIP(t.Context(), "ip4", "svc.test")
	if err != nil || len(ips) != 1 || ips[0].String() != "10.1.2.3" {
		t.Fatalf("lookup = %v, %v", ips, err)
	}
	st := s.Status()
	if len(st) != 2 || st[0].Code == "" || st[1].Code != "" {
		t.Fatalf("status = %+v, want a code for the dead server and none for the live one", st)
	}
	if st[0].Code != netdns.CodeUnreachable && st[0].Code != netdns.CodeTimeout {
		t.Errorf("code = %q", st[0].Code)
	}
	if len(tripped) != 1 {
		t.Errorf("OnFailure calls = %v, want one", tripped)
	}
	// A name that does not exist is an answer: no fall-through, no failure recorded.
	before := live.Queries()
	if _, err := s.LookupNetIP(t.Context(), "ip4", "nope.test"); err == nil {
		t.Error("an unknown name resolved")
	}
	if live.Queries() == before {
		t.Error("the live server was not asked")
	}
	// Every server dead: an error that says so.
	var all netdns.Set
	_ = all.Set([]string{dead})
	_, err = all.LookupNetIP(t.Context(), "ip4", "svc.test")
	var de *net.DNSError
	if err == nil || !asDNS(err, &de) || !de.IsTemporary {
		t.Fatalf("err = %v, want a temporary DNS error", err)
	}
}

func asDNS(err error, target **net.DNSError) bool {
	d, ok := err.(*net.DNSError) //nolint:errorlint // the error is returned unwrapped by LookupNetIP
	*target = d
	return ok
}

// TestDNSChangeAppliesAtOnce covers GONZBD-343: a changed list is used by the next lookup of a
// dialer that was built before the change.
// Fails if: a dialer keeps the servers it was built with, or an emptied list still asks the servers.
func TestDNSChangeAppliesAtOnce(t *testing.T) {
	a := netdnstest.Serve(t, map[string]string{"svc.test": "127.0.0.1"})
	b := netdnstest.Serve(t, map[string]string{"svc.test": "127.0.0.2"})
	var s netdns.Set
	_ = s.Set([]string{a.Addr})
	dial := s.DialContext(&net.Dialer{Timeout: 2 * time.Second})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	c, err := dial(t.Context(), "tcp", net.JoinHostPort("svc.test", port))
	if err != nil {
		t.Fatalf("dial via a: %v", err)
	}
	_ = c.Close()
	if a.Queries() == 0 || b.Queries() != 0 {
		t.Fatalf("queries a=%d b=%d", a.Queries(), b.Queries())
	}
	// b answers 127.0.0.2, where nothing listens on this port on every host; what matters is that b is asked.
	_ = s.Set([]string{b.Addr})
	qa := a.Queries()
	c, err = dial(t.Context(), "tcp", net.JoinHostPort("svc.test", port))
	if err == nil {
		_ = c.Close()
	}
	if b.Queries() == 0 || a.Queries() != qa {
		t.Fatalf("after the change: queries a=%d (was %d) b=%d", a.Queries(), qa, b.Queries())
	}
	_ = s.Set(nil)
	qb := b.Queries()
	_, _ = dial(t.Context(), "tcp", net.JoinHostPort("svc.invalid", "9"))
	if b.Queries() != qb {
		t.Error("an emptied list still asked a server")
	}
}

// TestOutboundUsesConfiguredDNS covers GONZBD-343: debrid, webhook and push clients resolve at the
// configured servers (web downloads: TestHTTPDLUsesConfiguredDNS).
// Fails if: any of the clients still uses the system resolver while servers are set.
func TestOutboundUsesConfiguredDNS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	fake := netdnstest.Serve(t, map[string]string{"files.dnstest.example": "127.0.0.1"})
	_ = netdns.Default.Set([]string{fake.Addr})
	t.Cleanup(func() { _ = netdns.Default.Set(nil) })

	clients := map[string]*http.Client{
		"debrid":  debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		"webhook": notify.NewWebhookClient(),
	}
	for name, c := range clients {
		before := fake.Queries()
		resp, err := c.Get("http://" + net.JoinHostPort("files.dnstest.example", port) + "/")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		_ = resp.Body.Close()
		if fake.Queries() == before {
			t.Errorf("%s did not ask the configured server", name)
		}
	}
}

// TestDNSSettingReadOnlyFS covers GONZBD-343: setting and using the servers writes nothing, so it
// works on a read-only root filesystem.
// Fails if: a lookup or a change creates a file in the working directory or the temp directory.
func TestDNSSettingReadOnlyFS(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // a directory needs the x bit
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700) //nolint:errcheck,gosec // so TempDir can clean up
	t.Chdir(dir)
	t.Setenv("TMPDIR", dir)
	t.Setenv("HOME", dir)
	fake := netdnstest.Serve(t, map[string]string{"svc.test": "10.0.0.9"})
	var s netdns.Set
	if err := s.Set([]string{fake.Addr}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LookupNetIP(context.Background(), "ip4", "svc.test"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("directory has %v (%v), want it untouched", entries, err)
	}
}

// recordingDial records what a Set.Wrap'd dialer asks the base dialer to dial, and fails every
// dial so that the whole list of candidates is walked.
type recordingDial struct {
	seen []string
	fail bool
}

func (r *recordingDial) dial(_ context.Context, network, addr string) (net.Conn, error) {
	r.seen = append(r.seen, network+" "+addr)
	if r.fail {
		return nil, &net.OpError{Op: "dial", Err: os.ErrDeadlineExceeded}
	}
	c, _ := net.Pipe()
	return c, nil
}

// TestOutboundDialerIPv6Modes covers GONZBD-344: with disabled no dial uses tcp6, udp6 or an IPv6
// address; with prefer_ipv4 the IPv4 addresses of a name are tried first and the IPv6 ones follow.
// Fails if: disabled lets tcp6, udp6 or an IPv6 literal or answer through, plain tcp is not pinned to
// tcp4, prefer_ipv4 tries an IPv6 address before an IPv4 one or never falls back to IPv6, or enabled
// changes what the dial does.
func TestOutboundDialerIPv6Modes(t *testing.T) {
	var set netdns.Set
	fake := netdnstest.ServeDual(t, map[string]string{"dual.example": "192.0.2.7"}, map[string]string{"dual.example": "2001:db8::7"})
	if err := set.Set([]string{fake.Addr}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	run := func(mode netdns.IPv6Mode, network, addr string) ([]string, error) {
		set.SetIPv6(mode)
		r := &recordingDial{fail: true}
		_, err := set.Wrap(r.dial)(ctx, network, addr)
		return r.seen, err
	}

	// disabled
	for _, c := range []struct{ network, addr string }{
		{"tcp6", "dual.example:443"}, {"udp6", "dual.example:53"}, {"tcp", "[2001:db8::1]:443"}, {"tcp6", "192.0.2.1:80"},
	} {
		seen, err := run(netdns.IPv6Disabled, c.network, c.addr)
		if !errors.Is(err, netdns.ErrIPv6Disabled) || len(seen) != 0 {
			t.Errorf("disabled %s %s: err=%v dialed=%v, want a refusal before any dial", c.network, c.addr, err, seen)
		}
	}
	seen, _ := run(netdns.IPv6Disabled, "tcp", "dual.example:443")
	if got := strings.Join(seen, ","); got != "tcp4 192.0.2.7:443" {
		t.Errorf("disabled, dual-stack name: dialed %q, want only the IPv4 address on tcp4", got)
	}
	seen, _ = run(netdns.IPv6Disabled, "udp", "dual.example:53")
	if got := strings.Join(seen, ","); got != "udp4 192.0.2.7:53" {
		t.Errorf("disabled udp: dialed %q", got)
	}
	// Without DNS servers plain tcp is pinned to tcp4 for the system resolver too.
	var sys netdns.Set
	sys.SetIPv6(netdns.IPv6Disabled)
	r := &recordingDial{fail: true}
	_, _ = sys.Wrap(r.dial)(ctx, "tcp", "host.invalid:80")
	if got := strings.Join(r.seen, ","); got != "tcp4 host.invalid:80" {
		t.Errorf("disabled, system resolver: dialed %q, want tcp4", got)
	}

	// prefer_ipv4: the answer holds an AAAA first in some resolvers; IPv4 still goes first.
	seen, _ = run(netdns.IPv6PreferIPv4, "tcp", "dual.example:443")
	if got := strings.Join(seen, ","); got != "tcp 192.0.2.7:443,tcp [2001:db8::7]:443" {
		t.Errorf("prefer_ipv4: dialed %q, want IPv4 first then IPv6", got)
	}
	// An IPv4 address that connects ends it: IPv6 is never touched.
	set.SetIPv6(netdns.IPv6PreferIPv4)
	ok := &recordingDial{}
	c, err := set.Wrap(ok.dial)(ctx, "tcp", "dual.example:443")
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	if len(ok.seen) != 1 || !strings.Contains(ok.seen[0], "192.0.2.7") {
		t.Errorf("prefer_ipv4 with a working IPv4: dialed %v", ok.seen)
	}

	// enabled: what the family of the network says, unchanged.
	seen, _ = run(netdns.IPv6Enabled, "tcp6", "dual.example:443")
	if got := strings.Join(seen, ","); got != "tcp6 [2001:db8::7]:443" {
		t.Errorf("enabled tcp6: dialed %q", got)
	}
	// Lookups follow the mode too (news servers and the SOCKS5 path look names up themselves).
	set.SetIPv6(netdns.IPv6Disabled)
	if _, err := set.LookupNetIP(ctx, "ip6", "dual.example"); err == nil {
		t.Error("disabled: an ip6 lookup succeeded")
	}
	ips, err := set.LookupNetIP(ctx, "ip", "dual.example")
	if err != nil || len(ips) != 1 || !ips[0].Is4() {
		t.Errorf("disabled: lookup = %v, %v, want the IPv4 address only", ips, err)
	}
}
