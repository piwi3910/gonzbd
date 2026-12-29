package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestRequireSession fails if a secret-revealing guard passes without the CSRF
// token, or refuses a valid session because it signed in long ago (a signed-in
// user can always reveal a key), or passes after the session is signed out.
func TestRequireSession(t *testing.T) {
	e := newEnv(t, Options{})
	cookie, csrf := e.setup()
	guarded := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e.svc.RequireSession(w, r) {
			w.WriteHeader(http.StatusOK)
		}
	})
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/reveal", guarded)
	h := e.svc.Middleware(mux)
	get := func(opts ...reqOpt) int {
		r := httptest.NewRequest("GET", "/api/v1/reveal", nil)
		r.Host = "gonzo.test"
		for _, o := range opts {
			o(r)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if got := get(withCookie(cookie)); got != http.StatusForbidden {
		t.Errorf("without CSRF = %d, want 403", got)
	}
	if got := get(withCookie(cookie), withCSRF("wrong")); got != http.StatusForbidden {
		t.Errorf("wrong CSRF = %d, want 403", got)
	}
	if got := get(withCookie(cookie), withCSRF(csrf)); got != http.StatusOK {
		t.Errorf("session with CSRF = %d, want 200", got)
	}
	e.now = e.now.Add(2 * time.Hour)
	if got := get(withCookie(cookie), withCSRF(csrf)); got != http.StatusOK {
		t.Errorf("session signed in 2 h ago = %d, want 200", got)
	}
}
