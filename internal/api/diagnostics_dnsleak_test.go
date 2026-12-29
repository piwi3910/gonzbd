package api

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

type fakeDNSLeak struct {
	fakeTorrent
	res torrentnet.DNSLeakResult
}

func (f *fakeDNSLeak) DNSLeakCheck(context.Context) torrentnet.DNSLeakResult { return f.res }

// TestDNSLeakCodesOnly: every state, reason, use and parameter value of the DNS leak diagnostic is a code
// from a fixed set (the web app words them), never a sentence; the only free values are resolver
// addresses and interface names.
func TestDNSLeakCodesOnly(t *testing.T) {
	fake := &fakeDNSLeak{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	e := torrentEnv(t, fake)
	codes := map[string]bool{
		"ok": true, "leak": true, "unknown": true, "not_applicable": true, "path_down": true,
		"bound": true, "system": true, "proxy": true, "proxy_name": true,
		"on_interface": true, "other_interface": true, "loopback_stub": true, "no_route": true, "family_mismatch": true,
		"lookup_failed": true, "unsupported": true, "proxy_resolves": true, "system_resolver": true,
		"direct": true, "interface": true, "socks5": true,
	}
	free := regexp.MustCompile(`\.(address|interface|via)$`)
	check := func(what string, body []byte) {
		t.Helper()
		var v any
		if err := json.Unmarshal(body, &v); err != nil {
			t.Fatal(err)
		}
		var walk func(path string, v any)
		walk = func(path string, v any) {
			switch x := v.(type) {
			case map[string]any:
				for k, c := range x {
					walk(path+"."+k, c)
				}
			case []any:
				for _, c := range x {
					walk(path, c)
				}
			case string:
				if !free.MatchString(path) && !codes[x] {
					t.Errorf("%s %s: %q is not a code", what, path, x)
				}
			}
		}
		walk("", v)
	}

	fake.res = torrentnet.DNSLeakResult{State: torrentnet.DNSLeak, Mode: torrentnet.Interface, Interface: "wg0", Resolvers: []torrentnet.DNSResolver{
		{Address: "10.2.0.1", Use: "bound", State: "ok", Reason: "on_interface"},
		{Address: "192.0.2.53", Use: "system", State: "leak", Reason: "other_interface", Params: map[string]string{"via": "eth0"}},
		{Address: "127.0.0.53", Use: "bound", State: "unknown", Reason: "loopback_stub"},
	}}
	rec := e.do(http.MethodGet, "/api/v1/diagnostics/dns-leak", nil, "")
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body)
	}
	check("interface", rec.Body.Bytes())
	var got dnsLeakDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.State != "leak" || got.Interface != "wg0" || len(got.Resolvers) != 3 || got.Resolvers[1].Params["via"] != "eth0" {
		t.Fatalf("body %+v", got)
	}

	fake.res = torrentnet.DNSLeakResult{State: torrentnet.DNSNotApplicable, Mode: torrentnet.Direct}
	rec = e.do(http.MethodGet, "/api/v1/diagnostics/dns-leak", nil, "")
	check("direct", rec.Body.Bytes())
	if !strings.Contains(rec.Body.String(), `"state":"not_applicable"`) || !strings.Contains(rec.Body.String(), `"resolvers":[]`) {
		t.Errorf("direct: %s", rec.Body)
	}

	fake.res = torrentnet.PathDownDNS(torrentnet.SOCKS5)
	rec = e.do(http.MethodGet, "/api/v1/diagnostics/dns-leak", nil, "")
	check("down", rec.Body.Bytes())
	if !strings.Contains(rec.Body.String(), `"reason":"path_down"`) || !strings.Contains(rec.Body.String(), `"mode":"socks5"`) {
		t.Errorf("down: %s", rec.Body)
	}
}
