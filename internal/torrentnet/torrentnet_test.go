package torrentnet

import (
	"context"
	"errors"
	"net"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func ifaces(list ...Iface) func() ([]Iface, error) {
	return func() ([]Iface, error) { return list, nil }
}

func ips(s ...string) []net.IP {
	var out []net.IP
	for _, a := range s {
		out = append(out, net.ParseIP(a))
	}
	return out
}

// TestPathInterface: an interface is usable while it is up and has a routable address; every other
// state is "down" with a reason, and the family of the address decides what is bound.
func TestPathInterface(t *testing.T) {
	cases := []struct {
		name  string
		cfg   Config
		list  []Iface
		down  string // part of the reason, "" when up
		v4    string
		v6    string
		label string
	}{
		{"up", Config{Mode: Interface, Interface: "wg0"}, []Iface{{Name: "wg0", Up: true, Addrs: ips("10.2.0.2", "fe80::1")}}, "", "10.2.0.2", "", "interface wg0 (10.2.0.2)"},
		{"both families", Config{Mode: Interface, Interface: "wg0"}, []Iface{{Name: "wg0", Up: true, Addrs: ips("10.2.0.2", "2001:db8::2")}}, "", "10.2.0.2", "2001:db8::2", ""},
		{"down", Config{Mode: Interface, Interface: "wg0"}, []Iface{{Name: "wg0", Up: false, Addrs: ips("10.2.0.2")}}, "wg0 is down", "", "", ""},
		{"no address", Config{Mode: Interface, Interface: "wg0"}, []Iface{{Name: "wg0", Up: true}}, "has no address", "", "", ""},
		{"link-local only", Config{Mode: Interface, Interface: "wg0"}, []Iface{{Name: "wg0", Up: true, Addrs: ips("169.254.1.1", "fe80::1")}}, "has no address", "", "", ""},
		{"gone", Config{Mode: Interface, Interface: "wg0"}, []Iface{{Name: "eth0", Up: true, Addrs: ips("192.0.2.5")}}, "does not exist", "", "", ""},
		{"none chosen", Config{Mode: Interface}, nil, "no network interface", "", "", ""},
		{"direct", Config{Mode: Direct}, nil, "", "", "", "default route"},
		{"unset mode is direct", Config{}, nil, "", "", "", "default route"},
		{"unknown mode", Config{Mode: "carrier pigeon"}, nil, "unknown network mode", "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := &Resolver{Config: func() Config { return c.cfg }, Interfaces: ifaces(c.list...)}
			rt, err := r.Resolve(context.Background())
			if c.down != "" {
				var de *DownError
				if !errors.As(err, &de) || !contains(de.Reason, c.down) || de.Mode != c.cfg.Mode {
					t.Fatalf("got %v (%+v), want down with %q", err, de, c.down)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if rt.IPv4.String() != orNil(c.v4) || rt.IPv6.String() != orNil(c.v6) {
				t.Errorf("addresses %v %v, want %q %q", rt.IPv4, rt.IPv6, c.v4, c.v6)
			}
			if c.label != "" && rt.Label() != c.label {
				t.Errorf("label %q, want %q", rt.Label(), c.label)
			}
		})
	}
}

func orNil(s string) string {
	if s == "" {
		return "<nil>"
	}
	return s
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestPathProxy: the proxy address is validated, the probe decides up or down, a probe result is reused
// for a moment so the proxy is not asked on every look, and the reason carries no credential.
func TestPathProxy(t *testing.T) {
	var probes atomic.Int64
	var fail atomic.Bool
	r := &Resolver{
		Config: func() Config { return Config{Mode: SOCKS5, Proxy: "socks5://me:hunter2@proxy.lan:1080"} },
		Probe: func(context.Context, *url.URL) error {
			probes.Add(1)
			if fail.Load() {
				return errors.New("cannot connect")
			}
			return nil
		},
		ProbeEvery: 50 * time.Millisecond,
	}
	rt, err := r.Resolve(context.Background())
	if err != nil || rt.Mode != SOCKS5 || rt.Label() != "SOCKS5 proxy proxy.lan:1080" {
		t.Fatalf("%+v %v", rt, err)
	}
	for range 5 {
		_, _ = r.Resolve(context.Background())
	}
	if probes.Load() != 1 {
		t.Errorf("the proxy was probed %d times in a row", probes.Load())
	}
	fail.Store(true)
	time.Sleep(60 * time.Millisecond)
	_, err = r.Resolve(context.Background())
	if !IsDown(err) || contains(err.Error(), "hunter2") || contains(err.Error(), "me:") {
		t.Errorf("down error %v must say it is down without a credential", err)
	}
	for _, bad := range []string{"", "http://proxy:1", "socks5://", "proxy.lan:1080"} {
		r2 := &Resolver{Config: func() Config { return Config{Mode: SOCKS5, Proxy: bad} }, Probe: func(context.Context, *url.URL) error { return nil }}
		if _, err := r2.Resolve(context.Background()); !IsDown(err) {
			t.Errorf("proxy %q: %v", bad, err)
		}
	}
}

// TestProbeSOCKS5: the probe negotiates the method and the login with a real listener and tells a
// refused login, a non-proxy and a closed port apart without asking for a connection.
func TestProbeSOCKS5(t *testing.T) {
	serve := func(handler func(c net.Conn)) *url.URL {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				go func() { defer func() { _ = c.Close() }(); handler(c) }()
			}
		}()
		return &url.URL{Scheme: "socks5", Host: ln.Addr().String()}
	}
	read := func(c net.Conn, n int) []byte {
		b := make([]byte, n)
		_, _ = c.Read(b)
		return b
	}
	open := serve(func(c net.Conn) { read(c, 3); _, _ = c.Write([]byte{5, 0}) })
	if err := ProbeSOCKS5(context.Background(), open); err != nil {
		t.Errorf("open proxy: %v", err)
	}
	login := func(ok bool) *url.URL {
		u := serve(func(c net.Conn) {
			read(c, 4)
			_, _ = c.Write([]byte{5, 2})
			read(c, 3+2+4) // 1 + 1+2 + 1+4 with the login below
			if ok {
				_, _ = c.Write([]byte{1, 0})
			} else {
				_, _ = c.Write([]byte{1, 1})
			}
		})
		u.User = url.UserPassword("me", "pass")
		return u
	}
	if err := ProbeSOCKS5(context.Background(), login(true)); err != nil {
		t.Errorf("accepted login: %v", err)
	}
	if err := ProbeSOCKS5(context.Background(), login(false)); err == nil {
		t.Error("a refused login is up")
	}
	notProxy := serve(func(c net.Conn) { read(c, 3); _, _ = c.Write([]byte("HT")) })
	if err := ProbeSOCKS5(context.Background(), notProxy); err == nil {
		t.Error("a non-proxy is up")
	}
	closed := serve(func(net.Conn) {})
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	closed.Host = ln.Addr().String()
	_ = ln.Close()
	if err := ProbeSOCKS5(context.Background(), closed); err == nil {
		t.Error("a closed port is up")
	}
}

// TestSystemInterfaces: the real lookup lists the loopback interface up with its address.
func TestSystemInterfaces(t *testing.T) {
	ifs, err := SystemInterfaces()
	if err != nil || len(ifs) == 0 {
		t.Fatalf("%v %v", ifs, err)
	}
	var lo bool
	for _, i := range ifs {
		for _, a := range i.Addrs {
			if a.IsLoopback() && i.Up {
				lo = true
			}
		}
	}
	if !lo {
		t.Errorf("no loopback in %+v", ifs)
	}
}
