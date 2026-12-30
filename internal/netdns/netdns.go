// Package netdns holds the DNS servers an admin chose for Gonzo's own outbound connections
// (GONZBD-343): news servers, indexers, debrid services, web downloads, webhooks and the update
// check look names up there instead of at the system resolver. With none set nothing changes.
//
// The servers are tried in order; one that cannot be reached falls through to the next, and the
// outcome per server is kept as a code (Status). A name that does not exist is an answer, not a
// failure, and ends the lookup. A change applies to the next lookup: dialers ask the Set every time.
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

// Set is a list of DNS servers that can be replaced while lookups run.
type Set struct {
	mu      sync.RWMutex
	servers []string // host:port, in order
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

// DialContext returns a dial function that looks names up in the set and connects with d. Without
// servers it is d.DialContext itself. Literal addresses, "localhost" and unix sockets never touch
// DNS.
func (s *Set) DialContext(d *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if len(s.Servers()) == 0 || strings.HasPrefix(network, "unix") {
			return d.DialContext(ctx, network, addr)
		}
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return d.DialContext(ctx, network, addr)
		}
		if _, err := netip.ParseAddr(host); err == nil || strings.EqualFold(host, "localhost") {
			return d.DialContext(ctx, network, addr)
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
			c, err := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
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

// Dial is Default.DialContext.
func Dial(d *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return Default.DialContext(d)
}

// LookupNetIP is Default.LookupNetIP.
func LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error) {
	return Default.LookupNetIP(ctx, network, host)
}
