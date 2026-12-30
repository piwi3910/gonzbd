package transmissionimport_test

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/transmissionimport"
)

const hashFragment = "8f1b7c0e5a6d3b9f4e2a1c7d8b0e6f3a5c9d2e4bQxZ7rT1k"

func fixture(t testing.TB) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "v4.0", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type env struct {
	st       *store.Store
	f        *clientimport.Flow
	logs     *bytes.Buffer
	root     string
	reloaded int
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
	for _, d := range []string{comp, inc} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	e := &env{st: st, logs: &bytes.Buffer{}, root: root}
	e.f = clientimport.NewFlow(transmissionimport.New(), clientimport.Options{
		Store:      st,
		Folders:    storage.NewFolders(storage.Settings{IncompleteDir: inc, CompleteDir: comp}),
		Logger:     slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		OnSchedule: func(context.Context) error { e.reloaded++; return nil },
	})
	return e
}

// withRoot points the fixture's /downloads at a folder that exists here.
func (e *env) withRoot(t testing.TB, b []byte) []byte {
	t.Helper()
	for _, d := range []string{"complete", "incomplete"} {
		if err := os.MkdirAll(filepath.Join(e.root, "dl", d), 0o750); err != nil {
			t.Fatal(err)
		}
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

func apply(t testing.TB, e *env, ch clientimport.Choices) clientimport.ApplyResult {
	t.Helper()
	body, _ := json.Marshal(ch)
	v, err := e.f.Apply(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	return v.(clientimport.ApplyResult)
}

func exec(t testing.TB, st *store.Store, q string, args ...any) {
	t.Helper()
	err := st.Tx(context.Background(), func(tx *sql.Tx) error { _, err := tx.Exec(q, args...); return err })
	if err != nil {
		t.Fatal(err)
	}
}

func rules(t testing.TB, st *store.Store) []schedule.Rule {
	t.Helper()
	c, err := schedule.NewRepo(st).Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return c.Rules
}

func has(ms []clientimport.Message, code string) bool {
	for _, m := range ms {
		if m.Code == code {
			return true
		}
	}
	return false
}

func TestTransmissionImportPreviewMapping(t *testing.T) {
	e := newEnv(t)
	// Something here already differs: the port and a limit.
	if err := settings.New(e.st).SetTorrentListenPort(context.Background(), 6881); err != nil {
		t.Fatal(err)
	}
	pv := e.preview(t, e.withRoot(t, fixture(t)))
	got := byKey(pv)

	want := map[string]clientimport.Status{
		"folder:complete":                     clientimport.StatusChanged,
		"folder:incomplete":                   clientimport.StatusChanged,
		clientimport.SettingSpeedTorrent:      clientimport.StatusSupported,
		clientimport.SettingSpeedTorrentUp:    clientimport.StatusSupported,
		clientimport.SettingAltSpeedTorrent:   clientimport.StatusSupported,
		clientimport.SettingAltSpeedTorrentUp: clientimport.StatusSupported,
		"alt_speed_schedule":                  clientimport.StatusSupported,
		clientimport.SettingSeedRatio:         clientimport.StatusSupported,
		clientimport.SettingSeedMinutes:       clientimport.StatusSupported,
		clientimport.SettingTorrentPort:       clientimport.StatusChanged,
		"peer-limit-global":                   clientimport.StatusUnsupported,
		"peer-limit-per-torrent":              clientimport.StatusUnsupported,
		"rpc:login":                           clientimport.StatusUnsupported,
		"script":                              clientimport.StatusUnsupported,
	}
	if len(got) != len(want) {
		t.Errorf("%d items, want %d: %+v", len(got), len(want), pv.Items)
	}
	for k, st := range want {
		if g, ok := got[k]; !ok || g.Status != st {
			t.Errorf("%s: %+v, want %s", k, g, st)
		}
	}
	// kB/s in the file, bytes/s here.
	for id, v := range map[string]string{
		clientimport.SettingSpeedTorrent: "10000000", clientimport.SettingSpeedTorrentUp: "1000000",
		clientimport.SettingAltSpeedTorrent: "2000000", clientimport.SettingAltSpeedTorrentUp: "500000",
		clientimport.SettingSeedRatio: "2.5", clientimport.SettingSeedMinutes: "45", clientimport.SettingTorrentPort: "51413",
	} {
		if got[id].Details["value"] != v {
			t.Errorf("%s = %v, want %s", id, got[id].Details["value"], v)
		}
	}
	if c := got[clientimport.SettingTorrentPort]; c.Conflict == nil || c.Conflict.Code != "import.setting_differs" {
		t.Errorf("port conflict %+v", c.Conflict)
	}
	if !has(got["peer-limit-global"].Messages, clientimport.CodeSettingNotSupported) {
		t.Errorf("peer limit: %+v", got["peer-limit-global"])
	}
	if l := got["rpc:login"]; l.Name != "tm-user" || !has(l.Messages, clientimport.CodeNewKeyNeeded) {
		t.Errorf("login %+v", l)
	}
	if !has(got["script"].Messages, clientimport.CodeScriptNeverRun) {
		t.Errorf("script %+v", got["script"])
	}
	// Nothing was written by the preview.
	if n := len(rules(t, e.st)); n != 0 {
		t.Errorf("preview wrote %d rules", n)
	}
}

func TestTransmissionImportAltSpeedToSchedule(t *testing.T) {
	e := newEnv(t)
	pv := e.preview(t, e.withRoot(t, fixture(t)))
	it := byKey(pv)["alt_speed_schedule"]
	if it.Kind != clientimport.KindSchedule || it.Status != clientimport.StatusSupported || !it.Selected {
		t.Fatalf("schedule item %+v", it)
	}
	// Day mask 62 is Monday to Friday; 480 and 1020 are 08:00 and 17:00.
	if d, _ := json.Marshal(it.Details); string(d) != `{"days":["mon","tue","wed","thu","fri"],"from":"08:00","until":"17:00"}` {
		t.Errorf("details %s", d)
	}

	// Left out in the preview: nothing is added.
	var all []string
	for _, i := range pv.Items {
		if i.Key != "alt_speed_schedule" && i.Status != clientimport.StatusUnsupported {
			all = append(all, i.Key)
		}
	}
	apply(t, e, clientimport.Choices{Token: pv.Token, Items: &all, Replace: true})
	if n := len(rules(t, e.st)); n != 0 || e.reloaded != 0 {
		t.Fatalf("left out, yet %d rules, %d reloads", n, e.reloaded)
	}

	// Taken: one alt_speed rule, which the scheduler validates.
	exec(t, e.st, `INSERT INTO schedules(id, position, days, time, action, name) VALUES ('mine', 0, 'sat', '01:00', 'pause', 'mine')`)
	pv = e.preview(t, e.withRoot(t, fixture(t)))
	res := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true})
	rs := rules(t, e.st)
	if len(rs) != 2 || rs[0].ID != "mine" || rs[1].Action != schedule.ActionAltSpeed ||
		strings.Join(rs[1].Days, ",") != "mon,tue,wed,thu,fri" || rs[1].Time != "08:00" || rs[1].Until != "17:00" || !rs[1].IsEnabled() {
		t.Fatalf("rules %+v", rs)
	}
	if _, err := schedule.Validate(schedule.Config{Timezone: "UTC", Rules: rs}); err != nil {
		t.Errorf("stored rules do not validate: %v", err)
	}
	if e.reloaded != 1 || !res.RollbackAvailable {
		t.Errorf("reloaded %d, %+v", e.reloaded, res)
	}

	// The same file again: the rule is already here.
	if it := byKey(e.preview(t, e.withRoot(t, fixture(t))))["alt_speed_schedule"]; it.Selected || !has(it.Messages, "import.same_as_existing") {
		t.Errorf("second preview %+v", it)
	}

	// Rollback puts the rules back to what they were.
	if _, err := e.f.Rollback(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if rs := rules(t, e.st); len(rs) != 1 || rs[0].ID != "mine" {
		t.Errorf("after rollback %+v", rs)
	}
	if e.reloaded != 2 {
		t.Errorf("reloaded %d after rollback", e.reloaded)
	}
}

func TestTransmissionImportAltSpeedOvernightAndInvalid(t *testing.T) {
	e := newEnv(t)
	mk := func(begin, end, day string) map[string]clientimport.PreviewItem {
		return byKey(e.preview(t, []byte(`{"peer-port":1,"alt-speed-time-enabled":true,"alt-speed-time-begin":`+begin+`,"alt-speed-time-end":`+end+`,"alt-speed-time-day":`+day+`}`)))
	}
	it := mk("1320", "360", "65")["alt_speed_schedule"] // 22:00 to 06:00, Sunday and Saturday
	if d, _ := json.Marshal(it.Details); it.Status != clientimport.StatusSupported || string(d) != `{"days":["sat","sun"],"from":"22:00","until":"06:00"}` {
		t.Errorf("overnight %+v %s", it, d)
	}
	for _, c := range [][3]string{{"480", "480", "127"}, {"480", "1020", "0"}, {"2000", "10", "127"}} {
		if it := mk(c[0], c[1], c[2])["alt_speed_schedule"]; it.Status != clientimport.StatusUnsupported {
			t.Errorf("%v: %+v", c, it)
		}
	}
}

func TestTransmissionImportNoPasswordHash(t *testing.T) {
	e := newEnv(t)
	pv := e.preview(t, e.withRoot(t, fixture(t)))
	login := byKey(pv)["rpc:login"]
	if login.Status != clientimport.StatusUnsupported || login.Selected || !has(login.Messages, clientimport.CodeNewKeyNeeded) {
		t.Fatalf("login %+v", login)
	}
	res := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true})
	body, _ := json.Marshal([]any{pv, res})
	for _, frag := range []string{hashFragment, "secret-hook"} {
		if bytes.Contains(body, []byte(frag)) || strings.Contains(e.logs.String(), frag) {
			t.Errorf("%q reached a response or a log", frag)
		}
	}
	// Not in the database either, and no API key was made.
	var n int
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM api_keys`).Scan(&n); err != nil || n != 0 {
		t.Errorf("api keys %d %v", n, err)
	}
	rows, err := e.st.Read().Query(`SELECT value FROM settings`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v string
		_ = rows.Scan(&v)
		if strings.Contains(v, hashFragment) {
			t.Error("the hash is stored")
		}
	}
	// A file with a password but no user name still asks for a new key.
	it := byKey(e.preview(t, []byte(`{"rpc-port":9091,"rpc-password":"{abcdef"}`)))["rpc:login"]
	if !has(it.Messages, clientimport.CodeNewKeyNeeded) {
		t.Errorf("password only: %+v", it)
	}
}

func zipOf(t testing.TB, files map[string][]byte) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for n, c := range files {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(c)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestTransmissionImportIgnoresTorrentsAndResume(t *testing.T) {
	e := newEnv(t)
	// Entries that are not valid data at all: opening one would fail loudly.
	file := zipOf(t, map[string][]byte{
		"transmission-daemon/settings.json":                 e.withRoot(t, fixture(t)),
		"transmission-daemon/torrents/a.torrent":            []byte("not bencode"),
		"transmission-daemon/torrents/b.torrent":            []byte("d8:announce"),
		"transmission-daemon/resume/a.resume":               []byte("garbage"),
		"transmission-daemon/blocklists/list":               []byte("x"),
		"transmission-daemon/torrents/sub/c.magnet":         []byte("magnet:?xt=urn:btih:aaaa"),
		"transmission-daemon/resume/settings.json-evil.bin": []byte(`{"download-dir":"/evil"}`),
	})
	pv := e.preview(t, file)
	got := byKey(pv)
	if tr := got["torrents"]; tr.Status != clientimport.StatusUnsupported || !has(tr.Messages, clientimport.CodeTorrentsNotImported) {
		t.Fatalf("torrents %+v", tr)
	}
	if got["folder:complete"].Details["path"] == "/evil" || got[clientimport.SettingSpeedTorrent].Status != clientimport.StatusSupported {
		t.Errorf("settings %+v", got["folder:complete"])
	}
	// A settings.json inside torrents/ or resume/ is never taken as the settings.
	only := zipOf(t, map[string][]byte{"resume/settings.json": []byte(`{"download-dir":"/evil","peer-port":1}`)})
	if it := byKey(e.preview(t, only)); it["folder:complete"].Key != "" || it[clientimport.SettingTorrentPort].Key != "" {
		t.Errorf("settings were read from resume/: %+v", it)
	}
	// A .torrent file itself: only the note.
	pv = e.preview(t, []byte("d8:announce4:http4:infod4:name1:aee"))
	if len(pv.Items) != 1 || pv.Items[0].Key != "torrents" {
		t.Errorf("torrent file: %+v", pv.Items)
	}
	// Applying never creates a job.
	apply(t, e, clientimport.Choices{Token: e.preview(t, file).Token, Replace: true})
	var n int
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM jobs`).Scan(&n); err != nil || n != 0 {
		t.Errorf("jobs %d %v", n, err)
	}
}

func TestTransmissionImportNeverTakesQueueOrHistory(t *testing.T) {
	e := newEnv(t)
	// Queue, history, partial downloads and a script, as another client would
	// have them: the engine refuses them whatever a parser maps.
	pv := e.preview(t, []byte(`{"peer-port":51413,"queue":[{"name":"x"}],"history":[{"name":"y"}],"torrents":[{"id":1}],"script-torrent-done-enabled":true,"script-torrent-done-filename":"/bin/evil.sh","resume":{"a":1}}`))
	for _, it := range pv.Items {
		switch it.Kind {
		case clientimport.KindSetting, clientimport.KindSchedule, clientimport.KindFolder:
		default:
			t.Errorf("unexpected kind %+v", it)
		}
	}
	res := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true})
	for _, ai := range res.Items {
		if ai.Kind != clientimport.KindSetting {
			t.Errorf("applied %+v", ai)
		}
	}
	for _, table := range []string{"jobs", "servers", "categories", "api_keys"} {
		var n int
		if err := e.st.Read().QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s: %d %v", table, n, err)
		}
	}
	if strings.Contains(e.logs.String(), "evil.sh") {
		t.Error("a script path was logged")
	}
	// The engine itself refuses a queue, history or partial-download item,
	// whatever a parser maps.
	stub := clientimport.NewFlow(queueParser{}, clientimport.Options{Store: e.st, Logger: slog.Default()})
	v, err := stub.Preview(context.Background(), []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range v.(clientimport.Preview).Items {
		if it.Status != clientimport.StatusUnsupported || it.Selected || !has(it.Messages, "import.not_settings") {
			t.Errorf("engine took %+v", it)
		}
	}
	// Not Transmission's file: refused.
	if _, err := e.f.Preview(context.Background(), []byte(`{"hello":"world"}`)); err == nil {
		t.Error("an unrelated JSON file was accepted")
	}
	if _, err := e.f.Preview(context.Background(), []byte(`not json`)); err == nil {
		t.Error("garbage was accepted")
	}
}

func TestTransmissionImportDisabledLimitsAreLeftOut(t *testing.T) {
	e := newEnv(t)
	got := byKey(e.preview(t, []byte(`{"peer-port":1,"speed-limit-down":5,"speed-limit-down-enabled":false,"ratio-limit":2,"ratio-limit-enabled":false}`)))
	for _, k := range []string{clientimport.SettingSpeedTorrent, clientimport.SettingSeedRatio} {
		if _, ok := got[k]; ok {
			t.Errorf("%s was mapped", k)
		}
	}
}

// queueParser maps what no import may take.
type queueParser struct{}

func (queueParser) Client() string { return "stub" }
func (queueParser) MaxFile() int64 { return 1 << 10 }
func (queueParser) Parse([]byte) (clientimport.Mapping, error) {
	return clientimport.Mapping{Items: []clientimport.Item{
		{Key: "q", Kind: "queue", Name: "q"}, {Key: "h", Kind: "history", Name: "h"}, {Key: "p", Kind: "partial", Name: "p"},
	}}, nil
}

// TestTransmissionImportSettingsFormats imports settings.json files in both
// spellings Transmission saves: kebab-case (4.0, the default of 4.x) and
// snake_case (TR_SAVE_VERSION_FORMAT=5, the default of 5). Key names, the
// kB/s of 1000 bytes, the schedule bit mask and the two renamed ratio keys
// match docs/Editing-Configuration-Files.md (current and 4.0.6) and
// libtransmission/{session-settings.h,api-compat.cc,utils.cc} in
// https://github.com/transmission/transmission.
func TestTransmissionImportSettingsFormats(t *testing.T) {
	for _, dir := range []string{"v4.0", "v4.1-snake"} {
		t.Run(dir, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join("testdata", dir, "settings.json")) //nolint:gosec // fixtures of this package
			if err != nil {
				t.Fatal(err)
			}
			e := newEnv(t)
			got := byKey(e.preview(t, e.withRoot(t, b)))
			for id, v := range map[string]string{
				clientimport.SettingSpeedTorrent: "10000000", clientimport.SettingSpeedTorrentUp: "1000000",
				clientimport.SettingAltSpeedTorrent: "2000000", clientimport.SettingAltSpeedTorrentUp: "500000",
				clientimport.SettingSeedRatio: "2.5", clientimport.SettingSeedMinutes: "45", clientimport.SettingTorrentPort: "51413",
			} {
				if got[id].Details["value"] != v {
					t.Errorf("%s = %v, want %s", id, got[id].Details["value"], v)
				}
			}
			for _, k := range []string{"folder:complete", "folder:incomplete", "alt_speed_schedule", "rpc:login", "script", "peer-limit-global"} {
				if _, ok := got[k]; !ok {
					t.Errorf("%s missing", k)
				}
			}
		})
	}
}
