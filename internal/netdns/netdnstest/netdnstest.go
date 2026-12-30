// Package netdnstest is a fake DNS server for tests: it answers A queries from a table over UDP.
package netdnstest

import (
	"net"
	"net/netip"
	"sync/atomic"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// Server is a running fake DNS server.
type Server struct {
	// Addr is host:port of the server.
	Addr    string
	queries atomic.Int64
}

// Queries is how many questions the server received.
func (s *Server) Queries() int { return int(s.queries.Load()) }

// Serve answers A queries for the names in hosts (without the trailing dot) with their address, AAAA
// queries with an empty answer, and any other name with NXDOMAIN. It stops with the test.
func Serve(t *testing.T, hosts map[string]string) *Server {
	t.Helper()
	return ServeDual(t, hosts, nil)
}

// ServeDual is Serve that also answers AAAA queries from aaaa (name without the trailing dot to an
// IPv6 address); a name missing there gets an empty AAAA answer.
func ServeDual(t *testing.T, hosts, aaaa map[string]string) *Server {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{Addr: pc.LocalAddr().String()}
	t.Cleanup(func() { _ = pc.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var m dnsmessage.Message
			if m.Unpack(buf[:n]) != nil || len(m.Questions) == 0 {
				continue
			}
			s.queries.Add(1)
			q := m.Questions[0]
			resp := dnsmessage.Message{Header: dnsmessage.Header{ID: m.ID, Response: true, Authoritative: true, RecursionAvailable: true}, Questions: m.Questions}
			name := q.Name.String()
			ip, ok := hosts[name[:len(name)-1]]
			switch {
			case !ok:
				resp.RCode = dnsmessage.RCodeNameError
			case q.Type == dnsmessage.TypeAAAA:
				if v6, ok := aaaa[name[:len(name)-1]]; ok {
					a := netip.MustParseAddr(v6).As16()
					resp.Answers = []dnsmessage.Resource{{Header: dnsmessage.ResourceHeader{Name: q.Name, Type: dnsmessage.TypeAAAA, Class: dnsmessage.ClassINET, TTL: 1}, Body: &dnsmessage.AAAAResource{AAAA: a}}}
				}
			case q.Type == dnsmessage.TypeA:
				a := netip.MustParseAddr(ip).As4()
				resp.Answers = []dnsmessage.Resource{{Header: dnsmessage.ResourceHeader{Name: q.Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 1}, Body: &dnsmessage.AResource{A: a}}}
			}
			if out, err := resp.Pack(); err == nil {
				_, _ = pc.WriteTo(out, from)
			}
		}
	}()
	return s
}

// Dead returns the address of a UDP port nothing answers on (a closed local socket).
func Dead(t *testing.T) string {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := pc.LocalAddr().String()
	_ = pc.Close()
	return a
}
