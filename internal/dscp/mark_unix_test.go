//go:build linux || darwin || freebsd

package dscp

import (
	"net"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

func readOpt(t *testing.T, c net.Conn, level, opt int) int {
	t.Helper()
	rc, err := c.(*net.TCPConn).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var v int
	var gerr error
	if err := rc.Control(func(fd uintptr) { v, gerr = unix.GetsockoptInt(int(fd), level, opt) }); err != nil || gerr != nil {
		t.Fatalf("getsockopt: %v %v", err, gerr)
	}
	return v
}

func listen(t *testing.T, network, addr string) net.Listener {
	t.Helper()
	ln, err := net.Listen(network, addr)
	if err != nil {
		t.Skipf("cannot listen on %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	return ln
}

// TestDSCPMarkedOnDial fails if a dialed IPv4 socket does not carry the DSCP
// value in the upper six bits of IP_TOS when it is read back, if the ECN bits
// are not left as they were, or if a changed setting does not apply to the
// next dial.
func TestDSCPMarkedOnDial(t *testing.T) {
	ln := listen(t, "tcp4", "127.0.0.1:0")
	m := New(nil)
	on(m, map[Class]int{Usenet: 8, API: 46})

	dial := func(k Class, ecn int) net.Conn {
		d := &net.Dialer{Control: func(network, address string, rc syscall.RawConn) error {
			if ecn != 0 {
				_ = rc.Control(func(fd uintptr) { _ = unix.SetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_TOS, ecn) })
			}
			return m.Control(k)(network, address, rc)
		}}
		c, err := d.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		return c
	}

	if got := readOpt(t, dial(Usenet, 0), unix.IPPROTO_IP, unix.IP_TOS); got != 8<<2 {
		t.Fatalf("CS1: IP_TOS = %#x, want %#x", got, 8<<2)
	}
	if got := readOpt(t, dial(API, 0), unix.IPPROTO_IP, unix.IP_TOS); got != 46<<2 {
		t.Fatalf("EF: IP_TOS = %#x, want %#x", got, 46<<2)
	}
	if got := readOpt(t, dial(Usenet, 0x2), unix.IPPROTO_IP, unix.IP_TOS); got != 8<<2|0x2 {
		t.Fatalf("with an ECN bit set: IP_TOS = %#x, want %#x (ECN bits untouched)", got, 8<<2|0x2)
	}
	on(m, map[Class]int{Usenet: 34})
	if got := readOpt(t, dial(Usenet, 0), unix.IPPROTO_IP, unix.IP_TOS); got != 34<<2 {
		t.Fatalf("after a change: IP_TOS = %#x, want %#x (AF41)", got, 34<<2)
	}
	for _, s := range m.Statuses() {
		if s.Class == Usenet && (s.Effect != EffectOK || s.Marked != 1) {
			t.Fatalf("usenet status = %+v, want ok after 1 marked socket since the change", s)
		}
	}
}

// TestDSCPIPv6 fails if a dialed IPv6 socket does not carry the DSCP value in
// IPV6_TCLASS.
func TestDSCPIPv6(t *testing.T) {
	ln := listen(t, "tcp6", "[::1]:0")
	m := New(nil)
	on(m, map[Class]int{Usenet: 8})
	d := &net.Dialer{Control: m.Control(Usenet)}
	c, err := d.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Skipf("no IPv6 loopback: %v", err)
	}
	defer func() { _ = c.Close() }()
	if got := readOpt(t, c, unix.IPPROTO_IPV6, unix.IPV6_TCLASS); got != 8<<2 {
		t.Fatalf("IPV6_TCLASS = %#x, want %#x (CS1)", got, 8<<2)
	}
}

// TestDSCPAcceptedConn fails if a connection gonzbd accepts is not marked with
// the web class value, or is marked while the class has none.
func TestDSCPAcceptedConn(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer func() { _ = ln.Close() }()
	m := New(nil)
	on(m, map[Class]int{Web: 18})
	accept := func() net.Conn {
		go func() {
			if c, err := net.Dial("tcp4", ln.Addr().String()); err == nil {
				defer func() { _ = c.Close() }()
				buf := make([]byte, 1)
				_, _ = c.Read(buf)
			}
		}()
		c, err := ln.Accept()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	c := accept()
	m.Mark(Web, c)
	if got := readOpt(t, c, unix.IPPROTO_IP, unix.IP_TOS); got != 18<<2 {
		t.Fatalf("IP_TOS = %#x, want %#x (AF21)", got, 18<<2)
	}
	c = accept()
	m.Mark(Download, c) // no value for this class
	if got := readOpt(t, c, unix.IPPROTO_IP, unix.IP_TOS); got != 0 {
		t.Fatalf("an unmarked class set IP_TOS = %#x", got)
	}
}
