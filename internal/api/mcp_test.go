package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/mcp"
	"github.com/piwi3910/gonzbd/internal/stream"
)

// fakeStreamLive says job n1 is downloading one playable file.
type fakeStreamLive struct{}

func (fakeStreamLive) StreamLookup(string, string) (stream.LiveFile, bool) { return nil, false }

func (fakeStreamLive) StreamList(id string) ([]stream.LiveInfo, bool) {
	if id != "n1" {
		return nil, false
	}
	return []stream.LiveInfo{{Name: "Release.mkv", Size: 1000, Ready: 400}}, true
}

// mcpEnv serves the real API handler to an MCP handler, the way cmd/gonzbd does.
func mcpEnv(t *testing.T, withSecrets bool) (*env, *mcp.Handler) {
	t.Helper()
	e := newDetailEnv(t).env
	o := mcp.Options{Backend: mcp.HandlerBackend{H: e.mux}}
	if withSecrets {
		o.Secrets = func(ctx context.Context) ([]string, error) { return mcp.Secrets(ctx, e.st.Read()) }
	}
	return e, mcp.New(o)
}

func rpc(t *testing.T, h http.Handler, method, params string) map[string]any {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"` + method + `"`
	if params != "" {
		body += `,"params":` + params
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body+"}"))
	r.Header.Set("Accept", "application/json, text/event-stream")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s: %v: %s", method, err, w.Body)
	}
	return out
}

// callTool returns the text of the tool's answer and whether it was an error.
func callTool(t *testing.T, h http.Handler, name string, args map[string]any) (string, bool) {
	t.Helper()
	p, _ := json.Marshal(map[string]any{"name": name, "arguments": args})
	out := rpc(t, h, "tools/call", string(p))
	res, ok := out["result"].(map[string]any)
	if !ok {
		t.Fatalf("%s: no result: %v", name, out)
	}
	c := res["content"].([]any)[0].(map[string]any)
	isErr, _ := res["isError"].(bool)
	return c["text"].(string), isErr
}

// snapshot is a digest of every row of every table, so that any write shows.
func snapshot(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, n)
	}
	_ = rows.Close()
	h := sha256.New()
	for _, tb := range tables {
		rs, err := db.Query(`SELECT * FROM "` + tb + `"`) //nolint:gosec // names from sqlite_master
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rs.Columns()
		fmt.Fprintf(h, "table %s %v\n", tb, cols)
		var lines []string
		for rs.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rs.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			lines = append(lines, fmt.Sprint(vals...))
		}
		_ = rs.Close()
		slices.Sort(lines)
		for _, l := range lines {
			fmt.Fprintln(h, l)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func seedMCPJobs(t *testing.T, e *env) {
	t.Helper()
	e.seed(t,
		seedJob{id: "q1", name: "Queued.One", category: "tv", state: "queued", bytes: 1000, updated: day},
		seedJob{id: "q2", name: "Downloading.Two", category: "movies", state: "downloading", bytes: 2000, updated: day.Add(time.Minute)},
		seedJob{id: "h1", name: "Failed.One", category: "tv", state: "failed", updated: day.Add(time.Hour), trans: []tr{
			{"queued", "downloading", day, ""}, {"downloading", "failed", day.Add(time.Minute), "12 of 100 articles missing on all servers"}}},
		seedJob{id: "h2", name: "Done.Two", category: "tv", state: "completed", updated: day.Add(2 * time.Hour), trans: done(day, 60, 20, false)},
	)
	e.exec(t, `UPDATE jobs SET failure_code = 'articles_missing', reason_code = 'download.articles_missing',
	  reason_params = '{"missing":12,"total":100}' WHERE id = 'h1'`)
}

// TestMCPReadOnly fails when a tool of the MCP server can change anything: it lists the tools the
// server registers, requires each to say readOnlyHint: true, calls each of them (valid and invalid
// arguments, existing and missing jobs) against a database that holds a queue and a history, and
// compares a digest of every row of every table before and after. A tool added later must be
// listed here, so that someone reads what it does.
func TestMCPReadOnly(t *testing.T) {
	e, h := mcpEnv(t, true)
	seedMCPJobs(t, e)
	e.exec(t, `INSERT INTO settings(key, value, updated_at) VALUES ('mcp.enabled', 'true', 'x')`)

	list := rpc(t, h, "tools/list", "")["result"].(map[string]any)["tools"].([]any)
	var names []string
	for _, x := range list {
		tl := x.(map[string]any)
		names = append(names, tl["name"].(string))
		ann, _ := tl["annotations"].(map[string]any)
		if ann["readOnlyHint"] != true {
			t.Errorf("tool %v is not annotated readOnlyHint: true: %v", tl["name"], ann)
		}
		if ann["destructiveHint"] == true {
			t.Errorf("tool %v is annotated destructive", tl["name"])
		}
	}
	want := []string{"get_server_status", "list_queue", "list_history", "get_job", "explain_job"}
	if !slices.Equal(names, want) {
		t.Fatalf("the registered tools are %v, the test knows %v: add the new tool to this test and say what it reads", names, want)
	}
	if got := h.ToolNames(); !slices.Equal(got, want) {
		t.Errorf("ToolNames = %v", got)
	}

	before := snapshot(t, e.st.Read())
	calls := []struct {
		tool string
		args map[string]any
		fail bool
	}{
		{"get_server_status", nil, false},
		{"list_queue", nil, false},
		{"list_queue", map[string]any{"state": []any{"queued", "downloading"}, "category": "tv", "q": "One", "sort": "-size", "limit": 1, "offset": 0}, false},
		{"list_queue", map[string]any{"state": "bogus"}, true},
		{"list_history", nil, false},
		{"list_history", map[string]any{"outcome": "failed", "code": "articles_missing", "limit": 10, "offset": 0, "sort": "name", "archived": "all"}, false},
		{"list_history", map[string]any{"from": "2000-01-01", "to": "2100-01-01", "q": "One", "category": "tv"}, false},
		{"list_history", map[string]any{"code": "not_a_code"}, true},
		{"get_job", map[string]any{"id": "q1"}, false},
		{"get_job", map[string]any{"id": "h1"}, false},
		{"get_job", map[string]any{"id": "nope"}, true},
		{"explain_job", map[string]any{"id": "q1"}, false},
		{"explain_job", map[string]any{"id": "q2"}, false},
		{"explain_job", map[string]any{"id": "h1"}, false},
		{"explain_job", map[string]any{"id": "h2"}, false},
		{"explain_job", map[string]any{"id": "nope"}, true},
		// Ids that try to reach a write or a secret: refused before any call.
		{"get_job", map[string]any{"id": "q1/password/reveal"}, true},
		{"get_job", map[string]any{"id": "q1/cancel"}, true},
	}
	seen := map[string]bool{}
	for _, c := range calls {
		text, isErr := callTool(t, h, c.tool, c.args)
		if isErr != c.fail {
			t.Errorf("%s %v: isError = %v (%s), want %v", c.tool, c.args, isErr, text, c.fail)
		}
		seen[c.tool] = true
	}
	for _, n := range want {
		if !seen[n] {
			t.Errorf("tool %s is not called by this test", n)
		}
	}
	if got := snapshot(t, e.st.Read()); got != before {
		t.Error("the database changed while the tools ran")
	}
	// And the API's own state: nothing was paused, cancelled or reordered.
	if len(e.ctl.downloads)+len(e.ctl.post)+len(e.ctl.limits)+len(e.ctl.cancelled) != 0 {
		t.Errorf("a tool controlled the downloader: %+v", e.ctl)
	}

	// The queue and history answers carry what a user asks an assistant about.
	text, _ := callTool(t, h, "list_history", map[string]any{"outcome": "failed"})
	for _, w := range []string{"Failed.One", "articles_missing", "download.articles_missing"} {
		if !strings.Contains(text, w) {
			t.Errorf("list_history misses %q: %s", w, text)
		}
	}
	text, _ = callTool(t, h, "explain_job", map[string]any{"id": "h1"})
	for _, w := range []string{"download.articles_missing", "12 of 100 articles", "failure"} {
		if !strings.Contains(text, w) {
			t.Errorf("explain_job misses %q: %s", w, text)
		}
	}
	text, _ = callTool(t, h, "list_queue", map[string]any{"state": "queued"})
	if !strings.Contains(text, "Queued.One") || strings.Contains(text, "Downloading.Two") {
		t.Errorf("list_queue filter: %s", text)
	}
	text, _ = callTool(t, h, "get_server_status", nil)
	if !strings.Contains(text, "downloads_paused") {
		t.Errorf("get_server_status: %s", text)
	}
}

// TestMCPRedaction fails when a secret reaches a tool's output. It puts a fake secret in every
// place the database keeps one (server, NZB, API key, indexer, plugin, integration, webhook,
// push, two-factor and setting columns), then makes each secret appear in the text a tool prints
// (a job's explanation, a transition, a failure reason), in a URL with credentials, and in a
// job name, and asserts none of them is in the output of any tool. Without the redaction layer
// the same seed does leak, so the test cannot pass by an empty answer.
func TestMCPRedaction(t *testing.T) {
	// Fake values made at run time, each of a kind a real one has: long, mixed.
	places := []string{
		"server password", "NZB password", "main API key", "indexer key", "plugin secret", "integration token",
		"webhook signing", "webhook header", "push private", "totp secret", "setting secret", "plugin key secret", "stream signing secret",
	}
	secrets := map[string]string{}
	for _, p := range places {
		sum := sha256.Sum256([]byte("mcp-redaction-test " + p))
		secrets[p] = "Fx" + strings.ToUpper(hex.EncodeToString(sum[:3])) + "-" + hex.EncodeToString(sum[3:9])
	}
	e, leaky := mcpEnv(t, false)
	safe := mcp.New(mcp.Options{
		Backend: mcp.HandlerBackend{H: e.mux},
		Secrets: func(ctx context.Context) ([]string, error) { return mcp.Secrets(ctx, e.st.Read()) },
	})
	ts := "2026-01-01T00:00:00Z"
	e.exec(t, `INSERT INTO servers(id, name, host, port, username, password, max_conns, created_at, updated_at)
		VALUES ('s1', 'Prov', 'news.example', 563, 'user', '`+secrets["server password"]+`', 5, '`+ts+`', '`+ts+`')`)
	e.exec(t, `INSERT OR REPLACE INTO api_keys(scope, key, updated_at) VALUES ('main', '`+secrets["main API key"]+`', '`+ts+`')`)
	e.exec(t, `INSERT INTO indexers(id, name, url, api_key, created_at) VALUES ('i1', 'Idx', 'https://idx.example/api', '`+secrets["indexer key"]+`', '`+ts+`')`)
	e.exec(t, `INSERT INTO plugin_secrets(ref, plugin_id, key, value, updated_at) VALUES ('r1', 'p1', 'token', '`+secrets["plugin secret"]+`', '`+ts+`')`)
	e.exec(t, `INSERT INTO integrations(id, kind, name, secrets) VALUES ('g1', 'plex', 'Plex', '{"token":"`+secrets["integration token"]+`","signing_secret":"`+secrets["webhook signing"]+`"}')`)
	e.exec(t, `INSERT INTO webhook_secrets(name, value, updated_at) VALUES ('hdr', '`+secrets["webhook header"]+`', '`+ts+`')`)
	e.exec(t, `INSERT OR REPLACE INTO push_settings(id, vapid_public, vapid_private) VALUES (1, 'pub', '`+secrets["push private"]+`')`)
	e.exec(t, `INSERT INTO users(username, password_hash, role, totp_secret, created_at, updated_at) VALUES ('mallory', 'h', 'viewer', '`+secrets["totp secret"]+`', '`+ts+`', '`+ts+`')`)
	e.exec(t, `INSERT INTO settings(key, value, updated_at) VALUES ('thing.api_key', '`+secrets["setting secret"]+`', '`+ts+`')`)
	e.exec(t, `INSERT INTO plugin_keys(plugin_id, key_hash, prefix, signing_secret, created_at) VALUES ('p1', 'hash', 'gzp_', '`+secrets["plugin key secret"]+`', '`+ts+`')`)

	// The stream signing secret is stored with the settings (auth.stream_secret); a job that can
	// be played is listed by get_job, and a signed link to it is made the way the native API does.
	e.exec(t, `INSERT INTO settings(key, value, updated_at) VALUES ('auth.stream_secret', '`+secrets["stream signing secret"]+`', '`+ts+`')`)
	e.api.stream = stream.New(stream.Options{
		Live: fakeStreamLive{}, Jobs: e.jobs, Store: e.st, JobDir: func(string) (string, error) { return t.TempDir(), nil },
	})
	e.api.streamSigner = auth.NewStreamSigner([]byte(secrets["stream signing secret"]), nil)

	// Each secret shows up in the text of its own job: a job name, an explanation, a transition
	// and a failure reason parameter carry it, as an error message from a provider could.
	e.seed(t, seedJob{id: "n1", name: "Release{{" + secrets["NZB password"] + "}}", category: "tv", state: "queued", bytes: 10, updated: day})
	e.exec(t, `UPDATE jobs SET password = '`+secrets["NZB password"]+`' WHERE id = 'n1'`)
	i := 0
	for place, s := range secrets {
		i++
		id := fmt.Sprintf("f%d", i)
		why := "login rejected for " + place + ": " + s + " (see https://user:" + s + "@news.example/x?apikey=" + s + "&t=1)"
		e.seed(t, seedJob{id: id, name: "Failed " + id, category: "tv", state: "failed", updated: day.Add(time.Duration(i) * time.Minute), trans: []tr{
			{"queued", "downloading", day, ""}, {"downloading", "failed", day.Add(time.Minute), why}}})
		params, _ := json.Marshal(map[string]any{"detail": why, "password": s})
		e.exec(t, `UPDATE jobs SET failure_code = 'failed', reason_code = 'download.failed', reason_params = '`+string(params)+`', explanation = '`+strings.ReplaceAll(why, "'", "''")+`' WHERE id = '`+id+`'`)
	}
	linkReq := httptest.NewRecorder()
	e.mux.ServeHTTP(linkReq, httptest.NewRequest(http.MethodGet, "/api/v1/jobs/n1/stream-link?name=Release.mkv", http.NoBody))
	var link struct {
		URL         string `json:"url"`
		AbsoluteURL string `json:"absolute_url"`
	}
	if err := json.Unmarshal(linkReq.Body.Bytes(), &link); err != nil || !strings.Contains(link.URL, "sig=") {
		t.Fatalf("no signed link was made: %d %s", linkReq.Code, linkReq.Body)
	}
	sig := ""
	if u, err := url.Parse(link.URL); err == nil {
		sig = u.Query().Get("sig")
	}
	ids := []string{"n1"}
	for j := 1; j <= len(secrets); j++ {
		ids = append(ids, fmt.Sprintf("f%d", j))
	}

	dump := func(h http.Handler) string {
		var all strings.Builder
		add := func(name string, args map[string]any) {
			text, _ := callTool(t, h, name, args)
			all.WriteString(text)
		}
		add("get_server_status", nil)
		add("list_queue", map[string]any{"limit": 100})
		add("list_history", map[string]any{"limit": 100})
		add("list_history", map[string]any{"limit": 100, "outcome": "failed"})
		for _, id := range ids {
			add("get_job", map[string]any{"id": id})
			add("explain_job", map[string]any{"id": id})
		}
		return all.String()
	}

	// The seed leaks without the redaction list, or this test proves nothing.
	if raw := dump(leaky); !strings.Contains(raw, secrets["NZB password"]) {
		t.Fatalf("the seed does not put the NZB password in any output without the literal list: %.400s", raw)
	}
	found, err := mcp.Secrets(context.Background(), e.st.Read())
	if err != nil {
		t.Fatal(err)
	}
	for place, s := range secrets {
		if !slices.Contains(found, s) {
			t.Errorf("the redaction list does not hold the %s", place)
		}
	}

	out := dump(safe)
	for place, s := range secrets {
		if strings.Contains(out, s) {
			t.Errorf("the %s %q is in a tool output", place, s)
		}
	}
	for _, leakWord := range []string{"user:", "apikey=Fx"} {
		if strings.Contains(out, leakWord) {
			t.Errorf("credentials in a URL survived: %q in the output", leakWord)
		}
	}
	// What the answer is for survives, and says it was redacted.
	for _, w := range []string{"REDACTED", "Failed f1", "download.failed", "Release{{"} {
		if !strings.Contains(out, w) {
			t.Errorf("the output misses %q", w)
		}
	}
	// get_job lists the files that can be played, and no signed link, link host or signature.
	text, _ := callTool(t, safe, "get_job", map[string]any{"id": "n1"})
	if !strings.Contains(text, "stream_files") || !strings.Contains(text, "Release.mkv") || !strings.Contains(text, "ready_bytes") {
		t.Errorf("get_job lists no stream files: %.600s", text)
	}
	for _, leak := range []string{link.URL, link.AbsoluteURL, sig, "sig=", "stream/file", "stream-link", "stream-playlist", "exp="} {
		if leak != "" && strings.Contains(out, leak) {
			t.Errorf("a signed stream link leaked into a tool output: %q", leak)
		}
	}
	// A job's password is never in the output as such, only as has_password.
	if !strings.Contains(out, "has_password") {
		t.Error("has_password is missing")
	}
}
