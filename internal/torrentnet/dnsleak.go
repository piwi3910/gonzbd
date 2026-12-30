package torrentnet

import (
	"bufio"
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
)

// The DNS leak check (GONZBD-348): do the name lookups of the torrent client leave the way its other
// traffic does? It is local only. It reads the resolver list of the machine and asks the kernel which
// interface a packet to each resolver would leave by (a routing question, which sends nothing); it opens
// no connection, so no outside service is involved, and every answer is a code with params for the web
// app to word.
//
// What the client does with names, by mode (see torrentdl/netroute.go):
//
//   - direct: the system resolver, by the default route. Nothing is bound, so there is nothing to check.
//   - interface: the names of HTTP trackers and of the DHT bootstrap nodes are looked up with queries sent
//     from the interface's address ("bound"); the names of UDP trackers are looked up by the system
//     resolver, which Gonzo cannot bind ("system"). Both ask the resolvers of the machine.
//   - socks5: the proxy resolves the names, so no resolver of the machine is asked. Only the name of the
//     proxy itself, when it is not an address, is looked up by the system resolver.

// States of a DNSLeak and of one resolver entry.
const (
	DNSOK            = "ok"             // lookups reach the resolver through the torrent path
	DNSLeak          = "leak"           // lookups leave through another interface
	DNSUnknown       = "unknown"        // it cannot be told from here
	DNSNotApplicable = "not_applicable" // direct mode: there is no torrent path to leak from
)

// Uses of a resolver, that is which lookups of the client ask it.
const (
	// DNSUseBound: HTTP tracker names and DHT bootstrap names, asked from the interface's address.
	DNSUseBound = "bound"
	// DNSUseSystem: UDP tracker names, asked by the system resolver, unbound.
	DNSUseSystem = "system"
	// DNSUseProxy: every name, resolved by the SOCKS5 proxy.
	DNSUseProxy = "proxy"
	// DNSUseProxyName: the name of the SOCKS5 proxy itself, asked by the system resolver.
	DNSUseProxyName = "proxy_name"
)

// Reasons of one resolver entry; codes for the web app to word.
const (
	DNSOnInterface    = "on_interface"    // the packets leave by the torrent interface
	DNSOtherInterface = "other_interface" // they leave by another one; params "via" names it
	DNSLoopbackStub   = "loopback_stub"   // a resolver on this machine (a stub): where it asks is not visible
	DNSNoRoute        = "no_route"        // there is no route to the resolver from there
	DNSFamilyMismatch = "family_mismatch" // the bound address is of the other IP family than the resolver
	DNSLookupFailed   = "lookup_failed"   // the routing question failed
	DNSUnsupported    = "unsupported"     // this platform cannot answer the routing question
	DNSProxyResolves  = "proxy_resolves"  // the proxy resolves, no resolver of this machine is asked
	DNSSystemResolver = "system_resolver" // the proxy's name is looked up by the system resolver
	// DNSPathDown is the Reason of a whole DNSLeak: the path is down, so there is nothing to look at.
	DNSPathDown = "path_down"
)

// Errors of a RouteLookup.
var (
	// ErrNoRoute: the kernel has no route for the question.
	ErrNoRoute = errors.New("no route")
	// ErrRouteUnsupported: this platform cannot answer the question.
	ErrRouteUnsupported = errors.New("route lookup is not supported here")
)

// RouteLookup tells the index of the interface a packet from src (invalid: any) to dst would leave by.
// It sends nothing.
type RouteLookup func(src, dst netip.Addr) (ifIndex int, err error)

// DNSResolver is one resolver and what the lookups that ask it do.
type DNSResolver struct {
	// Address is the resolver's IP address; empty for Use DNSUseProxy and DNSUseProxyName.
	Address string
	// Use is one of the DNSUse constants.
	Use string
	// State is DNSOK, DNSLeak or DNSUnknown; Reason is one of the reasons above.
	State  string
	Reason string
	// Params: "via" is the interface the packets leave by, where it is known.
	Params map[string]string
}

// DNSLeakResult is the outcome of the check.
type DNSLeakResult struct {
	// State is DNSOK, DNSLeak, DNSUnknown or DNSNotApplicable.
	State string
	// Reason is DNSPathDown when the path is down; Params holds the mode of the path then.
	Reason string
	Params map[string]string
	// Mode is the mode of the torrent path; Interface its interface in interface mode.
	Mode      Mode
	Interface string
	Resolvers []DNSResolver
}

// DNSInputs are what the check reads from the machine; the zero value reads the real one.
type DNSInputs struct {
	// Nameservers replaces the resolver list of the machine.
	Nameservers []netip.Addr
	// Lookup replaces the routing question.
	Lookup RouteLookup
	// IfaceName replaces the name of an interface index.
	IfaceName func(index int) string
}

// maxDNSResolvers bounds the list of resolvers that is looked at.
const maxDNSResolvers = 8

// CheckDNS decides, from the route of the torrent path and the resolvers of this machine, whether the
// client's name lookups leave through it. It opens no connection.
func CheckDNS(rt Route, in DNSInputs) DNSLeakResult {
	res := DNSLeakResult{Mode: rt.Mode, Interface: rt.Iface}
	switch rt.Mode {
	case Interface:
		in = in.withDefaults()
		var src netip.Addr
		if ip := firstIP(rt); ip != nil {
			src, _ = netip.AddrFromSlice(ip)
			src = src.Unmap()
		}
		for _, ns := range in.Nameservers {
			res.Resolvers = append(res.Resolvers, in.entry(ns, src, DNSUseBound, rt.Iface))
		}
		for _, ns := range in.Nameservers {
			res.Resolvers = append(res.Resolvers, in.entry(ns, netip.Addr{}, DNSUseSystem, rt.Iface))
		}
	case SOCKS5:
		res.Resolvers = append(res.Resolvers, DNSResolver{Use: DNSUseProxy, State: DNSOK, Reason: DNSProxyResolves})
		if rt.Proxy != nil {
			if _, err := netip.ParseAddr(rt.Proxy.Hostname()); err != nil && rt.Proxy.Hostname() != "" {
				res.Resolvers = append(res.Resolvers, DNSResolver{Use: DNSUseProxyName, State: DNSUnknown, Reason: DNSSystemResolver})
			}
		}
	default:
		res.State = DNSNotApplicable
		return res
	}
	res.State = overall(res.Resolvers)
	return res
}

// PathDownDNS is the result while the torrent path is down: nothing to look at.
func PathDownDNS(mode Mode) DNSLeakResult {
	res := DNSLeakResult{State: DNSUnknown, Reason: DNSPathDown, Params: map[string]string{}, Mode: mode}
	if mode != "" {
		res.Params["mode"] = string(mode)
	}
	return res
}

func overall(rs []DNSResolver) string {
	state := DNSOK
	for _, r := range rs {
		switch r.State {
		case DNSLeak:
			return DNSLeak
		case DNSUnknown:
			state = DNSUnknown
		}
	}
	return state
}

func firstIP(rt Route) net.IP {
	if rt.IPv4 != nil {
		return rt.IPv4
	}
	return rt.IPv6
}

func (in DNSInputs) withDefaults() DNSInputs {
	if in.Nameservers == nil {
		in.Nameservers = SystemNameservers()
	}
	if in.Lookup == nil {
		in.Lookup = SystemRouteLookup
	}
	if in.IfaceName == nil {
		in.IfaceName = func(i int) string {
			if ifc, err := net.InterfaceByIndex(i); err == nil {
				return ifc.Name
			}
			return ""
		}
	}
	return in
}

// entry judges one resolver for one kind of lookup; src is the address the lookup is sent from (invalid
// when the system picks it).
func (in DNSInputs) entry(ns, src netip.Addr, use, iface string) DNSResolver {
	e := DNSResolver{Address: ns.String(), Use: use}
	set := func(state, reason string) DNSResolver {
		e.State, e.Reason = state, reason
		return e
	}
	if ns.IsLoopback() || ns.IsUnspecified() {
		// A stub on this machine (systemd-resolved, dnsmasq, a forwarder): where it asks is its own
		// business and not visible here.
		return set(DNSUnknown, DNSLoopbackStub)
	}
	if src.IsValid() && src.Is4() != ns.Is4() {
		return set(DNSUnknown, DNSFamilyMismatch)
	}
	idx, err := in.Lookup(src, ns)
	switch {
	case errors.Is(err, ErrNoRoute):
		return set(DNSUnknown, DNSNoRoute)
	case errors.Is(err, ErrRouteUnsupported):
		return set(DNSUnknown, DNSUnsupported)
	case err != nil:
		return set(DNSUnknown, DNSLookupFailed)
	}
	name := in.IfaceName(idx)
	if name == "" {
		return set(DNSUnknown, DNSLookupFailed)
	}
	if name == iface {
		return set(DNSOK, DNSOnInterface)
	}
	e.Params = map[string]string{"via": name}
	return set(DNSLeak, DNSOtherInterface)
}

// resolvConf is the file the resolvers of the machine are read from.
const resolvConf = "/etc/resolv.conf"

// SystemNameservers returns the resolvers of this machine as the Go resolver reads them from
// /etc/resolv.conf; with none, the loopback addresses it falls back to.
func SystemNameservers() []netip.Addr {
	f, err := os.Open(resolvConf)
	if err != nil {
		return defaultNameservers()
	}
	defer func() { _ = f.Close() }()
	return ParseNameservers(f)
}

func defaultNameservers() []netip.Addr {
	return []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("::1")}
}

// ParseNameservers reads the nameserver lines of a resolv.conf: at most maxDNSResolvers, without
// repeats and without a zone.
func ParseNameservers(r interface{ Read([]byte) (int, error) }) []netip.Addr {
	var out []netip.Addr
	seen := map[netip.Addr]bool{}
	sc := bufio.NewScanner(r)
	for sc.Scan() && len(out) < maxDNSResolvers {
		f := strings.Fields(sc.Text())
		if len(f) < 2 || f[0] != "nameserver" {
			continue
		}
		a, err := netip.ParseAddr(f[1])
		if err != nil {
			continue
		}
		a = a.WithZone("").Unmap()
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	if len(out) == 0 {
		return defaultNameservers()
	}
	return out
}
