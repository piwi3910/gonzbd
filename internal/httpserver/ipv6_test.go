package httpserver

import (
	"context"
	"go/build"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/netdns"
)

// TestIPv6SettingKeepsListener covers GONZBD-344: the IPv6 mode concerns outbound connections only.
// The server's listener accepts IPv6 clients under every mode, and the package does not use netdns.
// Fails if: a listener opened while ipv6=disabled stops accepting an IPv6 client, or httpserver
// imports netdns.
func TestIPv6SettingKeepsListener(t *testing.T) {
	t.Cleanup(func() { netdns.Default.SetIPv6(netdns.IPv6Enabled) })
	netdns.Default.SetIPv6(netdns.IPv6Disabled)

	probe, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skip("no IPv6 loopback on this host")
	}
	addr := probe.Addr().String()
	_ = probe.Close()

	s := New(Options{Addr: addr, Logger: quiet()})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.ListenAndServe(ctx) }()
	t.Cleanup(func() { cancel(); t.Log(<-done) })

	var resp *http.Response
	for i := 0; i < 50; i++ {
		c := &http.Client{Timeout: time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, a string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp6", a) // a plain dialer: the test is about the listener
		}}}
		if resp, err = c.Get("http://" + addr + "/healthz/live"); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("an IPv6 client could not reach the listener under ipv6=disabled: %v", err)
	}
	_ = resp.Body.Close()

	p, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range p.Imports {
		if imp == "github.com/piwi3910/gonzo/internal/netdns" {
			t.Error("httpserver imports netdns: the listener must not follow the outbound IPv6 mode")
		}
	}
}
