package plugins

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/plugins/tagging/tagger"
)

// The first-party plugins (GONZBD-200) live in plugins/<id>/ and are shipped as the packages
// in plugins/dist, listed in plugins/catalogue.json. These tests run each of them in the
// plugin host, and check the catalogue against the packages and the first-party key.

const firstPartyKeyID = "15cc10cfaf0fcba5"

func repoPath(parts ...string) string {
	return filepath.Join(append([]string{"..", ".."}, parts...)...)
}

// installFirstParty copies the source of plugins/<id> (its manifest, entry and interface files,
// not its Go code) into the test's plugin folder, builds a WebAssembly entry, and lets mutate
// change the manifest first.
func installFirstParty(t *testing.T, e *testEnv, id string, mutate func(*Manifest)) {
	t.Helper()
	src := repoPath("plugins", id)
	b, err := os.ReadFile(filepath.Join(src, ManifestFile)) //nolint:gosec // a fixed path in the repository
	if err != nil {
		t.Fatal(err)
	}
	m, err := ParseManifest(b)
	if err != nil {
		t.Fatalf("the manifest of %s: %v", id, err)
	}
	if mutate != nil {
		mutate(&m)
	}
	dst := filepath.Join(e.dir, id)
	if err := os.MkdirAll(dst, 0o750); err != nil {
		t.Fatal(err)
	}
	mb, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dst, ManifestFile), mb, 0o600); err != nil {
		t.Fatal(err)
	}
	copyOne := func(rel string) {
		data, err := os.ReadFile(filepath.Join(src, rel)) //nolint:gosec // a fixed path in the repository
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dst, rel)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, rel), data, 0o600); err != nil { //nolint:gosec // a path in the test's own folder
			t.Fatal(err)
		}
	}
	switch m.Kind {
	case KindJS:
		copyOne(m.Entry)
	case KindWasm:
		if err := os.WriteFile(filepath.Join(dst, m.Entry), buildWasm(t, "./plugins/"+id), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if m.UI != nil {
		if err := filepath.WalkDir(filepath.Join(src, "ui"), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(src, p)
			copyOne(rel)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func saveSettings(t *testing.T, e *testEnv, id string, values map[string]any) {
	t.Helper()
	upd := SettingsUpdate{}
	for k, v := range values {
		b, _ := json.Marshal(v)
		upd[k] = b
	}
	if _, err := e.mgr.SaveSettings(context.Background(), id, upd); err != nil {
		t.Fatalf("saving the settings of %s: %v", id, err)
	}
}

func pluginLogText(e *testEnv, id string) string {
	logs, _ := e.mgr.Logs(id)
	var b strings.Builder
	for _, l := range logs {
		b.WriteString(l.Level + ": " + l.Msg + "\n")
	}
	return b.String()
}

// ---- failure-link ----

// detailJobs is a Jobs that can say where a job came from, like gonzbd's own.
type detailJobs struct {
	*fakeJobs
	detail map[string]JobDetail
}

func (d detailJobs) Detail(ctx context.Context, id string) (JobDetail, error) {
	if j, ok := d.detail[id]; ok {
		return j, nil
	}
	info, err := d.Get(ctx, id)
	return JobDetail{JobInfo: info}, err
}

type storedLink struct {
	ID    string `json:"id"`
	URL   string `json:"url"`
	Label string `json:"label"`
}

func storedLinks(t *testing.T, e *testEnv) []storedLink {
	t.Helper()
	v, found, err := e.mgr.repo.kvGet(context.Background(), "failure-link", "links")
	if err != nil || !found {
		t.Fatalf("kv links = %q %v %v", v, found, err)
	}
	var out []storedLink
	if err := json.Unmarshal([]byte(v), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (e *testEnv) failed(id string) {
	e.t.Helper()
	if _, err := e.invoke("failure-link", Event{Type: HookJobFailed, Job: &JobInfo{ID: id}}); err != nil {
		e.t.Fatalf("job.failed %s: %v", id, err)
	}
}

// TestPluginFailureLink runs the failure-link plugin (JavaScript) in the host: a job that fails gets
// the address of its indexer's page, from the NZB's meta tags or the host it was fetched from, through
// the template of the settings or else the home page; a job whose indexer is not known gets a record
// saying so; the records are bounded; and the plugin has a panel in the details of a finished job.
// It fails if a link names the wrong indexer, a template is not filled in and escaped, the home page
// is used when the settings forbid it, or the storage grows without bound.
func TestPluginFailureLink(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.MaxFailures = 1000 })
	jobs := detailJobs{fakeJobs: e.jobs, detail: map[string]JobDetail{}}
	e.start(func(o *Options) { o.Jobs, o.MaxFailures = jobs, 1000 })
	installFirstParty(t, e, "failure-link", nil)
	e.enable("failure-link")
	saveSettings(t, e, "failure-link", map[string]any{"templates": []string{
		"geek.example = https://geek.example/search?q={name}&cat={meta.category}",
		"indexer.example = https://indexer.example/s/{host}?q={name}",
		"not a template",
	}})
	add := func(id string, d JobDetail) {
		d.JobInfo = JobInfo{ID: id, Name: "Show S01E01 PROPER & more", State: "failed"}
		jobs.detail[id] = d
		e.jobs.jobs[id] = d.JobInfo
	}
	link := func(id string) storedLink {
		t.Helper()
		e.failed(id)
		for _, l := range storedLinks(t, e) {
			if l.ID == id {
				return l
			}
		}
		t.Fatalf("no link was kept for %s", id)
		return storedLink{}
	}

	add("meta", JobDetail{Meta: map[string][]string{"indexer": {"geek.example"}, "category": {"TV > HD"}}})
	if l := link("meta"); l.URL != "https://geek.example/search?q=Show%20S01E01%20PROPER%20%26%20more&cat=TV%20%3E%20HD" || l.Label != "geek.example" {
		t.Errorf("meta tag + template: %+v", l)
	}
	add("fetched", JobDetail{SourceHost: "www.Indexer.Example:8080"})
	if l := link("fetched"); l.URL != "https://indexer.example/s/www.Indexer.Example%3A8080?q=Show%20S01E01%20PROPER%20%26%20more" {
		t.Errorf("source host + template: %+v", l)
	}
	add("home", JobDetail{SourceHost: "other.example"})
	if l := link("home"); l.URL != "https://other.example/" || l.Label != "other.example" {
		t.Errorf("home page: %+v", l)
	}
	// A template of the second candidate wins over the home page of the first.
	add("order", JobDetail{Meta: map[string][]string{"indexer": {"first.example"}}, SourceHost: "indexer.example"})
	if l := link("order"); !strings.HasPrefix(l.URL, "https://indexer.example/s/") {
		t.Errorf("a template should beat a home page: %+v", l)
	}
	// An indexer that is a name, not a host, has no page to guess.
	add("name", JobDetail{Meta: map[string][]string{"indexer": {"My Indexer"}}})
	if l := link("name"); l.URL != "" || l.Label != "My Indexer" {
		t.Errorf("a name: %+v", l)
	}
	add("nothing", JobDetail{})
	if l := link("nothing"); l.URL != "" || l.Label != "" {
		t.Errorf("nothing known: %+v", l)
	}
	// Another tag names the indexer when the settings say so.
	saveSettings(t, e, "failure-link", map[string]any{"meta_keys": []string{"x-site"}})
	add("custom", JobDetail{Meta: map[string][]string{"indexer": {"ignored.example"}, "x-site": {"geek.example"}}})
	if l := link("custom"); !strings.HasPrefix(l.URL, "https://geek.example/search?q=") {
		t.Errorf("custom meta tag: %+v", l)
	}
	// The home page can be switched off.
	saveSettings(t, e, "failure-link", map[string]any{"fallback_home": false})
	add("nohome", JobDetail{SourceHost: "other.example"})
	if l := link("nohome"); l.URL != "" || l.Label != "other.example" {
		t.Errorf("home page switched off: %+v", l)
	}
	if !strings.Contains(pluginLogText(e, "failure-link"), "ignored template") {
		t.Errorf("a template that is not one was not reported:\n%s", pluginLogText(e, "failure-link"))
	}

	// The same job failing again replaces its record; the storage stays bounded.
	for i := range 170 {
		add(fmt.Sprintf("bulk%d", i), JobDetail{SourceHost: "other.example"})
		e.failed(fmt.Sprintf("bulk%d", i))
	}
	e.failed("bulk169")
	links := storedLinks(t, e)
	if len(links) != 150 || links[len(links)-1].ID != "bulk169" || links[0].ID != "bulk20" {
		t.Errorf("%d links kept, first %q, last %q", len(links), links[0].ID, links[len(links)-1].ID)
	}
	if slices.ContainsFunc(links, func(l storedLink) bool { return l.ID == "meta" }) {
		t.Error("the oldest record was kept past the bound")
	}

	// The panel is in the details of a finished job, and its files are there.
	m := e.mgr.get("failure-link").manifest
	var slots []string
	for _, p := range m.UI.Panels {
		slots = append(slots, p.Slot)
		if _, err := os.Stat(filepath.Join(e.dir, "failure-link", "ui", p.Entry)); err != nil {
			t.Errorf("panel %s: %v", p.ID, err)
		}
		if p.Title["nl"] == "" {
			t.Errorf("panel %s has no Dutch title", p.ID)
		}
	}
	if !slices.Contains(slots, SlotHistoryDetail) {
		t.Errorf("no panel in %s: %v", SlotHistoryDetail, slots)
	}
}

// ---- cleanup ----

// TestPluginCleanup runs the cleanup plugin (WebAssembly, built from plugins/cleanup) at the
// before-publish hook against a staged output with files that must go, files that must stay, and
// links that lead outside the folder. It fails if a file the rules do not name goes, one they name
// stays, a "keep" rule is overridden, a dry run removes anything, the rules that name every file
// remove it, or anything outside the job's staging folder is touched: a link to a file outside is
// removed itself and what it points at survives, and a link to a folder outside is never entered.
func TestPluginCleanup(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, func(o *Options) { o.MaxFailures = 1000 })
	installFirstParty(t, e, "cleanup", nil)
	e.enable("cleanup")

	build := func() stagingRig {
		r := newStagingRig(t)
		write := func(rel, body string) {
			p := filepath.Join(r.stage, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write("Sample/sample.mkv", "sample")
		write("art/cover.jpg", "tiny")
		write("art/poster.jpg", strings.Repeat("p", 3000))
		write("keep-me.nfo", "nfo")
		write("notes/readme.txt", "txt")
		// movie.nfo is made by newStagingRig, with links named dirlink, filelink and relescape.
		if err := os.Symlink(filepath.Join(r.outside, "secret.txt"), filepath.Join(r.stage, "evil.nfo")); err != nil {
			t.Fatal(err)
		}
		return r
	}
	run := func(r stagingRig) {
		e.mgr.RunSync(WithStagingDir(ctx, r.stage), HookBeforePublish, e.job())
	}
	exists := func(r stagingRig, rel string) bool {
		_, err := os.Lstat(filepath.Join(r.stage, filepath.FromSlash(rel)))
		return err == nil
	}

	saveSettings(t, e, "cleanup", map[string]any{
		"rules": []string{"*.nfo", "sample/*", "*.jpg smaller:1KB", "ext:txt", "nonsense smaller:"},
		"keep":  []string{"keep-me.nfo"},
	})
	r := build()
	run(r)
	for _, gone := range []string{"movie.nfo", "evil.nfo", "Sample/sample.mkv", "Sample", "art/cover.jpg", "notes/readme.txt", "notes", "sub/b.txt", "sub/deep"} {
		if exists(r, gone) {
			t.Errorf("%s was not removed", gone)
		}
	}
	for _, stays := range []string{"movie.mkv", "keep-me.nfo", "art/poster.jpg", "art", "sub/..weird..name", "dirlink", "filelink", "relescape", "empty"} {
		if !exists(r, stays) {
			t.Errorf("%s was removed", stays)
		}
	}
	r.outsideIntact(t) // evil.nfo pointed at secret.txt; dirlink at the folder
	if !strings.Contains(pluginLogText(e, "cleanup"), "removed 7 files") || !strings.Contains(pluginLogText(e, "cleanup"), `rule "nonsense smaller:" ignored`) {
		t.Errorf("the plugin's log:\n%s", pluginLogText(e, "cleanup"))
	}

	// A rule that names everything removes nothing: that would leave no output.
	saveSettings(t, e, "cleanup", map[string]any{"rules": []string{"*"}, "keep": nil})
	r = build()
	run(r)
	if !exists(r, "movie.mkv") || !exists(r, "movie.nfo") {
		t.Error("rules that name every file removed some of them")
	}
	if !strings.Contains(pluginLogText(e, "cleanup"), "nothing was removed") {
		t.Errorf("the plugin's log:\n%s", pluginLogText(e, "cleanup"))
	}

	// A dry run says what would go and removes nothing.
	saveSettings(t, e, "cleanup", map[string]any{"rules": []string{"*.nfo"}, "dry_run": true})
	r = build()
	run(r)
	if !exists(r, "movie.nfo") || !exists(r, "evil.nfo") || !strings.Contains(pluginLogText(e, "cleanup"), "would remove (dry run) 3 files") {
		t.Errorf("dry run: %s", pluginLogText(e, "cleanup"))
	}

	// Folders that end up empty can be kept.
	saveSettings(t, e, "cleanup", map[string]any{"rules": []string{"sample/*"}, "dry_run": false, "remove_empty_dirs": false})
	r = build()
	run(r)
	if exists(r, "Sample/sample.mkv") || !exists(r, "Sample") {
		t.Error("remove_empty_dirs=false: the file should go and its folder stay")
	}

	// A staged tree that is not offered (any other hook) is not reached at all.
	r = build()
	e.mgr.RunSync(ctx, HookJobAdded, e.job())
	if !exists(r, "movie.nfo") {
		t.Error("the plugin touched files outside before-publish")
	}
	r.outsideIntact(t)
}

// ---- tagging ----

// TestPluginTagging runs the tagging service (remote, an HTTP server the user starts) in-process and
// has gonzbd deliver job.added events to it: the rules of the plugin's settings form travel with the
// event, the answer is stored in the plugin's storage and the panel can read it from there. It fails
// if a rule tags a job it does not match (or misses one it does), the number of tags is not bounded,
// an event without a good signature is answered, a job without tags leaves a record, a rule that does
// not parse stops the other rules, or the storage keeps growing with the number of jobs.
func TestPluginTagging(t *testing.T) {
	ctx := context.Background()
	var secret atomic.Value
	secret.Store("")
	var logged atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tagger.Handler{Secret: secret.Load().(string), Log: func(string, ...any) { logged.Add(1) }}.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	e := newEnv(t, func(o *Options) { o.MaxFailures = 1000 })
	installFirstParty(t, e, "tagging", func(m *Manifest) {
		m.Entry = srv.URL + "/events"
		m.Hosts = []string{strings.TrimPrefix(srv.URL, "http://")}
		m.Limits.TimeoutMS = 3000
	})
	_, creds := e.enable("tagging")
	if creds == nil {
		t.Fatal("no credentials were made for the remote plugin")
	}
	secret.Store(creds.SigningSecret)
	saveSettings(t, e, "tagging", map[string]any{"rules": []string{
		"4K: name~2160p|uhd; size>8GB",
		"Anime: category=anime",
		"Big: size>1GB",
		"Small: size<10MB",
		"broken rule without a colon",
		"Repack: name~\\b(proper|repack)\\b",
		"Doubled: category=ANIME",
		"Doubled: category=anime",
	}})
	add := func(id, name, category string, bytes int64) {
		e.jobs.jobs[id] = JobInfo{ID: id, Name: name, Category: category, State: "downloading", Bytes: bytes}
		e.mgr.RunSync(ctx, HookJobAdded, e.jobs.jobs[id])
	}
	tags := func(id string) []string {
		v, found, err := e.mgr.repo.kvGet(ctx, "tagging", "tags."+id)
		if err != nil {
			t.Fatal(err)
		}
		if !found {
			return nil
		}
		var out []string
		if err := json.Unmarshal([]byte(v), &out); err != nil {
			t.Fatalf("tags.%s = %q: %v", id, v, err)
		}
		return out
	}
	const gb = int64(1 << 30)
	add("a", "Movie.2160p.UHD.BluRay", "movies", 12*gb)
	add("b", "Some.Show.S01E01.PROPER.720p", "anime", 2*gb)
	add("c", "Tiny.Thing", "", 5<<20)
	add("d", "Plain.Release", "tv", 500<<20)
	for id, want := range map[string][]string{
		"a": {"4K", "Big"},
		"b": {"Anime", "Big", "Repack", "Doubled"},
		"c": {"Small"},
		"d": nil,
	} {
		if got := tags(id); !slices.Equal(got, want) {
			t.Errorf("job %s tags = %v, want %v", id, got, want)
		}
	}
	if logged.Load() == 0 {
		t.Error("a rule that cannot be read was not reported")
	}
	// The number of tags follows the setting.
	saveSettings(t, e, "tagging", map[string]any{"max_tags": 1})
	add("e", "Movie.2160p.UHD.BluRay", "anime", 12*gb)
	if got := tags("e"); !slices.Equal(got, []string{"4K"}) {
		t.Errorf("max_tags 1: %v", got)
	}

	// The event the service got carried the settings and was signed; a bad signature is refused.
	post := func(sig string) int {
		body := `{"type":"job.added","job":{"id":"x","name":"Movie.2160p","bytes":1},"settings":{"rules":["T: name~movie"]}}`
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/events", strings.NewReader(body))
		if sig == "good" {
			sig = notify.Sign(creds.SigningSecret, []byte(body))
		}
		req.Header.Set("X-Gonzbd-Signature", sig)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}
	if c := post("good"); c != http.StatusOK {
		t.Errorf("a signed event: %d", c)
	}
	for _, bad := range []string{"", "sha256=00", "good-not"} {
		if c := post(bad); c != http.StatusUnauthorized {
			t.Errorf("signature %q: %d, want 401", bad, c)
		}
	}

	// The storage is bounded: old tags make room for new ones.
	for i := range 260 {
		add(fmt.Sprintf("many%d", i), "Tiny", "", 1)
	}
	keys, _ := e.mgr.repo.kvList(ctx, "tagging", "tags.")
	if len(keys) != MaxRecentKeys || tags("many259") == nil || tags("many0") != nil || tags("a") != nil {
		t.Errorf("%d tag records kept, newest %v, oldest %v", len(keys), tags("many259"), tags("many0"))
	}
	if v, found, _ := e.mgr.repo.kvGet(ctx, "tagging", "settings.rules"); !found || v == "" {
		t.Error("making room for tags removed the plugin's settings")
	}

	// The panel is in the job's details and in those of a finished job.
	var slots []string
	for _, p := range e.mgr.get("tagging").manifest.UI.Panels {
		slots = append(slots, p.Slot)
	}
	slices.Sort(slots)
	if !slices.Equal(slots, []string{SlotHistoryDetail, SlotJobDetail}) {
		t.Errorf("panels in %v", slots)
	}
}

// ---- the catalogue ----

// TestPackReproducible fails if a package depends on anything but the files: the time they were
// made, the order the file system lists them in or the folder they were in. A checksum and a
// signature over a package are only worth something if the same files give the same bytes.
func TestPackReproducible(t *testing.T) {
	src := repoPath("plugins", "failure-link")
	pack := func(mtime int64) []byte {
		dir := t.TempDir()
		for _, f := range []string{"index.js", ManifestFile, "ui/panel.html", "ui/panel.js", "z-last.txt", "a-first.txt"} {
			p := filepath.Join(dir, filepath.FromSlash(f))
			if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
				t.Fatal(err)
			}
			data := []byte(f)
			if b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(f))); err == nil { //nolint:gosec // a fixed path in the repository
				data = b
			}
			if err := os.WriteFile(p, data, 0o600); err != nil { //nolint:gosec // a path in the test's own folder
				t.Fatal(err)
			}
			tm := time.Unix(mtime, 0)
			if err := os.Chtimes(p, tm, tm); err != nil {
				t.Fatal(err)
			}
		}
		out := filepath.Join(t.TempDir(), "p.zip")
		if _, err := Pack(dir, out); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out) //nolint:gosec // the test's own file
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if a, b := pack(1_000_000_000), pack(1_700_000_000); !slices.Equal(a, b) {
		t.Error("two packs of the same files differ")
	}
}

type problems []string

func (p *problems) addf(format string, a ...any) { *p = append(*p, fmt.Sprintf(format, a...)) }

// verifyCatalogueSignatures checks that every version of the catalogue has a signature file
// next to its package, that the catalogue lists the same signature, and that the signature
// verifies against the keys the manager trusts, with the key id wantKey.
func verifyCatalogueSignatures(ctx context.Context, m *Manager, root string, cat Catalogue, wantKey string) problems {
	var p problems
	for _, e := range cat.Plugins {
		for _, v := range e.Versions {
			sigFile := filepath.Join(root, strings.TrimSuffix(v.URL, ".zip")+".sig")
			b, err := os.ReadFile(sigFile) //nolint:gosec // a path in the repository
			if err != nil {
				p.addf("%s %s: the signature file %s is missing", e.ID, v.Version, filepath.Base(sigFile))
				continue
			}
			doc, err := ParseSignature(b)
			if err != nil {
				p.addf("%s %s: %v", e.ID, v.Version, err)
				continue
			}
			if doc.KeyID != wantKey {
				p.addf("%s %s: signed by key %q, want %q", e.ID, v.Version, doc.KeyID, wantKey)
			}
			if !strings.EqualFold(doc.SHA256, v.SHA256) {
				p.addf("%s %s: the signature is over %s, the package is %s", e.ID, v.Version, doc.SHA256, v.SHA256)
			}
			if doc.Signature != v.Signature || doc.KeyID != v.KeyID {
				p.addf("%s %s: the catalogue does not list the signature of %s (run `go run ./scripts/firstparty sigs`)", e.ID, v.Version, filepath.Base(sigFile))
			}
			ver, err := m.Verify(ctx, v.SHA256, &doc)
			if err != nil || ver.State != SigValid || ver.KeyID != wantKey {
				p.addf("%s %s: the signature does not verify: %+v %v", e.ID, v.Version, ver, err)
			}
		}
	}
	return p
}

func sha256File(t *testing.T, path string) (string, int64) {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // a path in the repository
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), int64(len(b))
}

func readCatalogue(t *testing.T, path string) Catalogue {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // a path in the repository
	if err != nil {
		t.Fatal(err)
	}
	var c Catalogue
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		t.Fatalf("the catalogue: %v", err)
	}
	if c.Format != CatalogueFormat || c.Version != 1 {
		t.Fatalf("the catalogue is %q version %d", c.Format, c.Version)
	}
	return c
}

// TestFirstPartyCatalogue checks plugins/catalogue.json against the packages in plugins/dist:
// every plugin in plugins/ is listed; every entry's package exists, has the SHA-256 and size the
// catalogue lists and unpacks like an installation does; its manifest is valid, is the one the
// entry describes, and has a settings form and English and Dutch labels for everything the interface
// shows; the package loads in the plugin host; the plugin has a documentation page in the site's
// navigation; and every version has a signature file that verifies against the built-in first-party
// key (id 15cc10cfaf0fcba5), listed in the catalogue too.
//
// Until the first signature file exists the signatures are not checked, and the test says so in its
// output; from the first .sig file on, a version without a valid signature fails the test.
func TestFirstPartyCatalogue(t *testing.T) {
	ctx := context.Background()
	cat := readCatalogue(t, repoPath("plugins", "catalogue.json"))
	e := newEnv(t)
	if k := firstPartyKey(); k.ID != firstPartyKeyID {
		t.Fatalf("the first-party key is %s, not %s", k.ID, firstPartyKeyID)
	}

	listed := map[string]bool{}
	for _, entry := range cat.Plugins {
		listed[entry.ID] = true
		if len(entry.Versions) == 0 {
			t.Errorf("%s has no versions", entry.ID)
		}
		for _, v := range entry.Versions {
			name := entry.ID + " " + v.Version
			if strings.Contains(v.URL, "..") || strings.HasPrefix(v.URL, "/") || strings.Contains(v.URL, "://") {
				t.Errorf("%s: the package address %q is not inside plugins/", name, v.URL)
				continue
			}
			pkg := repoPath("plugins", filepath.FromSlash(v.URL))
			if _, err := os.Stat(pkg); err != nil {
				t.Errorf("%s: the package is missing: %v", name, err)
				continue
			}
			sum, size := sha256File(t, pkg)
			if sum != v.SHA256 {
				t.Errorf("%s: the package has sha256 %s, the catalogue lists %s (run `make plugins`)", name, sum, v.SHA256)
			}
			if v.Size != size {
				t.Errorf("%s: the package is %d bytes, the catalogue lists %d", name, size, v.Size)
			}
			dir := filepath.Join(e.dir, entry.ID)
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			root, err := ExtractPackage(pkg, dir)
			if err != nil {
				t.Errorf("%s: the package does not unpack: %v", name, err)
				continue
			}
			mb, err := os.ReadFile(filepath.Join(root, ManifestFile)) //nolint:gosec // just unpacked
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			m, err := ParseManifest(mb)
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			checkFirstPartyManifest(t, name, entry, v, m, root)
			if _, _, err := func() (Info, *Credentials, error) {
				if err := e.mgr.Scan(ctx); err != nil {
					return Info{}, nil, err
				}
				return e.mgr.Enable(ctx, entry.ID)
			}(); err != nil {
				t.Errorf("%s: the package does not load in the plugin host: %v", name, err)
			}
		}
	}
	srcs, _ := filepath.Glob(repoPath("plugins", "*", ManifestFile))
	for _, s := range srcs {
		if id := filepath.Base(filepath.Dir(s)); !listed[id] {
			t.Errorf("plugins/%s is not in the catalogue (run `make plugins`)", id)
		}
	}
	if len(cat.Plugins) < 3 {
		t.Errorf("the catalogue lists %d plugins, want the three first-party plugins", len(cat.Plugins))
	}

	sigs, _ := filepath.Glob(repoPath("plugins", "dist", "*.sig"))
	if len(sigs) == 0 {
		t.Log("SIGNATURES NOT CHECKED: there are no .sig files in plugins/dist yet; sign with scripts/sign-first-party.sh <keyfile>")
		return
	}
	for _, p := range verifyCatalogueSignatures(ctx, e.mgr, repoPath("plugins"), cat, firstPartyKeyID) {
		t.Error(p)
	}
}

// checkFirstPartyManifest checks what a catalogue entry promises about the manifest in its package.
func checkFirstPartyManifest(t *testing.T, name string, entry CatalogueEntry, v CatalogueVersion, m Manifest, root string) {
	t.Helper()
	if m.ID != entry.ID || m.Version != v.Version || m.Kind != entry.Kind || m.Name != entry.Name {
		t.Errorf("%s: the manifest is %s %s (%s) %q, the catalogue says %s %s (%s) %q", name, m.ID, m.Version, m.Kind, m.Name, entry.ID, v.Version, entry.Kind, entry.Name)
	}
	if m.MinGonzbd != v.MinGonzbd || !slices.Equal(m.Capabilities, v.Capabilities) || !slices.Equal(m.Hosts, v.Hosts) {
		t.Errorf("%s: the catalogue's preview (capabilities, hosts, min_gonzbd) differs from the manifest", name)
	}
	if m.Description == "" {
		t.Errorf("%s: no description", name)
	}
	if m.Kind != KindRemote {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(m.Entry))); err != nil {
			t.Errorf("%s: the entry is missing from the package: %v", name, err)
		}
	}
	schema := m.Schema()
	if len(schema.Fields) == 0 {
		t.Errorf("%s: no settings form", name)
	}
	needBoth := func(what string, l Labels) {
		for _, loc := range []string{"en", "nl"} {
			if strings.TrimSpace(l[loc]) == "" {
				t.Errorf("%s: %s has no %s text", name, what, loc)
			}
		}
	}
	for _, f := range schema.Fields {
		needBoth("the label of "+f.Key, f.Label)
		needBoth("the help of "+f.Key, f.Help)
		for _, o := range f.Options {
			needBoth("the option "+o.Value+" of "+f.Key, o.Label)
		}
	}
	if m.UI != nil {
		dir := m.UI.Dir
		if dir == "" {
			dir = "ui"
		}
		for _, mn := range m.UI.Menu {
			needBoth("the menu entry "+mn.ID, mn.Label)
		}
		for _, p := range m.UI.Pages {
			needBoth("the page "+p.ID, p.Title)
		}
		for _, p := range m.UI.Panels {
			needBoth("the panel "+p.ID, p.Title)
			if _, err := os.Stat(filepath.Join(root, dir, filepath.FromSlash(p.Entry))); err != nil {
				t.Errorf("%s: the panel %s: %v", name, p.ID, err)
			}
		}
		if _, err := os.Stat(filepath.Join(root, dir, "gonzbd-ui.js")); err != nil {
			t.Errorf("%s: the page script is missing from the package: %v", name, err)
		}
	}
	// A page of the documentation, in the navigation of the site.
	if _, err := os.Stat(repoPath("docs", "plugins", m.ID+".md")); err != nil {
		t.Errorf("%s: no documentation page: %v", name, err)
	}
	nav, _ := os.ReadFile(repoPath("mkdocs.yml"))
	if !strings.Contains(string(nav), "plugins/"+m.ID+".md") {
		t.Errorf("%s: docs/plugins/%s.md is not in the nav of mkdocs.yml", name, m.ID)
	}
	if entry.Homepage == "" || !strings.HasSuffix(entry.Homepage, "/plugins/"+m.ID+"/") {
		t.Errorf("%s: the homepage %q is not the documentation page", name, entry.Homepage)
	}
}

// TestFirstPartySignatureCheck is the signature half of TestFirstPartyCatalogue, run with a key of
// its own: it fails if a missing, forged, misdirected or unlisted signature passes the check, or a
// good one does not.
func TestFirstPartySignatureCheck(t *testing.T) {
	ctx := context.Background()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	_, other, _ := ed25519.GenerateKey(nil)
	e := newEnv(t)
	if _, err := e.mgr.AddTrustedKey(ctx, base64.StdEncoding.EncodeToString(pub), "test"); err != nil {
		t.Fatal(err)
	}
	keyID := KeyID(pub)

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dist"), 0o750); err != nil {
		t.Fatal(err)
	}
	var cat Catalogue
	for _, id := range []string{"one", "two"} {
		body := []byte("package " + id)
		pkg := filepath.Join(root, "dist", id+"-1.0.0.zip")
		if err := os.WriteFile(pkg, body, 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		hexSum := hex.EncodeToString(sum[:])
		doc := Sign(priv, hexSum)
		b, _ := json.Marshal(doc)
		if err := os.WriteFile(strings.TrimSuffix(pkg, ".zip")+".sig", b, 0o600); err != nil {
			t.Fatal(err)
		}
		cat.Plugins = append(cat.Plugins, CatalogueEntry{ID: id, Versions: []CatalogueVersion{{Version: "1.0.0", URL: "dist/" + id + "-1.0.0.zip", SHA256: hexSum, Signature: doc.Signature, KeyID: doc.KeyID}}})
	}
	if p := verifyCatalogueSignatures(ctx, e.mgr, root, cat, keyID); len(p) != 0 {
		t.Fatalf("good signatures refused: %v", p)
	}
	if p := verifyCatalogueSignatures(ctx, e.mgr, root, cat, "0000000000000000"); len(p) == 0 {
		t.Error("a signature by another key than the first-party key passed")
	}

	mutate := func(name string, f func(c *Catalogue)) {
		c := cat
		c.Plugins = slices.Clone(cat.Plugins)
		for i := range c.Plugins {
			c.Plugins[i].Versions = slices.Clone(c.Plugins[i].Versions)
		}
		f(&c)
		if p := verifyCatalogueSignatures(ctx, e.mgr, root, c, keyID); len(p) == 0 {
			t.Errorf("%s passed", name)
		}
	}
	mutate("a catalogue that does not list the signature", func(c *Catalogue) { c.Plugins[0].Versions[0].Signature = "" })
	mutate("a package that changed after it was signed", func(c *Catalogue) { c.Plugins[1].Versions[0].SHA256 = strings.Repeat("0", 64) })
	// A signature by a key nobody trusts, with the right key id written in.
	forged := Sign(other, cat.Plugins[0].Versions[0].SHA256)
	forged.KeyID = keyID
	b, _ := json.Marshal(forged)
	if err := os.WriteFile(filepath.Join(root, "dist", "one-1.0.0.sig"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if p := verifyCatalogueSignatures(ctx, e.mgr, root, cat, keyID); len(p) == 0 {
		t.Error("a forged signature passed")
	}
	if err := os.Remove(filepath.Join(root, "dist", "two-1.0.0.sig")); err != nil {
		t.Fatal(err)
	}
	if p := verifyCatalogueSignatures(ctx, e.mgr, root, cat, keyID); !slices.ContainsFunc(p, func(s string) bool { return strings.Contains(s, "two 1.0.0: the signature file") }) {
		t.Errorf("a missing signature file passed: %v", p)
	}
}
