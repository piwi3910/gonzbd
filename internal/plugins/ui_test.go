package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// uiPlugin writes a plugin with a ui folder and enables it. Files of the ui folder are
// given relative to it; "../" puts one beside it, in the plugin's own folder.
func (e *testEnv) uiPlugin(id string, caps []Capability, files map[string]string) {
	e.t.Helper()
	e.write(id, Manifest{Kind: KindJS, Entry: "index.js", Capabilities: caps,
		UI: &UI{
			Menu:   []UIMenu{{ID: "main", Icon: "puzzle", Label: Labels{"en": "Hello", "nl": "Hallo"}, Page: "main"}},
			Pages:  []UIPage{{ID: "main", Title: Labels{"en": "Hello"}, Entry: "index.html"}},
			Panels: []UIPanel{{ID: "side", Slot: SlotJobDetail, Title: Labels{"en": "Side"}, Entry: "panel.html"}},
		}}, map[string][]byte{"index.js": []byte("function onEvent(){}"), "secret.txt": []byte("top secret")})
	for name, body := range files {
		p := filepath.Join(e.dir, id, "ui", filepath.FromSlash(name))
		if strings.HasPrefix(name, "../") {
			p = filepath.Join(e.dir, id, filepath.FromSlash(strings.TrimPrefix(name, "../")))
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			e.t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			e.t.Fatal(err)
		}
	}
	e.enable(id)
}

func uiGet(h http.Handler, target string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// TestPluginPageSandbox: the files of a plugin's ui folder are served under /plugin-ui/<id>/
// with a strict Content-Security-Policy and nothing else of the plugin is reachable.
// Fails if a response lacks the policy (also an error), a path leaves the ui folder
// (.., encoded, backslash, hidden file, a link that points out, the manifest, the entry),
// a plugin that is off or has no ui capability is served, the session cookie changes the
// answer or a cookie is set, or a method other than GET and HEAD is accepted.
func TestPluginPageSandbox(t *testing.T) {
	e := newEnv(t)
	e.uiPlugin("hello", []Capability{CapUI, CapKV}, map[string]string{
		"index.html":      `<script src="app.js"></script>`,
		"app.js":          `parent.postMessage("hi", "*")`,
		"panel.html":      `<p>panel</p>`,
		"sub/deep.css":    `p{}`,
		".hidden.html":    `<p>hidden</p>`,
		"notes.exe":       `MZ`,
		"../outside.html": `<p>outside the ui folder</p>`,
	})
	if err := os.WriteFile(filepath.Join(t.TempDir(), "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// A link inside the ui folder that points out of the plugin, and one that points to the manifest.
	outside := filepath.Join(t.TempDir(), "leak.html")
	if err := os.WriteFile(outside, []byte("leak"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(e.dir, "hello", "ui", "link.html")); err != nil {
		t.Skip("symbolic links are not available: ", err)
	}
	if err := os.Symlink(filepath.Join(e.dir, "hello", ManifestFile), filepath.Join(e.dir, "hello", "ui", "manifest.html")); err != nil {
		t.Fatal(err)
	}
	h := e.mgr.UIHandler("")

	policy := "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'none'; frame-ancestors 'self'"
	check := func(w *httptest.ResponseRecorder, what string) {
		t.Helper()
		if csp := w.Header().Get("Content-Security-Policy"); !strings.HasPrefix(csp, policy) {
			t.Errorf("%s: Content-Security-Policy = %q", what, csp)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Set-Cookie") != "" {
			t.Errorf("%s: headers = %v", what, w.Header())
		}
	}

	for target, want := range map[string]string{
		"/plugin-ui/hello/":             `<script src="app.js"></script>`,
		"/plugin-ui/hello/index.html":   `<script src="app.js"></script>`,
		"/plugin-ui/hello/app.js":       `parent.postMessage("hi", "*")`,
		"/plugin-ui/hello/panel.html":   `<p>panel</p>`,
		"/plugin-ui/hello/sub/deep.css": `p{}`,
	} {
		w := uiGet(h, target, nil)
		if w.Code != 200 || w.Body.String() != want {
			t.Errorf("GET %s = %d %q", target, w.Code, w.Body.String())
		}
		check(w, target)
	}
	if ct := uiGet(h, "/plugin-ui/hello/app.js", nil).Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("Content-Type of a script = %q", ct)
	}

	// Nothing outside the ui folder, however the path is written.
	for _, target := range []string{
		"/plugin-ui/hello/../secret.txt", "/plugin-ui/hello/..%2fsecret.txt", "/plugin-ui/hello/%2e%2e/secret.txt",
		"/plugin-ui/hello/..%5csecret.txt", "/plugin-ui/hello/sub/../../index.js", "/plugin-ui/hello//etc/passwd",
		"/plugin-ui/hello/.hidden.html", "/plugin-ui/hello/notes.exe", "/plugin-ui/hello/link.html", "/plugin-ui/hello/manifest.html",
		"/plugin-ui/hello/gonzbd-plugin.json", "/plugin-ui/hello/index.js", "/plugin-ui/hello/outside.html", "/plugin-ui/hello/sub/",
		"/plugin-ui/hello/%00", "/plugin-ui/hello/missing.html", "/plugin-ui/hello/./index.html", "/plugin-ui/hello/sub//deep.css",
		"/plugin-ui/..%2fhello/index.html", "/plugin-ui/HELLO/index.html", "/plugin-ui/nope/index.html", "/plugin-ui/", "/plugin-ui",
	} {
		w := uiGet(h, target, nil)
		if w.Code != http.StatusNotFound && w.Code != http.StatusMovedPermanently && w.Code != http.StatusBadRequest {
			t.Errorf("GET %s = %d %q, want a refusal", target, w.Code, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "top secret") || strings.Contains(w.Body.String(), "leak") || strings.Contains(w.Body.String(), "outside the ui") ||
			strings.Contains(w.Body.String(), `"capabilities"`) {
			t.Errorf("GET %s leaked: %q", target, w.Body.String())
		}
		if w.Code == http.StatusNotFound {
			check(w, target)
		}
	}

	// The session cookie changes nothing: same answer, no cookie set.
	plain := uiGet(h, "/plugin-ui/hello/index.html", nil)
	withCookie := uiGet(h, "/plugin-ui/hello/index.html", map[string]string{"Cookie": "gonzbd_session=abcdef; other=1"})
	if withCookie.Code != plain.Code || withCookie.Body.String() != plain.Body.String() || withCookie.Header().Get("Set-Cookie") != "" {
		t.Errorf("a cookie changed the answer: %d vs %d, %v", withCookie.Code, plain.Code, withCookie.Header())
	}
	// A request that is refused is refused with and without a cookie.
	if w := uiGet(h, "/plugin-ui/hello/secret.txt", map[string]string{"Cookie": "gonzbd_session=abcdef", "Authorization": "Bearer x"}); w.Code != http.StatusNotFound {
		t.Errorf("secret.txt with a cookie = %d", w.Code)
	}
	// The handler removes the Cookie header before it reads anything.
	var seen string
	r := httptest.NewRequest(http.MethodGet, "/plugin-ui/hello/index.html", nil)
	r.Header.Set("Cookie", "gonzbd_session=abcdef")
	h.ServeHTTP(httptest.NewRecorder(), r)
	seen = r.Header.Get("Cookie")
	if seen != "" {
		t.Errorf("the Cookie header was left on the request: %q", seen)
	}

	// Methods.
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(m, "/plugin-ui/hello/index.html", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s = %d", m, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/plugin-ui/hello/index.html", nil))
	if w.Code != 200 || w.Body.Len() != 0 {
		t.Errorf("HEAD = %d with %d bytes", w.Code, w.Body.Len())
	}

	// A base path is honoured.
	hb := e.mgr.UIHandler("/gonzbd")
	if w := uiGet(hb, "/gonzbd/plugin-ui/hello/index.html", nil); w.Code != 200 {
		t.Errorf("under a base path = %d", w.Code)
	}
	if w := uiGet(hb, "/plugin-ui/hello/index.html", nil); w.Code != http.StatusNotFound {
		t.Errorf("without the base path = %d", w.Code)
	}

	// Off, or without the capability: nothing is served.
	if _, err := e.mgr.Disable(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	if w := uiGet(h, "/plugin-ui/hello/index.html", nil); w.Code != http.StatusNotFound {
		t.Errorf("a disabled plugin is served: %d", w.Code)
	}
	e.write("plain", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapKV}}, map[string][]byte{"index.js": []byte("")})
	if err := os.MkdirAll(filepath.Join(e.dir, "plain", "ui"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.dir, "plain", "ui", "index.html"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.enable("plain")
	if w := uiGet(h, "/plugin-ui/plain/index.html", nil); w.Code != http.StatusNotFound {
		t.Errorf("a plugin without the ui capability is served: %d", w.Code)
	}
}

// TestPluginUIManifest: the ui section and the settings form are checked when the manifest is
// read. Fails if a menu entry can name an icon outside the fixed set, open a page that does not
// exist, lack its English label, if a panel can take a slot that is not fixed, a ui folder can
// be the plugin's own folder or leave it, or the ui section works without the capability.
func TestPluginUIManifest(t *testing.T) {
	good := `{"id":"x1","name":"X","version":"1.0.0","kind":"js","entry":"index.js","capabilities":["ui","kv"],
"ui":{"menu":[{"id":"m","icon":"puzzle","label":{"en":"X","nl":"Ix","pt-BR":"Xis"},"page":"p"}],
"pages":[{"id":"p","title":{"en":"X"},"entry":"index.html"}],
"panels":[{"id":"q","slot":"dashboard","title":{"en":"Q"},"entry":"panels/q.html","height":120}]},
"settings":{"fields":[{"key":"token","type":"secret","label":{"en":"Token"}}]}}`
	if _, err := ParseManifest([]byte(good)); err != nil {
		t.Fatalf("a good manifest: %v", err)
	}
	for name, mut := range map[string]func(string) string{
		"icon":           func(s string) string { return strings.Replace(s, `"puzzle"`, `"skull"`, 1) },
		"no page":        func(s string) string { return strings.Replace(s, `"page":"p"`, `"page":"nope"`, 1) },
		"no english":     func(s string) string { return strings.Replace(s, `"en":"X","nl"`, `"fr":"X","nl"`, 1) },
		"slot":           func(s string) string { return strings.Replace(s, `"dashboard"`, `"footer"`, 1) },
		"dir dot":        func(s string) string { return strings.Replace(s, `"ui":{`, `"ui":{"dir":".",`, 1) },
		"dir up":         func(s string) string { return strings.Replace(s, `"ui":{`, `"ui":{"dir":"../x",`, 1) },
		"dir abs":        func(s string) string { return strings.Replace(s, `"ui":{`, `"ui":{"dir":"/etc",`, 1) },
		"entry up":       func(s string) string { return strings.Replace(s, `"index.html"`, `"../index.html"`, 1) },
		"entry not html": func(s string) string { return strings.Replace(s, `"index.html"`, `"index.js"`, 1) },
		"height":         func(s string) string { return strings.Replace(s, `"height":120`, `"height":5000`, 1) },
		"no capability":  func(s string) string { return strings.Replace(s, `["ui","kv"]`, `["kv"]`, 1) },
		"capability alone": func(s string) string {
			i := strings.Index(s, `"ui":{`)
			j := strings.Index(s, `"settings"`)
			return s[:i] + s[j:]
		},
		"locale":         func(s string) string { return strings.Replace(s, `"pt-BR"`, `"Portuguese"`, 1) },
		"field type":     func(s string) string { return strings.Replace(s, `"secret"`, `"colour"`, 1) },
		"settings no kv": func(s string) string { return strings.Replace(s, `["ui","kv"]`, `["ui"]`, 1) },
		"field rule typo": func(s string) string {
			return strings.Replace(s, `"type":"secret"`, `"type":"secret","requird":true`, 1)
		},
	} {
		if _, err := ParseManifest([]byte(mut(good))); err == nil {
			t.Errorf("%s: the manifest was accepted", name)
		}
	}
	// A plugin may still carry the empty settings object of earlier manifests.
	if _, err := ParseManifest([]byte(`{"id":"x2","name":"X","version":"1.0.0","kind":"js","entry":"index.js","settings":{}}`)); err != nil {
		t.Errorf("empty settings: %v", err)
	}
}

// TestPluginBridge: a call from a plugin's page ends in the same capability check as a call from
// its code, and the plugin's switch. Fails if a call without the capability passes, an operation
// outside the bridge's list (the settings, with secrets) is reachable, or a plugin that is off
// answers.
func TestPluginBridge(t *testing.T) {
	e := newEnv(t)
	e.uiPlugin("reader", []Capability{CapUI, CapJobRead, CapKV}, map[string]string{"index.html": "x"})
	ctx := context.Background()
	call := func(id, op, args string) (string, error) {
		out, err := e.mgr.UICall(ctx, id, op, json.RawMessage(args))
		return string(out), err
	}
	if out, err := call("reader", "job.get", `{"id":"j1"}`); err != nil || !strings.Contains(out, `"Show.S01E01.PROPER"`) {
		t.Errorf("job.get = %s, %v", out, err)
	}
	if _, err := call("reader", "kv.set", `{"key":"a","value":"b"}`); err != nil {
		t.Errorf("kv.set: %v", err)
	}
	if out, err := call("reader", "kv.get", `{"key":"a"}`); err != nil || !strings.Contains(out, `"b"`) {
		t.Errorf("kv.get = %s, %v", out, err)
	}
	for _, c := range []struct{ op, args, code string }{
		{"job.change", `{"id":"j1","change":{"priority":1}}`, CodeDenied},
		{"http.fetch", `{"url":"http://127.0.0.1/"}`, CodeDenied},
		{"settings.get", `{}`, CodeBadRequest},
		{"events", `{}`, CodeBadRequest},
		{"job.get", `{"id":""}`, CodeBadRequest},
	} {
		_, err := call("reader", c.op, c.args)
		var he *HostError
		if !errors.As(err, &he) || he.Code != c.code {
			t.Errorf("%s = %v, want %s", c.op, err, c.code)
		}
	}
	if len(e.jobs.appliedChanges()) != 0 {
		t.Errorf("a call without job.write changed a job")
	}
	if _, err := call("nope", "kv.get", `{"key":"a"}`); !errors.Is(err, ErrNoUI) {
		t.Errorf("unknown plugin: %v", err)
	}
	if _, err := e.mgr.Disable(ctx, "reader"); err != nil {
		t.Fatal(err)
	}
	if _, err := call("reader", "kv.get", `{"key":"a"}`); !errors.Is(err, ErrNoUI) {
		t.Errorf("a disabled plugin answers: %v", err)
	}
}

// TestPluginExampleUI: the example plugin of the SDK is a valid plugin with a page, a panel and a
// settings form, and what its manifest names is served. Fails if the example drifts from the
// manifest rules or its ui files go missing.
func TestPluginExampleUI(t *testing.T) {
	e := newEnv(t)
	m := NewManager(Options{Store: e.st, Dir: filepath.Join("..", "..", "sdk", "examples"), Jobs: e.jobs, Version: "1.0.0"})
	t.Cleanup(m.Close)
	ctx := context.Background()
	if err := m.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	info, _, err := m.Enable(ctx, "js-hello")
	if err != nil {
		t.Fatal(err)
	}
	if info.UI == nil || len(info.UI.Menu) != 1 || len(info.UI.Pages) != 1 || len(info.UI.Panels) != 1 || len(info.Settings) == 0 {
		t.Fatalf("the example has no ui or settings: %+v", info)
	}
	h := m.UIHandler("")
	for _, f := range []string{"index.html", "page.js", "panel.html", "panel.js", "gonzbd-ui.js"} {
		if w := uiGet(h, "/plugin-ui/js-hello/"+f, nil); w.Code != 200 || w.Body.Len() == 0 {
			t.Errorf("GET %s = %d", f, w.Code)
		}
	}
	if w := uiGet(h, "/plugin-ui/js-hello/index.js", nil); w.Code != http.StatusNotFound {
		t.Errorf("the plugin's own code is served: %d", w.Code)
	}
	v, err := m.Settings(ctx, "js-hello")
	if err != nil || v.Values["greeting"] != "New job" || v.Values["post_completed"] != true {
		t.Errorf("the example's settings = %+v, %v", v, err)
	}
}
