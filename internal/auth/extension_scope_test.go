package auth

import (
	"net/http"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

// TestExtensionKeyScope fails when a key the browser extension is documented to take (an NZB-only
// key or a per-app key with the add scope, GONZBD-255) cannot make a call the extension makes,
// or when a key reaches a call the extension never makes. The extension calls:
//
//	POST /api/v1/jobs/check-duplicates  the connection test (stores nothing)
//	GET  /api/v1/categories             the category submenu (an NZB-only key sees 403 and the
//	                                    extension then offers no category choice)
//	POST /api/v1/jobs                   one link
//	POST /api/v1/jobs/links             several links, magnet and .torrent links
//
// The calls go through the real middleware; the routes behind it are stubs, so a 404 from the mux
// means the key was let through.
func TestExtensionKeyScope(t *testing.T) {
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
	addOnly, readOnly, ownJobs := mk("ext-add", apikeys.ScopeAddOnly), mk("ext-read", apikeys.ScopeReadOnly), mk("ext-own", apikeys.ScopeOwnJobs)

	type call struct{ method, path string }
	check := call{"POST", "/api/v1/jobs/check-duplicates"}
	categories := call{"GET", "/api/v1/categories"}
	one := call{"POST", "/api/v1/jobs"}
	links := call{"POST", "/api/v1/jobs/links"}
	cases := []struct {
		name  string
		key   string
		call  call
		allow bool
	}{
		{"NZB-only key tests the connection", nzbKey, check, true},
		{"NZB-only key adds one link", nzbKey, one, true},
		{"NZB-only key adds a link list", nzbKey, links, true},
		{"NZB-only key cannot list categories", nzbKey, categories, false},
		{"NZB-only key cannot read the queue", nzbKey, call{"GET", "/api/v1/queue"}, false},
		{"NZB-only key cannot change settings", nzbKey, call{"PUT", "/api/v1/settings/general"}, false},

		{"add-only key tests the connection", addOnly, check, true},
		{"add-only key adds one link", addOnly, one, true},
		{"add-only key adds a link list", addOnly, links, true},
		{"add-only key lists categories", addOnly, categories, true},
		{"add-only key cannot change a category", addOnly, call{"PUT", "/api/v1/categories/tv"}, false},
		{"add-only key cannot change settings", addOnly, call{"PUT", "/api/v1/settings/general"}, false},

		{"read-only key cannot add", readOnly, one, false},
		{"read-only key cannot add a link list", readOnly, links, false},
		{"read-only key cannot test the connection", readOnly, check, false},

		{"own-jobs key adds a link list", ownJobs, links, true},
		{"own-jobs key cannot list categories", ownJobs, categories, false},
	}
	for _, c := range cases {
		for _, via := range []string{"Authorization", APIKeyHeader} {
			opt := withBearer(c.key)
			if via == APIKeyHeader {
				opt = withAPIKey(c.key)
			}
			got := e.do(c.call.method, c.call.path, "", opt).Code
			refused := got == http.StatusForbidden || got == http.StatusUnauthorized
			if refused == c.allow {
				t.Errorf("%s via %s: %s %s = %d, want it %s", c.name, via, c.call.method, c.call.path, got, map[bool]string{true: "allowed", false: "refused"}[c.allow])
			}
		}
	}

	// The extension sends the key in a header only: in the query string it is never accepted.
	if got := e.do("POST", "/api/v1/jobs?apikey="+nzbKey, "").Code; got != http.StatusUnauthorized {
		t.Errorf("key in the query string = %d, want 401", got)
	}
}
