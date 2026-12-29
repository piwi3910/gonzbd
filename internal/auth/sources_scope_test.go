package auth

import (
	"net/http"
	"testing"

	"github.com/piwi3910/gonzo/internal/apikeys"
)

// TestSourcesRequireReadScope: the list of sources (GONZBD-304) needs the read scope. A credential that
// reads may call it; one that only adds, streams, shows the widget or sends NZBs is refused with 403, and
// no credential changes a source through it. Fails if the call is open to a key without the read scope,
// if a read-only key is refused, or if a write method is allowed on it.
func TestSourcesRequireReadScope(t *testing.T) {
	const path = "/api/v1/sources"
	if got := RequiredScope(http.MethodGet, path); got != ScopeRead {
		t.Fatalf("GET %s requires %q, want read", path, got)
	}
	e, repo := newKeyEnv(t, Options{})
	e.setup()
	ctx := t.Context()
	nzbKey, _ := repo.Get(ctx, apikeys.ScopeNZB)
	mk := func(name string, sc apikeys.Scope) string {
		_, key, err := repo.CreateClient(ctx, name, sc)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	for _, c := range []struct {
		name  string
		key   string
		allow bool
	}{
		{"read-only key", mk("src-read", apikeys.ScopeReadOnly), true},
		{"add-only key (it reads too)", mk("src-add", apikeys.ScopeAddOnly), true},
		{"NZB-only key", nzbKey, false},
		{"stream key", mk("src-stream", apikeys.ScopeStream), false},
		{"widget key", mk("src-widget", apikeys.ScopeWidget), false},
		{"own-jobs key", mk("src-own", apikeys.ScopeOwnJobs), false},
	} {
		for _, via := range []string{"Authorization", APIKeyHeader} {
			opt := withBearer(c.key)
			if via == APIKeyHeader {
				opt = withAPIKey(c.key)
			}
			code := e.do("GET", path, "", opt).Code
			if c.allow && (code == http.StatusForbidden || code == http.StatusUnauthorized) {
				t.Errorf("%s via %s: GET %s = %d, want it allowed", c.name, via, path, code)
			}
			if !c.allow && code != http.StatusForbidden && code != http.StatusUnauthorized {
				t.Errorf("%s via %s: GET %s = %d, want 403", c.name, via, path, code)
			}
		}
	}
	// No credential below admin writes through the list.
	ro := mk("src-read2", apikeys.ScopeReadOnly)
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		if code := e.do(m, path, "", withBearer(ro)).Code; code != http.StatusForbidden && code != http.StatusUnauthorized {
			t.Errorf("a read-only key %s %s = %d, want 403", m, path, code)
		}
	}
}
