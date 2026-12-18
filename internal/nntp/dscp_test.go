//go:build linux || darwin || freebsd

package nntp

import (
	"context"
	"net"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/piwi3910/gonzbd/internal/dscp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// tosOf reads IP_TOS back from the socket of c.
func tosOf(t *testing.T, c *Conn) int {
	t.Helper()
	tc, ok := c.nc.(*net.TCPConn)
	if !ok {
		t.Fatalf("connection is %T, want a TCP connection", c.nc)
	}
	rc, err := tc.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var v int
	var gerr error
	if err := rc.Control(func(fd uintptr) { v, gerr = unix.GetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_TOS) }); err != nil || gerr != nil {
		t.Fatalf("read IP_TOS: %v %v", err, gerr)
	}
	return v
}

// capture wraps a Control hook and records every address it was asked to
// mark.
type capture struct {
	mu    sync.Mutex
	addrs []string
	next  func(network, address string, c syscall.RawConn) error
}

func (p *capture) control(network, address string, c syscall.RawConn) error {
	p.mu.Lock()
	p.addrs = append(p.addrs, address)
	p.mu.Unlock()
	return p.next(network, address, c)
}

func (p *capture) seen() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.addrs...)
}

func enabled(vals map[dscp.Class]int) dscp.Config {
	c := dscp.Config{Enabled: true, Value: map[dscp.Class]int{}}
	for _, k := range dscp.Classes {
		c.Value[k] = dscp.Unset
	}
	for k, v := range vals {
		c.Value[k] = v
	}
	return c
}

// TestDSCPMarkedOnDial fails if an NNTP connection is not marked with the
// Usenet class value on the socket gonzbd opens (read back with getsockopt),
// if a connection through a SOCKS5 proxy is marked anywhere but on the hop to
// the proxy, if the connections of every endpoint are not marked, or if a
// change of the setting does not apply to the next connection.
func TestDSCPMarkedOnDial(t *testing.T) {
	id, rel := oneArticle()
	_ = id
	ctx := context.Background()
	m := dscp.New(nil)
	m.Set(enabled(map[dscp.Class]int{dscp.Usenet: 8}))

	t.Run("direct", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		cfg := serverCfg(t, s, "127.0.0.1")
		cfg.Control = m.Control(dscp.Usenet)
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if got := tosOf(t, c); got != 8<<2 {
			t.Fatalf("IP_TOS = %#x, want %#x (CS1)", got, 8<<2)
		}
	})

	t.Run("a change applies to the next connection", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		cfg := serverCfg(t, s, "127.0.0.1")
		cfg.Control = m.Control(dscp.Usenet)
		m.Set(enabled(map[dscp.Class]int{dscp.Usenet: 46}))
		defer m.Set(enabled(map[dscp.Class]int{dscp.Usenet: 8}))
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if got := tosOf(t, c); got != 46<<2 {
			t.Fatalf("IP_TOS = %#x, want %#x (EF)", got, 46<<2)
		}
	})

	t.Run("through a proxy only the hop to the proxy", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		px := newSocksServer(t, "", "")
		cap := &capture{next: m.Control(dscp.Usenet)}
		cfg := serverCfg(t, s, "127.0.0.1")
		cfg.Proxy, cfg.Control = "socks5://"+px.addr(), cap.control
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if got := cap.seen(); len(got) != 1 || got[0] != px.addr() {
			t.Fatalf("marked sockets to %v, want only the proxy %s", got, px.addr())
		}
		if got := tosOf(t, c); got != 8<<2 {
			t.Fatalf("IP_TOS = %#x, want %#x on the socket to the proxy", got, 8<<2)
		}
	})

	t.Run("every endpoint", func(t *testing.T) {
		a, b, ids := twoServers(t, nntptest.Options{Latency: 2 * time.Millisecond})
		cap := &capture{next: m.Control(dscp.Usenet)}
		base := baseCfg()
		base.Control = cap.control
		set := NewEndpointSet(EndpointOptions{
			Base: base, MaxConns: 8, PipelineDepth: 1, Mode: ModeBalance,
			Endpoints: []Endpoint{serverEndpoint(a, "a", "US"), serverEndpoint(b, "b", "EU")},
		})
		defer func() { _ = set.Close() }()
		var wg sync.WaitGroup
		for i := range 80 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _ = set.Body(ctx, ids[i%len(ids)], nil)
			}()
		}
		wg.Wait()
		seen := map[string]bool{}
		for _, addr := range cap.seen() {
			seen[addr] = true
		}
		if !seen[a.Addr()] || !seen[b.Addr()] {
			t.Fatalf("marked sockets to %v, want both %s and %s", cap.seen(), a.Addr(), b.Addr())
		}
	})

	t.Run("the default hook covers a connection with no hook of its own", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		SetDefaultControl(m.Control(dscp.Usenet))
		defer SetDefaultControl(nil)
		c, err := Dial(ctx, serverCfg(t, s, "127.0.0.1"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if got := tosOf(t, c); got != 8<<2 {
			t.Fatalf("IP_TOS = %#x, want %#x", got, 8<<2)
		}
	})
}
