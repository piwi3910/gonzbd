package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

const testPW = "correct horse battery"

type env struct {
	t   *testing.T
	st  *store.Store
	svc *Service
	h   http.Handler
	now time.Time
}

func newEnv(t *testing.T, o Options) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{t: t, st: st, now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	o.Now = func() time.Time { return e.now }
	e.svc = New(st, o)
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	for _, p := range []string{"/api/v1/queue", "/api/v1/events", "/healthz/live", "/api", "/",
		"/api/v1/jobs", "/api/v1/status", "/api/v1/history", "/api/v1/settings/general", "/api/v1/jobs/check-duplicates"} {
		mux.Handle(p, ok)
	}
	mux.Handle("POST /api/v1/queue", ok)
	e.h = e.svc.Middleware(mux)
	return e
}

type reqOpt func(*http.Request)

func withOrigin(o string) reqOpt { return func(r *http.Request) { r.Header.Set("Origin", o) } }
func withCSRF(tok string) reqOpt { return func(r *http.Request) { r.Header.Set(CSRFHeader, tok) } }
func withCookie(c *http.Cookie) reqOpt {
	return func(r *http.Request) { r.AddCookie(c) }
}

func (e *env) do(method, target, body string, opts ...reqOpt) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = "gonzbd.test"
	r.RemoteAddr = "192.0.2.1:5555"
	for _, o := range opts {
		o(r)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

const sameOrigin = "http://gonzbd.test"

func (e *env) setup() (*http.Cookie, string) {
	e.t.Helper()
	w := e.do("POST", "/api/v1/auth/setup", `{"username":"admin","password":"`+testPW+`"}`, withOrigin(sameOrigin))
	if w.Code != 200 {
		e.t.Fatalf("setup = %d %s", w.Code, w.Body)
	}
	return cookieAndCSRF(e.t, w)
}

func cookieAndCSRF(t *testing.T, w *httptest.ResponseRecorder) (*http.Cookie, string) {
	t.Helper()
	var resp sessionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == CookieName {
			return c, resp.CSRFToken
		}
	}
	t.Fatal("no session cookie")
	return nil, ""
}

func want(t *testing.T, w *httptest.ResponseRecorder, code int) {
	t.Helper()
	if w.Code != code {
		t.Fatalf("status = %d, want %d (body %s)", w.Code, code, w.Body)
	}
}

func TestUIAuthRequired(t *testing.T) {
	e := newEnv(t, Options{})
	ck, _ := e.setup()
	// Dropping the session check for any /api/v1 path would make these 200.
	for _, p := range []string{"/api/v1/queue", "/api/v1/events"} {
		w := e.do("GET", p, "")
		want(t, w, 401)
		if !strings.Contains(w.Body.String(), `"authentication required"`) {
			t.Fatalf("%s body = %s", p, w.Body)
		}
		want(t, e.do("GET", p, "", withCookie(ck)), 200)
	}
	// Gating non-API paths (UI, probes, SABnzbd /api) would make these 401.
	for _, p := range []string{"/healthz/live", "/", "/api?mode=version", "/api"} {
		want(t, e.do("GET", p, ""), 200)
	}
	// A bogus cookie is not a session.
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(&http.Cookie{Name: CookieName, Value: "nope", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})), 401)
}

func TestCSRFProtection(t *testing.T) {
	e := newEnv(t, Options{TrustedOrigins: []string{"https://proxy.example"}})
	ck, csrf := e.setup()
	post := func(opts ...reqOpt) int {
		return e.do("POST", "/api/v1/queue", "{}", append([]reqOpt{withCookie(ck)}, opts...)...).Code
	}
	// Skipping the CSRF header check makes this 200.
	if c := post(withOrigin(sameOrigin)); c != 403 {
		t.Fatalf("no token = %d", c)
	}
	// Comparing against anything but the session's token makes this 200.
	if c := post(withOrigin(sameOrigin), withCSRF("wrong")); c != 403 {
		t.Fatalf("wrong token = %d", c)
	}
	// Skipping the origin check makes these 200.
	if c := post(withOrigin("http://evil.example"), withCSRF(csrf)); c != 403 {
		t.Fatalf("cross origin = %d", c)
	}
	if c := post(withCSRF(csrf)); c != 403 {
		t.Fatalf("no origin/referer = %d", c)
	}
	// Ignoring Referer when Origin is absent would make this 403.
	if c := post(func(r *http.Request) { r.Header.Set("Referer", sameOrigin+"/queue") }, withCSRF(csrf)); c != 200 {
		t.Fatalf("same-origin referer = %d", c)
	}
	if c := post(func(r *http.Request) { r.Header.Set("Referer", "http://evil.example/") }, withCSRF(csrf)); c != 403 {
		t.Fatalf("cross referer = %d", c)
	}
	if c := post(withOrigin(sameOrigin), withCSRF(csrf)); c != 200 {
		t.Fatalf("valid = %d", c)
	}
	// Ignoring TrustedOrigins makes this 403.
	if c := post(withOrigin("https://proxy.example"), withCSRF(csrf)); c != 200 {
		t.Fatalf("trusted origin = %d", c)
	}
	// Login has no session yet but still needs the origin check.
	body := `{"username":"admin","password":"` + testPW + `"}`
	want(t, e.do("POST", "/api/v1/auth/login", body, withOrigin("http://evil.example")), 403)
	want(t, e.do("POST", "/api/v1/auth/login", body), 403)
	want(t, e.do("POST", "/api/v1/auth/login", body, withOrigin(sameOrigin)), 200)
	// GET needs no token.
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(ck)), 200)
}

func TestFirstRunRequiresSetup(t *testing.T) {
	e := newEnv(t, Options{})
	// Letting API routes through before a user exists makes these 200.
	for _, p := range []string{"/api/v1/queue", "/api/v1/events"} {
		w := e.do("GET", p, "")
		want(t, w, 403)
		if !strings.Contains(w.Body.String(), `"setup required"`) {
			t.Fatalf("body = %s", w.Body)
		}
	}
	want(t, e.do("POST", "/api/v1/auth/login", `{}`, withOrigin(sameOrigin)), 403)
	// Non-API paths stay open.
	want(t, e.do("GET", "/healthz/live", ""), 200)

	w := e.do("GET", "/api/v1/auth/session", "")
	want(t, w, 200)
	var s sessionResponse
	_ = json.Unmarshal(w.Body.Bytes(), &s)
	if !s.SetupRequired || s.Authenticated {
		t.Fatalf("session = %+v", s)
	}

	// Short passwords are refused.
	want(t, e.do("POST", "/api/v1/auth/setup", `{"username":"a","password":"short"}`, withOrigin(sameOrigin)), 400)
	// Setup needs the origin check too.
	want(t, e.do("POST", "/api/v1/auth/setup", `{"username":"a","password":"`+testPW+`"}`, withOrigin("http://evil.example")), 403)

	ck, _ := e.setup()
	// A second setup must not overwrite the admin: removing the guard makes this 200.
	want(t, e.do("POST", "/api/v1/auth/setup", `{"username":"x","password":"`+testPW+`"}`, withOrigin(sameOrigin)), 409)
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(ck)), 200)
}

func TestSessionTokenStoredHashed(t *testing.T) {
	e := newEnv(t, Options{SecureCookie: true})
	ck, _ := e.setup()
	// Storing the raw token (or no hash) makes this fail.
	var stored string
	if err := e.st.Read().QueryRow(`SELECT token_hash FROM auth_sessions`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == ck.Value || stored != hashToken(ck.Value) || len(stored) != 64 {
		t.Fatalf("stored %q for cookie %q", stored, ck.Value)
	}
	// Dropping any cookie attribute makes this fail.
	if !ck.HttpOnly || !ck.Secure || ck.SameSite != http.SameSiteLaxMode || ck.Path != "/" {
		t.Fatalf("cookie attrs = %+v", ck)
	}
	var hash string
	if err := e.st.Read().QueryRow(`SELECT password_hash FROM users`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hash, testPW) || !strings.HasPrefix(hash, "$argon2id$v=19$m=7168,t=5,p=1$") {
		t.Fatalf("hash = %q", hash)
	}
}

func TestLoginRateLimit(t *testing.T) {
	e := newEnv(t, Options{})
	e.setup()
	bad := `{"username":"admin","password":"wrong password"}`
	good := `{"username":"admin","password":"` + testPW + `"}`
	login := func(body string) int {
		return e.do("POST", "/api/v1/auth/login", body, withOrigin(sameOrigin)).Code
	}
	// A different threshold or a missing counter changes these codes.
	for i := 0; i < 5; i++ {
		if c := login(bad); c != 401 {
			t.Fatalf("attempt %d = %d", i, c)
		}
	}
	// Even the right password is refused while blocked.
	if c := login(good); c != 429 {
		t.Fatalf("blocked = %d", c)
	}
	// The account is blocked from every address; an address that only
	// guessed at other accounts is not.
	from := func(addr, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
		r.Host, r.RemoteAddr = "gonzbd.test", addr
		r.Header.Set("Origin", sameOrigin)
		w := httptest.NewRecorder()
		e.h.ServeHTTP(w, r)
		return w
	}
	want(t, from("192.0.2.99:1", good), 429)
	want(t, from("192.0.2.99:1", `{"username":"other","password":"x"}`), 401)
	// The block must expire.
	e.now = e.now.Add(5*time.Minute + time.Second)
	if c := login(good); c != 200 {
		t.Fatalf("after block = %d", c)
	}
}

func TestLoginGenericErrorAndLogout(t *testing.T) {
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	a := e.do("POST", "/api/v1/auth/login", `{"username":"nobody","password":"`+testPW+`"}`, withOrigin(sameOrigin))
	b := e.do("POST", "/api/v1/auth/login", `{"username":"admin","password":"wrong password"}`, withOrigin(sameOrigin))
	// Distinguishing unknown user from bad password makes these differ.
	if a.Code != 401 || a.Body.String() != b.Body.String() {
		t.Fatalf("a=%d %s b=%d %s", a.Code, a.Body, b.Code, b.Body)
	}
	want(t, e.do("POST", "/api/v1/auth/logout", "", withCookie(ck), withOrigin(sameOrigin), withCSRF(csrf)), 200)
	// Logout that leaves the session row behind makes this 200.
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(ck)), 401)
}

func TestSessionSlidingExpiry(t *testing.T) {
	e := newEnv(t, Options{SessionTTL: time.Hour})
	ck, _ := e.setup()
	// Not sliding: the session would expire 1h after login.
	e.now = e.now.Add(45 * time.Minute)
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(ck)), 200)
	e.now = e.now.Add(45 * time.Minute)
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(ck)), 200)
	// Never expiring makes this 200.
	e.now = e.now.Add(2 * time.Hour)
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(ck)), 401)
}

func TestChangePassword(t *testing.T) {
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	other := e.do("POST", "/api/v1/auth/login", `{"username":"admin","password":"`+testPW+`"}`, withOrigin(sameOrigin))
	otherCk, _ := cookieAndCSRF(t, other)
	change := func(cur, nw string) int {
		return e.do("POST", "/api/v1/auth/password", `{"currentPassword":"`+cur+`","newPassword":"`+nw+`"}`,
			withCookie(ck), withOrigin(sameOrigin), withCSRF(csrf)).Code
	}
	// Not verifying the current password makes this 200.
	if c := change("wrong password", "new password 1"); c != 403 {
		t.Fatalf("wrong current = %d", c)
	}
	if c := change(testPW, "short"); c != 400 {
		t.Fatalf("short = %d", c)
	}
	if c := change(testPW, "new password 1"); c != 200 {
		t.Fatalf("change = %d", c)
	}
	// Keeping other sessions alive after a password change makes this 200.
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(otherCk)), 401)
	want(t, e.do("GET", "/api/v1/queue", "", withCookie(ck)), 200)
	want(t, e.do("POST", "/api/v1/auth/login", `{"username":"admin","password":"`+testPW+`"}`, withOrigin(sameOrigin)), 401)
	want(t, e.do("POST", "/api/v1/auth/login", `{"username":"admin","password":"new password 1"}`, withOrigin(sameOrigin)), 200)
}

func TestBasePath(t *testing.T) {
	e := newEnv(t, Options{BasePath: "/gonzbd"})
	// Ignoring BasePath would let the prefixed API through unauthenticated.
	want(t, e.do("GET", "/gonzbd/api/v1/queue", ""), 403)
	want(t, e.do("GET", "/gonzbd/healthz/live", ""), 200)
}
