package intake

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/outbound"
)

// TestOutboundProxy covers GONZBD-154 for NZB URL fetches.
// Fails if: a fetch ignores the configured proxy, a proxy on a private
// address is refused by the address policy, the policy stops applying to the
// target a proxied fetch asks for, or removing the proxy does not return to
// direct connections.
func TestOutboundProxy(t *testing.T) {
	ctx := t.Context()
	var proxied, direct atomic.Int32
	var gotHost atomic.Value
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxied.Add(1)
		gotHost.Store(r.Host)
		_, _ = w.Write(nzbXML("p.bin", 100, "p1@x"))
	}))
	defer proxy.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		direct.Add(1)
		_, _ = w.Write(nzbXML("d.bin", 100, "d1@x"))
	}))
	defer target.Close()

	var p outbound.Proxy
	if err := p.Set(proxy.URL); err != nil {
		t.Fatal(err)
	}
	e := newEnv(t, func(o *Options) { o.Proxy = p.Func(nil) }) // AllowPrivate unset: never

	t.Run("a fetch goes through the proxy", func(t *testing.T) {
		ids, err := e.svc.Submit(ctx, Submission{URL: "http://nzb.invalid/a.nzb"})
		if err != nil {
			t.Fatal(err)
		}
		waitState(t, e.jobs, ids[0], job.Queued)
		if proxied.Load() != 1 || gotHost.Load() != "nzb.invalid" {
			t.Fatalf("proxy saw %d requests for %v, want 1 for nzb.invalid", proxied.Load(), gotHost.Load())
		}
	})

	t.Run("the address policy still applies to the target", func(t *testing.T) {
		before := proxied.Load()
		ids, err := e.svc.Submit(ctx, Submission{URL: "http://10.1.2.3/a.nzb"})
		if err != nil {
			t.Fatal(err)
		}
		if r := reasonOf(t, e, ids[0]); !strings.Contains(r, "blocked") {
			t.Fatalf("reason %q, want a policy refusal", r)
		}
		if proxied.Load() != before {
			t.Fatal("the proxy was asked for a blocked address")
		}
	})

	t.Run("without a proxy the fetch is direct", func(t *testing.T) {
		if err := p.Set(""); err != nil {
			t.Fatal(err)
		}
		e2 := newEnv(t, func(o *Options) {
			o.Proxy = p.Func(nil)
			o.AllowPrivate = func(context.Context) bool { return true }
		})
		ids, err := e2.svc.Submit(ctx, Submission{URL: target.URL + "/a.nzb"})
		if err != nil {
			t.Fatal(err)
		}
		waitState(t, e2.jobs, ids[0], job.Queued)
		if direct.Load() != 1 {
			t.Fatalf("target got %d direct requests, want 1", direct.Load())
		}
	})
}

// TestOutboundProxyParse covers the accepted proxy addresses and the masking
// of a proxy password.
func TestOutboundProxyParse(t *testing.T) {
	for _, ok := range []string{"", "http://proxy.lan:3128", "https://u:p@proxy.lan", "socks5://10.0.0.1:1080"} {
		if _, err := outbound.Parse(ok); err != nil {
			t.Errorf("Parse(%q): %v", ok, err)
		}
	}
	for _, bad := range []string{"proxy.lan:3128", "ftp://x", "http://", "http://h/path", "http://h?q=1"} {
		if _, err := outbound.Parse(bad); err == nil {
			t.Errorf("Parse(%q) accepted", bad)
		}
	}
	u, _ := url.Parse(outbound.Masked("http://bob:secret@h:1"))
	if pw, _ := u.User.Password(); pw != outbound.MaskedPassword {
		t.Errorf("masked password = %q", pw)
	}
	if got := outbound.KeepPassword("http://bob:********@h:1", "http://bob:secret@h:1"); !strings.Contains(got, "secret") {
		t.Errorf("KeepPassword = %q", got)
	}
}
