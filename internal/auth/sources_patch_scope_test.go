package auth

import (
	"net/http"
	"testing"

	"github.com/piwi3910/gonzo/internal/apikeys"
)

// TestPatchSourceRequiresAdmin: changing a source (GONZBD-305) needs the admin scope. A read-only, add-only,
// NZB-only, stream, widget or own-jobs credential is refused with 403 or 401; the main key, which is
// admin, is let through to the handler. Fails if the route is open to a lower scope or the document and
// the middleware disagree.
func TestPatchSourceRequiresAdmin(t *testing.T) {
	const path = "/api/v1/sources/server:1"
	if got := RequiredScope(http.MethodPatch, path); got != ScopeAdmin {
		t.Fatalf("PATCH %s requires %q, want admin", path, got)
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
	for name, key := range map[string]string{
		"read-only key": mk("sp-read", apikeys.ScopeReadOnly), "add-only key": mk("sp-add", apikeys.ScopeAddOnly),
		"NZB-only key": nzbKey, "stream key": mk("sp-stream", apikeys.ScopeStream),
		"widget key": mk("sp-widget", apikeys.ScopeWidget), "own-jobs key": mk("sp-own", apikeys.ScopeOwnJobs),
	} {
		for _, opt := range []func(*http.Request){withBearer(key), withAPIKey(key)} {
			if code := e.do("PATCH", path, `{"enabled":false}`, opt).Code; code != http.StatusForbidden && code != http.StatusUnauthorized {
				t.Errorf("%s: PATCH %s = %d, want 403", name, path, code)
			}
		}
	}
	mainKey, _ := repo.Get(ctx, apikeys.ScopeMain)
	if code := e.do("PATCH", path, `{"enabled":false}`, withBearer(mainKey)).Code; code == http.StatusForbidden || code == http.StatusUnauthorized {
		t.Errorf("the main key: PATCH %s = %d, want it allowed", path, code)
	}
}
