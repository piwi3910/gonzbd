package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/plugins"
	"github.com/piwi3910/gonzo/internal/store"
)

// levelMux registers the routes of the API with the level of a signed-in account on every
// request, for tests that run the handlers without the auth middleware.
type levelMux struct {
	*http.ServeMux
	level auth.Level
}

func (m levelMux) Handle(pattern string, h http.Handler) {
	m.ServeMux.Handle(pattern, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(auth.WithLevel(r.Context(), m.level)))
	}))
}

// TestPluginBridgeRoles: a plugin's page runs as the account that is signed in. A viewer, and a
// token that only reads, run the operations that read; the ones that change something (a job, the
// plugin's storage, a request to a host) are refused them with reason read_only. An admin and a
// write token run both, the capability check of the plugin still applies to all, and nobody
// signed out reaches the bridge. Fails if a read-only account changes something through a page,
// or if a read operation is refused to an account that may read.
func TestPluginBridgeRoles(t *testing.T) {
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "roles.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := filepath.Join(t.TempDir(), "plugins")
	if err := os.MkdirAll(filepath.Join(dir, "roles", "ui"), 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `{"id":"roles","name":"Roles","version":"1.0.0","kind":"js","entry":"index.js",
"capabilities":["kv","log","job.read","ui"],
"ui":{"pages":[{"id":"main","title":{"en":"Main"},"entry":"index.html"}]}}`
	for name, body := range map[string]string{"gonzo-plugin.json": manifest, "index.js": "function onEvent(){}", "ui/index.html": "<p>x</p>"} {
		if err := os.WriteFile(filepath.Join(dir, "roles", filepath.FromSlash(name)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m := plugins.NewManager(plugins.Options{Store: st, Dir: dir, Jobs: apiJobs{}, Version: "1.0.0", AllowUnsigned: func(context.Context) bool { return true }})
	t.Cleanup(m.Close)
	authSvc := auth.New(st, auth.Options{})
	mux := http.NewServeMux()
	authSvc.Routes(mux)
	New(Options{Store: st, Jobs: job.NewRepo(st), Plugins: m}).Routes(mux)
	h := authSvc.Middleware(mux)

	type login struct {
		cookie *http.Cookie
		csrf   string
		bearer string
	}
	do := func(who login, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host, r.RemoteAddr = "gonzo.test", "192.0.2.1:5555"
		r.Header.Set("Origin", "http://gonzo.test")
		switch {
		case who.bearer != "":
			r.Header.Set("Authorization", "Bearer "+who.bearer)
		case who.cookie != nil:
			r.AddCookie(who.cookie)
			r.Header.Set(auth.CSRFHeader, who.csrf)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	session := func(w *httptest.ResponseRecorder) login {
		t.Helper()
		if w.Code != http.StatusOK {
			t.Fatalf("sign-in = %d %s", w.Code, w.Body)
		}
		var s struct{ CSRFToken string }
		_ = json.Unmarshal(w.Body.Bytes(), &s)
		for _, c := range w.Result().Cookies() {
			if c.Name == auth.CookieName {
				return login{cookie: c, csrf: s.CSRFToken}
			}
		}
		t.Fatal("no session cookie")
		return login{}
	}
	const pw = "correct horse battery"
	admin := session(do(login{}, "POST", "/api/v1/auth/setup", `{"username":"root","password":"`+pw+`"}`))
	if w := do(admin, "POST", "/api/v1/users", `{"username":"guest","password":"`+pw+`","role":"viewer"}`); w.Code != http.StatusCreated {
		t.Fatalf("create viewer = %d %s", w.Code, w.Body)
	}
	viewer := session(do(login{}, "POST", "/api/v1/auth/login", `{"username":"guest","password":"`+pw+`"}`))
	token := func(scope string) login {
		w := do(admin, "POST", "/api/v1/me/tokens", `{"name":"`+scope+`","scope":"`+scope+`"}`)
		var out struct {
			Token string `json:"token"`
		}
		if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Token == "" {
			t.Fatalf("%s token = %d %s", scope, w.Code, w.Body)
		}
		return login{bearer: out.Token}
	}
	readToken, writeToken := token("read"), token("write")

	if w := do(admin, "POST", "/api/v1/plugins/rescan", ""); w.Code != http.StatusOK {
		t.Fatalf("rescan = %d %s", w.Code, w.Body)
	}
	if w := do(admin, "POST", "/api/v1/plugins/roles/enable", ""); w.Code != http.StatusOK {
		t.Fatalf("enable = %d %s", w.Code, w.Body)
	}

	call := func(who login, op, args string) (int, string) {
		w := do(who, "POST", "/api/v1/plugins/roles/bridge", `{"op":"`+op+`","args":`+args+`}`)
		var e struct {
			Reason string `json:"reason"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &e)
		return w.Code, e.Reason
	}
	reads := map[string]string{
		"kv.get":      `{"key":"a"}`,
		"kv.list":     `{}`,
		"log":         `{"level":"info","msg":"hello"}`,
		"job.get":     `{"id":"j"}`,
		"plugin.info": `{}`,
	}
	writes := map[string]string{
		"kv.set":     `{"key":"a","value":"b"}`,
		"kv.delete":  `{"key":"a"}`,
		"job.change": `{"id":"j","change":{"priority":1}}`,
		"http.fetch": `{"url":"https://example.org/"}`,
	}
	for who, l := range map[string]login{"viewer": viewer, "read token": readToken} {
		for op, args := range reads {
			if code, reason := call(l, op, args); code != http.StatusOK {
				t.Errorf("%s: %s = %d %s, want it to run", who, op, code, reason)
			}
		}
		for op, args := range writes {
			if code, reason := call(l, op, args); code != http.StatusForbidden || reason != "read_only" {
				t.Errorf("%s: %s = %d %q, want 403 read_only", who, op, code, reason)
			}
		}
	}
	for who, l := range map[string]login{"admin": admin, "write token": writeToken} {
		for op, args := range reads {
			if code, reason := call(l, op, args); code != http.StatusOK {
				t.Errorf("%s: %s = %d %s, want it to run", who, op, code, reason)
			}
		}
		if code, reason := call(l, "kv.set", writes["kv.set"]); code != http.StatusOK {
			t.Errorf("%s: kv.set = %d %s, want it to run", who, code, reason)
		}
		// The plugin's own capabilities still decide: it declared neither job.write nor http.
		for _, op := range []string{"job.change", "http.fetch"} {
			if code, reason := call(l, op, writes[op]); code != http.StatusForbidden || reason != plugins.CodeDenied {
				t.Errorf("%s: %s = %d %q, want 403 %s", who, op, code, reason, plugins.CodeDenied)
			}
		}
	}
	// Nobody signed out, and a name that is none of the bridge's is a write.
	if code, _ := call(login{}, "kv.get", reads["kv.get"]); code != http.StatusUnauthorized {
		t.Errorf("signed out = %d, want 401", code)
	}
	if code, reason := call(viewer, "settings.get", `{}`); code != http.StatusForbidden || reason != "read_only" {
		t.Errorf("viewer: an unknown operation = %d %q, want 403 read_only", code, reason)
	}
	if !plugins.UIOpWrites("job.change") || plugins.UIOpWrites("kv.get") || !plugins.UIOpWrites("nope") {
		t.Error("UIOpWrites does not tell reading from writing")
	}
}
