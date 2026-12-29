package auth

import (
	"net/http"
	"testing"
)

// TestIndexerSearchScopes: a credential that may only read can search the
// indexers, a write credential can add or health-check a result, and managing
// indexers (which stores their keys) or importing from Prowlarr needs admin.
// Fails if a read token cannot search, a read token can add a result, or a
// write token can change an indexer or read a Prowlarr with the stored key.
func TestIndexerSearchScopes(t *testing.T) {
	for _, c := range []struct {
		method, path string
		read, write  bool
	}{
		{http.MethodGet, "/api/v1/indexers", true, true},
		{http.MethodGet, "/api/v1/indexers/search", true, true},
		{http.MethodGet, "/api/v1/indexers/results/cached", true, true},
		{http.MethodPost, "/api/v1/indexers/results/abc/add", false, true},
		{http.MethodPost, "/api/v1/indexers/results/abc/health", false, true},
		{http.MethodPost, "/api/v1/indexers", false, false},
		{http.MethodPut, "/api/v1/indexers/abc", false, false},
		{http.MethodDelete, "/api/v1/indexers/abc", false, false},
		{http.MethodPost, "/api/v1/indexers/abc/test", false, false},
		{http.MethodPost, "/api/v1/indexers/test", false, false},
		{http.MethodPost, "/api/v1/indexers/prowlarr/list", false, false},
		{http.MethodPost, "/api/v1/indexers/prowlarr/import", false, false},
	} {
		if got := levelAllows(LevelRead, c.method, c.path); got != c.read {
			t.Errorf("read level %s %s = %v, want %v", c.method, c.path, got, c.read)
		}
		if got := levelAllows(LevelWrite, c.method, c.path); got != c.write {
			t.Errorf("write level %s %s = %v, want %v", c.method, c.path, got, c.write)
		}
		if !levelAllows(LevelAdmin, c.method, c.path) {
			t.Errorf("admin level %s %s refused", c.method, c.path)
		}
	}
}
