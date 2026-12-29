package torrentdl

import (
	"context"
	"errors"
	"go/build"
	"net"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/netdns/netdnstest"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// TestTorrentBoundResolverUnchangedByDNSSetting covers GONZBD-343 and the torrent network rules: a
// torrent client bound to an interface resolves from the interface's address and never at the DNS
// servers set for Gonzo's other connections.
// Fails if: a lookup of the bound resolver or the bound tracker dialer reaches the configured
// servers, the resolver stops binding to the interface address, or the torrent packages import netdns.
func TestTorrentBoundResolverUnchangedByDNSSetting(t *testing.T) {
	fake := netdnstest.Serve(t, map[string]string{"tracker.dnstest.example": "127.0.0.1"})
	_ = netdns.Default.Set([]string{fake.Addr})
	t.Cleanup(func() { _ = netdns.Default.Set(nil) })

	rt := torrentnet.Route{Mode: torrentnet.Interface, IPv4: net.IPv4(127, 0, 0, 1)}
	// The bound resolver dials whatever resolver address it is given, from the interface address.
	target := netdnstest.Serve(t, nil)
	conn, err := boundResolver(rt).Dial(context.Background(), "udp", target.Addr)
	if err != nil {
		t.Fatal(err)
	}
	if la := conn.LocalAddr().(*net.UDPAddr); !la.IP.Equal(rt.IPv4) {
		t.Errorf("bound resolver socket is on %v, want %v", la.IP, rt.IPv4)
	}
	if ra := conn.RemoteAddr().String(); ra != target.Addr {
		t.Errorf("bound resolver dialed %s, want the system's %s", ra, target.Addr)
	}
	_ = conn.Close()

	// A name looked up by the bound tracker dialer never reaches the configured servers.
	d := &Downloader{}
	_, _ = d.dialer(&rt)(context.Background(), "tcp", "tracker.dnstest.example:80")
	if n := fake.Queries(); n != 0 {
		t.Errorf("the configured DNS server got %d queries from the torrent client", n)
	}

	for _, dir := range []string{".", "../torrentnet"} {
		p, err := build.ImportDir(dir, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range p.Imports {
			if imp == "github.com/piwi3910/gonzo/internal/netdns" {
				t.Errorf("%s imports netdns: the torrent client must resolve through its own route", dir)
			}
		}
	}
}

// TestIPv6SettingAppliesAtOnceNotToTorrents covers GONZBD-344: the IPv6 mode of outbound
// connections changes the next dial of a connection Gonzo opens itself, with no restart, and leaves
// the torrent client's dialer alone (it follows /settings/torrent-network).
// Fails if: a mode change needs a restart to refuse an IPv6 dial, a torrent tracker dial is refused
// or rewritten by the mode, or a torrent package imports netdns.
func TestIPv6SettingAppliesAtOnceNotToTorrents(t *testing.T) {
	ln, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skip("no IPv6 loopback on this host")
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
	addr := ln.Addr().String()
	ctx := context.Background()
	t.Cleanup(func() { netdns.Default.SetIPv6(netdns.IPv6Enabled) })

	outbound := netdns.Default.Wrap((&net.Dialer{Timeout: 2 * time.Second}).DialContext)
	netdns.Default.SetIPv6(netdns.IPv6Enabled)
	if c, err := outbound(ctx, "tcp", addr); err != nil {
		t.Fatalf("enabled: %v", err)
	} else {
		_ = c.Close()
	}
	netdns.Default.SetIPv6(netdns.IPv6Disabled) // the same dial function, no rebuild
	if _, err := outbound(ctx, "tcp", addr); !errors.Is(err, netdns.ErrIPv6Disabled) {
		t.Fatalf("disabled: err = %v, want the refusal at once", err)
	}

	// The torrent client's tracker dialer still reaches an IPv6 address while the mode is disabled.
	d := &Downloader{}
	c, err := d.dialer(nil)(ctx, "tcp", addr)
	if err != nil {
		t.Fatalf("the torrent dialer was refused under ipv6=disabled: %v", err)
	}
	_ = c.Close()
	netdns.Default.SetIPv6(netdns.IPv6PreferIPv4)

	for _, dir := range []string{".", "../torrentnet"} {
		p, err := build.ImportDir(dir, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range p.Imports {
			if imp == "github.com/piwi3910/gonzo/internal/netdns" {
				t.Errorf("%s imports netdns", dir)
			}
		}
	}
}
