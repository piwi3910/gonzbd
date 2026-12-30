package httpdl

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/netdns/netdnstest"
	"github.com/piwi3910/gonzo/internal/outbound"
)

// TestHTTPDLUsesConfiguredDNS covers GONZBD-343: web downloads look the host up at the DNS servers
// the admin set.
// Fails if: the client still resolves with the system resolver while servers are set.
func TestHTTPDLUsesConfiguredDNS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	fake := netdnstest.Serve(t, map[string]string{"files.dnstest.example": "127.0.0.1"})
	_ = netdns.Default.Set([]string{fake.Addr})
	t.Cleanup(func() { _ = netdns.Default.Set(nil) })

	c := newClient(ClientOptions{Guard: outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}})
	resp, err := c.Get("http://" + net.JoinHostPort("files.dnstest.example", port) + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if fake.Queries() == 0 {
		t.Error("the configured server was not asked")
	}
}
