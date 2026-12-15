package auth

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

// TestStreamWidgetMCPScopesStayApart fails when the stream, widget or mcp key scope reaches a
// call that belongs to another of them: a stream key may call the stream endpoints of a job and
// nothing else, a widget key only GET /api/v1/widget, and an mcp key nothing on the native API
// (it reads through /mcp, which TestMCPAuthorization covers). The SABnzbd API refuses all three
// by its own scope table.
func TestStreamWidgetMCPScopesStayApart(t *testing.T) {
	streamPaths := []string{
		"/api/v1/jobs/j1/stream", "/api/v1/jobs/j1/stream/file", "/api/v1/jobs/j1/stream-link", "/api/v1/jobs/j1/stream-playlist",
	}
	otherPaths := []string{
		"/api/v1/widget", "/api/v1/queue", "/api/v1/jobs", "/api/v1/jobs/j1", "/api/v1/history", "/api/v1/status",
		"/api/v1/settings/mcp", "/api/v1/settings/general", "/api/v1/metrics", "/mcp", "/api/v1/users",
	}
	for _, p := range streamPaths {
		if !keyAllows(apikeys.ScopeStream, "GET", p) {
			t.Errorf("a stream key is refused GET %s", p)
		}
		if keyAllows(apikeys.ScopeStream, "POST", p) || keyAllows(apikeys.ScopeStream, "DELETE", p) {
			t.Errorf("a stream key may write to %s", p)
		}
		for _, sc := range []apikeys.Scope{apikeys.ScopeWidget, apikeys.ScopeMCP, apikeys.ScopeMetrics} {
			if keyAllows(sc, "GET", p) {
				t.Errorf("a %s key reaches the stream endpoint %s", sc, p)
			}
		}
	}
	for _, p := range otherPaths {
		if keyAllows(apikeys.ScopeStream, "GET", p) {
			t.Errorf("a stream key reaches GET %s", p)
		}
		if keyAllows(apikeys.ScopeMCP, "GET", p) || keyAllows(apikeys.ScopeMCP, "POST", p) {
			t.Errorf("an mcp key reaches %s on the native API", p)
		}
		if p != "/api/v1/widget" && keyAllows(apikeys.ScopeWidget, "GET", p) {
			t.Errorf("a widget key reaches GET %s", p)
		}
	}
	if !keyAllows(apikeys.ScopeWidget, "GET", "/api/v1/widget") {
		t.Error("a widget key is refused GET /api/v1/widget")
	}
	if keyAllows(apikeys.ScopeWidget, "POST", "/api/v1/widget") {
		t.Error("a widget key may POST to the widget endpoint")
	}
}
