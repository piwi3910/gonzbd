package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestRequireFresh fails if a secret-revealing guard passes without the CSRF
// token, or for a session older than the window, or refuses a fresh one.
func TestRequireFresh(t *testing.T) {
	e := newEnv(t, Options{})
	cookie, csrf := e.setup()
	guarded := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e.svc.RequireFresh(w, r, FreshWindow) {
			w.WriteHeader(http.StatusOK)
		}
	})
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/reveal", guarded)
	h := e.svc.Middleware(mux)
	get := func(opts ...reqOpt) int {
		r := httptest.NewRequest("GET", "/api/v1/reveal", nil)
		r.Host = "gonzbd.test"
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
		t.Errorf("fresh session with CSRF = %d, want 200", got)
	}
	e.now = e.now.Add(FreshWindow + time.Minute)
	if got := get(withCookie(cookie), withCSRF(csrf)); got != http.StatusForbidden {
		t.Errorf("stale session = %d, want 403", got)
	}
}
