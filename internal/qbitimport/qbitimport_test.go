package qbitimport_test

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/qbitimport"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
)

const (
	hashA = "QUSBlRfGhq7DGtP01cbh2A=="
	hashB = "Mb8iSZv5kQV4v8hZPx3pT0rpnXvEB1uUz"
)

func read(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // fixtures of this package
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// joined is qBittorrent.conf followed by categories.json, as `cat` makes it.
func joined(t testing.TB, ver string) []byte {
	t.Helper()
	return append(append(read(t, ver+"/qBittorrent.conf"), '\n'), read(t, ver+"/categories.json")...)
}

type env struct {
	st      *store.Store
	f       *clientimport.Flow
	folders *storage.Folders
	logs    *bytes.Buffer
	root    string
}

func newEnv(t testing.TB, mod func(*clientimport.Options)) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	root := t.TempDir()
	comp, inc := filepath.Join(root, "complete"), filepath.Join(root, "incomplete")
	for _, d := range []string{comp, inc} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	e := &env{st: st, logs: &bytes.Buffer{}, root: root, folders: storage.NewFolders(storage.Settings{IncompleteDir: inc, CompleteDir: comp})}
	o := clientimport.Options{Store: st, Folders: e.folders, Logger: slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))}
	if mod != nil {
		mod(&o)
	}
	e.f = clientimport.NewFlow(qbitimport.New(), o)
	return e
}

// withRoot points the fixture's /downloads at a folder that exists here.
func (e *env) withRoot(b []byte) []byte {
	if err := os.MkdirAll(filepath.Join(e.root, "dl"), 0o750); err != nil {
		panic(err)
	}
	return bytes.ReplaceAll(b, []byte("/downloads"), []byte(filepath.ToSlash(e.root)+"/dl"))
}

func (e *env) preview(t testing.TB, file []byte) clientimport.Preview {
	t.Helper()
	v, err := e.f.Preview(context.Background(), file)
	if err != nil {
		t.Fatal(err)
	}
	return v.(clientimport.Preview)
}

func byKey(pv clientimport.Preview) map[string]clientimport.PreviewItem {
	m := map[string]clientimport.PreviewItem{}
	for _, it := range pv.Items {
		m[it.Key] = it
	}
	return m
}

func apply(t testing.TB, e *env, ch clientimport.Choices) (clientimport.ApplyResult, error) {
	t.Helper()
	body, _ := json.Marshal(ch)
	v, err := e.f.Apply(context.Background(), body)
	if err != nil {
		return clientimport.ApplyResult{}, err
	}
	return v.(clientimport.ApplyResult), nil
}

func exec(t testing.TB, st *store.Store, q string, args ...any) {
	t.Helper()
	err := st.Tx(context.Background(), func(tx *sql.Tx) error { _, err := tx.Exec(q, args...); return err })
	if err != nil {
		t.Fatal(err)
	}
}

func setting(t testing.TB, st *store.Store, key string) (string, bool) {
	t.Helper()
	v, ok, err := settings.New(st).Get(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	return v, ok
}

func codes(ms []clientimport.Message) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.Code)
	}
	return out
}

func has(ms []clientimport.Message, code string) bool {
	for _, m := range ms {
		if m.Code == code {
			return true
		}
	}
	return false
}

func TestQbitImportPreviewMapping(t *testing.T) {
	e := newEnv(t, nil)
	// Something here already differs: a category, the port and a limit.
	exec(t, e.st, `INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at) VALUES ('sonarr', 'old', 0, 1, '[]', 1, 't', 't')`)
	if err := settings.New(e.st).SetTorrentListenPort(context.Background(), 6881); err != nil {
		t.Fatal(err)
	}
	pv := e.preview(t, e.withRoot(joined(t, "v4.6")))
	got := byKey(pv)

	want := map[string]clientimport.Status{
		"category:radarr":                     clientimport.StatusSupported,
		"category:sonarr":                     clientimport.StatusChanged,
		"category:other":                      clientimport.StatusSupported, // outside the default path: imported without a folder
		"category:tv/anime":                   clientimport.StatusUnsupported,
		"folder:complete":                     clientimport.StatusChanged,
		clientimport.SettingSpeedTorrent:      clientimport.StatusSupported,
		clientimport.SettingSpeedTorrentUp:    clientimport.StatusSupported,
		clientimport.SettingAltSpeedTorrent:   clientimport.StatusSupported,
		clientimport.SettingAltSpeedTorrentUp: clientimport.StatusSupported,
		clientimport.SettingSeedRatio:         clientimport.StatusSupported,
		clientimport.SettingSeedMinutes:       clientimport.StatusSupported,
		clientimport.SettingTorrentPort:       clientimport.StatusChanged, // 6881 is set here
		"webui:login":                         clientimport.StatusUnsupported,
		"alt_speed_schedule":                  clientimport.StatusUnsupported,
		"autorun":                             clientimport.StatusUnsupported,
	}
	if len(got) != len(want) {
		t.Errorf("%d items, want %d: %+v", len(got), len(want), pv.Items)
	}
	for k, st := range want {
		if g, ok := got[k]; !ok || g.Status != st {
			t.Errorf("%s: %+v, want %s", k, g, st)
		}
	}
	if c := got["category:radarr"]; c.Details["dir"] != "movies" {
		t.Errorf("radarr dir %v", c.Details["dir"])
	}
	if c := got["category:sonarr"]; c.Conflict == nil || c.Conflict.Code != "import.category_differs" || c.Details["dir"] != "tv" {
		t.Errorf("sonarr %+v", c)
	}
	if c := got["category:other"]; !has(c.Messages, "import.category_dir_dropped") || c.Details["dir"] != "" {
		t.Errorf("other %+v", c)
	}
	// KiB/s in the file, bytes/s here.
	if g := got[clientimport.SettingSpeedTorrent]; g.Details["value"] != "10485760" {
		t.Errorf("download limit %v", g.Details["value"])
	}
	if g := got[clientimport.SettingSpeedTorrentUp]; g.Details["value"] != "1048576" {
		t.Errorf("upload limit %v", g.Details["value"])
	}
	if g := got[clientimport.SettingAltSpeedTorrent]; g.Details["value"] != "2048000" {
		t.Errorf("alt download limit %v", g.Details["value"])
	}
	if g := got[clientimport.SettingSeedRatio]; g.Details["value"] != "2" {
		t.Errorf("ratio %v", g.Details["value"])
	}
	if g := got[clientimport.SettingSeedMinutes]; g.Details["value"] != "1440" {
		t.Errorf("minutes %v", g.Details["value"])
	}
	if g := got[clientimport.SettingTorrentPort]; g.Details["value"] != "51820" || g.Conflict == nil || g.Conflict.Code != "import.setting_differs" {
		t.Errorf("port %+v", g)
	}
	if g := got["webui:login"]; g.Name != "mediauser" || !has(g.Messages, "import.new_key_needed") {
		t.Errorf("web login %+v", g)
	}
	if !has(got["autorun"].Messages, "import.script_never_run") {
		t.Errorf("autorun %+v", got["autorun"])
	}
	if pv.Counts.Unsupported != 4 {
		t.Errorf("counts %+v", pv.Counts)
	}
}

func TestQbitImportApplyMergesCategories(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	exec(t, e.st, `INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at) VALUES ('sonarr', 'old', 2, 3, '[]', 1, 't', 't')`)
	exec(t, e.st, `INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at) VALUES ('mine', 'keep', 1, 1, '[]', 2, 't', 't')`)
	file := e.withRoot(joined(t, "v4.6"))
	cat := func(name string) (dir string, prio, pp int, ok bool) {
		err := e.st.Read().QueryRow(`SELECT dir, priority, post_process FROM categories WHERE name = ?`, name).Scan(&dir, &prio, &pp)
		return dir, prio, pp, err == nil
	}

	// Default: a category that exists keeps its settings, a new one is created.
	pv := e.preview(t, file)
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token}); err != nil {
		t.Fatal(err)
	}
	if d, p, pp, _ := cat("sonarr"); d != "old" || p != 2 || pp != 3 {
		t.Errorf("sonarr changed without being asked: %s %d %d", d, p, pp)
	}
	if d, _, _, ok := cat("radarr"); !ok || d != "movies" {
		t.Errorf("radarr %q %v", d, ok)
	}
	if d, p, pp, _ := cat("mine"); d != "keep" || p != 1 || pp != 1 {
		t.Errorf("a category the file does not have changed: %s %d %d", d, p, pp)
	}

	// Overwrite: only the folder changes; priority and post-processing stay.
	pv = e.preview(t, file)
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true}); err != nil {
		t.Fatal(err)
	}
	if d, p, pp, _ := cat("sonarr"); d != "tv" || p != 2 || pp != 3 {
		t.Errorf("sonarr after overwrite: %s %d %d", d, p, pp)
	}
	// The limits and the port were written the way the settings screens write them.
	if v, _ := setting(t, e.st, settings.TargetLimitKey(settings.TargetTorrent)); v != "10485760" {
		t.Errorf("download limit %q", v)
	}
	if v, _ := setting(t, e.st, settings.TargetSourceKey(settings.TargetTorrent)); v != settings.LimitManual {
		t.Errorf("limit source %q", v)
	}
	if v, _ := setting(t, e.st, settings.KeySeedRatioLimit); v != "2" {
		t.Errorf("ratio %q", v)
	}
	if n, err := settings.New(e.st).TorrentListenPort(ctx); err != nil || n != 51820 {
		t.Errorf("port %d %v", n, err)
	}
	if e.folders.Complete() != filepath.Join(e.root, "dl") {
		t.Errorf("complete folder %s", e.folders.Complete())
	}
}

func TestQbitImportRollbackSettings(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	exec(t, e.st, `INSERT INTO settings(key, value, updated_at) VALUES (?, '123', 't')`, settings.KeySeedMinutesLimit)
	pv := e.preview(t, e.withRoot(joined(t, "v4.6")))
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true}); err != nil {
		t.Fatal(err)
	}
	if v, _ := setting(t, e.st, settings.KeySeedMinutesLimit); v != "1440" {
		t.Fatalf("minutes %q", v)
	}
	if _, err := e.f.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if v, _ := setting(t, e.st, settings.KeySeedMinutesLimit); v != "123" {
		t.Errorf("minutes %q after the rollback", v)
	}
	for _, k := range []string{settings.KeySeedRatioLimit, settings.TargetLimitKey(settings.TargetTorrent), settings.TargetSourceKey(settings.TargetTorrent), settings.KeyTorrentListenPort} {
		if v, ok := setting(t, e.st, k); ok {
			t.Errorf("%s = %q survived the rollback", k, v)
		}
	}
}

func TestQbitImportPathsValidated(t *testing.T) {
	e := newEnv(t, nil)
	cats := `{
 "up": {"save_path": "/data/../../etc"},
 "abs": {"save_path": "/somewhere/else"},
 "win": {"save_path": "C:\\Users\\me\\tv"},
 "unc": {"save_path": "\\\\nas\\share\\tv"},
 "nul": {"save_path": "tv\u0000x"},
 "rel": {"save_path": "shows/tv"},
 "in": {"save_path": "/data/torrents/in/deep"}
}`
	conf := "[BitTorrent]\nSession\\DefaultSavePath=/data/torrents\n"
	pv := e.preview(t, []byte(conf+cats))
	got := byKey(pv)
	for _, n := range []string{"up", "abs", "win", "unc", "nul"} {
		it := got["category:"+n]
		if !has(it.Messages, "import.category_dir_dropped") || it.Details["dir"] != "" {
			t.Errorf("%s kept a path that manual entry would refuse: %+v", n, it)
		}
	}
	if got["category:rel"].Details["dir"] != "shows/tv" || got["category:in"].Details["dir"] != "in/deep" {
		t.Errorf("relative paths: %+v %+v", got["category:rel"], got["category:in"])
	}
	// The default save path is a folder that has to exist here and be writable.
	if f := got["folder:complete"]; f.Status != clientimport.StatusUnsupported || !has(f.Messages, "import.folder_unusable") {
		t.Errorf("a folder that does not exist: %+v", f)
	}
	good := filepath.Join(e.root, "newdl")
	if err := os.MkdirAll(good, 0o750); err != nil {
		t.Fatal(err)
	}
	pv = e.preview(t, []byte("[BitTorrent]\nSession\\DefaultSavePath="+filepath.ToSlash(good)+"\n"))
	if f := byKey(pv)["folder:complete"]; f.Status != clientimport.StatusChanged {
		t.Errorf("a usable folder: %+v", f)
	}
	pv = e.preview(t, []byte("[BitTorrent]\nSession\\DefaultSavePath=relative/dir\n"))
	if f := byKey(pv)["folder:complete"]; f.Status != clientimport.StatusUnsupported {
		t.Errorf("a relative folder: %+v", f)
	}
}

func TestQbitImportNoPasswordHash(t *testing.T) {
	e := newEnv(t, nil)
	pv := e.preview(t, e.withRoot(joined(t, "v4.6")))
	it := byKey(pv)["webui:login"]
	if it.Status != clientimport.StatusUnsupported || it.Selected || it.Name != "mediauser" {
		t.Fatalf("%+v", it)
	}
	if len(it.Messages) != 1 || it.Messages[0].Code != "import.new_key_needed" || it.Messages[0].Params["user"] != "mediauser" {
		t.Errorf("the preview does not say a new key is needed: %+v", it.Messages)
	}
	// An English sentence is never part of a message.
	for _, m := range pv.Items {
		for _, msg := range m.Messages {
			if strings.Contains(msg.Code, " ") {
				t.Errorf("prose in a code: %q", msg.Code)
			}
		}
	}
	out, _ := json.Marshal(pv)
	res, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	applied, _ := json.Marshal(res)
	var dump strings.Builder
	for _, tbl := range []string{"settings", "api_keys", "client_imports", "categories", "servers"} {
		rows, err := e.st.Read().Query("SELECT * FROM " + tbl)
		if err != nil {
			continue
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			_ = rows.Scan(ptrs...)
			dump.WriteString(tbl)
			for _, v := range vals {
				dump.WriteString(" " + toString(v))
			}
			dump.WriteString("\n")
		}
		_ = rows.Close()
	}
	for where, text := range map[string]string{"preview": string(out), "apply result": string(applied), "database": dump.String(), "log": e.logs.String()} {
		if strings.Contains(text, hashA) || strings.Contains(text, hashB) || strings.Contains(strings.ToLower(text), "pbkdf2") {
			t.Errorf("the web password hash is in the %s", where)
		}
	}
	// No API key was made from it either.
	var n int
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM api_keys`).Scan(&n); err == nil && n != 0 {
		t.Errorf("%d api keys written", n)
	}
}

func toString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case []byte:
		return string(x)
	case string:
		return x
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// zipOf makes a zip; the payload of every entry in broken is damaged, so
// reading it fails its checksum: a parser that opened it would fail.
func zipOf(t testing.TB, entries map[string][]byte, broken ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range entries {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	out := buf.Bytes()
	for _, name := range broken {
		i := bytes.Index(out, entries[name])
		if i < 0 {
			t.Fatalf("%s is not in the zip", name)
		}
		out[i] ^= 0xff
	}
	return out
}

func TestQbitImportIgnoresTorrentsAndResume(t *testing.T) {
	e := newEnv(t, nil)
	secret := "Secret.Movie.2024.2160p"
	resume := "d8:completedi1e9:save_path13:/data/torrent4:name" + "23:" + secret + "e"

	// 1. The fast-resume data of a torrent by itself.
	pv := e.preview(t, []byte(resume))
	if len(pv.Items) != 1 || pv.Items[0].Status != clientimport.StatusUnsupported || !has(pv.Items[0].Messages, "import.torrents_not_imported") {
		t.Fatalf("fast-resume data: %+v", pv.Items)
	}

	// 2. A zip with the settings and a BT_backup folder. The folder's entries
	// cannot be opened, so reading one would fail the preview.
	zb := zipOf(t, map[string][]byte{
		"qBittorrent/config/qBittorrent.conf":      read(t, "v5.0/qBittorrent.conf"),
		"qBittorrent/config/categories.json":       read(t, "v5.0/categories.json"),
		"qBittorrent/data/BT_backup/aa.fastresume": []byte(resume),
		"qBittorrent/data/BT_backup/aa.torrent":    []byte("d4:name23:" + secret + "e"),
	}, "qBittorrent/data/BT_backup/aa.fastresume", "qBittorrent/data/BT_backup/aa.torrent")
	pv = e.preview(t, zb)
	out, _ := json.Marshal(pv)
	if strings.Contains(string(out), secret) {
		t.Fatal("a torrent's name is in the preview")
	}
	got := byKey(pv)
	if tor, ok := got["torrents"]; !ok || tor.Status != clientimport.StatusUnsupported || tor.Selected {
		t.Errorf("torrents: %+v", tor)
	}
	if _, ok := got["category:sonarr"]; !ok {
		t.Errorf("the settings in the zip were not read: %v", codes(nil))
	}

	// 3. The data file of qBittorrent has the torrents in a [Resume] section.
	conf := "[BitTorrent]\nSession\\Port=6881\n\n[Resume]\n1\\hash=0123456789abcdef\n1\\name=" + secret + "\n"
	pv = e.preview(t, []byte(conf))
	out, _ = json.Marshal(pv)
	if strings.Contains(string(out), secret) || strings.Contains(string(out), "0123456789abcdef") {
		t.Fatal("resume data is in the preview")
	}
	if tor := byKey(pv)["torrents"]; tor.Status != clientimport.StatusUnsupported {
		t.Errorf("torrents: %+v", tor)
	}

	// Applying everything changes no job and writes nothing of the torrents.
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM jobs`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d jobs %v", n, err)
	}
}

func TestQbitImportNeverTakesQueueOrHistory(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	if _, err := job.NewRepo(e.st).Create(ctx, job.NewJob{Name: "already.here", Category: "tv", NZB: []byte("<nzb/>")}); err != nil {
		t.Fatal(err)
	}
	conf := string(e.withRoot(read(t, "v5.0/qBittorrent.conf"))) + "\n[Resume]\n1\\name=linux.iso\n\n" + string(read(t, "v5.0/categories.json"))
	pv := e.preview(t, []byte(conf))
	for _, it := range pv.Items {
		switch it.Kind {
		case clientimport.KindCategory, clientimport.KindFolder, clientimport.KindSetting:
		default:
			t.Errorf("%s is a %s, which is not a setting", it.Key, it.Kind)
		}
	}
	// Naming the torrents item is refused.
	names := []string{"torrents"}
	body, _ := json.Marshal(clientimport.Choices{Token: pv.Token, Items: &names})
	if _, err := e.f.Apply(ctx, body); !errors.Is(err, clientimport.ErrBadChoice) {
		t.Fatalf("applying the torrents: %v", err)
	}
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true}); err != nil {
		t.Fatal(err)
	}
	var jobs int
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM jobs`).Scan(&jobs); err != nil || jobs != 1 {
		t.Errorf("%d jobs %v", jobs, err)
	}
	var name string
	if err := e.st.Read().QueryRow(`SELECT name FROM jobs`).Scan(&name); err != nil || name != "already.here" {
		t.Errorf("the job is %q", name)
	}
	if strings.Contains(e.logs.String(), "linux.iso") {
		t.Error("a torrent name reached the log")
	}
}

func TestQbitImportVersions(t *testing.T) {
	for _, tc := range []struct {
		ver    string
		keys   []string
		absent []string
	}{
		{"v4.6", []string{"category:radarr", "category:sonarr", "folder:complete", clientimport.SettingSpeedTorrent, clientimport.SettingSeedRatio, clientimport.SettingTorrentPort, "webui:login"}, nil},
		{"v5.0", []string{"category:prowlarr", "category:sonarr", "folder:complete", clientimport.SettingSpeedTorrentUp, clientimport.SettingSeedRatio, clientimport.SettingSeedMinutes, clientimport.SettingTorrentPort, "webui:login"}, []string{"autorun", "alt_speed_schedule"}},
	} {
		t.Run(tc.ver, func(t *testing.T) {
			e := newEnv(t, nil)
			pv := e.preview(t, joined(t, tc.ver))
			got := byKey(pv)
			for _, k := range tc.keys {
				if _, ok := got[k]; !ok {
					t.Errorf("%s is missing: %d items", k, len(got))
				}
			}
			for _, k := range tc.absent {
				if _, ok := got[k]; ok {
					t.Errorf("%s should not be listed", k)
				}
			}
		})
	}
	// 5.0: -1 is no limit; the relative category folder stays relative; a
	// zero download limit is the same as here.
	e := newEnv(t, nil)
	got := byKey(e.preview(t, joined(t, "v5.0")))
	if g := got[clientimport.SettingSeedRatio]; g.Details["value"] != "0" {
		t.Errorf("ratio -1 became %v", g.Details["value"])
	}
	if g := got[clientimport.SettingSeedMinutes]; g.Details["value"] != "0" {
		t.Errorf("minutes -1 became %v", g.Details["value"])
	}
	if g := got["category:sonarr"]; g.Details["dir"] != "tv" {
		t.Errorf("sonarr %v", g.Details["dir"])
	}
	if g := got["category:prowlarr"]; g.Details["dir"] != "prowlarr" {
		t.Errorf("prowlarr %v", g.Details["dir"])
	}
	if g := got[clientimport.SettingSpeedTorrent]; g.Selected {
		t.Errorf("an unchanged limit is selected: %+v", g)
	}
	// Files that are not qBittorrent's.
	for _, junk := range []string{"", "hello", "[server]\nhost=x\n", `{"a": 1}`, "<xml/>"} {
		if _, err := e.f.Preview(context.Background(), []byte(junk)); err == nil {
			t.Errorf("%q was accepted", junk)
		}
	}
}

func TestQbitImportRoutes(t *testing.T) {
	e := newEnv(t, nil)
	hub := clientimport.NewHub(slog.Default())
	hub.Register(qbitimport.Client, e.f)
	mux := http.NewServeMux()
	hub.Routes(mux)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for name, b := range map[string][]byte{"qBittorrent.conf": read(t, "v5.0/qBittorrent.conf")} {
		fw, _ := mw.CreateFormFile("file", name)
		_, _ = fw.Write(b)
	}
	fw, _ := mw.CreateFormFile("file", "categories.json")
	_, _ = fw.Write(read(t, "v5.0/categories.json"))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/qbittorrent/preview", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var pv clientimport.Preview
	if err := json.Unmarshal(rec.Body.Bytes(), &pv); err != nil {
		t.Fatal(err)
	}
	got := byKey(pv)
	if _, ok := got["category:sonarr"]; !ok {
		t.Errorf("the categories of the second file are missing: %+v", pv.Items)
	}
	if _, ok := got[clientimport.SettingSpeedTorrentUp]; !ok {
		t.Errorf("the settings of the first file are missing")
	}
}

func TestQbitImportPortFixed(t *testing.T) {
	e := newEnv(t, func(o *clientimport.Options) { o.TorrentPortFixed = true })
	it := byKey(e.preview(t, joined(t, "v5.0")))[clientimport.SettingTorrentPort]
	if it.Status != clientimport.StatusUnsupported || !has(it.Messages, "import.port_fixed") {
		t.Errorf("%+v", it)
	}
}
