package sabimport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

func fixture(t testing.TB) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "sabnzbd.ini"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func openStore(t testing.TB) (*store.Store, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(dir, "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st, dir
}

// dump renders every table the import can touch, deterministically.
func dump(t testing.TB, st *store.Store) string {
	t.Helper()
	var sb strings.Builder
	for _, tbl := range []string{"servers", "server_stats", "server_usage", "categories", "api_keys", "settings", "rss_feeds", "rss_rules"} {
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

func okTest(_ context.Context, s servers.Server) servers.TestResult {
	return servers.TestResult{OK: true, Stage: servers.StageOK, Message: "ok " + s.Host}
}

func newImporter(t testing.TB, st *store.Store, dir string, mod func(*Options)) *Importer {
	t.Helper()
	o := Options{Store: st, CompleteDir: filepath.Join(dir, "complete"), IncompleteDir: filepath.Join(dir, "incomplete"), TestServer: okTest}
	for _, d := range []string{o.CompleteDir, o.IncompleteDir} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if mod != nil {
		mod(&o)
	}
	return New(o)
}

func itemOf(pv Preview, area, name, setting string) (Item, bool) {
	for _, it := range pv.Items {
		if it.Area == area && it.Name == name && it.Setting == setting {
			return it, true
		}
	}
	return Item{}, false
}

func planFixture(t *testing.T, cur State) Preview {
	t.Helper()
	p, err := Parse(bytes.NewReader(fixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	return Plan(context.Background(), p, cur)
}

func TestSabIniMapping(t *testing.T) {
	// Fails if a SABnzbd setting is mapped to the wrong gonzbd field or status, a secret is shown, or an unsupported setting goes unlisted.
	pv := planFixture(t, State{CompleteDir: "/downloads/complete", IncompleteDir: "/downloads/incomplete"})

	if len(pv.Servers) != 4 {
		t.Fatalf("servers: %d", len(pv.Servers))
	}
	byName := map[string]ServerPlan{}
	for _, s := range pv.Servers {
		byName[s.Name] = s
	}
	tls := byName["Primary TLS"]
	if tls.Host != "news.primary.example.com" || tls.Port != 563 || !tls.TLS || tls.Username != "alice" ||
		tls.srv.Password != "s3cret-primary" || tls.MaxConns != 30 || tls.PipelineDepth != 2 || tls.Priority != 0 ||
		tls.Role != servers.RolePrimary || !tls.Enabled || tls.RetentionDays != 3000 ||
		tls.QuotaBytes != 500<<30 || tls.QuotaPeriod != servers.PeriodMonthly || tls.QuotaResetDay != 1 || !tls.Selected {
		t.Errorf("Primary TLS: %+v", tls)
	}
	plain := byName["Primary plain"]
	if plain.TLS || plain.Port != 119 || plain.Role != servers.RoleFallback || plain.Priority != 1 {
		t.Errorf("Primary plain: %+v", plain)
	}
	if tls.Account != "alice@news.primary.example.com" || plain.Account != tls.Account || tls.AccountMaxConns != 30 {
		t.Errorf("accounts: %q %q %d", tls.Account, plain.Account, tls.AccountMaxConns)
	}
	block := byName["Block backup"]
	if block.srv.Password != "pass#1" || block.Role != servers.RoleFallback || block.Priority != 5 ||
		block.QuotaBytes != 100<<30 || block.Account != "" || !block.Importable {
		t.Errorf("Block backup: %+v", block)
	}
	broken := byName["Broken credential"]
	if broken.Importable || broken.Selected || !strings.Contains(broken.Problem, "!!!encoded!!!") || broken.Enabled {
		t.Errorf("Broken credential: %+v", broken)
	}

	cats := map[string]CategoryPlan{}
	for _, c := range pv.Categories {
		cats[c.Name] = c
	}
	if c := cats["tv"]; c.Dir != "tv" || c.PostProcess != 3 || c.Priority != 0 {
		t.Errorf("tv: %+v", c)
	}
	if c := cats["movies"]; c.Dir != "movies" || c.PostProcess != 2 || c.Priority != 1 {
		t.Errorf("movies: %+v", c)
	}
	if c := cats["music"]; c.Dir != "/mnt/other/music" || c.PostProcess != 1 || c.Priority != 0 {
		t.Errorf("music: %+v", c)
	}
	if c := cats["sneaky"]; c.Dir != "" {
		t.Errorf("sneaky kept a traversing dir: %+v", c)
	}
	if _, ok := cats["*"]; !ok || len(pv.Categories) != 5 {
		t.Errorf("categories: %+v", pv.Categories)
	}

	if len(pv.APIKeys) != 2 || pv.APIKeys[0].Scope != "main" || pv.APIKeys[1].Scope != "nzb" ||
		pv.APIKeys[0].key == pv.APIKeys[1].key || pv.APIKeys[0].Value != "…0000" || pv.APIKeys[1].Value != "…1111" {
		t.Errorf("keys: %+v", pv.APIKeys)
	}
	if pv.Bandwidth == nil || pv.Bandwidth.BytesPerSecond != 10<<20 || pv.Bandwidth.Percent != 50 {
		t.Errorf("bandwidth: %+v", pv.Bandwidth)
	}

	want := []struct {
		area, name, setting string
		status              Status
	}{
		{AreaServer, "Primary TLS", "host", StatusSupported},
		{AreaServer, "Primary TLS", "ssl", StatusSupported},
		{AreaServer, "Primary TLS", "password", StatusSupported},
		{AreaServer, "Primary TLS", "connections", StatusSupported},
		{AreaServer, "Primary TLS", "quota", StatusChanged},
		{AreaServer, "Primary TLS", "ssl_verify", StatusUnsupported},
		{AreaServer, "Primary TLS", "timeout", StatusUnsupported},
		{AreaServer, "Primary plain", "optional", StatusUnsupported},
		{AreaServer, "Primary plain", "priority", StatusSupported},
		{AreaServer, "Broken credential", "password", StatusUnsupported},
		{AreaCategory, "tv", "dir", StatusChanged},
		{AreaScript, "tv", "script", StatusUnsupported},
		{AreaPath, "movies", "dir", StatusChanged},
		{AreaPath, "music", "dir", StatusChanged},
		{AreaCategory, "music", "priority", StatusChanged},
		{AreaCategory, "sneaky", "dir", StatusUnsupported},
		{AreaCategory, "movies", "pp", StatusSupported},
		{AreaAPIKey, "main", "api_key", StatusSupported},
		{AreaAPIKey, "nzb", "nzb_key", StatusSupported},
		{AreaPath, "", "complete_dir", StatusChanged},
		{AreaPath, "", "download_dir", StatusChanged},
		{AreaBandwidth, "", "bandwidth_max", StatusChanged},
		{AreaOther, "", "direct_unpack", StatusChanged},
		{AreaOther, "", "propagation_delay", StatusChanged},
		{AreaScript, "", "script_dir", StatusUnsupported},
		{AreaScript, "", "queue_complete", StatusUnsupported},
		{AreaOther, "", "dirscan_dir", StatusUnsupported},
		{AreaOther, "", "email_server", StatusUnsupported},
		{AreaOther, "", "password", StatusUnsupported},
		{AreaOther, "", "quota_size", StatusUnsupported},
		{AreaFeed, "feed one", "uri", StatusSupported},
		{AreaFeed, "feed one", "filters", StatusChanged},
		{AreaSection, "apprise", "[apprise]", StatusUnsupported},
	}
	for _, w := range want {
		it, ok := itemOf(pv, w.area, w.name, w.setting)
		if !ok {
			t.Errorf("no item %s/%s/%s", w.area, w.name, w.setting)
			continue
		}
		if it.Status != w.status {
			t.Errorf("%s/%s/%s: status %s, want %s (%s)", w.area, w.name, w.setting, it.Status, w.status, it.Reason)
		}
		if w.status != StatusSupported && it.Reason == "" {
			t.Errorf("%s/%s/%s: no reason", w.area, w.name, w.setting)
		}
	}
	if _, ok := itemOf(pv, AreaScript, "", "pre_script"); ok {
		t.Error("pre_script = None is listed although no script is set")
	}
	if pv.Counts.Supported == 0 || pv.Counts.Unsupported == 0 || pv.Counts.Changed == 0 {
		t.Errorf("counts: %+v", pv.Counts)
	}
	raw, _ := json.Marshal(pv)
	for _, secret := range []string{"s3cret-primary", "pass#1", "706173732331", "fake-main-key-for-tests-0000", "fake-nzb-key-for-tests-1111", "webpass-FAKE", "mailpass-FAKE", "RSSKEY-FAKE"} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Errorf("preview JSON leaks %q", secret)
		}
	}
}

func TestSabIniMappingDuplicatesAndConflicts(t *testing.T) {
	// Fails if a server matching host, port and username, a differing API key, a changed path or a shared category folder goes unreported.
	cur := State{
		Servers:    []servers.Server{{ID: "e1", Name: "Mine", Host: "NEWS.primary.example.com", Port: 563, Username: "alice"}},
		Categories: []categories.Category{{Name: "TV", Dir: "tv"}, {Name: "shows", Dir: "movies"}},
		MainKey:    "fake-other-main-key-0000", NZBKey: "fake-nzb-key-for-tests-1111",
		BandwidthLimit: 123456, CompleteDir: "/downloads/complete", IncompleteDir: "/downloads/incomplete",
	}
	pv := planFixture(t, cur)
	var dup ServerPlan
	for _, s := range pv.Servers {
		if s.Name == "Primary TLS" {
			dup = s
		}
	}
	if !dup.Duplicate || dup.DuplicateOf != "Mine" || dup.Selected {
		t.Errorf("duplicate not detected: %+v", dup)
	}
	kinds := map[string]bool{}
	for _, c := range pv.Conflicts {
		kinds[c.Kind+"/"+c.Subject] = true
	}
	for _, k := range []string{"server_duplicate/Primary TLS", "api_key/main", "path/complete_dir", "path/download_dir", "category_name/tv", "category_dir/movies", "bandwidth/bandwidth_limit"} {
		if !kinds[k] {
			t.Errorf("conflict %s not listed: %+v", k, pv.Conflicts)
		}
	}
	if kinds["api_key/nzb"] {
		t.Error("identical nzb key reported as conflict")
	}
	if pv.APIKeys[0].Selected || !pv.APIKeys[1].Selected {
		t.Errorf("default key selection: %+v", pv.APIKeys)
	}
	for _, p := range pv.Paths {
		if !strings.Contains(p.Warning, "mapped") {
			t.Errorf("path %s has no mapping warning", p.Setting)
		}
	}
}

func TestSabIniUnreadableCredentialFormats(t *testing.T) {
	// Fails if a malformed encoded password is imported as garbage instead of being named as unreadable.
	for _, pw := range []string{"!!!encoded!!!zz", "!!!encoded!!!7", "!!!encoded!!!7g"} {
		if _, err := decodePassword(pw); err == nil {
			t.Errorf("%q decoded", pw)
		}
	}
	if got, err := decodePassword("!!!encoded!!! a20"); err != nil || got != "\n " {
		// " a" is 0x0a (SABnzbd pads values below 16 with a space), "20" a space.
		t.Errorf("padded hex: %q %v", got, err)
	}
	if got, err := decodePassword("plain"); err != nil || got != "plain" {
		t.Errorf("plain: %q %v", got, err)
	}
}

func TestParseConfigObj(t *testing.T) {
	// Fails if the parser mishandles comments, quoting, lists, multiline values or nesting.
	src := "\xef\xbb\xbf# top comment\n__version__ = 19\n[misc]\n a = 1 # trailing\n b = \"x # not a comment\"\n c = 'q'\n d = one, two,three\n e = single,\n f = ,\n g = \"\"\"line1\nline2\"\"\"\n h =\n [[sub one]]\n  k = v\n  [[[deep]]]\n   z = 9\n[servers]\n[[x]]\nhost = h\nbad line\n"
	p, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	misc := p.Root.Child("misc")
	for k, want := range map[string]string{"a": "1", "b": "x # not a comment", "c": "q", "d": "one,two,three", "e": "single", "f": "", "g": "line1\nline2", "h": ""} {
		if got, ok := misc.Get(k); !ok || got != want {
			t.Errorf("%s = %q (%v), want %q", k, got, ok, want)
		}
	}
	if !misc.Values["d"].IsList || len(misc.Values["d"].List) != 3 || !misc.Values["e"].IsList || len(misc.Values["f"].List) != 0 {
		t.Errorf("lists: %+v %+v %+v", misc.Values["d"], misc.Values["e"], misc.Values["f"])
	}
	if v, _ := misc.Child("sub one").Child("deep").Get("z"); v != "9" {
		t.Errorf("nested: %q", v)
	}
	if v, _ := p.Root.Get("__version__"); v != "19" {
		t.Errorf("root: %q", v)
	}
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "not a setting") {
		t.Errorf("warnings: %v", p.Warnings)
	}
	if _, err := Parse(strings.NewReader("just text\n[other]\nk=v\n")); !errors.Is(err, ErrNotSabIni) {
		t.Errorf("non sabnzbd.ini: %v", err)
	}
}

func FuzzSabIniParse(f *testing.F) {
	// Fails if Parse panics, hangs or returns neither a result nor an error for any input.
	f.Add(fixture(f))
	f.Add([]byte("[misc]\na = \"\"\"x\n"))
	f.Add([]byte("[[a]]\n[[[b]]]\n[misc]\n'k' = 'v\nk2 = \"a\" b\n"))
	f.Add([]byte("[servers]\n[[x]]\npassword = !!!encoded!!!zz\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := Parse(bytes.NewReader(data))
		if err == nil {
			if p == nil || p.Root == nil {
				t.Fatal("nil result without error")
			}
			// Planning whatever parsed must not panic either.
			pv := Plan(context.Background(), p, State{})
			if _, err := json.Marshal(pv); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func seed(t *testing.T, st *store.Store) {
	t.Helper()
	ctx := context.Background()
	repo := servers.NewRepo(st)
	dup, err := repo.Create(ctx, servers.Server{Name: "Existing primary", Host: "news.primary.example.com", Port: 563, TLS: true, Username: "alice",
		Password: "old-pass", MaxConns: 5, Enabled: true, Priority: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, servers.Server{Name: "Unrelated", Host: "other.example.org", Port: 119, Username: "u", Password: "p", MaxConns: 2, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO server_stats(server_id, bytes, ok) VALUES (?, 99, 7)`, dup.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	cr := categories.NewRepo(st)
	for _, c := range []categories.Category{{Name: "tv", Dir: "old-tv", PostProcess: 1}, {Name: "keepme", Dir: "k", Priority: 2, PostProcess: 3}} {
		if err := cr.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	kr := apikeys.NewRepo(st)
	if err := kr.Set(ctx, apikeys.ScopeMain, "fake-existing-main-key-0000"); err != nil {
		t.Fatal(err)
	}
	if err := kr.Set(ctx, apikeys.ScopeNZB, "fake-existing-nzb-key-0000"); err != nil {
		t.Fatal(err)
	}
	if err := settings.New(st).SetBandwidthLimit(ctx, 5000); err != nil {
		t.Fatal(err)
	}
}

func TestSabImportPreviewOnly(t *testing.T) {
	// Fails if previewing changes any server, category, key or setting, records an import, or returns a secret in the JSON.
	st, dir := openStore(t)
	seed(t, st)
	im := newImporter(t, st, dir, nil)
	before := dump(t, st)

	_, pv, err := im.Preview(context.Background(), fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if dump(t, st) != before {
		t.Fatal("preview changed the configuration")
	}
	if rec, err := im.Last(context.Background()); err != nil || rec != nil {
		t.Fatalf("preview recorded an import: %+v %v", rec, err)
	}
	if pv.Token == "" || pv.ExpiresAt == "" {
		t.Errorf("no token: %+v", pv)
	}

	// The same through HTTP; the response body is what a client sees.
	mux := http.NewServeMux()
	im.Routes(mux)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "sabnzbd.ini")
	_, _ = fw.Write(fixture(t))
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/api/v1/import/sabnzbd/preview", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body)
	}
	for _, secret := range []string{"s3cret-primary", "pass#1", "706173732331", "fake-main-key-for-tests-0000", "fake-nzb-key-for-tests-1111",
		"webpass-FAKE", "mailpass-FAKE", "RSSKEY-FAKE", "old-pass", "fake-existing-main-key-0000"} {
		if strings.Contains(rec.Body.String(), secret) {
			t.Errorf("preview response leaks %q", secret)
		}
	}
	if dump(t, st) != before {
		t.Fatal("HTTP preview changed the configuration")
	}
	if im.Pending() != 2 {
		t.Errorf("pending %d", im.Pending())
	}
}

func TestSabConfigImport(t *testing.T) {
	// Fails if apply skips the explicit choices, replaces a conflicting key without being asked, or rollback does not restore every table exactly.
	ctx := context.Background()
	st, dir := openStore(t)
	seed(t, st)
	reloads := 0
	im := newImporter(t, st, dir, func(o *Options) {
		o.OnChange = func(context.Context) error { reloads++; return nil }
	})
	before := dump(t, st)

	// Default choices: the conflicting main key and bandwidth limit stay.
	token, pv, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	if !res.RollbackAvailable || res.ImportID == "" || reloads != 1 {
		t.Errorf("result: %+v reloads %d", res, reloads)
	}
	srvs, _ := servers.NewRepo(st).List(ctx)
	names := map[string]servers.Server{}
	for _, s := range srvs {
		names[s.Name] = s
	}
	if len(srvs) != 4 || names["Existing primary"].MaxConns != 5 || names["Primary plain"].Password != "s3cret-primary" || names["Block backup"].Password != "pass#1" {
		t.Errorf("servers after default apply: %+v", srvs)
	}
	if _, ok := names["Broken credential"]; ok {
		t.Error("server with unreadable password was imported")
	}
	kr := apikeys.NewRepo(st)
	if k, _ := kr.Get(ctx, apikeys.ScopeMain); k != "fake-existing-main-key-0000" {
		t.Errorf("main key replaced without being asked: %q", k)
	}
	if lim, _ := settings.New(st).BandwidthLimit(ctx); lim != 5000 {
		t.Errorf("bandwidth replaced without being asked: %d", lim)
	}
	for _, a := range res.APIKeys {
		if a.Name == "main API key" && a.Action != "skipped" {
			t.Errorf("main key: %+v", a)
		}
	}
	if len(res.ServerChecks) != 2 || len(res.PathChecks) == 0 {
		t.Errorf("checks: %+v %+v", res.ServerChecks, res.PathChecks)
	}
	if _, err := im.Apply(ctx, token, Choices{}); !errors.Is(err, ErrUnknownToken) {
		t.Errorf("token reusable: %v", err)
	}
	if _, err := im.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if after := dump(t, st); after != before {
		t.Fatalf("rollback is not exact\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if reloads != 2 {
		t.Errorf("reloads %d", reloads)
	}
	if _, err := im.Rollback(ctx, ""); !errors.Is(err, ErrAlreadyRolledBack) {
		t.Errorf("second rollback: %v", err)
	}

	// Explicit choices: overwrite the duplicate, replace keys and limit.
	token, _, err = im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	yes := true
	res, err = im.Apply(ctx, token, Choices{
		Servers:    []string{"news.primary.example.com", "news.block.example.net"},
		Categories: []string{"tv", "movies"}, ReplaceAPIKeys: true, Bandwidth: &yes,
	})
	if err != nil {
		t.Fatal(err)
	}
	srvs, _ = servers.NewRepo(st).List(ctx)
	if len(srvs) != 3 {
		t.Fatalf("servers: %+v", srvs)
	}
	var upd servers.Server
	for _, s := range srvs {
		if s.Host == "news.primary.example.com" {
			upd = s
		}
	}
	if upd.Name != "Primary TLS" || upd.MaxConns != 30 || upd.Password != "s3cret-primary" {
		t.Errorf("duplicate not overwritten: %+v", upd)
	}
	if k, _ := kr.Get(ctx, apikeys.ScopeMain); k != "fake-main-key-for-tests-0000" {
		t.Errorf("main key %q", k)
	}
	if k, _ := kr.Get(ctx, apikeys.ScopeNZB); k != "fake-nzb-key-for-tests-1111" {
		t.Errorf("nzb key %q", k)
	}
	if lim, _ := settings.New(st).BandwidthLimit(ctx); lim != 10<<20 {
		t.Errorf("bandwidth %d", lim)
	}
	cs, _ := categories.NewRepo(st).List(ctx)
	got := map[string]categories.Category{}
	for _, c := range cs {
		got[c.Name] = c
	}
	if got["tv"].Dir != "tv" || got["movies"].PostProcess != 2 || got["keepme"].Dir != "k" || got["music"].Name != "" {
		t.Errorf("categories: %+v", cs)
	}
	if rec, err := im.Last(ctx); err != nil || rec == nil || !rec.RollbackAvailable || rec.ID != res.ImportID {
		t.Errorf("last: %+v %v", rec, err)
	}
	if _, err := im.Rollback(ctx, "not-the-latest"); !errors.Is(err, ErrNotLatest) {
		t.Errorf("wrong id: %v", err)
	}
	if _, err := im.Rollback(ctx, res.ImportID); err != nil {
		t.Fatal(err)
	}
	if after := dump(t, st); after != before {
		t.Fatalf("second rollback is not exact\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if rec, _ := im.Last(ctx); rec == nil || rec.RollbackAvailable {
		t.Errorf("rollback still offered: %+v", rec)
	}
	// Choosing something the preview does not contain, or cannot import, is refused.
	token, _, _ = im.Preview(ctx, fixture(t))
	if _, err := im.Apply(ctx, token, Choices{Servers: []string{"nope"}}); !errors.Is(err, ErrBadChoice) {
		t.Errorf("unknown server: %v", err)
	}
	if _, err := im.Apply(ctx, token, Choices{Servers: []string{"broken.example.org"}}); !errors.Is(err, ErrBadChoice) {
		t.Errorf("unimportable server: %v", err)
	}
	if dump(t, st) != before {
		t.Error("refused apply changed state")
	}
	_ = pv
}

func TestSabConfigImportOnEmptyDatabase(t *testing.T) {
	// Fails if rollback of an import into an empty configuration leaves the imported rows or keys behind.
	ctx := context.Background()
	st, dir := openStore(t)
	im := newImporter(t, st, dir, nil)
	before := dump(t, st)
	token, _, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	if dump(t, st) == before {
		t.Fatal("apply changed nothing")
	}
	if _, err := im.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if after := dump(t, st); after != before {
		t.Fatalf("rollback not exact:\n%s", after)
	}
}

func TestSabImportScriptsNeverRun(t *testing.T) {
	// Fails if an imported script setting is executed, copied, or its folder is read, or if scripts are not listed as unsupported.
	ctx := context.Background()
	st, dir := openStore(t)
	scripts := filepath.Join(dir, "scripts")
	marker := filepath.Join(dir, "marker")
	if err := os.MkdirAll(scripts, 0o755); err != nil { //nolint:gosec // the test needs a runnable script folder
		t.Fatal(err)
	}
	sh := "#!/bin/sh\ntouch " + marker + "\n"
	for _, n := range []string{"run.sh", "tv-notify.py"} {
		if err := os.WriteFile(filepath.Join(scripts, n), []byte(sh), 0o755); err != nil { //nolint:gosec // an executable script that must never run
			t.Fatal(err)
		}
	}
	// An unreadable folder: any attempt to list or open it would fail the import.
	if err := os.Chmod(scripts, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(scripts, 0o755) }) //nolint:gosec // restore so the temp dir can be removed
	ini := "[misc]\nscript_dir = " + scripts + "\npre_script = run.sh\nqueue_complete = run.sh\nend_queue_script = run.sh\ncomplete_dir = " + dir + "/c\n" +
		"[categories]\n[[tv]]\nscript = tv-notify.py\ndir = tv\n[nscript]\nnscript_enable = 1\nnscript_script = run.sh\n" +
		"[servers]\n[[a.example.com]]\nhost = a.example.com\nconnections = 2\n"
	im := newImporter(t, st, dir, nil)
	token, pv, err := im.Preview(ctx, []byte(ini))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []struct{ area, name, setting string }{
		{AreaScript, "", "script_dir"}, {AreaScript, "", "pre_script"}, {AreaScript, "", "queue_complete"},
		{AreaScript, "", "end_queue_script"}, {AreaScript, "tv", "script"}, {AreaScript, "nscript", "[nscript]"},
	} {
		it, ok := itemOf(pv, w.area, w.name, w.setting)
		if !ok || it.Status != StatusUnsupported {
			t.Errorf("%+v not listed unsupported: %+v", w, it)
		}
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an imported script ran (marker: %v)", err)
	}
	for _, pc := range res.PathChecks {
		if strings.Contains(pc.Path, "scripts") {
			t.Errorf("script folder was checked: %+v", pc)
		}
	}
	// Nothing was copied anywhere under the data directory.
	_ = filepath.Walk(dir, func(p string, _ os.FileInfo, _ error) error {
		if strings.HasSuffix(p, "run.sh") && !strings.HasPrefix(p, scripts) {
			t.Errorf("script copied to %s", p)
		}
		return nil
	})
}

func TestSabImportUploadNotRetained(t *testing.T) {
	// Fails if the uploaded file or its unmapped secrets stay on disk or in memory after apply, cancel or expiry.
	ctx := context.Background()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	st, dir := openStore(t)
	im := newImporter(t, st, dir, func(o *Options) { o.TTL = 80 * time.Millisecond })
	mux := http.NewServeMux()
	im.Routes(mux)
	upload := func() string {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, _ := mw.CreateFormFile("file", "sabnzbd.ini")
		_, _ = fw.Write(fixture(t))
		_ = mw.Close()
		req := httptest.NewRequest("POST", "/api/v1/import/sabnzbd/preview", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var pv Preview
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &pv) != nil {
			t.Fatalf("preview: %d %s", rec.Code, rec.Body)
		}
		return pv.Token
	}
	noTemp := func(when string) {
		t.Helper()
		ents, _ := os.ReadDir(tmp)
		if len(ents) != 0 {
			t.Errorf("%s: temp files left: %v", when, ents)
		}
	}

	token := upload()
	noTemp("after preview")
	if im.Pending() != 1 {
		t.Fatalf("pending %d", im.Pending())
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	if im.Pending() != 0 {
		t.Errorf("pending after apply: %d", im.Pending())
	}
	noTemp("after apply")

	token = upload()
	if !im.Cancel(token) || im.Pending() != 0 || im.Cancel(token) {
		t.Errorf("cancel: pending %d", im.Pending())
	}
	noTemp("after cancel")

	token = upload()
	deadline := time.Now().Add(5 * time.Second)
	for im.Pending() != 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if im.Pending() != 0 {
		t.Fatal("preview did not expire")
	}
	if _, err := im.Apply(ctx, token, Choices{}); !errors.Is(err, ErrUnknownToken) {
		t.Errorf("expired token: %v", err)
	}
	noTemp("after expiry")

	// Settings the import does not map never reach the database files.
	files, _ := filepath.Glob(filepath.Join(dir, "g.db*"))
	if len(files) == 0 {
		t.Fatal("no database files")
	}
	for _, f := range files {
		data, _ := os.ReadFile(f) //nolint:gosec // paths come from the test temp dir
		for _, s := range []string{"webpass-FAKE", "mailpass-FAKE", "smtp.example.com", "[sabnzbd]"} {
			if bytes.Contains(data, []byte(s)) {
				t.Errorf("%s contains unmapped upload content %q", filepath.Base(f), s)
			}
		}
	}
	var sum string
	if err := st.Read().QueryRow(`SELECT summary FROM sab_imports`).Scan(&sum); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"s3cret-primary", "pass#1", "fake-main-key-for-tests-0000"} {
		if strings.Contains(sum, s) {
			t.Errorf("import record summary contains %q", s)
		}
	}
}

func TestSabImportPostChecks(t *testing.T) {
	// Fails if an unreachable server or an unusable path is not reported, or is reported without naming what failed.
	ctx := context.Background()
	st, dir := openStore(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close() // nothing listens here any more
	notDir := filepath.Join(dir, "afile")
	if err := os.WriteFile(notDir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	ini := fmt.Sprintf("[misc]\ncomplete_dir = %s/sub\ndownload_dir = %s\n[categories]\n[[movies]]\ndir = %s/movies\n[servers]\n[[down.example]]\nhost = 127.0.0.1\nport = %d\nconnections = 2\nusername = u\npassword = secret-zzz\n[[off]]\nhost = 127.0.0.1\nport = %d\nusername = v\nconnections = 1\nenable = 0\n",
		notDir, dir, notDir, port, port)
	im := newImporter(t, st, dir, func(o *Options) { o.TestServer = nil })
	token, _, err := im.Preview(ctx, []byte(ini))
	if err != nil {
		t.Fatal(err)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	var down, off *ServerCheck
	for i := range res.ServerChecks {
		switch res.ServerChecks[i].Name {
		case "down.example":
			down = &res.ServerChecks[i]
		case "off":
			off = &res.ServerChecks[i]
		}
	}
	if down == nil || down.OK || down.Message == "" || down.Stage == "" || down.Port != port {
		t.Errorf("unreachable server not reported: %+v", res.ServerChecks)
	}
	if off == nil || !off.Skipped {
		t.Errorf("disabled server: %+v", off)
	}
	bad, good := 0, 0
	for _, pc := range res.PathChecks {
		switch {
		case !pc.OK && !pc.Skipped && strings.Contains(pc.Message, notDir):
			bad++
		case pc.OK:
			good++
		}
	}
	if bad < 2 || good < 2 { // complete_dir and the category folder fail; the two running dirs pass
		t.Errorf("path checks: %+v", res.PathChecks)
	}
	if !res.RollbackAvailable {
		t.Error("failed checks must not undo the import")
	}
	joined := strings.Join(res.Warnings, "\n")
	if !strings.Contains(joined, "down.example") || !strings.Contains(joined, notDir) {
		t.Errorf("warnings do not name the failures: %v", res.Warnings)
	}
	raw, _ := json.Marshal(res)
	if bytes.Contains(raw, []byte("secret-zzz")) {
		t.Error("apply result leaks a password")
	}
}

func TestSabImportHTTP(t *testing.T) {
	// Fails if the routes do not map errors to the documented status codes or the last-import endpoint misreports rollback availability.
	st, dir := openStore(t)
	im := newImporter(t, st, dir, nil)
	mux := http.NewServeMux()
	im.Routes(mux)
	do := func(method, path, ct, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	if rec := do("GET", "/api/v1/import/sabnzbd", "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"last":null`) || !strings.Contains(rec.Body.String(), `"rollback_available":false`) {
		t.Errorf("empty last: %d %s", rec.Code, rec.Body)
	}
	if rec := do("POST", "/api/v1/import/sabnzbd/preview", "application/json", "{}"); rec.Code != 400 {
		t.Errorf("non-multipart preview: %d", rec.Code)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "x.ini")
	_, _ = fw.Write([]byte("hello"))
	_ = mw.Close()
	if rec := do("POST", "/api/v1/import/sabnzbd/preview", mw.FormDataContentType(), body.String()); rec.Code != 422 {
		t.Errorf("not an ini: %d %s", rec.Code, rec.Body)
	}
	if rec := do("POST", "/api/v1/import/sabnzbd/apply", "application/json", `{"token":"nope"}`); rec.Code != 404 {
		t.Errorf("unknown token: %d", rec.Code)
	}
	if rec := do("POST", "/api/v1/import/sabnzbd/rollback", "", ""); rec.Code != 404 {
		t.Errorf("rollback without import: %d", rec.Code)
	}
	token, _, _ := im.Preview(context.Background(), fixture(t))
	if rec := do("POST", "/api/v1/import/sabnzbd/apply", "application/json", `{"token":"`+token+`","servers":["zzz"]}`); rec.Code != 400 {
		t.Errorf("bad choice: %d %s", rec.Code, rec.Body)
	}
	rec := do("POST", "/api/v1/import/sabnzbd/apply", "application/json", `{"token":"`+token+`"}`)
	if rec.Code != 200 {
		t.Fatalf("apply: %d %s", rec.Code, rec.Body)
	}
	if rec := do("GET", "/api/v1/import/sabnzbd", "", ""); !strings.Contains(rec.Body.String(), `"rollback_available":true`) {
		t.Errorf("last: %s", rec.Body)
	}
	if rec := do("POST", "/api/v1/import/sabnzbd/rollback", "application/json", `{"id":"other"}`); rec.Code != 409 {
		t.Errorf("wrong id: %d", rec.Code)
	}
	if rec := do("POST", "/api/v1/import/sabnzbd/rollback", "application/json", `{}`); rec.Code != 200 {
		t.Errorf("rollback: %d %s", rec.Code, rec.Body)
	}
	if rec := do("POST", "/api/v1/import/sabnzbd/rollback", "application/json", `{}`); rec.Code != 409 {
		t.Errorf("second rollback: %d", rec.Code)
	}
	token, _, _ = im.Preview(context.Background(), fixture(t))
	if rec := do("POST", "/api/v1/import/sabnzbd/cancel", "application/json", `{"token":"`+token+`"}`); rec.Code != 200 {
		t.Errorf("cancel: %d", rec.Code)
	}
	if rec := do("POST", "/api/v1/import/sabnzbd/cancel", "application/json", `{"token":"`+token+`"}`); rec.Code != 404 {
		t.Errorf("second cancel: %d", rec.Code)
	}
}
