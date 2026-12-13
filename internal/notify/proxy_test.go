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
