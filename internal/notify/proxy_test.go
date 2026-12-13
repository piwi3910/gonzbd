package notify

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/outbound"
)

// TestOutboundProxy covers GONZBD-154 for webhooks.
// Fails if: a webhook call ignores the configured outbound proxy, or goes
// through it after it was removed.
func TestOutboundProxy(t *testing.T) {
	var proxied, direct atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "hook.invalid" {
			proxied.Add(1)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		direct.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()

	var p outbound.Proxy
	if err := p.Set(proxy.URL); err != nil {
		t.Fatal(err)
	}
	s := NewSenderVia(p.Func(nil))
	call := func(url string) WebhookResult {
		return s.SendWebhook(t.Context(), Webhook{URL: url, Method: "POST", Enabled: true}, nil,
			Message{Type: EventJobFailed, Title: "x"}, nil, "id")
	}
	if r := call("http://hook.invalid/x"); !r.OK() || proxied.Load() != 1 {
		t.Fatalf("through the proxy: ok=%v err=%q proxied=%d, want one proxied call", r.OK(), r.Err, proxied.Load())
	}
	if err := p.Set(""); err != nil {
		t.Fatal(err)
	}
	if r := call(target.URL + "/x"); !r.OK() || direct.Load() != 1 || proxied.Load() != 1 {
		t.Fatalf("after removal: ok=%v err=%q direct=%d proxied=%d, want one direct call", r.OK(), r.Err, direct.Load(), proxied.Load())
	}
}

// proxyKinds sends one message on a channel of kind through a Sender via the
// outbound proxy, then again after the proxy was removed.
func proxyKinds(t *testing.T, kind string, cfg func(url string) Config) {
	t.Helper()
	var proxied, direct atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "hook.invalid" {
			proxied.Add(1)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		direct.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	var p outbound.Proxy
	if err := p.Set(proxy.URL); err != nil {
		t.Fatal(err)
	}
	s := NewSenderVia(p.Func(nil))
	send := func(url string) error {
		return s.Send(t.Context(), Channel{Kind: kind, Config: cfg(url)}, Message{Type: EventJobFailed, Level: "error", Title: "x"})
	}
	if err := send("http://hook.invalid/x"); err != nil || proxied.Load() != 1 {
		t.Fatalf("through the proxy: err=%v proxied=%d, want one proxied call", err, proxied.Load())
	}
	if err := p.Set(""); err != nil {
		t.Fatal(err)
	}
	if err := send(target.URL + "/x"); err != nil || direct.Load() != 1 || proxied.Load() != 1 {
		t.Fatalf("after removal: err=%v direct=%d proxied=%d, want one direct call", err, direct.Load(), proxied.Load())
	}
}

// TestNtfyUsesProxy covers GONZBD-162.
// Fails if an ntfy request ignores the outbound proxy, or keeps using it
// after it was removed in Settings.
func TestNtfyUsesProxy(t *testing.T) {
	proxyKinds(t, KindNtfy, func(u string) Config { return Config{URL: u, Topic: "t"} })
}

// TestAppriseUsesProxy covers GONZBD-162.
// Fails if an Apprise request ignores the outbound proxy, or keeps using it
// after it was removed in Settings.
func TestAppriseUsesProxy(t *testing.T) {
	proxyKinds(t, KindApprise, func(u string) Config { return Config{URL: u} })
}
