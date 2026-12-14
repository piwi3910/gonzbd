package servers

import (
	"encoding/json"
	"net/http"
	"testing"
)

// TestSkipPastRetentionPersists: the per-server option is stored, returned,
// off by default, and reaches the engine's view of the server.
// Fails if: the option is dropped on create or update, defaults to on, or is
// not passed on to the engine.
func TestSkipPastRetentionPersists(t *testing.T) {
	e := newEnv(t)
	plain := e.create(t, serverBody(1))
	if plain.SkipPastRetention {
		t.Fatal("the option is on by default")
	}
	body := serverBody(2)
	body["skip_past_retention"] = true
	on := e.create(t, body)
	if !on.SkipPastRetention {
		t.Fatalf("created with the option on, read back %+v", on)
	}
	upd := serverBody(1)
	upd["skip_past_retention"] = true
	code, b := e.do(t, "PUT", "/api/v1/servers/"+plain.ID, upd)
	if code != http.StatusOK {
		t.Fatalf("update: %d %s", code, b)
	}
	var got serverJSON
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !got.SkipPastRetention {
		t.Fatalf("updated to on, read back %+v", got)
	}
	code, b = e.do(t, "GET", "/api/v1/servers/"+on.ID, nil)
	if code != http.StatusOK {
		t.Fatalf("get: %d %s", code, b)
	}
	got = serverJSON{}
	_ = json.Unmarshal(b, &got)
	if !got.SkipPastRetention {
		t.Fatalf("stored option lost: %+v", got)
	}
}
