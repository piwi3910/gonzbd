package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// TestHandlerFallsBackToIndex fails if client-side routes 404 instead of
// receiving the SPA entry point (or the not-built notice in a bare checkout).
func TestHandlerFallsBackToIndex(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/queue/123", nil))
	if rec.Code != http.StatusOK && rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 200 (built) or 503 (not built)", rec.Code)
	}
}

// TestServiceWorkerServedAtRoot fails if the push service worker is not
// served as JavaScript from the root and uncached, or if a missing worker
// falls back to index.html (a browser refuses to register HTML as a script).
func TestServiceWorkerServedAtRoot(t *testing.T) {
	h := handler(fstest.MapFS{
		"index.html": {Data: []byte("<html></html>")},
		"sw.js":      {Data: []byte("self.addEventListener('push', () => {});")},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sw.js", nil))
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("sw.js: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	if !strings.Contains(rec.Body.String(), "push") {
		t.Errorf("body = %q", rec.Body)
	}
}

// TestAppPolicyLimitsFrames fails if the app's pages (the entry point, a client-side route, a
// file) stop carrying a policy that lets a frame load only gonzbd's own addresses: a plugin page
// could then navigate its frame to another site and keep the trust of the bridge.
func TestAppPolicyLimitsFrames(t *testing.T) {
	h := handler(fstest.MapFS{
		"index.html": {Data: []byte("<html></html>")},
		"app.js":     {Data: []byte("1")},
	})
	for _, path := range []string{"/", "/queue/123", "/app.js"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		csp := rec.Header().Get("Content-Security-Policy")
		for _, want := range []string{"frame-src 'self'", "child-src 'self'"} {
			if !strings.Contains(csp, want) {
				t.Errorf("%s: policy %q lacks %q", path, csp, want)
			}
		}
		if strings.Contains(csp, "default-src") || strings.Contains(csp, "script-src") {
			t.Errorf("%s: policy %q limits more than frames", path, csp)
		}
	}
}
