package sabapi

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

// Fails if a stream or mcp key can call any mode of the SABnzbd API, or a widget key calls one
// beyond the read modes of a dashboard tile.
func TestStreamAndMCPKeysRefusedOnSABnzbdAPI(t *testing.T) {
	for _, sc := range []apikeys.Scope{apikeys.ScopeStream, apikeys.ScopeMCP, apikeys.ScopeMetrics} {
		for _, mode := range []string{"queue", "history", "version", "auth", "addurl", "addfile", "pause", "get_config"} {
			if permitted(sc, mode, "") {
				t.Errorf("a %s key may call mode=%s", sc, mode)
			}
		}
	}
	for _, mode := range []string{"addurl", "pause", "get_config", "delete"} {
		if permitted(apikeys.ScopeWidget, mode, "") {
			t.Errorf("a widget key may call mode=%s", mode)
		}
	}
}
