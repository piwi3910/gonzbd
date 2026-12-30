package jdimport_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/jdimport"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
)

const general = "org.jdownloader.settings.GeneralSettings.json"

func read(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // fixtures of this package
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type env struct {
	st   *store.Store
	f    *clientimport.Flow
	logs *bytes.Buffer
	root string
}

func newEnv(t testing.TB) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	root := t.TempDir()
	comp, inc := filepath.Join(root, "complete"), filepath.Join(root, "incomplete")
	for _, d := range []string{comp, inc, filepath.Join(root, "jd")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	logs := &bytes.Buffer{}
	folders := storage.NewFolders(storage.Settings{IncompleteDir: inc, CompleteDir: comp})
	f := clientimport.NewFlow(jdimport.New(), clientimport.Options{Store: st, Folders: folders, Logger: slog.New(slog.NewTextHandler(logs, nil))})
	return &env{st: st, f: f, logs: logs, root: root}
}

// fixture is GeneralSettings with /downloads pointed at a folder that exists.
func (e *env) fixture(t testing.TB) []byte {
	return bytes.ReplaceAll(read(t, general), []byte("/downloads"), []byte(filepath.ToSlash(e.root)))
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

func has(ms []clientimport.Message, code string) bool {
	for _, m := range ms {
		if m.Code == code {
			return true
		}
	}
	return false
}

func makeZip(t testing.TB, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for n, c := range files {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(c))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestJDownloaderImportPreviewMapping(t *testing.T) {
	e := newEnv(t)
	pv := e.preview(t, e.fixture(t))
	got := byKey(pv)
	if f := got["folder:complete"]; f.Status != clientimport.StatusChanged || f.Details["path"] != filepath.ToSlash(e.root)+"/jd" {
		t.Errorf("folder: %+v", f)
	}
	if s := got[clientimport.SettingSpeedHTTP]; s.Status != clientimport.StatusSupported || s.Details["value"] != "2097152" {
		t.Errorf("speed: %+v", s)
	}
	if s := got[clientimport.SettingActiveJobsHTTP]; s.Status != clientimport.StatusSupported || s.Details["value"] != "3" {
		t.Errorf("jobs at once: %+v", s)
	}
	// Apply: the http limit and the http cap are stored, and a rollback undoes them.
	ctx := context.Background()
	body, _ := json.Marshal(clientimport.Choices{Token: pv.Token, Replace: true})
	if _, err := e.f.Apply(ctx, body); err != nil {
		t.Fatal(err)
	}
	n, err := settings.New(e.st).TargetLimit(ctx, settings.TargetHTTP)
	if err != nil || n != 2097152 {
		t.Errorf("http limit %d %v", n, err)
	}
	caps, err := settings.New(e.st).ActiveJobsByProtocol(ctx)
	if err != nil || caps[job.KindHTTP] != 3 {
		t.Errorf("caps %v %v", caps, err)
	}
	if _, err := e.f.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if caps, _ := settings.New(e.st).ActiveJobsByProtocol(ctx); len(caps) != 0 {
		t.Errorf("caps %v survived the rollback", caps)
	}
	// More than the range allowed here is brought inside it, with a message;
	// a limit that is switched off is no limit.
	big := `{"maxsimultanedownloads": 20, "downloadspeedlimit": 5000, "downloadspeedlimitenabled": false}`
	got = byKey(e.preview(t, []byte(big)))
	if s := got[clientimport.SettingActiveJobsHTTP]; s.Details["value"] != "8" || !has(s.Messages, clientimport.CodeValueClamped) {
		t.Errorf("clamp: %+v", s)
	}
	if s := got[clientimport.SettingSpeedHTTP]; s.Details["value"] != "0" {
		t.Errorf("switched off: %+v", s)
	}
	// A cap that differs from the one in use here is marked changed.
	if err := settings.New(e.st).SetActiveJobsByProtocol(ctx, map[string]int{"http": 2}); err != nil {
		t.Fatal(err)
	}
	got = byKey(e.preview(t, []byte(`{"maxsimultanedownloads": 5}`)))
	if s := got[clientimport.SettingActiveJobsHTTP]; s.Status != clientimport.StatusChanged || !has([]clientimport.Message{*s.Conflict}, clientimport.CodeSettingDiffers) {
		t.Errorf("changed: %+v", s)
	}
	// A file that is not JDownloader's is refused.
	if _, err := e.f.Preview(ctx, []byte("[BitTorrent]\nfoo=1\n")); err == nil {
		t.Error("a configuration of another client was taken")
	}
}

func TestJDownloaderImportEncryptedUnsupported(t *testing.T) {
	e := newEnv(t)
	secret := "hunter2-super-secret"
	z := makeZip(t, map[string]string{
		"cfg/" + general: string(e.fixture(t)),
		"cfg/org.jdownloader.settings.AccountSettings.ejs":      "\x00\x01" + secret,
		"cfg/org.jdownloader.usenet.UsenetServers.ejs":          "\x02" + secret,
		"cfg/org.jdownloader.controlling.packagizer.rules.json": `[{"name":"` + secret + `"}]`,
	})
	pv := e.preview(t, z)
	got := byKey(pv)
	for _, k := range []string{"accounts", "usenet_servers"} {
		it, ok := got[k]
		if !ok || it.Status != clientimport.StatusUnsupported || !has(it.Messages, clientimport.CodeEncryptedNotImported) {
			t.Errorf("%s: %+v", k, it)
		}
	}
	if it := got["package_name_rules"]; it.Status != clientimport.StatusUnsupported {
		t.Errorf("package rules: %+v", it)
	}
	if b, _ := json.Marshal(pv); strings.Contains(string(b), secret) {
		t.Error("the content of an encrypted file reached the preview")
	}
	// A bare encrypted file is listed, not decrypted or refused as garbage.
	pv = e.preview(t, append([]byte(`{"defaultdownloadfolder": "/x"}`+"\n"), []byte("\x00\x9f\xff\xfe"+secret)...))
	if it := byKey(pv)["accounts"]; it.Status != clientimport.StatusUnsupported || !has(it.Messages, clientimport.CodeEncryptedNotImported) {
		t.Errorf("binary part: %+v", it)
	}
	// An account list inside a JSON file is not read either.
	pv = e.preview(t, []byte(`{"maxsimultanedownloads": 2}`+"\n"+`{"accounts":[{"user":"u","password":"`+secret+`"}]}`))
	if it := byKey(pv)["accounts"]; it.Status != clientimport.StatusUnsupported {
		t.Errorf("json accounts: %+v", it)
	}
	if strings.Contains(e.logs.String(), secret) {
		t.Error("a secret reached the log")
	}
}

func TestJDownloaderImportPathsValidated(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"relative/dir", `C:\\Users\\me\\dl`, "/data/../../etc", "/does/not/exist", "dl\\u0000x", "\\\\\\\\nas\\\\share"} {
		pv := e.preview(t, []byte(`{"defaultdownloadfolder": "`+p+`"}`))
		f := byKey(pv)["folder:complete"]
		if f.Status != clientimport.StatusUnsupported || !has(f.Messages, "import.folder_unusable") {
			t.Errorf("%q was accepted: %+v", p, f)
		}
	}
	pv := e.preview(t, e.fixture(t))
	if f := byKey(pv)["folder:complete"]; f.Status == clientimport.StatusUnsupported {
		t.Errorf("a usable folder: %+v", f)
	}
}

func TestJDownloaderImportIgnoresLists(t *testing.T) {
	e := newEnv(t)
	inner := makeZip(t, map[string]string{"1": "http://example.invalid/secret-link"})
	z := makeZip(t, map[string]string{
		"cfg/" + general:                string(e.fixture(t)),
		"cfg/downloadList12.zip":        string(inner),
		"cfg/linkcollector3.zip":        string(inner),
		"cfg/downloadList13.zip.backup": "garbage",
	})
	pv := e.preview(t, z)
	b, _ := json.Marshal(pv)
	if strings.Contains(string(b), "secret-link") || strings.Contains(e.logs.String(), "secret-link") {
		t.Error("a link of a list was read")
	}
	got := byKey(pv)
	for _, k := range []string{"download_list", "linkgrabber_list"} {
		if it := got[k]; it.Status != clientimport.StatusUnsupported || !has(it.Messages, clientimport.CodeQueueNotImported) || it.Selected {
			t.Errorf("%s: %+v", k, it)
		}
	}
	// A list that is not a valid zip is never opened, so it cannot break the import.
	if len(got) != 5 {
		t.Errorf("%d items: %v", len(got), pv.Items)
	}
}

func TestJDownloaderImportNeverTakesQueueOrHistory(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := job.NewRepo(e.st).Create(ctx, job.NewJob{Name: "already.here", Category: "tv", NZB: []byte("<nzb/>")}); err != nil {
		t.Fatal(err)
	}
	pv := e.preview(t, e.fixture(t))
	for _, it := range pv.Items {
		switch it.Kind {
		case clientimport.KindFolder, clientimport.KindSetting:
		default:
			t.Errorf("%s is a %s, which is not a setting", it.Key, it.Kind)
		}
	}
	// Naming an unsupported item is refused.
	z := e.preview(t, makeZip(t, map[string]string{"cfg/" + general: string(e.fixture(t)), "cfg/downloadList1.zip": "x"}))
	names := []string{"download_list"}
	body, _ := json.Marshal(clientimport.Choices{Token: z.Token, Items: &names})
	if _, err := e.f.Apply(ctx, body); !errors.Is(err, clientimport.ErrBadChoice) {
		t.Fatalf("applying the list: %v", err)
	}
	body, _ = json.Marshal(clientimport.Choices{Token: pv.Token, Replace: true})
	if _, err := e.f.Apply(ctx, body); err != nil {
		t.Fatal(err)
	}
	var jobs, hist int
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM jobs`).Scan(&jobs); err != nil || jobs != 1 {
		t.Errorf("%d jobs %v", jobs, err)
	}
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM jobs WHERE state IN ('completed','failed')`).Scan(&hist); err != nil || hist != 0 {
		t.Errorf("%d history rows %v", hist, err)
	}
}

// TestJDownloaderSpeedLimitFiles imports GeneralSettings files written like
// JDownloader writes them (lower-cased getter names of
// org.jdownloader.settings.GeneralSettings in the JDownloader source:
// https://github.com/mirror/jdownloader/blob/master/src/org/jdownloader/settings/GeneralSettings.java)
// and checks the http limit and cap that result. The limit counts only while
// DownloadSpeedLimitEnabled (default false) is on and, at a restart, while
// DownloadSpeedLimitRememberedEnabled (default true) is not off; a switch
// that is on without a value uses JDownloader's default of 51200 bytes/s.
func TestJDownloaderSpeedLimitFiles(t *testing.T) {
	for _, tc := range []struct {
		file       string
		limit, cap string
	}{
		{general, "2097152", "3"},
		{"GeneralSettings.speedlimit-off.json", "0", "5"},
		{"GeneralSettings.speedlimit-not-remembered.json", "0", "5"},
		{"GeneralSettings.speedlimit-default.json", "51200", "5"},
		{"GeneralSettings.no-enabled-key.json", "0", "5"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			e := newEnv(t)
			file := bytes.ReplaceAll(read(t, tc.file), []byte("/downloads"), []byte(filepath.ToSlash(e.root)))
			got := byKey(e.preview(t, file))
			if s := got[clientimport.SettingSpeedHTTP]; s.Details["value"] != tc.limit {
				t.Errorf("limit %+v, want %s", s, tc.limit)
			}
			if s := got[clientimport.SettingActiveJobsHTTP]; s.Details["value"] != tc.cap {
				t.Errorf("cap %+v, want %s", s, tc.cap)
			}
			if f := got["folder:complete"]; f.Details["path"] != filepath.ToSlash(e.root)+"/jd" {
				t.Errorf("folder %+v", f)
			}
		})
	}
}
