package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
