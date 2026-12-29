package torrentnet

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"net/netip"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func addrs(ss ...string) []netip.Addr {
	var out []netip.Addr
	for _, s := range ss {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

// fakeRoutes answers the routing question from a table: the interface index per destination.
func fakeRoutes(table map[string]int, seen *[][2]string) RouteLookup {
	return func(src, dst netip.Addr) (int, error) {
		if seen != nil {
			*seen = append(*seen, [2]string{src.String(), dst.String()})
		}
		if i, ok := table[dst.String()]; ok {
			return i, nil
		}
		return 0, ErrNoRoute
	}
}

func names(m map[int]string) func(int) string { return func(i int) string { return m[i] } }

func ifaceRoute() Route {
	return Route{Mode: Interface, Iface: "wg0", IPv4: net.ParseIP("10.2.0.2").To4()}
}

func find(t *testing.T, r DNSLeakResult, addr, use string) DNSResolver {
	t.Helper()
	for _, e := range r.Resolvers {
		if e.Address == addr && e.Use == use {
			return e
		}
	}
	t.Fatalf("no entry %s/%s in %+v", addr, use, r.Resolvers)
	return DNSResolver{}
}

// TestDNSLeakDiagnosticStates: each resolver of the machine is judged by the interface a packet to it
// leaves by: ok on the torrent interface, leak on another, unknown where it cannot be told; the whole
// is the worst of them.
func TestDNSLeakDiagnosticStates(t *testing.T) {
	ifn := names(map[int]string{3: "wg0", 2: "eth0"})
	rt := ifaceRoute()

	// every resolver behind the VPN: ok, for the bound and the system lookups alike
	r := CheckDNS(rt, DNSInputs{Nameservers: addrs("10.2.0.1"), Lookup: fakeRoutes(map[string]int{"10.2.0.1": 3}, nil), IfaceName: ifn})
	if r.State != DNSOK || len(r.Resolvers) != 2 {
		t.Fatalf("all on the interface: %+v", r)
	}
	if e := find(t, r, "10.2.0.1", DNSUseBound); e.State != DNSOK || e.Reason != DNSOnInterface {
		t.Errorf("bound: %+v", e)
	}

	// a resolver that the default route reaches: leak, naming the interface
	r = CheckDNS(rt, DNSInputs{Nameservers: addrs("10.2.0.1", "192.0.2.53"), Lookup: fakeRoutes(map[string]int{"10.2.0.1": 3, "192.0.2.53": 2}, nil), IfaceName: ifn})
	if r.State != DNSLeak {
		t.Fatalf("one resolver by eth0: %+v", r)
	}
	if e := find(t, r, "192.0.2.53", DNSUseBound); e.State != DNSLeak || e.Reason != DNSOtherInterface || e.Params["via"] != "eth0" {
		t.Errorf("leak entry: %+v", e)
	}

	// bound and system lookups are judged apart: the bound one is sent from the interface's address, the
	// system one from whatever the kernel picks
	var seen [][2]string
	lookup := func(src, dst netip.Addr) (int, error) {
		seen = append(seen, [2]string{src.String(), dst.String()})
		if src.IsValid() {
			return 3, nil
		}
		return 2, nil
	}
	r = CheckDNS(rt, DNSInputs{Nameservers: addrs("203.0.113.9"), Lookup: lookup, IfaceName: ifn})
	if r.State != DNSLeak ||
		find(t, r, "203.0.113.9", DNSUseBound).State != DNSOK || find(t, r, "203.0.113.9", DNSUseSystem).State != DNSLeak {
		t.Fatalf("bound ok, system leak: %+v", r)
	}
	if !reflect.DeepEqual(seen, [][2]string{{"10.2.0.2", "203.0.113.9"}, {"invalid IP", "203.0.113.9"}}) {
		t.Errorf("questions asked: %v", seen)
	}

	// unknown: a stub on this machine, no route, a family the bound address cannot reach
	r = CheckDNS(rt, DNSInputs{Nameservers: addrs("127.0.0.53", "198.51.100.1", "2001:db8::1"), Lookup: fakeRoutes(map[string]int{"2001:db8::1": 3}, nil), IfaceName: ifn})
	if r.State != DNSUnknown {
		t.Fatalf("nothing provable: %+v", r)
	}
	if e := find(t, r, "127.0.0.53", DNSUseBound); e.State != DNSUnknown || e.Reason != DNSLoopbackStub {
		t.Errorf("stub: %+v", e)
	}
	if e := find(t, r, "198.51.100.1", DNSUseBound); e.State != DNSUnknown || e.Reason != DNSNoRoute {
		t.Errorf("no route: %+v", e)
	}
	if e := find(t, r, "2001:db8::1", DNSUseBound); e.State != DNSUnknown || e.Reason != DNSFamilyMismatch {
		t.Errorf("family: %+v", e)
	}
	// ... and the same resolver by the system lookup is judged by its route
	if e := find(t, r, "2001:db8::1", DNSUseSystem); e.State != DNSOK {
		t.Errorf("system v6: %+v", e)
	}

	// a platform that cannot tell
	r = CheckDNS(rt, DNSInputs{Nameservers: addrs("10.2.0.1"), Lookup: func(_, _ netip.Addr) (int, error) { return 0, ErrRouteUnsupported }, IfaceName: ifn})
	if r.State != DNSUnknown || r.Resolvers[0].Reason != DNSUnsupported {
		t.Errorf("unsupported: %+v", r)
	}

	// SOCKS5: the proxy resolves; an address as the proxy host asks nobody
	proxy, _ := url.Parse("socks5://10.8.0.1:1080")
	r = CheckDNS(Route{Mode: SOCKS5, Proxy: proxy}, DNSInputs{})
	if r.State != DNSOK || len(r.Resolvers) != 1 || r.Resolvers[0].Use != DNSUseProxy || r.Resolvers[0].Reason != DNSProxyResolves {
		t.Errorf("socks5 by address: %+v", r)
	}
	// ... a proxy named by a name is looked up by the system resolver: not provable
	proxy, _ = url.Parse("socks5://vpn-proxy:1080")
	r = CheckDNS(Route{Mode: SOCKS5, Proxy: proxy}, DNSInputs{})
	if r.State != DNSUnknown || len(r.Resolvers) != 2 || r.Resolvers[1].Use != DNSUseProxyName {
		t.Errorf("socks5 by name: %+v", r)
	}

	// the path is down: nothing to look at
	if d := PathDownDNS(Interface); d.State != DNSUnknown || d.Reason != DNSPathDown || d.Params["mode"] != "interface" || len(d.Resolvers) != 0 {
		t.Errorf("path down: %+v", d)
	}
}

// TestDNSLeakDirectModeNotApplicable: with no torrent path chosen there is nothing a lookup could leak
// from, so the answer is not applicable, never ok, and nothing is asked of the machine.
func TestDNSLeakDirectModeNotApplicable(t *testing.T) {
	asked := false
	r := CheckDNS(Route{Mode: Direct}, DNSInputs{
		Nameservers: addrs("192.0.2.53"),
		Lookup:      func(_, _ netip.Addr) (int, error) { asked = true; return 2, nil },
	})
	if r.State != DNSNotApplicable || r.State == DNSOK || len(r.Resolvers) != 0 || r.Mode != Direct {
		t.Fatalf("direct: %+v", r)
	}
	if asked {
		t.Error("the routing was asked in direct mode")
	}
}

func TestParseNameservers(t *testing.T) {
	got := ParseNameservers(strings.NewReader("# c\nsearch lan\nnameserver 10.2.0.1\nnameserver fe80::1%eth0\nnameserver 10.2.0.1\nnameserver nope\noptions edns0\nnameserver ::ffff:192.0.2.1\n"))
	want := addrs("10.2.0.1", "fe80::1", "192.0.2.1")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
	// none: the loopback fallback the Go resolver uses
	got = ParseNameservers(strings.NewReader("search lan\n"))
	if !reflect.DeepEqual(got, addrs("127.0.0.1", "::1")) {
		t.Errorf("default: %v", got)
	}
}

// TestDNSLeakNoOutsideService: the check opens no connection to anyone. The source of the check may not
// import an HTTP client or call a dial, listen or lookup function; the only thing it asks the network
// stack is a routing question, which sends nothing.
func TestDNSLeakNoOutsideService(t *testing.T) {
	forbiddenImports := map[string]bool{"net/http": true, "crypto/tls": true, "golang.org/x/net/proxy": true, "net/rpc": true}
	forbiddenCalls := regexpSet("Dial", "DialContext", "DialTimeout", "DialTCP", "DialUDP", "Listen", "ListenPacket", "ListenUDP", "ListenTCP",
		"LookupHost", "LookupIP", "LookupAddr", "LookupCNAME", "LookupIPAddr", "LookupNetIP", "LookupSRV", "LookupMX", "LookupTXT", "LookupNS", "LookupPort", "ResolveTCPAddr", "ResolveUDPAddr", "ResolveIPAddr", "Connect", "Sendto", "Sendmsg")
	files := []string{"dnsleak.go", "dnsleak_route_linux.go", "dnsleak_route_other.go"}
	fset := token.NewFileSet()
	for _, name := range files {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			if p := strings.Trim(imp.Path.Value, `"`); forbiddenImports[p] {
				t.Errorf("%s imports %s", name, p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && forbiddenCalls[sel.Sel.Name] {
				t.Errorf("%s: %s is a call that reaches out", name, sel.Sel.Name)
			}
			return true
		})
	}
	// and the real thing, run against a resolver list that names a public address: it must only ask
	// the routing question (any answer is fine; the platform may not support it)
	r := CheckDNS(ifaceRoute(), DNSInputs{Nameservers: addrs("203.0.113.9"), IfaceName: names(map[int]string{1: "lo"})})
	if r.Mode != Interface || len(r.Resolvers) == 0 {
		t.Errorf("%+v", r)
	}
}

func regexpSet(ss ...string) map[string]bool {
	m := map[string]bool{}
	for _, s := range ss {
		m[s] = true
	}
	return m
}
