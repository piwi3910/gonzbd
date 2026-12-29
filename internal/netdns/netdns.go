// Package netdns holds the DNS servers an admin chose for Gonzo's own outbound connections
// (GONZBD-343): news servers, indexers, debrid services, web downloads, webhooks and the update
// check look names up there instead of at the system resolver. With none set nothing changes.
//
// The servers are tried in order; one that cannot be reached falls through to the next, and the
// outcome per server is kept as a code (Status). A name that does not exist is an answer, not a
// failure, and ends the lookup. A change applies to the next lookup: dialers ask the Set every time.
//
// The same dial and lookup path carries the IPv6 mode (GONZBD-344): "enabled" (default),
// "prefer_ipv4" (addresses are tried IPv4 first, IPv6 after) and "disabled" (no tcp6, udp6 or IPv6
// address is used). It applies to the next connection and never to listeners.
//
// The torrent client is deliberately not a user of this package: bound to an interface or a SOCKS5
// proxy it resolves through that route only (internal/torrentdl boundResolver), and a lookup sent to
// these servers would leave the chosen path.
//
// Nothing here writes to disk: the list lives in the settings table, and the Go resolver only reads
// the files it always reads.
package netdns

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// MaxServers is the most servers a list may hold.
const MaxServers = 4

// Codes of a server's last outcome (Status.Code); empty means it answered.
const (
	CodeTimeout     = "dns_timeout"     // no answer in time
	CodeUnreachable = "dns_unreachable" // the server could not be reached or refused
	CodeServFail    = "dns_servfail"    // it answered with a failure
)

const (
	lookupTimeout = 4 * time.Second
	dialTimeout   = 3 * time.Second
)

// Status is the last outcome of one configured server.
type Status struct {
	Server string    `json:"server"`
	Code   string    `json:"code,omitempty"` // empty: the last lookup was answered
	At     time.Time `json:"at"`
}

// IPv6Mode says how outbound connections treat IPv6 (GONZBD-344).
type IPv6Mode string

// The IPv6 modes; the empty string means IPv6Enabled.
const (
	IPv6Enabled    IPv6Mode = "enabled"     // the system's behaviour
	IPv6PreferIPv4 IPv6Mode = "prefer_ipv4" // IPv4 addresses first, IPv6 after
	IPv6Disabled   IPv6Mode = "disabled"    // no tcp6, udp6 or IPv6 address
)

// ErrIPv6Disabled is the error of a connection refused because the IPv6 mode is "disabled".
var ErrIPv6Disabled = errors.New("IPv6 is turned off in the network settings")

// ParseIPv6Mode validates a mode typed by an admin; empty means IPv6Enabled.
func ParseIPv6Mode(s string) (IPv6Mode, error) {
	switch m := IPv6Mode(strings.TrimSpace(s)); m {
	case "", IPv6Enabled:
		return IPv6Enabled, nil
	case IPv6PreferIPv4, IPv6Disabled:
		return m, nil
	}
	return "", fmt.Errorf("%q is not one of enabled, prefer_ipv4, disabled", s)
}

// Set is a list of DNS servers that can be replaced while lookups run.
type Set struct {
	mu      sync.RWMutex
	servers []string // host:port, in order
	ipv6    IPv6Mode
	status  map[string]Status
	// OnFailure, when set, is called when a server starts failing (not on every failed lookup).
	OnFailure func(server, code string)
}

// Default is the set the application's outbound connections use.
var Default = &Set{}

// Normalize validates a list typed by an admin: IP addresses with an optional port (port 53 when
// missing), at most MaxServers, duplicates dropped. A server is returned as the bare address when
// it uses port 53, else as host:port ("[v6]:port" for IPv6).
func Normalize(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, raw := range in {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		hp, err := parse(s)
		if err != nil {
			return nil, err
		}
		host, port, _ := net.SplitHostPort(hp)
		v := hp
		if port == "53" {
			v = host
		}
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	if len(out) > MaxServers {
		return nil, fmt.Errorf("at most %d DNS servers", MaxServers)
	}
	return out, nil
}

// parse turns "ip", "ip:port", "[ip]:port" into host:port.
func parse(s string) (string, error) {
	bad := fmt.Errorf("%q is not an IP address with an optional port", s)
	if ip, err := netip.ParseAddr(s); err == nil {
		if ip.Zone() != "" {
			return "", bad
		}
		return net.JoinHostPort(ip.Unmap().String(), "53"), nil
	}
	host, port, err := net.SplitHostPort(s)
	if err != nil {
		return "", bad
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || ip.Zone() != "" {
		return "", bad
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("%q has an invalid port", s)
	}
	return net.JoinHostPort(ip.Unmap().String(), strconv.Itoa(n)), nil
}

// Set replaces the list (already normalized, or empty for the system resolver). It applies to the
// next lookup.
func (s *Set) Set(servers []string) error {
	norm, err := Normalize(servers)
	if err != nil {
		return err
	}
	list := make([]string, 0, len(norm))
	for _, v := range norm {
		hp, _ := parse(v)
		list = append(list, hp)
	}
	s.mu.Lock()
	s.servers = list
	st := map[string]Status{}
	for _, hp := range list {
		if old, ok := s.status[hp]; ok {
			st[hp] = old
		}
	}
	s.status = st
	s.mu.Unlock()
	return nil
}

// SetIPv6 changes the IPv6 mode (empty means enabled); it applies to the next connection.
func (s *Set) SetIPv6(m IPv6Mode) {
	if m == "" {
		m = IPv6Enabled
	}
	s.mu.Lock()
	s.ipv6 = m
	s.mu.Unlock()
}

// IPv6 returns the IPv6 mode in force.
func (s *Set) IPv6() IPv6Mode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ipv6 == "" {
		return IPv6Enabled
	}
	return s.ipv6
}

// Servers returns the list in force as host:port; empty means the system resolver.
func (s *Set) Servers() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]string(nil), s.servers...)
}

// Status returns the last outcome per configured server, in list order. A server not used yet has
// a zero At.
func (s *Set) Status() []Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Status, 0, len(s.servers))
	for _, hp := range s.servers {
		st, ok := s.status[hp]
		if !ok {
			st = Status{Server: hp}
		}
		out = append(out, st)
	}
	return out
}

func (s *Set) record(server, code string) {
	s.mu.Lock()
	prev := s.status[server]
	if s.status == nil {
		s.status = map[string]Status{}
	}
	s.status[server] = Status{Server: server, Code: code, At: time.Now().UTC()}
	cb := s.OnFailure
	s.mu.Unlock()
	if code != "" && prev.Code == "" && cb != nil {
		cb(server, code)
	}
}

// classify maps a lookup error to the code of the server's outcome.
func classify(err error) string {
	var de *net.DNSError
	if errors.As(err, &de) {
		switch {
		case de.IsTimeout:
			return CodeTimeout
		case strings.Contains(de.Err, "server misbehaving"):
			return CodeServFail
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeTimeout
	}
	return CodeUnreachable
}

func resolverFor(server string) *net.Resolver {
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, network, server)
	}}
}

// LookupNetIP resolves host; network is "ip", "ip4" or "ip6". Without servers it is the system
// resolver's answer. With servers, the first that answers decides; when none does the error is a
// *net.DNSError (temporary) and Status says why per server.
func (s *Set) LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error) {
	mode := s.IPv6()
	if mode == IPv6Enabled {
		return s.lookup(ctx, network, host)
	}
	if mode == IPv6Disabled {
		switch network {
		case "ip6":
			return nil, &net.DNSError{Err: ErrIPv6Disabled.Error(), Name: host, IsNotFound: true}
		case "ip":
			network = "ip4"
		}
	}
	ips, err := s.lookup(ctx, network, host)
	if err != nil {
		return nil, err
	}
	return orderByMode(mode, ips, host)
}

// orderByMode applies the IPv6 mode to an answer: disabled drops IPv6 addresses (and says "no such
// host" when none is left), prefer_ipv4 puts IPv4 first with each family keeping its order.
func orderByMode(mode IPv6Mode, ips []netip.Addr, host string) ([]netip.Addr, error) {
	out := make([]netip.Addr, 0, len(ips))
	var v6 []netip.Addr
	for _, ip := range ips {
		switch {
		case ip.Is4() || ip.Is4In6():
			out = append(out, ip)
		case mode == IPv6Disabled:
		default:
			v6 = append(v6, ip)
		}
	}
	if mode == IPv6Disabled && len(out) == 0 {
		return nil, &net.DNSError{Err: "no IPv4 address (IPv6 is turned off)", Name: host, IsNotFound: true}
	}
	return append(out, v6...), nil
}

func (s *Set) lookup(ctx context.Context, network, host string) ([]netip.Addr, error) {
	servers := s.Servers()
	if len(servers) == 0 {
		return net.DefaultResolver.LookupNetIP(ctx, network, host)
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{ip}, nil
	}
	timedOut := false
	for _, srv := range servers {
		lctx, cancel := context.WithTimeout(ctx, lookupTimeout)
		ips, err := resolverFor(srv).LookupNetIP(lctx, network, host)
		cancel()
		if err == nil {
			s.record(srv, "")
			return ips, nil
		}
		var de *net.DNSError
		if errors.As(err, &de) && de.IsNotFound {
			s.record(srv, "") // the server answered: the name does not exist (or has no such family)
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err() // the caller gave up; that says nothing about the server
		}
		code := classify(err)
		s.record(srv, code)
		timedOut = timedOut || code == CodeTimeout
	}
	return nil, &net.DNSError{Err: "all configured DNS servers failed", Name: host, IsTemporary: true, IsTimeout: timedOut}
}

// dialFunc is the shape of net.Dialer.DialContext.
type dialFunc = func(ctx context.Context, network, addr string) (net.Conn, error)

// DialContext returns a dial function that applies the IPv6 mode, looks names up in the set and
// connects with d. Without servers and in the default mode it is d.DialContext itself. Literal
// addresses, "localhost" and unix sockets never touch DNS.
func (s *Set) DialContext(d *net.Dialer) dialFunc {
	return s.Wrap(d.DialContext)
}

// Wrap is DialContext over any base dial function (the tests record what it is asked to dial).
func (s *Set) Wrap(base dialFunc) dialFunc {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if strings.HasPrefix(network, "unix") {
			return base(ctx, network, addr)
		}
		mode := s.IPv6()
		if mode == IPv6Disabled {
			n, err := noIPv6Network(network)
			if err != nil {
				return nil, &net.OpError{Op: "dial", Net: network, Err: err}
			}
			network = n
		}
		servers := s.Servers()
		if len(servers) == 0 && mode != IPv6PreferIPv4 {
			if mode == IPv6Disabled {
				if host, _, err := net.SplitHostPort(addr); err == nil {
					if ip, err := netip.ParseAddr(host); err == nil && ip.Is6() && !ip.Is4In6() {
						return nil, &net.OpError{Op: "dial", Net: network, Err: ErrIPv6Disabled}
					}
				}
			}
			return base(ctx, network, addr)
		}
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return base(ctx, network, addr)
		}
		if ip, err := netip.ParseAddr(host); err == nil {
			if mode == IPv6Disabled && ip.Is6() && !ip.Is4In6() {
				return nil, &net.OpError{Op: "dial", Net: network, Err: ErrIPv6Disabled}
			}
			return base(ctx, network, addr)
		}
		if strings.EqualFold(host, "localhost") {
			return base(ctx, network, addr)
		}
		fam := "ip"
		switch {
		case strings.HasSuffix(network, "4"):
			fam = "ip4"
		case strings.HasSuffix(network, "6"):
			fam = "ip6"
		}
		ips, err := s.LookupNetIP(ctx, fam, host)
		if err != nil {
			return nil, &net.OpError{Op: "dial", Net: network, Err: err}
		}
		var last error
		for _, ip := range ips {
			c, err := base(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return c, nil
			}
			last = err
			if ctx.Err() != nil {
				break
			}
		}
		if last == nil {
			last = &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
		}
		return nil, last
	}
}

// Control is a net.Dialer Control hook for libraries that dial on their own: it refuses an IPv6
// socket while the IPv6 mode of Default is "disabled".
func Control(network, address string, _ syscall.RawConn) error {
	if Default.IPv6() == IPv6Disabled && strings.HasSuffix(network, "6") {
		return ErrIPv6Disabled
	}
	return nil
}

// noIPv6Network maps a network to its IPv4-only form, and refuses an IPv6-only one.
func noIPv6Network(network string) (string, error) {
	switch network {
	case "tcp", "udp", "ip":
		return network + "4", nil
	case "tcp6", "udp6", "ip6":
		return "", ErrIPv6Disabled
	}
	return network, nil
}

// Dial is Default.DialContext.
func Dial(d *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return Default.DialContext(d)
}

// LookupNetIP is Default.LookupNetIP.
func LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error) {
	return Default.LookupNetIP(ctx, network, host)
}
