package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeBackend answers the paths the tools read and records them.
type fakeBackend struct {
	mu    sync.Mutex
	paths []string
}

func (f *fakeBackend) Get(_ context.Context, path string) (int, []byte, error) {
	f.mu.Lock()
	f.paths = append(f.paths, path)
	f.mu.Unlock()
	switch {
	case strings.HasPrefix(path, "/api/v1/jobs/missing"):
		return 404, []byte(`{"error":"job not found"}`), nil
	case strings.HasPrefix(path, "/api/v1/queue/summary"):
		return 200, []byte(`{"speed":1000,"active_downloads":1}`), nil
	case strings.HasPrefix(path, "/api/v1/jobs/"):
		if strings.HasSuffix(path, "/explain") {
			return 200, []byte(`{"limit":"queued","summary":"next"}`), nil
		}
		return 200, []byte(`{"job":{"id":"j1","name":"x","state":"failed","failure":{"code":"download.articles_missing"}},"transitions":[]}`), nil
	}
	return 200, []byte(`{"total":0,"jobs":[],"path":"` + path + `"}`), nil
}

func newTestHandler(o Options) *Handler {
	if o.Backend == nil {
		o.Backend = &fakeBackend{}
	}
	return New(o)
}

type rpcOut struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  map[string]any  `json:"result"`
	Error   *rpcError       `json:"error"`
}

func post(t *testing.T, h http.Handler, body string, hdr map[string]string) (*httptest.ResponseRecorder, rpcOut) {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Host = "gonzbd.test"
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out rpcOut
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

const modernMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"t","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}}`

func modernHdr(method, name string) map[string]string {
	h := map[string]string{"MCP-Protocol-Version": VersionModern, "Mcp-Method": method}
	if name != "" {
		h["Mcp-Name"] = name
	}
	return h
}

// TestMCPLegacyHandshake covers the revisions before 2026-07-28: initialize negotiates a version
// (the same one when supported, else the latest the server has), no session id is issued, the
// initialized notification is 202 with no body, and MCP-Protocol-Version is validated afterwards.
func TestMCPLegacyHandshake(t *testing.T) {
	h := newTestHandler(Options{})
	for _, c := range []struct{ ask, want string }{
		{"2025-11-25", "2025-11-25"}, {"2025-06-18", "2025-06-18"}, {"2025-03-26", "2025-03-26"},
		{"2024-11-05", "2025-11-25"}, {"2099-01-01", "2025-11-25"}, {"", "2025-11-25"},
	} {
		w, out := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"`+c.ask+`","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`, nil)
		if w.Code != 200 || out.Result["protocolVersion"] != c.want {
			t.Errorf("initialize(%q) = %d %v, want version %s", c.ask, w.Code, out.Result, c.want)
		}
		if w.Header().Get("Mcp-Session-Id") != "" || w.Header().Get("MCP-Session-Id") != "" {
			t.Error("a session id was issued")
		}
		if _, has := out.Result["resultType"]; has {
			t.Error("a legacy result carries resultType")
		}
	}
	if w, _ := post(t, h, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, nil); w.Code != http.StatusAccepted || w.Body.Len() != 0 {
		t.Errorf("a notification = %d with %d bytes, want 202 and no body", w.Code, w.Body.Len())
	}
	// tools/list with the negotiated version, with no header (counts as 2025-03-26) and with a wrong one.
	for hdr, want := range map[string]int{"2025-11-25": 200, "2025-03-26": 200, "": 200, "1999-01-01": 400} {
		w, out := post(t, h, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, map[string]string{"MCP-Protocol-Version": hdr})
		if w.Code != want {
			t.Errorf("tools/list with version %q = %d, want %d", hdr, w.Code, want)
		}
		if want == 400 && (out.Error == nil || out.Error.Code != codeUnsupportedVers) {
			t.Errorf("unsupported version error = %+v", out.Error)
		}
	}
	if _, out := post(t, h, `{"jsonrpc":"2.0","id":3,"method":"ping"}`, nil); out.Error != nil {
		t.Errorf("legacy ping = %+v", out.Error)
	}
}

// TestMCPModern covers 2026-07-28: no handshake, version and identity in _meta, the request
// headers, server/discover, resultType and the cache fields on lists.
func TestMCPModern(t *testing.T) {
	h := newTestHandler(Options{})
	w, out := post(t, h, `{"jsonrpc":"2.0","id":"d","method":"server/discover","params":{`+modernMeta+`}}`, modernHdr("server/discover", ""))
	if w.Code != 200 || out.Result["resultType"] != "complete" {
		t.Fatalf("discover = %d %s", w.Code, w.Body)
	}
	if vs, _ := out.Result["supportedVersions"].([]any); len(vs) == 0 || vs[0] != VersionModern {
		t.Errorf("supportedVersions = %v", out.Result["supportedVersions"])
	}
	if out.Result["cacheScope"] != "private" || out.Result["ttlMs"] == nil {
		t.Errorf("discover result lacks ttlMs/cacheScope: %v", out.Result)
	}
	if meta, _ := out.Result["_meta"].(map[string]any); meta["io.modelcontextprotocol/serverInfo"] == nil {
		t.Errorf("no serverInfo in _meta: %v", out.Result["_meta"])
	}
	w, out = post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+modernMeta+`}}`, modernHdr("tools/list", ""))
	if w.Code != 200 || out.Result["resultType"] != "complete" || out.Result["cacheScope"] == nil {
		t.Errorf("tools/list = %d %s", w.Code, w.Body)
	}

	// Headers that do not match the body: 400 and -32020.
	for name, hdr := range map[string]map[string]string{
		"no version header": {"Mcp-Method": "tools/list"},
		"wrong method":      {"MCP-Protocol-Version": VersionModern, "Mcp-Method": "tools/call"},
		"no method":         {"MCP-Protocol-Version": VersionModern},
		"older version":     {"MCP-Protocol-Version": "2025-06-18", "Mcp-Method": "tools/list"},
	} {
		w, out := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+modernMeta+`}}`, hdr)
		if w.Code != 400 || out.Error == nil || out.Error.Code != codeHeaderMismatch {
			t.Errorf("%s = %d %s", name, w.Code, w.Body)
		}
	}
	call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_server_status","arguments":{},` + modernMeta + `}}`
	if w, out := post(t, h, call, modernHdr("tools/call", "list_queue")); w.Code != 400 || out.Error == nil || out.Error.Code != codeHeaderMismatch {
		t.Errorf("Mcp-Name that does not match the tool = %d %s", w.Code, w.Body)
	}
	enc := "=?base64?" + base64.StdEncoding.EncodeToString([]byte("get_server_status")) + "?="
	if w, _ := post(t, h, call, modernHdr("tools/call", enc)); w.Code != 200 {
		t.Errorf("a Base64 Mcp-Name = %d %s", w.Code, w.Body)
	}

	// An unsupported version in _meta: 400, -32022 and the supported list.
	old := strings.Replace(modernMeta, "2026-07-28", "1900-01-01", 1)
	w, out = post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+old+`}}`, map[string]string{"MCP-Protocol-Version": "1900-01-01", "Mcp-Method": "tools/list"})
	data, _ := out.Error.Data.(map[string]any)
	if w.Code != 400 || out.Error.Code != codeUnsupportedVers || data["requested"] != "1900-01-01" || data["supported"] == nil {
		t.Errorf("unsupported version = %d %s", w.Code, w.Body)
	}
	// Methods that left the protocol, and unknown ones: 404 and -32601.
	for _, m := range []string{"initialize", "ping", "resources/list", "nope"} {
		w, out := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"`+m+`","params":{`+modernMeta+`}}`, modernHdr(m, ""))
		if w.Code != 404 || out.Error == nil || out.Error.Code != codeMethodNotFound {
			t.Errorf("modern %s = %d %s", m, w.Code, w.Body)
		}
	}
	// server/discover is not a legacy method.
	if w, _ := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`, nil); w.Code != 200 {
		t.Errorf("legacy discover = %d", w.Code)
	}
}

// TestMCPTransport covers the HTTP rules: Origin, methods, the body limit, batches, the switch.
func TestMCPTransport(t *testing.T) {
	denied := func(r *http.Request) bool { return r.Header.Get("Origin") == "" }
	h := newTestHandler(Options{OriginAllowed: denied})
	good := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	if w, out := post(t, h, good, map[string]string{"Origin": "http://evil.example"}); w.Code != 403 || out.Error == nil || len(out.ID) != 0 {
		t.Errorf("a foreign Origin = %d %s, want 403 and a JSON-RPC error without id", w.Code, w.Body)
	}
	if w, _ := post(t, h, good, nil); w.Code != 200 {
		t.Errorf("no Origin = %d", w.Code)
	}
	for _, m := range []string{http.MethodGet, http.MethodDelete, http.MethodPut} {
		r := httptest.NewRequest(m, "/mcp", http.NoBody)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 405 || w.Header().Get("Allow") != "POST" {
			t.Errorf("%s = %d allow %q, want 405 and Allow: POST", m, w.Code, w.Header().Get("Allow"))
		}
	}
	big := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"pad":"` + strings.Repeat("a", MaxBodyBytes) + `"}}`
	if w, _ := post(t, h, big, nil); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("a body over the limit = %d, want 413", w.Code)
	}
	for name, body := range map[string]string{
		"batch": `[` + good + `]`, "not json": `{`, "wrong version": `{"jsonrpc":"1.0","id":1,"method":"x"}`,
		"no method": `{"jsonrpc":"2.0","id":1}`, "null id": `{"jsonrpc":"2.0","id":null,"method":"tools/list"}`,
	} {
		if w, out := post(t, h, body, nil); w.Code != 400 || out.Error == nil {
			t.Errorf("%s = %d %s, want 400 and an error", name, w.Code, w.Body)
		}
	}
	if w, _ := post(t, h, good, map[string]string{"Accept": "text/html"}); w.Code != http.StatusNotAcceptable {
		t.Errorf("Accept: text/html = %d, want 406", w.Code)
	}
	// Refused authorization stops the request before anything is read.
	refused := newTestHandler(Options{Authorize: func(w http.ResponseWriter, _ *http.Request) bool { w.WriteHeader(401); return false }})
	if w, _ := post(t, refused, good, nil); w.Code != 401 {
		t.Errorf("refused = %d", w.Code)
	}
	// Off: 404 for every method, whatever the credentials.
	on := false
	off := newTestHandler(Options{Enabled: func() bool { return on }, Authorize: func(http.ResponseWriter, *http.Request) bool { return true }})
	if w, _ := post(t, off, good, nil); w.Code != 404 {
		t.Errorf("while off = %d, want 404", w.Code)
	}
	on = true
	if w, _ := post(t, off, good, nil); w.Code != 200 {
		t.Errorf("while on = %d, want 200", w.Code)
	}
}

// TestMCPToolArguments covers argument validation: unknown arguments, wrong types, ranges, and an
// id that tries to reach another path.
func TestMCPToolArguments(t *testing.T) {
	fb := &fakeBackend{}
	h := newTestHandler(Options{Backend: fb})
	call := func(name, args string) (map[string]any, bool) {
		_, out := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"`+name+`","arguments":`+args+`}}`, nil)
		if out.Error != nil {
			t.Fatalf("%s %s: protocol error %+v", name, args, out.Error)
		}
		isErr, _ := out.Result["isError"].(bool)
		c, _ := out.Result["content"].([]any)
		first, _ := c[0].(map[string]any)
		var parsed map[string]any
		_ = json.Unmarshal([]byte(first["text"].(string)), &parsed)
		return parsed, isErr
	}
	for _, bad := range []struct{ tool, args string }{
		{"list_queue", `{"nope":1}`}, {"list_queue", `{"limit":0}`}, {"list_queue", `{"limit":101}`}, {"list_queue", `{"limit":"5"}`},
		{"list_queue", `{"offset":-1}`}, {"list_queue", `{"state":5}`}, {"list_queue", `{"state":["a&limit=1"]}`}, {"list_queue", `{"sort":"drop"}`},
		{"list_history", `{"archived":"maybe"}`}, {"list_history", `{"from":"x y"}`}, {"list_history", `{"code":"A B"}`},
		{"get_job", `{}`}, {"get_job", `{"id":"../status"}`}, {"get_job", `{"id":"a/reveal"}`}, {"get_job", `{"id":"a?x=1"}`}, {"get_job", `{"id":""}`},
		{"explain_job", `{"id":"j1/../../x"}`}, {"get_server_status", `{"x":1}`},
	} {
		if _, isErr := call(bad.tool, bad.args); !isErr {
			t.Errorf("%s %s was accepted", bad.tool, bad.args)
		}
	}
	for _, p := range fb.paths {
		if strings.Contains(p, "..") || strings.Contains(p, "reveal") {
			t.Errorf("a bad argument reached the backend: %s", p)
		}
	}
	if len(fb.paths) != 0 {
		t.Errorf("bad arguments made %d backend calls: %v", len(fb.paths), fb.paths)
	}
	res, isErr := call("list_queue", `{"state":["queued","downloading"],"q":"a b","limit":5,"offset":10,"sort":"-eta"}`)
	if isErr || res["path"] != "/api/v1/queue?limit=5&offset=10&q=a+b&sort=-eta&state=queued%2Cdownloading" {
		t.Errorf("list_queue forwarded %v", res["path"])
	}
	res, _ = call("list_history", `{"outcome":"failed","code":"articles_missing","from":"2026-01-01","archived":"all"}`)
	if res["path"] != "/api/v1/history?archived=all&code=articles_missing&from=2026-01-01&limit=25&outcome=failed" {
		t.Errorf("list_history forwarded %v", res["path"])
	}
	if _, isErr := call("get_job", `{"id":"missing"}`); !isErr {
		t.Error("a missing job is not a tool error")
	}
	if res, isErr := call("explain_job", `{"id":"j1"}`); isErr || res["failure"] == nil || res["explanation"] == nil {
		t.Errorf("explain_job = %v", res)
	}
	// An unknown tool is a protocol error.
	_, out := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"delete_job","arguments":{}}}`, nil)
	if out.Error == nil || out.Error.Code != codeInvalidParams {
		t.Errorf("unknown tool = %+v", out.Error)
	}
}

// TestMCPResultBound fails when a tool can return more than the limit.
func TestMCPResultBound(t *testing.T) {
	huge := &bigBackend{}
	h := newTestHandler(Options{Backend: huge})
	_, out := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_queue","arguments":{}}}`, nil)
	c, _ := out.Result["content"].([]any)
	first, _ := c[0].(map[string]any)
	if out.Result["isError"] != true || len(first["text"].(string)) > 1024 {
		t.Errorf("an oversized answer was sent: error=%v, %d bytes", out.Result["isError"], len(first["text"].(string)))
	}
}

type bigBackend struct{}

func (bigBackend) Get(context.Context, string) (int, []byte, error) {
	return 200, []byte(`{"jobs":["` + strings.Repeat("x", MaxResultBytes+10) + `"]}`), nil
}
