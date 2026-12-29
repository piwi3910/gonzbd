package clientimport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
)

const (
	secretPass = "s3cr3t-Passw0rd-xyz"
	secretKey  = "0123456789abcdefSECRETKEY9876"
)

// fakeParser maps whatever the test hands it; Parse counts its calls.
type fakeParser struct {
	items []Item
	max   int64
	mu    sync.Mutex
	calls int
	err   error
}

func (p *fakeParser) Client() string { return "fakeclient" }
func (p *fakeParser) MaxFile() int64 {
	if p.max > 0 {
		return p.max
	}
	return 64 << 10
}
func (p *fakeParser) Parse(file []byte) (Mapping, error) {
	p.mu.Lock()
	p.calls++
	p.mu.Unlock()
	if p.err != nil {
		return Mapping{}, p.err
	}
	return Mapping{Items: append([]Item(nil), p.items...)}, nil
}

func openStore(t testing.TB) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// dump renders every table an import can touch, deterministically.
func dump(t testing.TB, st *store.Store) string {
	t.Helper()
	var sb strings.Builder
	for _, tbl := range []string{"servers", "server_endpoints", "accounts", "categories", "api_keys", "storage_settings", "jobs"} {
		rows, err := st.Read().Query("SELECT * FROM " + tbl + " ORDER BY 1, 2")
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&sb, "%s %v\n", tbl, vals)
		}
		_ = rows.Close()
	}
	return sb.String()
}

func srvItem(key, host, user string, conns int) Item {
	return Item{Key: key, Kind: KindServer, Server: &servers.Server{Name: host, Host: host, Port: 563, TLS: true, Username: user, Password: secretPass, MaxConns: conns, Enabled: true}}
}

func sampleItems() []Item {
	return []Item{
		srvItem("s1", "news.example.net", "alice", 10),
		{Key: "c1", Kind: KindCategory, Category: &Category{Name: "tv", Dir: "shows/tv", Priority: 1, PostProcess: 3}},
		{Key: "k1", Kind: KindAPIKey, APIKey: &APIKey{Scope: "main", Value: secretKey}},
		{Key: "q1", Kind: "script", Name: "post-process.sh", Status: StatusUnsupported, Messages: []Message{Msg(CodeScriptNeverRun)}},
	}
}

type env struct {
	st   *store.Store
	p    *fakeParser
	f    *Flow
	hub  *Hub
	logs *bytes.Buffer
	evs  []Event
}

func newEnv(t testing.TB, items []Item, mod func(*Options)) *env {
	t.Helper()
	e := &env{st: openStore(t), p: &fakeParser{items: items}, logs: &bytes.Buffer{}}
	o := Options{Store: e.st, Logger: slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		Notify: func(_ context.Context, ev Event) { e.evs = append(e.evs, ev) }}
	if mod != nil {
		mod(&o)
	}
	e.f = NewFlow(e.p, o)
	e.hub = NewHub(o.Logger)
	e.hub.Register("fakeclient", e.f)
	return e
}

func (e *env) mux() *http.ServeMux {
	m := http.NewServeMux()
	e.hub.Routes(m)
	return m
}

func upload(t testing.TB, path string, data []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "settings")
	_, _ = fw.Write(data)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func do(m http.Handler, req *http.Request) (int, map[string]any, string) {
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

func post(m http.Handler, path string, body any) (int, map[string]any, string) {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	return do(m, req)
}

func (e *env) preview(t testing.TB) Preview {
	t.Helper()
	v, err := e.f.Preview(context.Background(), []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	return v.(Preview)
}

func TestImportRoutesGeneric(t *testing.T) {
	e := newEnv(t, sampleItems(), nil)
	m := e.mux()

	code, body, _ := do(m, httptest.NewRequest(http.MethodGet, "/api/v1/import/clients", nil))
	if code != 200 || !strings.Contains(fmt.Sprint(body["clients"]), "fakeclient") {
		t.Fatalf("clients: %d %v", code, body)
	}
	code, body, _ = do(m, httptest.NewRequest(http.MethodGet, "/api/v1/import/fakeclient", nil))
	if code != 200 || body["rollback_available"] != false || body["last"] != nil {
		t.Fatalf("last before any import: %d %v", code, body)
	}

	code, pv, _ := do(m, upload(t, "/api/v1/import/fakeclient/preview", []byte("x")))
	if code != 200 || pv["token"] == "" || pv["client"] != "fakeclient" {
		t.Fatalf("preview: %d %v", code, pv)
	}
	token := pv["token"].(string)

	// Cancel, then the token is gone.
	if code, _, _ = post(m, "/api/v1/import/fakeclient/cancel", map[string]string{"token": token}); code != 200 {
		t.Fatalf("cancel: %d", code)
	}
	if code, b, _ := post(m, "/api/v1/import/fakeclient/apply", map[string]string{"token": token}); code != 404 || b["code"] != "import.unknown_token" {
		t.Fatalf("apply after cancel: %d %v", code, b)
	}
	if code, _, _ = post(m, "/api/v1/import/fakeclient/cancel", map[string]string{"token": token}); code != 404 {
		t.Fatalf("second cancel: %d", code)
	}

	_, pv, _ = do(m, upload(t, "/api/v1/import/fakeclient/preview", []byte("x")))
	token = pv["token"].(string)
	code, res, _ := post(m, "/api/v1/import/fakeclient/apply", map[string]any{"token": token})
	if code != 200 || res["rollback_available"] != true || res["client"] != "fakeclient" {
		t.Fatalf("apply: %d %v", code, res)
	}
	code, last, _ := do(m, httptest.NewRequest(http.MethodGet, "/api/v1/import/fakeclient", nil))
	if code != 200 || last["rollback_available"] != true {
		t.Fatalf("last: %d %v", code, last)
	}
	code, rb, _ := post(m, "/api/v1/import/fakeclient/rollback", map[string]string{})
	if code != 200 || rb["import_id"] != res["import_id"] {
		t.Fatalf("rollback: %d %v", code, rb)
	}
	if code, b, _ := post(m, "/api/v1/import/fakeclient/rollback", nil); code != 409 || b["code"] != "import.already_rolled_back" {
		t.Fatalf("second rollback: %d %v", code, b)
	}

	// A client nobody registered answers 404 on every call.
	for _, p := range []string{"preview", "apply", "cancel", "rollback"} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/import/nope/"+p, strings.NewReader("{}"))
		if code, b, _ := do(m, req); code != 404 || b["code"] != "import.unknown_client" {
			t.Errorf("%s of an unknown client: %d %v", p, code, b)
		}
	}
	if code, _, _ := do(m, httptest.NewRequest(http.MethodGet, "/api/v1/import/nope", nil)); code != 404 {
		t.Errorf("last of an unknown client: %d", code)
	}
	// A body that is not JSON.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/fakeclient/apply", strings.NewReader("{"))
	if code, b, _ := do(m, req); code != 400 || b["code"] != "import.bad_json" {
		t.Errorf("bad json: %d %v", code, b)
	}
}

func TestImportPreviewChangesNothing(t *testing.T) {
	e := newEnv(t, sampleItems(), nil)
	// Something already there that the preview conflicts with.
	if _, err := servers.NewRepo(e.st).Create(context.Background(), servers.Server{Name: "mine", Host: "news.example.net", Port: 563, TLS: true, Username: "alice", Password: "old", MaxConns: 4, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	before := dump(t, e.st)
	var ids int
	_ = e.st.Read().QueryRow(`SELECT count(*) FROM client_imports`).Scan(&ids)
	pv := e.preview(t)
	if got := dump(t, e.st); got != before {
		t.Fatalf("a preview changed the configuration:\nbefore %s\nafter  %s", before, got)
	}
	var after int
	_ = e.st.Read().QueryRow(`SELECT count(*) FROM client_imports`).Scan(&after)
	if after != ids {
		t.Fatal("a preview wrote an import record")
	}
	status := map[string]Status{}
	for _, it := range pv.Items {
		status[it.Key] = it.Status
	}
	if status["s1"] != StatusChanged || status["c1"] != StatusSupported || status["k1"] != StatusSupported || status["q1"] != StatusUnsupported {
		t.Fatalf("statuses %v", status)
	}
	if pv.Counts != (Counts{Supported: 2, Changed: 1, Unsupported: 1}) {
		t.Fatalf("counts %+v", pv.Counts)
	}
	for _, it := range pv.Items {
		if it.Key == "s1" && (it.Conflict == nil || it.Conflict.Code != "import.server_differs") {
			t.Fatalf("the changed server carries no conflict: %+v", it)
		}
	}
}

func TestImportTokenExpires(t *testing.T) {
	e := newEnv(t, sampleItems(), nil)
	if e.f.pending.TTL() != 15*time.Minute {
		t.Fatalf("ttl %v", e.f.pending.TTL())
	}
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	e.f.pending.SetClock(func() time.Time { return now })
	pv := e.preview(t)
	exp, err := time.Parse(time.RFC3339, pv.ExpiresAt)
	if err != nil || !exp.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("expires_at %q", pv.ExpiresAt)
	}
	now = now.Add(14*time.Minute + 59*time.Second)
	if _, ok := e.f.pending.Get(pv.Token); !ok {
		t.Fatal("the token expired early")
	}
	now = now.Add(2 * time.Second)
	body, _ := json.Marshal(Choices{Token: pv.Token})
	if _, err := e.f.Apply(context.Background(), body); !errors.Is(err, ErrUnknownToken) {
		t.Fatalf("an expired token applied: %v", err)
	}
	if e.f.Pending() != 0 {
		t.Fatal("the expired preview is still held")
	}
}

func apply(t testing.TB, e *env, ch Choices) (ApplyResult, error) {
	t.Helper()
	body, _ := json.Marshal(ch)
	v, err := e.f.Apply(context.Background(), body)
	if err != nil {
		return ApplyResult{}, err
	}
	return v.(ApplyResult), nil
}

func seed(t testing.TB, e *env) {
	t.Helper()
	ctx := context.Background()
	if _, err := servers.NewRepo(e.st).Create(ctx, servers.Server{Name: "mine", Host: "news.example.net", Port: 563, TLS: false, Username: "alice", Password: "old", MaxConns: 4, Enabled: true, ProviderGroup: "keepme"}); err != nil {
		t.Fatal(err)
	}
	if _, err := servers.NewRepo(e.st).Create(ctx, servers.Server{Name: "other", Host: "other.example.net", Port: 119, Username: "bob", Password: "bobpw", MaxConns: 2, Enabled: true, Account: "acct", AccountMaxConns: 5}); err != nil {
		t.Fatal(err)
	}
	err := e.st.Tx(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			`INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at) VALUES ('tv', 'old', 0, 1, '["x"]', 1, 't', 't')`,
			`INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at) VALUES ('movies', '', 0, 1, '[]', 2, 't', 't')`,
			`INSERT INTO api_keys(scope, key, updated_at) VALUES ('main', 'existing-main-key-123456', 't')`,
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestImportApplyRollbackCopy(t *testing.T) {
	e := newEnv(t, sampleItems(), nil)
	seed(t, e)
	before := dump(t, e.st)
	pv := e.preview(t)

	// The default selection leaves every changed item alone.
	res, err := apply(t, e, Choices{Token: pv.Token})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range res.Items {
		if it.Action != "skipped" {
			t.Fatalf("a changed item was applied without consent: %+v", it)
		}
		if it.Key == "q1" {
			t.Fatal("an unsupported item was listed as applied")
		}
	}
	if dump(t, e.st) != before {
		t.Fatal("skipping everything changed the configuration")
	}
	if _, err := e.f.Rollback(context.Background(), ""); err != nil {
		t.Fatal(err)
	}

	// Replace takes the changed ones too.
	pv = e.preview(t)
	res, err = apply(t, e, Choices{Token: pv.Token, Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	act := map[string]string{}
	for _, it := range res.Items {
		act[it.Key] = it.Action
	}
	if act["s1"] != "updated" || act["c1"] != "updated" || act["k1"] != "updated" {
		t.Fatalf("actions %v", act)
	}
	mid := dump(t, e.st)
	if mid == before {
		t.Fatal("the apply changed nothing")
	}

	// Rollback restores everything, byte for byte.
	if _, err := e.f.Rollback(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if got := dump(t, e.st); got != before {
		t.Fatalf("rollback did not restore:\nbefore %s\nafter  %s", before, got)
	}

	// Second import, replacing everything that conflicts, with a rollback copy made first.
	pv = e.preview(t)
	all := []string{"s1", "c1", "k1"}
	res, err = apply(t, e, Choices{Token: pv.Token, Items: &all})
	if err != nil {
		t.Fatal(err)
	}
	if !res.RollbackAvailable {
		t.Fatal("no rollback copy")
	}
	var snap string
	if err := e.st.Read().QueryRow(`SELECT snapshot FROM client_imports WHERE id = ?`, res.ImportID).Scan(&snap); err != nil || snap == "" {
		t.Fatalf("the rollback copy was not stored: %v", err)
	}
	list, _ := servers.NewRepo(e.st).List(context.Background())
	var mine *servers.Server
	for i := range list {
		if list[i].Username == "alice" {
			mine = &list[i]
		}
	}
	if mine == nil || mine.MaxConns != 10 || !mine.TLS || mine.Password != secretPass || mine.ProviderGroup != "keepme" || mine.Name != "mine" {
		t.Fatalf("the replaced server: %+v", mine)
	}
	var key string
	_ = e.st.Read().QueryRow(`SELECT key FROM api_keys WHERE scope='main'`).Scan(&key)
	if key != secretKey {
		t.Fatalf("the key was not replaced: %q", key)
	}
	if _, err := e.f.Rollback(context.Background(), res.ImportID); err != nil {
		t.Fatal(err)
	}
	if got := dump(t, e.st); got != before {
		t.Fatalf("second rollback did not restore:\nbefore %s\nafter  %s", before, got)
	}

	// Only the newest import keeps a copy.
	pv = e.preview(t)
	r1, _ := apply(t, e, Choices{Token: pv.Token})
	pv = e.preview(t)
	if _, err := apply(t, e, Choices{Token: pv.Token}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.f.Rollback(context.Background(), r1.ImportID); !errors.Is(err, ErrNotLatest) {
		t.Fatalf("rolling back an older import: %v", err)
	}
	if len(e.evs) == 0 || e.evs[0].Type != "applied" {
		t.Fatalf("notify: %+v", e.evs)
	}
}

func TestImportApplyFailureAtomic(t *testing.T) {
	e := newEnv(t, sampleItems(), func(o *Options) { o.failAt = "k1" }) // the key fails after server and category were written
	seed(t, e)
	before := dump(t, e.st)
	pv := e.preview(t)
	all := []string{"s1", "c1", "k1"}
	if _, err := apply(t, e, Choices{Token: pv.Token, Items: &all}); err == nil {
		t.Fatal("the failing apply succeeded")
	}
	if got := dump(t, e.st); got != before {
		t.Fatalf("a failed apply left changes:\nbefore %s\nafter  %s", before, got)
	}
	var n int
	_ = e.st.Read().QueryRow(`SELECT count(*) FROM client_imports`).Scan(&n)
	if n != 0 {
		t.Fatal("a failed apply left an import record")
	}
	// The preview is still there to try again.
	if e.f.Pending() != 1 {
		t.Fatalf("pending %d", e.f.Pending())
	}
	// A refused backup imports nothing either.
	e2 := newEnv(t, sampleItems(), func(o *Options) {
		o.BackupFirst = func(context.Context) (string, error) { return "", errors.New("disk full") }
	})
	pv = e2.preview(t)
	_, err := apply(t, e2, Choices{Token: pv.Token})
	var p *Problem
	if !errors.As(err, &p) || p.Code != "import.backup_failed" {
		t.Fatalf("backup failure: %v", err)
	}
	if dump(t, e2.st) != dump(t, openStore(t)) {
		t.Fatal("an apply without a backup changed the configuration")
	}
}

func TestImportSecretsRedacted(t *testing.T) {
	var notified []Event
	e := newEnv(t, sampleItems(), func(o *Options) {
		inner := o.Notify
		o.Notify = func(ctx context.Context, ev Event) { notified = append(notified, ev); inner(ctx, ev) }
		o.failAt = ""
	})
	m := e.mux()
	assertClean := func(what, text string) {
		t.Helper()
		for _, s := range []string{secretPass, secretKey, secretKey[:len(secretKey)-6]} {
			if strings.Contains(text, s) {
				t.Errorf("%s contains a secret (%q):\n%s", what, s, text)
			}
		}
	}
	_, _, raw := do(m, upload(t, "/api/v1/import/fakeclient/preview", []byte("x")))
	assertClean("the preview", raw)
	var pv Preview
	_ = json.Unmarshal([]byte(raw), &pv)
	for _, it := range pv.Items {
		if it.Kind == KindAPIKey {
			v, _ := it.Details["value"].(string)
			if !strings.HasSuffix(v, secretKey[len(secretKey)-4:]) || len(v) > 8 {
				t.Errorf("the key is masked to %q", v)
			}
		}
		if it.Kind == KindServer && it.Details["has_password"] != true {
			t.Error("the preview does not say a password is set")
		}
	}
	_, _, raw = post(m, "/api/v1/import/fakeclient/apply", map[string]any{"token": pv.Token})
	assertClean("the apply result", raw)
	var sum, snap string
	_ = e.st.Read().QueryRow(`SELECT summary, snapshot FROM client_imports`).Scan(&sum, &snap)
	assertClean("the stored summary", sum)
	_, _, raw = do(m, httptest.NewRequest(http.MethodGet, "/api/v1/import/fakeclient", nil))
	assertClean("the last import", raw)
	assertClean("the log", e.logs.String())
	assertClean("the activity event", fmt.Sprintf("%+v", notified))

	// The secrets are stored where every other one is: the server's password
	// and the API key in their own tables.
	var pw, key string
	_ = e.st.Read().QueryRow(`SELECT password FROM servers`).Scan(&pw)
	_ = e.st.Read().QueryRow(`SELECT key FROM api_keys WHERE scope='main'`).Scan(&key)
	if pw != secretPass || key != secretKey {
		t.Fatalf("the secrets were not stored: %q %q", pw, key)
	}

	// A failure's text is scrubbed before it can reach a log.
	items := sampleItems()
	got := scrub("failed at "+secretPass+" and "+secretKey, items)
	assertClean("a scrubbed error", got)
	// A refused backup logs no secret either.
	e2 := newEnv(t, sampleItems(), func(o *Options) {
		o.BackupFirst = func(context.Context) (string, error) { return "", errors.New("upload " + secretPass + " failed") }
	})
	pv2 := e2.preview(t)
	_, _ = apply(t, e2, Choices{Token: pv2.Token})
	assertClean("the log of a refused backup", e2.logs.String())
}

var codeRe = regexp.MustCompile(`^import\.[a-z_]+$`)

func TestImportMessagesCodesOnly(t *testing.T) {
	items := append(sampleItems(),
		Item{Key: "bad1", Kind: KindServer, Server: &servers.Server{Host: "", Port: 0}},
		Item{Key: "bad2", Kind: KindCategory, Category: &Category{Name: "x", Dir: "/abs/olute"}},
		Item{Key: "bad3", Kind: KindFolder, Folder: &Folder{Role: RoleComplete, Path: "/nonexistent"}},
		Item{Key: "bad4", Kind: KindAPIKey, APIKey: &APIKey{Scope: "root", Value: "abcdefghijklmnop"}},
	)
	e := newEnv(t, items, nil)
	pv := e.preview(t)
	n := 0
	check := func(m Message) {
		n++
		if !codeRe.MatchString(m.Code) {
			t.Errorf("message code %q is not a code", m.Code)
		}
		for k, v := range m.Params {
			if s, ok := v.(string); ok && strings.Contains(s, " ") && k != "path" && k != "name" && k != "existing" {
				t.Errorf("param %s=%q looks like prose", k, s)
			}
		}
	}
	byKey := map[string]PreviewItem{}
	for _, it := range pv.Items {
		byKey[it.Key] = it
		for _, m := range it.Messages {
			check(m)
		}
		if it.Conflict != nil {
			check(*it.Conflict)
		}
	}
	for _, k := range []string{"bad1", "bad3", "bad4"} {
		if byKey[k].Status != StatusUnsupported || len(byKey[k].Messages) == 0 {
			t.Errorf("%s: %+v", k, byKey[k])
		}
	}
	if m := byKey["bad2"].Messages; byKey["bad2"].Status != StatusSupported || len(m) != 1 || m[0].Code != "import.category_dir_dropped" {
		t.Errorf("an absolute category folder: %+v", byKey["bad2"])
	}
	if n < 5 {
		t.Fatalf("only %d messages seen", n)
	}
	// Errors are a code plus params next to the English fallback.
	m := e.mux()
	code, body, _ := post(m, "/api/v1/import/fakeclient/apply", map[string]any{"token": pv.Token, "items": []string{"bad1"}})
	if code != 400 || body["code"] != "import.item_unsupported" || body["params"].(map[string]any)["key"] != "bad1" || body["error"] == "" {
		t.Fatalf("%d %v", code, body)
	}
	code, body, _ = post(m, "/api/v1/import/fakeclient/apply", map[string]any{"token": pv.Token, "items": []string{"zzz"}})
	if code != 400 || body["code"] != "import.unknown_item" {
		t.Fatalf("%d %v", code, body)
	}
	e.p.err = NotRecognised("fakeclient")
	code, body, _ = do(m, upload(t, "/api/v1/import/fakeclient/preview", []byte("junk")))
	if code != 422 || body["code"] != "import.not_recognised" {
		t.Fatalf("%d %v", code, body)
	}
}

func TestImportNeverTakesQueueOrHistory(t *testing.T) {
	ctx := context.Background()
	items := []Item{
		// A parser that wrongly marks things it must never take as supported.
		{Key: "queue1", Kind: "queue", Name: "Some.Show.S01E01", Status: StatusSupported},
		{Key: "hist1", Kind: "history", Name: "Old.Movie", Status: StatusSupported},
		{Key: "partial1", Kind: "partial_download", Name: "half.nzb"},
		{Key: "tor1", Kind: "torrent", Name: "linux.iso", Status: StatusSupported},
		{Key: "tor2", Kind: "torrent_resume", Name: "linux.iso.fastresume"},
		{Key: "script1", Kind: "script", Name: "post.sh"},
		// Only a setting is taken.
		{Key: "c1", Kind: KindCategory, Category: &Category{Name: "tv"}},
	}
	e := newEnv(t, items, nil)
	jr := job.NewRepo(e.st)
	if _, err := jr.Create(ctx, job.NewJob{Name: "already.here", Category: "tv", NZB: []byte("<nzb/>")}); err != nil {
		t.Fatal(err)
	}
	before := dump(t, e.st)
	pv := e.preview(t)
	for _, it := range pv.Items {
		if it.Key == "c1" {
			continue
		}
		if it.Status != StatusUnsupported || it.Selected {
			t.Errorf("%s (%s) is %s, selected=%v", it.Key, it.Kind, it.Status, it.Selected)
		}
		if len(it.Messages) == 0 || it.Messages[len(it.Messages)-1].Code != "import.not_settings" {
			t.Errorf("%s has no import.not_settings message: %+v", it.Key, it.Messages)
		}
	}
	// Naming them anyway is refused, and a default apply takes only the category.
	all := []string{"queue1", "hist1", "tor1"}
	body, _ := json.Marshal(Choices{Token: pv.Token, Items: &all})
	if _, err := e.f.Apply(ctx, body); !errors.Is(err, ErrBadChoice) {
		t.Fatalf("applying a queue item: %v", err)
	}
	res, err := apply(t, e, Choices{Token: pv.Token})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 || res.Items[0].Kind != KindCategory {
		t.Fatalf("applied %+v", res.Items)
	}
	// The queue and history are as they were; nothing of the other client's was added.
	after := dump(t, e.st)
	if !strings.Contains(after, "already.here") {
		t.Fatal("the existing job is gone")
	}
	for _, name := range []string{"Some.Show", "Old.Movie", "half.nzb", "linux.iso", "post.sh"} {
		if strings.Contains(after, name) {
			t.Errorf("%s was imported", name)
		}
	}
	if strings.Count(after, "jobs ") != strings.Count(before, "jobs ") {
		t.Error("the number of jobs changed")
	}
	var n int
	for _, tbl := range []string{"jobs", "history"} {
		if err := e.st.Read().QueryRow(`SELECT count(*) FROM ` + tbl).Scan(&n); err == nil && tbl == "jobs" && n != 1 {
			t.Errorf("%d jobs", n)
		}
	}
}

func TestImportUploadBounded(t *testing.T) {
	e := newEnv(t, sampleItems(), nil)
	e.p.max = 4 << 10
	m := e.mux()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	big := bytes.Repeat([]byte("a"), 400<<10)
	code, body, _ := do(m, upload(t, "/api/v1/import/fakeclient/preview", big))
	if code != 400 || body["code"] != "import.upload_unreadable" {
		t.Fatalf("a large upload: %d %v", code, body)
	}
	if e.p.calls != 0 {
		t.Fatal("the parser ran on an oversize upload")
	}
	// A file just over the limit but inside the framing slack is refused by the flow.
	code, body, _ = do(m, upload(t, "/api/v1/import/fakeclient/preview", bytes.Repeat([]byte("a"), 5<<10)))
	if code != 400 || body["code"] != "import.upload_unreadable" || e.p.calls != 0 {
		t.Fatalf("a file over the limit: %d %v", code, body)
	}
	// Wrong shapes of upload.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/fakeclient/preview", strings.NewReader("plain"))
	if code, body, _ := do(m, req); code != 400 || body["code"] != "import.upload_format" {
		t.Fatalf("not multipart: %d %v", code, body)
	}
	// A good upload is parsed in memory; nothing is written to disk.
	if code, _, _ := do(m, upload(t, "/api/v1/import/fakeclient/preview", []byte("small"))); code != 200 || e.p.calls != 1 {
		t.Fatalf("a small upload: %d, parsed %d", code, e.p.calls)
	}
	if ents, _ := os.ReadDir(tmp); len(ents) != 0 {
		t.Fatalf("the upload left %d files in the temp folder", len(ents))
	}
}

func TestImportFoldersApplyAndRollback(t *testing.T) {
	dir := t.TempDir()
	inc, comp, newComp := filepath.Join(dir, "inc"), filepath.Join(dir, "comp"), filepath.Join(dir, "newcomp")
	for _, d := range []string{inc, comp, newComp} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	folders := storage.NewFolders(storage.Settings{IncompleteDir: inc, CompleteDir: comp})
	items := []Item{
		{Key: "f1", Kind: KindFolder, Folder: &Folder{Role: RoleComplete, Path: newComp}},
		{Key: "f2", Kind: KindFolder, Folder: &Folder{Role: RoleIncomplete, Path: inc}},
	}
	e := newEnv(t, items, func(o *Options) { o.Folders = folders })
	before := dump(t, e.st)
	pv := e.preview(t)
	st := map[string]Status{}
	for _, it := range pv.Items {
		st[it.Key] = it.Status
	}
	if st["f1"] != StatusChanged || st["f2"] != StatusSupported {
		t.Fatalf("%v", st)
	}
	all := []string{"f1", "f2"}
	if _, err := apply(t, e, Choices{Token: pv.Token, Items: &all}); err != nil {
		t.Fatal(err)
	}
	if folders.Complete() != newComp {
		t.Fatalf("the live complete folder is %s", folders.Complete())
	}
	if _, err := e.f.Rollback(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if folders.Complete() != comp {
		t.Fatalf("after the rollback the complete folder is %s", folders.Complete())
	}
	if got := dump(t, e.st); got != before {
		t.Fatalf("rollback did not restore the folders:\nbefore %s\nafter %s", before, got)
	}
}

func TestPendingStoresNothingWhenIdle(t *testing.T) {
	p := NewPending[int](time.Hour)
	tok, _ := p.Put(1)
	if v, ok := p.Get(tok); !ok || v != 1 || p.Len() != 1 {
		t.Fatal("get")
	}
	if !p.Drop(tok) || p.Drop(tok) || p.Len() != 0 {
		t.Fatal("drop")
	}
}
