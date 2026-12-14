package auth

import (
	"context"
	"net/http"
	"testing"
)

type fakePluginKeys map[string]string // key -> scope; "id:<key>" is the plugin id

func (f fakePluginKeys) IdentifyPluginKey(_ context.Context, secret string) (id, name, prefix, scope string, ok bool, err error) {
	scope, ok = f[secret]
	return "p-" + secret[len(PluginKeyPrefix):], "Plugin", secret[:len(PluginKeyPrefix)+2], scope, ok, nil
}

// TestPluginKeyScope fails if a plugin's key reaches anything but the jobs, the
// queue and the history, if a read key can change them, if the key works as
// X-Api-Key or in the query string, or if the audit log does not name the plugin.
func TestPluginKeyScope(t *testing.T) {
	var calls []APICall
	e := newEnv(t, Options{
		PluginKeys: fakePluginKeys{"gzp_reader": "read", "gzp_writer": "write", "gzp_admin": "admin"},
		OnAPICall:  func(c APICall) { calls = append(calls, c) },
	})
	e.setup()
	code := func(key, method, path string) int {
		return e.do(method, path, "", withBearer(key)).Code
	}
	allowed := func(c int) bool { return c != http.StatusUnauthorized && c != http.StatusForbidden }

	// Read key: reads of jobs, queue and history; nothing that changes, nothing else.
	for _, p := range []string{"/api/v1/queue", "/api/v1/jobs/abc", "/api/v1/history"} {
		if c := code("gzp_reader", "GET", p); !allowed(c) {
			t.Errorf("read key GET %s = %d", p, c)
		}
	}
	for _, c := range []struct{ method, path string }{
		{"POST", "/api/v1/jobs/abc/pause"}, {"POST", "/api/v1/jobs"}, {"PATCH", "/api/v1/jobs/abc"}, {"PUT", "/api/v1/status"},
		{"GET", "/api/v1/settings/general"}, {"GET", "/api/v1/plugins"}, {"GET", "/api/v1/users"}, {"GET", "/api/v1/status"},
	} {
		if got := code("gzp_reader", c.method, c.path); allowed(got) {
			t.Errorf("read key %s %s = %d", c.method, c.path, got)
		}
	}
	// Write key: manages jobs, the queue and the history; nothing else.
	for _, c := range []struct{ method, path string }{
		{"POST", "/api/v1/jobs/abc/pause"}, {"PATCH", "/api/v1/jobs/abc"}, {"POST", "/api/v1/jobs"}, {"POST", "/api/v1/jobs/bulk"}, {"GET", "/api/v1/queue"},
	} {
		if got := code("gzp_writer", c.method, c.path); !allowed(got) {
			t.Errorf("write key %s %s = %d", c.method, c.path, got)
		}
	}
	for _, c := range []struct{ method, path string }{
		{"PUT", "/api/v1/status"}, {"POST", "/api/v1/plugins/x/enable"}, {"POST", "/api/v1/plugins/x/key"}, {"PUT", "/api/v1/history/retention"},
		{"GET", "/api/v1/settings/general"}, {"PUT", "/api/v1/categories/tv"}, {"GET", "/api/v1/users"}, {"POST", "/api/v1/me/tokens"},
	} {
		if got := code("gzp_writer", c.method, c.path); allowed(got) {
			t.Errorf("write key %s %s = %d", c.method, c.path, got)
		}
	}
	// A key that claims admin is not honoured: a plugin never gets more than write.
	if got := code("gzp_admin", "GET", "/api/v1/queue"); got != http.StatusUnauthorized {
		t.Errorf("an admin-scope plugin key = %d", got)
	}
	// Not through X-Api-Key, not in the query string, and not unknown.
	if got := e.do("GET", "/api/v1/queue", "", withAPIKey("gzp_reader")).Code; got != http.StatusUnauthorized {
		t.Errorf("X-Api-Key = %d", got)
	}
	if got := e.do("GET", "/api/v1/queue?token=gzp_reader", "").Code; got != http.StatusUnauthorized {
		t.Errorf("query string = %d", got)
	}
	if got := code("gzp_nobody", "GET", "/api/v1/queue"); got != http.StatusUnauthorized {
		t.Errorf("unknown key = %d", got)
	}
	// The audit trail names the plugin and the key.
	var seen bool
	for _, c := range calls {
		if c.Credential.Kind == "plugin" && c.Credential.ID == "p-writer" && c.Method == "POST" && c.Path == "/api/v1/jobs/abc/pause" && !c.Denied {
			seen = true
			if got := c.Credential.Describe(); got == "" {
				t.Error("no description")
			}
		}
	}
	if !seen {
		t.Errorf("the plugin's call is not in the audit trail: %+v", calls)
	}
}
