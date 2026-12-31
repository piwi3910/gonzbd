package plugins

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

// probeScript calls every host operation and reports the error code of each in
// the name of its reply, so a test reads what the host answered.
const probeScript = `
function onEvent(event) {
  var out = [];
  function t(name, f) {
    try { f(); out.push(name + "=ok"); } catch (e) { out.push(name + "=" + e.code); }
  }
  t("log", function () { gonzo.log("info", "hi"); });
  t("job.get", function () { gonzo.job.get("j1"); });
  t("job.change", function () { gonzo.job.change("j1", { priority: 1 }); });
  t("http", function () { gonzo.http.fetch(event.title); });
  t("kv.set", function () { gonzo.kv.set("a", "b"); });
  t("kv.get", function () { gonzo.kv.get("a"); });
  t("kv.list", function () { gonzo.kv.list(""); });
  t("kv.delete", function () { gonzo.kv.delete("a"); });
  return { change: { name: out.join(" ") } };
}`

func probeResult(t *testing.T, e *testEnv, id string, url string) map[string]string {
	t.Helper()
	// The reply carries the codes in a name; it is only read, never applied (no job.write needed).
	p := e.mgr.get(id)
	h := &Host{m: e.mgr, p: p, hook: HookJobAdded}
	inst := p.inst
	r, err := inst.Handle(context.Background(), h, Event{Type: HookJobAdded, Title: url, Reply: true})
	if err != nil || r == nil || r.Change == nil || r.Change.Name == nil {
		t.Fatalf("probe: %v %+v", err, r)
	}
	out := map[string]string{}
	for _, f := range strings.Fields(*r.Change.Name) {
		k, v, _ := strings.Cut(f, "=")
		out[k] = v
	}
	return out
}

// TestPluginCapabilities fails if a capability a plugin declared does not give
// it the host call it guards, or gives it more than that.
func TestPluginCapabilities(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = fmt.Fprint(w, "hello") }))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")

	e := newEnv(t)
	all := []Capability{CapEvents, CapJobRead, CapJobWrite, CapHTTP, CapKV, CapLog}
	e.write("all", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: all, Hosts: []string{host}}, map[string][]byte{"index.js": []byte(probeScript)})
	e.enable("all")
	got := probeResult(t, e, "all", srv.URL)
	for _, op := range []string{"log", "job.get", "job.change", "http", "kv.set", "kv.get", "kv.list", "kv.delete"} {
		if got[op] != "ok" {
			t.Errorf("with every capability %s = %s", op, got[op])
		}
	}
	if ch := e.jobs.appliedChanges(); len(ch) != 1 || *ch[0].Priority != 1 {
		t.Errorf("job.change did not reach the job: %+v", ch)
	}

	// Each capability opens its own operations and no others.
	for _, c := range []struct {
		cap Capability
		ops []string
	}{
		{CapLog, []string{"log"}},
		{CapJobRead, []string{"job.get"}},
		{CapKV, []string{"kv.set", "kv.get", "kv.list", "kv.delete"}},
	} {
		id := "only-" + strings.ReplaceAll(string(c.cap), ".", "-")
		e.write(id, Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{c.cap}}, map[string][]byte{"index.js": []byte(probeScript)})
		e.enable(id)
		got := probeResult(t, e, id, srv.URL)
		for op, v := range got {
			want := CodeDenied
			for _, o := range c.ops {
				if o == op {
					want = "ok"
				}
			}
			if v != want {
				t.Errorf("with only %s: %s = %s, want %s", c.cap, op, v, want)
			}
		}
	}
}

// TestPluginCapabilityDenied fails if a call without its capability is not
// refused with capability_denied, in a JavaScript plugin and in a WebAssembly
// one, if the refusal is not logged, if a reply that changes the job passes
// without job.write, or if HTTP reaches a host that is not declared.
func TestPluginCapabilityDenied(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.MaxFailures = 100 })
	e.write("nothing", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents}, Hooks: []string{HookJobAdded}},
		map[string][]byte{"index.js": []byte(probeScript)})
	e.enable("nothing")
	got := probeResult(t, e, "nothing", "http://127.0.0.1/")
	for op, v := range got {
		if v != CodeDenied {
			t.Errorf("without capabilities %s = %s", op, v)
		}
	}
	logs, _ := e.mgr.Logs("nothing")
	var refused bool
	for _, l := range logs {
		refused = refused || (l.Source == "host" && strings.Contains(l.Msg, "refused kv.set"))
	}
	if !refused {
		t.Errorf("refusals are not logged: %+v", logs)
	}

	// A reply that changes the job needs job.write; without it nothing is applied.
	e.write("noteworthy", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents}, Hooks: []string{HookJobAdded}},
		map[string][]byte{"index.js": []byte(`function onEvent(){ return {change:{name:"hijacked"}}; }`)})
	e.enable("noteworthy")
	e.mgr.RunSync(context.Background(), HookJobAdded, e.job())
	if n := len(e.jobs.appliedChanges()); n != 0 || e.job().Name != "Show.S01E01.PROPER" {
		t.Fatalf("a plugin without job.write changed the job: %+v", e.jobs.appliedChanges())
	}

	// The same through WebAssembly: http without the capability. The calls get the longest time
	// limit the manifest allows: starting a module under -race on a loaded CI runner took more than
	// the default two seconds, and this test is about capabilities, not time.
	wasmLimits := Limits{TimeoutMS: MaxTimeoutMS}
	bin := buildWasm(t, "./internal/plugins/testdata/wasmprobe")
	e.write("wasm-nothing", Manifest{Kind: KindWasm, Entry: "plugin.wasm", Capabilities: []Capability{CapEvents, CapJobWrite}, Limits: wasmLimits}, map[string][]byte{"plugin.wasm": bin})
	e.enable("wasm-nothing")
	r, err := e.invoke("wasm-nothing", Event{Type: HookJobAdded, Title: "denied", Job: &JobInfo{ID: "j1"}, Reply: true})
	if err != nil || r == nil || *r.Change.Name != CodeDenied {
		t.Fatalf("wasm: %v %+v", err, r)
	}
	// And with the capability but a host that is not listed.
	e.write("wasm-http", Manifest{Kind: KindWasm, Entry: "plugin.wasm", Capabilities: []Capability{CapEvents, CapJobWrite, CapHTTP}, Hosts: []string{"api.example.net"}, Limits: wasmLimits},
		map[string][]byte{"plugin.wasm": bin})
	e.enable("wasm-http")
	r, err = e.invoke("wasm-http", Event{Type: HookJobAdded, Title: "denied", Job: &JobInfo{ID: "j1"}, Reply: true})
	if err != nil || r == nil || *r.Change.Name != CodeHost {
		t.Fatalf("wasm undeclared host: %v %+v", err, r)
	}
}

// TestPluginHTTPHosts fails if the HTTP host call reaches anything but a
// declared host, follows a redirect off the list, or reaches a private address
// that was only covered by a wildcard.
func TestPluginHTTPHosts(t *testing.T) {
	hit := make(chan string, 8)
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit <- r.URL.Path; _, _ = fmt.Fprint(w, "target") }))
	defer target.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/secret", http.StatusFound)
	}))
	defer redirector.Close()
	tHost, rHost := strings.TrimPrefix(target.URL, "http://"), strings.TrimPrefix(redirector.URL, "http://")

	e := newEnv(t)
	call := func(hosts []string, url string) (string, string) {
		e.write("http-probe", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapHTTP}, Hosts: hosts}, map[string][]byte{"index.js": []byte(`function onEvent(){}`)})
		e.enable("http-probe")
		p := e.mgr.get("http-probe")
		h := &Host{m: e.mgr, p: p}
		out, err := h.Call(context.Background(), "http.fetch", []byte(fmt.Sprintf(`{"url":%q}`, url)))
		if err != nil {
			var he *HostError
			if !errors.As(err, &he) {
				t.Fatalf("%v", err)
			}
			return "", he.Code
		}
		return string(out), ""
	}
	// Declared by address: allowed, private or not (the admin named it).
	if out, code := call([]string{tHost}, target.URL+"/ok"); code != "" || !strings.Contains(out, `"body":"target"`) {
		t.Fatalf("declared host: %s %s", out, code)
	}
	// Not declared.
	if _, code := call([]string{rHost}, target.URL+"/no"); code != CodeHost {
		t.Fatalf("undeclared host: %q", code)
	}
	// The redirect leads off the list: refused, and the target never sees it.
	if _, code := call([]string{rHost}, redirector.URL); code != CodeHost {
		t.Fatalf("redirect off the list: %q", code)
	}
	select {
	case p := <-hit:
		if p == "/secret" {
			t.Fatal("the redirect was followed to an undeclared host")
		}
	default:
	}
	// Schemes and credentials.
	for _, bad := range []string{"file:///etc/passwd", "ftp://" + tHost, "http://user:pw@" + tHost + "/"} {
		if _, code := call([]string{tHost}, bad); code != CodeBadRequest {
			t.Errorf("%s: %q", bad, code)
		}
	}
	// A different port of a declared name is a different host unless the entry has no port.
	if _, code := call([]string{"127.0.0.1:1"}, target.URL); code != CodeHost {
		t.Errorf("another port: %q", code)
	}
}

// TestPluginPrivateTargets fails if a wildcard entry can reach a private
// address, or a named host that resolves to one is refused.
func TestPluginPrivateTargets(t *testing.T) {
	lookup := func(ip string) func(context.Context, string) ([]netip.Addr, error) {
		return func(context.Context, string) ([]netip.Addr, error) { return []netip.Addr{netip.MustParseAddr(ip)}, nil }
	}
	ctx := context.Background()
	if _, err := checkTarget(ctx, []string{"*.example.com"}, "internal.example.com:80", lookup("10.0.0.5")); err == nil {
		t.Error("a wildcard reached 10.0.0.5")
	}
	if _, err := checkTarget(ctx, []string{"*.example.com"}, "metadata.example.com:80", lookup("169.254.169.254")); err == nil {
		t.Error("a wildcard reached the metadata address")
	}
	if ip, err := checkTarget(ctx, []string{"*.example.com"}, "www.example.com:80", lookup("93.184.216.34")); err != nil || ip.String() != "93.184.216.34" {
		t.Errorf("a public address: %v %v", ip, err)
	}
	if _, err := checkTarget(ctx, []string{"plex.lan"}, "plex.lan:32400", lookup("192.168.1.9")); err != nil {
		t.Errorf("a named LAN host: %v", err)
	}
	if _, err := checkTarget(ctx, []string{"plex.lan"}, "other.lan:32400", lookup("192.168.1.9")); err == nil {
		t.Error("a host that is not listed")
	}
	if _, err := checkTarget(ctx, []string{"192.168.1.9"}, "192.168.1.10:80", lookup("192.168.1.10")); err == nil {
		t.Error("another address than the declared one")
	}
}
