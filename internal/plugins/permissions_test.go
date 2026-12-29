package plugins

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// netProbe writes an enabled plugin that asks for the http capability and returns a function that
// makes one http.fetch host call for it, as a new invocation (so a revoke shows from the next call).
func netProbe(t *testing.T, e *testEnv, id, host string, caps ...Capability) func() (string, string) {
	t.Helper()
	e.write(id, Manifest{Kind: KindJS, Entry: "index.js", Capabilities: append([]Capability{CapEvents}, caps...), Hosts: []string{host}},
		map[string][]byte{"index.js": []byte(`function onEvent(){}`)})
	e.enable(id)
	return func() (string, string) {
		p := e.mgr.get(id)
		h := &Host{m: e.mgr, p: p}
		out, err := h.Call(context.Background(), "http.fetch", []byte(fmt.Sprintf(`{"url":"http://%s/x"}`, host)))
		if err != nil {
			var he *HostError
			if !errors.As(err, &he) {
				t.Fatalf("%v", err)
			}
			return "", he.Code
		}
		return string(out), ""
	}
}

// TestPluginNetworkGrantToggle: the http capability can be revoked and granted again without a
// reinstall; the revoke holds from the next call of a running plugin, survives a restart, and the
// allow-list is shown. Fails if a revoked plugin still fetches, the grant does not come back, the
// revoke is lost at restart or the info lacks the grant and the hosts.
func TestPluginNetworkGrantToggle(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = fmt.Fprint(w, "hello") }))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	e := newEnv(t)
	call := netProbe(t, e, "net", host, CapHTTP)

	i, err := e.mgr.Get(ctx, "net")
	if err != nil || i.Network == nil || !i.Network.Granted || len(i.Network.Hosts) != 1 || i.Network.Hosts[0] != host {
		t.Fatalf("info = %+v %v", i.Network, err)
	}
	if out, code := call(); code != "" || !strings.Contains(out, "hello") {
		t.Fatalf("granted: %s %q", out, code)
	}
	i, changed, err := e.mgr.SetNetwork(ctx, "net", false)
	if err != nil || !changed || i.Network.Granted || !i.Enabled || len(i.Network.Hosts) != 1 {
		t.Fatalf("revoke: %+v changed %v err %v", i.Network, changed, err)
	}
	if _, code := call(); code != CodeDenied {
		t.Fatalf("revoked: code %q, want %q", code, CodeDenied)
	}
	if _, changed, _ := e.mgr.SetNetwork(ctx, "net", false); changed {
		t.Error("revoking twice reports a change")
	}
	e.start() // a restart keeps the revoke
	if err := e.mgr.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	if i, _ := e.mgr.Get(ctx, "net"); i.Network == nil || i.Network.Granted {
		t.Fatalf("after restart: %+v", i.Network)
	}
	if _, code := call(); code != CodeDenied {
		t.Fatalf("revoked after restart: %q", code)
	}
	if i, changed, err := e.mgr.SetNetwork(ctx, "net", true); err != nil || !changed || !i.Network.Granted {
		t.Fatalf("grant: %+v %v %v", i.Network, changed, err)
	}
	if out, code := call(); code != "" || !strings.Contains(out, "hello") {
		t.Fatalf("granted again: %s %q", out, code)
	}
	// A plugin that never asked for the capability has nothing to toggle.
	e.write("quiet", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents}}, map[string][]byte{"index.js": []byte(`function onEvent(){}`)})
	e.enable("quiet")
	if _, _, err := e.mgr.SetNetwork(ctx, "quiet", false); !errors.Is(err, ErrNoNetwork) {
		t.Fatalf("no capability: %v", err)
	}
	if _, _, err := e.mgr.SetNetwork(ctx, "nope", false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown: %v", err)
	}
}

// TestPluginWithoutNetworkGrantRefused: a plugin without the http grant, whether it never asked or
// an admin revoked it, cannot reach the network from its host calls, and the target sees no request.
// Fails if a request leaves the host for a plugin that is not granted.
func TestPluginWithoutNetworkGrantRefused(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++; _, _ = fmt.Fprint(w, "hello") }))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	e := newEnv(t)

	// Never asked: the manifest has no http capability.
	e.write("never", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents}}, map[string][]byte{"index.js": []byte(`function onEvent(){}`)})
	e.enable("never")
	h := &Host{m: e.mgr, p: e.mgr.get("never")}
	if _, err := h.Call(context.Background(), "http.fetch", []byte(fmt.Sprintf(`{"url":"http://%s/"}`, host))); err == nil {
		t.Fatal("a plugin without the capability fetched")
	}

	// Asked, then revoked: the refusal is logged for the admin.
	call := netProbe(t, e, "revoked", host, CapHTTP)
	if _, _, err := e.mgr.SetNetwork(context.Background(), "revoked", false); err != nil {
		t.Fatal(err)
	}
	if _, code := call(); code != CodeDenied {
		t.Fatalf("code %q", code)
	}
	if hits != 0 {
		t.Fatalf("the target saw %d requests", hits)
	}
	logs, _ := e.mgr.Logs("revoked")
	found := false
	for _, l := range logs {
		found = found || strings.Contains(l.Msg, "revoked")
	}
	if !found {
		t.Errorf("the refusal is not in the plugin's log: %+v", logs)
	}
}

func unsignedPkg(t *testing.T, id, version string) []byte {
	return pluginZip(t, Manifest{ID: id, Version: version, Capabilities: []Capability{CapLog}}, helloJS)
}

func offEnv(t *testing.T) *testEnv {
	return newEnv(t, func(o *Options) { o.AllowUnsigned = func(context.Context) bool { return false } })
}

// TestUnsignedPluginsRefusedWhenOff: with allow_unsigned_plugins off a new unsigned install and an
// unsigned update are refused with ErrUnsignedNotAllowed at the stage, a package staged while it was
// on is refused when confirmed after it was turned off, and a remote plugin (always unsigned) too.
// Fails if any of those installs.
func TestUnsignedPluginsRefusedWhenOff(t *testing.T) {
	ctx := context.Background()
	e := offEnv(t)
	pkg := unsignedPkg(t, "plain", "1.0.0")
	if _, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil); !errors.Is(err, ErrUnsignedNotAllowed) {
		t.Fatalf("stage unsigned: %v", err)
	}
	if e.mgr.get("plain") != nil {
		t.Fatal("the plugin is installed")
	}
	// Staged while on, confirmed after off.
	on := true
	e.start(func(o *Options) { o.AllowUnsigned = func(context.Context) bool { return on } })
	st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
	if err != nil {
		t.Fatal(err)
	}
	on = false
	if _, err := e.mgr.Confirm(ctx, st.Token, approveAll(st)); !errors.Is(err, ErrUnsignedNotAllowed) {
		t.Fatalf("confirm after off: %v", err)
	}
	if e.mgr.get("plain") != nil {
		t.Fatal("installed although off")
	}
	// An update.
	on = true
	st, _ = e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
	if _, err := e.mgr.Confirm(ctx, st.Token, approveAll(st)); err != nil {
		t.Fatal(err)
	}
	on = false
	if _, err := e.mgr.StageFile(ctx, bytes.NewReader(unsignedPkg(t, "plain", "2.0.0")), nil); !errors.Is(err, ErrUnsignedNotAllowed) {
		t.Fatalf("unsigned update: %v", err)
	}
	// A remote plugin installed from its manifest address is unsigned.
	var srvURL string
	man := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(manifestJSON(t, Manifest{ID: "far", Kind: KindRemote, Entry: srvURL + "/events", Hosts: []string{strings.TrimPrefix(srvURL, "http://")},
			Capabilities: []Capability{CapEvents}, Hooks: []string{HookJobCompleted}}))
	}))
	defer man.Close()
	srvURL = man.URL
	if _, err := e.mgr.StageURL(ctx, man.URL+"/gonzo-plugin.json"); !errors.Is(err, ErrUnsignedNotAllowed) {
		t.Fatalf("remote: %v", err)
	}
}

// TestUnsignedSettingKeepsInstalled: turning the switch off does not stop, disable or remove a plugin
// installed unsigned earlier: it stays enabled, answers events and survives a restart.
// Fails if the switch touches installed plugins.
func TestUnsignedSettingKeepsInstalled(t *testing.T) {
	ctx := context.Background()
	on := true
	e := newEnv(t, func(o *Options) { o.AllowUnsigned = func(context.Context) bool { return on } })
	pkg := unsignedPkg(t, "early", "1.0.0")
	st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.mgr.Confirm(ctx, st.Token, Confirmation{AcceptUnsigned: true, Approve: st.Requested, Enable: true}); err != nil {
		t.Fatal(err)
	}
	on = false
	e.start(func(o *Options) { o.AllowUnsigned = func(context.Context) bool { return on } })
	if err := e.mgr.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	i, err := e.mgr.Get(ctx, "early")
	if err != nil || !i.Enabled || i.State != "enabled" || i.Install == nil || i.Install.Signature != SigUnsigned {
		t.Fatalf("after off: %+v %v", i, err)
	}
	if _, err := e.mgr.Disable(ctx, "early"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.mgr.Enable(ctx, "early"); err != nil {
		t.Fatalf("enable after off: %v", err)
	}
}

// TestSignedPluginInstallsWithUnsignedOff: a package signed by a trusted key installs and updates
// whatever the switch says. Fails if the switch blocks a signed package.
func TestSignedPluginInstallsWithUnsignedOff(t *testing.T) {
	ctx := context.Background()
	key := newSigner(t)
	e := offEnv(t)
	key.trust(t, e)
	pkg := unsignedPkg(t, "good", "1.0.0")
	st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), key.sig(t, pkg))
	if err != nil || st.NeedsUnsignedConfirm {
		t.Fatalf("stage signed: %+v %v", st, err)
	}
	if _, err := e.mgr.Confirm(ctx, st.Token, Confirmation{Approve: st.Requested}); err != nil {
		t.Fatal(err)
	}
	v2 := unsignedPkg(t, "good", "2.0.0")
	st, err = e.mgr.StageFile(ctx, bytes.NewReader(v2), key.sig(t, v2))
	if err != nil {
		t.Fatalf("signed update: %v", err)
	}
	if _, err := e.mgr.Confirm(ctx, st.Token, Confirmation{Approve: st.Requested}); err != nil {
		t.Fatal(err)
	}
	// A package signed by a key that is not trusted is not "signed" here.
	other := newSigner(t)
	pkg3 := unsignedPkg(t, "other", "1.0.0")
	if _, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg3), other.sig(t, pkg3)); err == nil {
		t.Fatal("a package signed by an untrusted key was staged with unsigned off")
	}
}
