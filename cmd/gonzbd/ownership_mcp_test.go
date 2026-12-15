package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestMCPShowsOnlyOwnJobs fails when the MCP endpoint answers a user's token, or a per-app key a
// user owns, with another owner's job, or shows a user the server's folders.
func TestMCPShowsOnlyOwnJobs(t *testing.T) {
	f := newOwnFixture(t)
	if code := f.admin.json("PUT", "/api/v1/settings/mcp", map[string]any{"enabled": true}, nil); code >= 300 {
		t.Fatalf("enable MCP = %d", code)
	}
	var tok struct {
		Token string `json:"token"`
	}
	if code := f.alice.json("POST", "/api/v1/me/tokens", map[string]string{"name": "assistant", "scope": "read"}, &tok); code != http.StatusCreated {
		t.Fatalf("alice's token = %d", code)
	}
	var key struct {
		Key string `json:"key"`
	}
	if code := f.admin.json("POST", "/api/v1/apikeys", map[string]any{"name": "alice-mcp", "scope": "mcp", "ownerId": f.aliceID}, &key); code != http.StatusCreated {
		t.Fatalf("alice's MCP key = %d", code)
	}
	var main struct {
		Key string `json:"key"`
	}
	if code := f.admin.do("GET", "/api/v1/apikeys/main/reveal", "", nil, &main); code != http.StatusOK {
		t.Fatalf("reveal = %d", code)
	}
	call := func(secret, tool string) string {
		body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + tool + `","arguments":{}}}`
		req, _ := http.NewRequest("POST", f.admin.base+"/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+secret)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("MCP %s = %d %s", tool, resp.StatusCode, b)
		}
		var out map[string]any
		if json.Unmarshal(b, &out) != nil {
			t.Fatalf("MCP %s: %s", tool, b)
		}
		return string(b)
	}
	for _, who := range []struct{ name, secret string }{{"alice's token", tok.Token}, {"alice's key", key.Key}} {
		for _, tool := range []string{"list_queue", "list_history", "get_server_status"} {
			out := call(who.secret, tool)
			if strings.Contains(out, f.bobJob) || strings.Contains(out, f.bobName) || strings.Contains(out, f.systemJob) {
				t.Errorf("%s: %s shows another owner's job: %s", who.name, tool, out)
			}
		}
		if out := call(who.secret, "list_queue"); !strings.Contains(out, f.aliceJob) {
			t.Errorf("%s: list_queue does not show alice's own job: %s", who.name, out)
		}
		if out := call(who.secret, "get_server_status"); strings.Contains(out, f.r.dir) {
			t.Errorf("%s: the server status shows the server's folders: %s", who.name, out)
		}
	}
	if out := call(main.Key, "list_queue"); !strings.Contains(out, f.bobJob) || !strings.Contains(out, f.aliceJob) {
		t.Errorf("the global key's list_queue does not show every job: %s", out)
	}
}
