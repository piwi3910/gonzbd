package nzbgetimport_test

import (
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
	"github.com/piwi3910/gonzo/internal/nzbgetimport"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
)

// Secrets and script names of the fixture that must never come back.
var forbidden = []string{
	"srvpw-one-9d2f", "srvpw-two-77aa", "srvpw-four-31c0", "control-secret-5588", "restricted-secret-1",
	"feedsecret-1234", "evil-scripts", "evil.py", "queue-evil", "EvilExtension", "evil-schedule",
}

func read(t testing.TB) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "nzbget.conf"))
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
	for _, d := range []string{comp, inc} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	e := &env{st: st, logs: &bytes.Buffer{}, root: root}
	folders := storage.NewFolders(storage.Settings{IncompleteDir: inc, CompleteDir: comp})
	e.f = clientimport.NewFlow(nzbgetimport.New(), clientimport.Options{
		Store: st, Folders: folders, Logger: slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	return e
}

// conf points the fixture's /downloads at folders that exist here.
func (e *env) conf(t testing.TB) []byte {
	t.Helper()
	for _, d := range []string{"dst", "inter"} {
		if err := os.MkdirAll(filepath.Join(e.root, "dl", d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	return bytes.ReplaceAll(read(t), []byte("/downloads"), []byte(filepath.ToSlash(e.root)+"/dl"))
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

func has(ms []clientimport.Message, code string) bool {
	for _, m := range ms {
		if m.Code == code {
			return true
		}
	}
	return false
}

func noSecrets(t testing.TB, what string, b []byte) {
	t.Helper()
	for _, s := range forbidden {
		if bytes.Contains(b, []byte(s)) {
			t.Errorf("%s holds %q", what, s)
		}
	}
}

func TestNzbgetImportPreviewMapping(t *testing.T) {
	e := newEnv(t)
	exec(t, e.st, `INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at) VALUES ('series', 'old', 0, 1, '[]', 1, 't', 't')`)
	pv := e.preview(t, e.conf(t))
	got := byKey(pv)

	want := map[string]clientimport.Status{
		"server:1": clientimport.StatusSupported, "server:2": clientimport.StatusSupported, "server:4": clientimport.StatusSupported,
		"category:Movies": clientimport.StatusSupported, "category:Series": clientimport.StatusChanged,
		"category:Music": clientimport.StatusSupported, "category:Elsewhere": clientimport.StatusSupported,
		"folder:complete": clientimport.StatusChanged, "folder:incomplete": clientimport.StatusChanged,
		"dir:nzb": clientimport.StatusUnsupported, "speed": clientimport.StatusSupported,
		"control:login":       clientimport.StatusUnsupported,
		"option:articlecache": clientimport.StatusUnsupported, "option:directwrite": clientimport.StatusUnsupported,
		"option:writebuffer": clientimport.StatusUnsupported, "option:continuepartial": clientimport.StatusUnsupported,
		"task:1": clientimport.StatusUnsupported, "task:2": clientimport.StatusUnsupported,
		"feed:1": clientimport.StatusUnsupported, "scripts": clientimport.StatusUnsupported,
	}
	if len(got) != len(want) {
		t.Errorf("%d items, want %d: %+v", len(got), len(want), pv.Items)
	}
	for k, st := range want {
		if g, ok := got[k]; !ok || g.Status != st {
			t.Errorf("%s: %+v, want %s", k, g, st)
		}
	}
	// The placeholder server of the shipped configuration is not listed.
	if _, ok := got["server:3"]; ok {
		t.Error("the placeholder server was listed")
	}
	if g := got["server:1"]; g.Details["host"] != "news.primary.example.net" || g.Details["port"] != 563 || g.Details["tls"] != true || g.Details["max_conns"] != 20 || g.Details["role"] != servers.RolePrimary || g.Details["has_password"] != true {
		t.Errorf("server 1 %+v", g.Details)
	}
	if g := got["server:2"]; g.Details["role"] != servers.RoleFallback || g.Details["priority"] != 1 || g.Details["tls"] != false || !has(g.Messages, clientimport.CodeSettingNotSupported) {
		t.Errorf("server 2 %+v %+v", g.Details, g.Messages)
	}
	if g := got["server:4"]; g.Details["enabled"] != false || g.Details["role"] != servers.RoleFallback {
		t.Errorf("server 4 %+v", g.Details)
	}
	// KB/s in the file, bytes/s here.
	if g := got["speed"]; g.Details["value"] != "10485760" || g.Details["id"] != clientimport.SettingSpeedUsenet {
		t.Errorf("speed %+v", g.Details)
	}
	if g := got["category:Movies"]; g.Details["dir"] != "movies" || g.Details["post_process"] != 3 || !has(g.Messages, clientimport.CodeSettingNotSupported) {
		t.Errorf("Movies %+v %+v", g.Details, g.Messages)
	}
	if g := got["category:Series"]; g.Conflict == nil || g.Conflict.Code != "import.category_differs" || g.Details["post_process"] != 1 || !has(g.Messages, clientimport.CodeScriptNeverRun) {
		t.Errorf("Series %+v", g)
	}
	if g := got["category:Elsewhere"]; !has(g.Messages, "import.category_dir_dropped") || g.Details["dir"] != "" {
		t.Errorf("Elsewhere %+v", g)
	}
	if g := got["folder:complete"]; g.Details["path"] != filepath.ToSlash(e.root)+"/dl/dst" {
		t.Errorf("complete folder %+v", g.Details)
	}
	if pv.Counts.Unsupported != 10 {
		t.Errorf("counts %+v", pv.Counts)
	}
	b, _ := json.Marshal(pv)
	noSecrets(t, "the preview", b)
}

func TestNzbgetImportServersDuplicates(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	repo := servers.NewRepo(e.st)
	// Same host, port and user as Server1, with other settings and its own password.
	if _, err := repo.Create(ctx, servers.Server{Name: "mine", Host: "NEWS.primary.example.net", Port: 563, TLS: true, Username: "alice", Password: "old", MaxConns: 4, Enabled: true, ProviderGroup: "keepme"}); err != nil {
		t.Fatal(err)
	}
	// Same host and user, another port: not a duplicate.
	if _, err := repo.Create(ctx, servers.Server{Name: "other port", Host: "news.backup.example.net", Port: 443, TLS: true, Username: "bob", Password: "x", MaxConns: 2, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	pv := e.preview(t, e.conf(t))
	got := byKey(pv)
	s1 := got["server:1"]
	if s1.Status != clientimport.StatusChanged || s1.Conflict == nil || s1.Conflict.Code != "import.server_differs" {
		t.Fatalf("server 1 %+v", s1)
	}
	if fields, _ := s1.Conflict.Params["fields"].([]string); !contains(fields, "max_conns") || !contains(fields, "password") {
		t.Errorf("conflict fields %v", s1.Conflict.Params["fields"])
	}
	if got["server:2"].Status != clientimport.StatusSupported || got["server:2"].Conflict != nil {
		t.Errorf("another port is a new server: %+v", got["server:2"])
	}
	b, _ := json.Marshal(pv)
	noSecrets(t, "the preview", b)

	// Without consent the existing one stays; with it, the same row is changed.
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token}); err != nil {
		t.Fatal(err)
	}
	list, _ := repo.List(ctx)
	if len(list) != 4 { // mine, other port, Backup, Idle
		t.Fatalf("%d servers after apply", len(list))
	}
	pv = e.preview(t, e.conf(t))
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true}); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.List(ctx)
	var mine *servers.Server
	for i := range list {
		if list[i].Name == "mine" {
			mine = &list[i]
		}
	}
	if len(list) != 4 || mine == nil || mine.MaxConns != 20 || mine.Password != "srvpw-one-9d2f" || mine.ProviderGroup != "keepme" {
		t.Errorf("merged server %+v in %d", mine, len(list))
	}
	var backup *servers.Server
	for i := range list {
		if list[i].Host == "news.backup.example.net" && list[i].Port == 119 {
			backup = &list[i]
		}
	}
	if backup == nil || backup.Role != servers.RoleFallback || !backup.Optional || backup.Priority != 1 {
		t.Errorf("backup %+v", backup)
	}
	noSecrets(t, "the log", e.logs.Bytes())
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func TestNzbgetImportPathVariables(t *testing.T) {
	e := newEnv(t)
	root := filepath.ToSlash(e.root)
	for _, d := range []string{"a/dst", "a/inter", "b", "c/dst2"} {
		if err := os.MkdirAll(filepath.Join(e.root, filepath.FromSlash(d)), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	complete := func(conf string) clientimport.PreviewItem {
		return byKey(e.preview(t, []byte(conf)))["folder:complete"]
	}
	// ${MainDir}, $MainDir and a variable that names another option.
	for _, c := range []string{
		"MainDir=" + root + "/a\nDestDir=${MainDir}/dst\n",
		"MainDir=" + root + "/a\nDestDir=$MainDir/dst\n",
		"MainDir=" + root + "/a\nDestDir=dst\n",                          // relative: against MainDir
		"MainDir=" + root + "/a/\nDestDir=./dst\n",                       // trailing slash, dot
		"Root=" + root + "/a\nMainDir=${Root}\nDestDir=${MainDir}/dst\n", // nested
		"MainDir=" + root + "/a\nBase=${MainDir}/dst\nDestDir=${Base}\n", // an option as variable
	} {
		it := complete(c)
		if it.Status != clientimport.StatusChanged || filepath.Clean(it.Details["path"].(string)) != filepath.Join(e.root, "a", "dst") {
			t.Errorf("%q: %+v", c, it)
		}
	}
	// The category folder inside DestDir is relative to it; one outside is dropped.
	pv := e.preview(t, []byte("MainDir="+root+"/a\nDestDir=${MainDir}/dst\nCategory1.Name=tv\nCategory1.DestDir=${DestDir}/shows/tv\nCategory2.Name=out\nCategory2.DestDir=${MainDir}/elsewhere\nCategory3.Name=up\nCategory3.DestDir=${DestDir}/../../x\n"))
	got := byKey(pv)
	if got["category:tv"].Details["dir"] != "shows/tv" {
		t.Errorf("tv %+v", got["category:tv"])
	}
	for _, n := range []string{"out", "up"} {
		if it := got["category:"+n]; !has(it.Messages, "import.category_dir_dropped") || it.Details["dir"] != "" {
			t.Errorf("%s kept a path outside the complete folder: %+v", n, it)
		}
	}
	// Refused by the destination validation: unknown variable, no MainDir, a
	// folder that does not exist, climbing, home folder, an environment variable.
	for _, c := range []string{
		"DestDir=${Nowhere}/dst\n",
		"DestDir=relative/dst\n",
		"MainDir=" + root + "/missing\nDestDir=${MainDir}/dst\n",
		"MainDir=" + root + "/a\nDestDir=${MainDir}/../../etc\n",
		"MainDir=~/downloads\nDestDir=${MainDir}/dst\n",
		"MainDir=" + root + "/a\nDestDir=$HOME/dst\n",
		"A=${B}\nB=${A}\nDestDir=${A}\n", // a cycle
	} {
		it := complete(c)
		if it.Status == clientimport.StatusChanged {
			t.Errorf("%q was accepted: %+v", c, it)
		}
		if it.Status != clientimport.StatusUnsupported || !has(it.Messages, "import.folder_unusable") {
			t.Errorf("%q: no folder-unusable message: %+v", c, it)
		}
	}
	// An unset DestDir lists no folder, and the file is still NZBGet's.
	if _, ok := byKey(e.preview(t, []byte("MainDir="+root+"/a\n")))["folder:complete"]; ok {
		t.Error("a folder without DestDir")
	}
}

func TestNzbgetImportNoControlPassword(t *testing.T) {
	e := newEnv(t)
	pv := e.preview(t, e.conf(t))
	got := byKey(pv)
	it := got["control:login"]
	if it.Status != clientimport.StatusUnsupported || it.Name != "nzbget" || !has(it.Messages, clientimport.CodeNewKeyNeeded) || it.Details != nil {
		t.Fatalf("control login %+v", it)
	}
	if it.Messages[0].Params["user"] != "nzbget" {
		t.Errorf("params %+v", it.Messages[0].Params)
	}
	b, _ := json.Marshal(pv)
	for _, s := range []string{"control-secret-5588", "restricted-secret-1", "restricted"} {
		if bytes.Contains(b, []byte(s)) {
			t.Errorf("the preview holds %q", s)
		}
	}
	// The password does not come back as an API key either, and it cannot be named.
	names := []string{"control:login"}
	body, _ := json.Marshal(clientimport.Choices{Token: pv.Token, Items: &names})
	if _, err := e.f.Apply(context.Background(), body); !errors.Is(err, clientimport.ErrBadChoice) {
		t.Fatalf("applying the login: %v", err)
	}
	pv = e.preview(t, e.conf(t))
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM api_keys`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d api keys %v", n, err)
	}
	noSecrets(t, "the log", e.logs.Bytes())
	// A configuration with only the user name still says a new key is needed.
	pv = e.preview(t, []byte("MainDir=/x\nControlUsername=admin\n"))
	if it := byKey(pv)["control:login"]; it.Name != "admin" || !has(it.Messages, clientimport.CodeNewKeyNeeded) {
		t.Errorf("%+v", it)
	}
}

func TestNzbgetImportScriptsUnsupported(t *testing.T) {
	e := newEnv(t)
	// A script that exists and that would leave a mark if it ran or were read.
	mark := filepath.Join(e.root, "ran")
	script := filepath.Join(e.root, "evil-scripts")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ntouch "+mark+"\n"), 0o700); err != nil { //nolint:gosec // an executable script the import must never run
		t.Fatal(err)
	}
	conf := string(e.conf(t)) + "\nPostScript=" + script + "\nCategory9.Name=Scripted\nCategory9.Extensions=EvilExtension\nTask3.Command=Process\nTask3.Param=" + script + "\n"
	pv := e.preview(t, []byte(conf))
	got := byKey(pv)
	for _, k := range []string{"scripts", "task:1", "task:2", "task:3", "feed:1"} {
		it, ok := got[k]
		if !ok || it.Status != clientimport.StatusUnsupported || it.Details != nil || it.Selected {
			t.Errorf("%s: %+v", k, it)
		}
	}
	if !has(got["scripts"].Messages, clientimport.CodeScriptNeverRun) || !has(got["category:Scripted"].Messages, clientimport.CodeScriptNeverRun) {
		t.Errorf("script messages %+v %+v", got["scripts"], got["category:Scripted"])
	}
	// Nothing of a script, extension, schedule command or feed URL is kept.
	b, _ := json.Marshal(pv)
	noSecrets(t, "the preview", b)
	if bytes.Contains(b, []byte(script)) {
		t.Error("the script path came back")
	}
	// They cannot be named in an apply, and applying leaves no trace of them.
	for _, k := range []string{"scripts", "task:1", "feed:1"} {
		names := []string{k}
		body, _ := json.Marshal(clientimport.Choices{Token: pv.Token, Items: &names})
		if _, err := e.f.Apply(context.Background(), body); !errors.Is(err, clientimport.ErrBadChoice) {
			t.Errorf("applying %s: %v", k, err)
		}
	}
	if _, err := apply(t, e, clientimport.Choices{Token: pv.Token, Replace: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("a script ran")
	}
	noSecrets(t, "the log", e.logs.Bytes())
	// Parsing keeps no script value in any item.
	m, err := nzbgetimport.New().Parse([]byte(conf))
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range m.Items {
		s := it.Name
		for _, msg := range it.Messages {
			for _, v := range msg.Params {
				s += " " + v.(string)
			}
		}
		for _, bad := range []string{"evil", "Evil", script} {
			if strings.Contains(s, bad) {
				t.Errorf("%s names %q", it.Key, bad)
			}
		}
	}
}

func TestNzbgetImportNeverTakesQueueOrHistory(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := job.NewRepo(e.st).Create(ctx, job.NewJob{Name: "already.here", Category: "tv", NZB: []byte("<nzb/>")}); err != nil {
		t.Fatal(err)
	}
	conf := string(e.conf(t)) + "\nQueueDir=/q/queue-marker\nLogFile=/q/history-marker.log\n"
	pv := e.preview(t, []byte(conf))
	for _, it := range pv.Items {
		switch it.Kind {
		case clientimport.KindServer, clientimport.KindCategory, clientimport.KindFolder, clientimport.KindSetting:
		default:
			t.Errorf("%s is a %s, which is not a setting", it.Key, it.Kind)
		}
		if strings.Contains(it.Key+it.Name, "queue") || strings.Contains(it.Key+it.Name, "history") {
			t.Errorf("the queue or history is listed: %+v", it)
		}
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
	// The speed limit went to the Usenet target and nothing else was set.
	if n, err := settings.New(e.st).TargetLimit(ctx, settings.TargetUsenet); err != nil || n != 10485760 {
		t.Errorf("usenet limit %d %v", n, err)
	}
	if n, _ := settings.New(e.st).TargetLimit(ctx, settings.TargetTorrent); n != 0 {
		t.Errorf("torrent limit %d", n)
	}
	// Rollback restores the limit.
	if _, err := e.f.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if n, _ := settings.New(e.st).TargetLimit(ctx, settings.TargetUsenet); n != 0 {
		t.Errorf("usenet limit after rollback %d", n)
	}
	if err := e.st.Read().QueryRow(`SELECT count(*) FROM jobs`).Scan(&jobs); err != nil || jobs != 1 {
		t.Errorf("%d jobs after rollback %v", jobs, err)
	}
}

func TestNzbgetImportNotRecognised(t *testing.T) {
	e := newEnv(t)
	for _, in := range []string{"", "hello\n", "[BitTorrent]\nSession\\Port=1\n", "PK\x03\x04junk", "a=b\x00c=d\n", "<?xml version=\"1.0\"?><nzb/>"} {
		_, err := e.f.Preview(context.Background(), []byte(in))
		var p *clientimport.Problem
		if !errors.As(err, &p) || p.Code != "import.not_recognised" {
			t.Errorf("%q: %v", in, err)
		}
	}
}

func TestNzbgetImportRoute(t *testing.T) {
	e := newEnv(t)
	hub := clientimport.NewHub(slog.Default())
	hub.Register(nzbgetimport.Client, e.f)
	mux := http.NewServeMux()
	hub.Routes(mux)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "nzbget.conf")
	_, _ = fw.Write(read(t))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/import/nzbget/preview", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	noSecrets(t, "the response", rec.Body.Bytes())
	if !strings.Contains(rec.Body.String(), `"server:1"`) {
		t.Errorf("no server in %s", rec.Body)
	}
}
