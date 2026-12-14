package integrations

import (
	"context"
	"crypto/md5" //nolint:gosec // Subsonic token authentication is defined with MD5
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/store"
)

type seen struct {
	Method, Path, Query string
	Header              http.Header
	Body                []byte
}

// capture is an app: it answers with answer and records every request.
type capture struct {
	srv  *httptest.Server
	mu   sync.Mutex
	reqs []seen
}

func newCapture(t *testing.T, code int, answer string) *capture {
	t.Helper()
	c := &capture{}
	c.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		c.mu.Lock()
		c.reqs = append(c.reqs, seen{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), b})
		c.mu.Unlock()
		w.WriteHeader(code)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(c.srv.Close)
	return c
}

func (c *capture) all() []seen {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]seen(nil), c.reqs...)
}

func (c *capture) reset() {
	c.mu.Lock()
	c.reqs = nil
	c.mu.Unlock()
}

type env struct {
	repo   *Repo
	runner *Runner
	st     *store.Store
	ctx    context.Context
	notes  *noteRec
}

type noteRec struct {
	mu sync.Mutex
	ev []activity.Event
}

func (n *noteRec) Note(_ context.Context, e activity.Event) {
	n.mu.Lock()
	n.ev = append(n.ev, e)
	n.mu.Unlock()
}

func (n *noteRec) list() []activity.Event {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]activity.Event(nil), n.ev...)
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// jobs are what the runner's job lookup knows.
func lookupJobs(_ context.Context, id string) (notify.JobInfo, bool) {
	cat := map[string]string{"j-movie": "movies", "j-tv": "tv"}[id]
	return notify.JobInfo{ID: id, Name: "Cosmos.Laundromat", Category: cat, State: "completed", Bytes: 42,
		OutputPath: "/downloads/complete/" + cat + "/Cosmos.Laundromat", TookSeconds: 7}, true
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	repo := NewRepo(st)
	rec := &noteRec{}
	r := NewRunner(Options{Repo: repo, Recorder: rec, Backoff: []time.Duration{5 * time.Millisecond}, Job: lookupJobs})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = r.Run(ctx) }()
	return &env{repo: repo, runner: r, st: st, ctx: ctx, notes: rec}
}

func (e *env) save(t *testing.T, i Integration) Integration {
	t.Helper()
	if i.ID == "" {
		i.ID = notify.NewID()
	}
	i.Enabled = true
	if ve := i.Validate(); ve != nil {
		t.Fatalf("validate %s: %v", i.Name, ve)
	}
	if ve, err := e.repo.Save(e.ctx, i, true); ve != nil || err != nil {
		t.Fatalf("save: %v %v", ve, err)
	}
	return i
}

func fire(r *Runner, typ, job string) {
	r.Notify(activity.Event{Type: typ, Source: "job", Level: "success", Title: job + " " + typ, At: time.Now(), TargetType: "job", TargetID: job})
}

// appCase describes one app: the fields, the rule, and the exact requests the
// action and the connection test must make.
type appCase struct {
	kind    string
	fields  map[string]string // "{srv}" is replaced by the test server's address
	secrets []string          // values that must never reach the history
	rule    Rule
	job     string
	// What the action sends.
	method, path, query string
	header              map[string]string
	body                string // JSON, compared as a value; empty means no body
	// What the connection test sends and what the app answers.
	statusMethod, statusPath string
	statusHeader             map[string]string
	statusBodyJSON           string
	wantInfo                 string
}

func sameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Errorf("the body is not JSON: %q", got)
		return
	}
	_ = json.Unmarshal([]byte(want), &w)
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func checkHeader(t *testing.T, got http.Header, want map[string]string) {
	t.Helper()
	for k, v := range want {
		if got.Get(k) != v {
			t.Errorf("header %s = %q, want %q", k, got.Get(k), v)
		}
	}
}

func runCase(t *testing.T, c appCase) {
	t.Helper()
	e := newEnv(t)
	app := newCapture(t, 200, c.statusBodyJSON)
	fields := map[string]string{}
	for k, v := range c.fields {
		fields[k] = strings.ReplaceAll(v, "{srv}", app.srv.URL)
	}
	in := e.save(t, Integration{Kind: c.kind, Name: c.kind + " test", Fields: fields, Rules: []Rule{c.rule}})

	// The trigger runs the action.
	fire(e.runner, c.rule.Trigger, c.job)
	waitFor(t, "the action's request", func() bool { return len(app.all()) >= 1 })
	got := app.all()[0]
	if got.Method != c.method || got.Path != c.path || got.Query != c.query {
		t.Errorf("action request = %s %s?%s, want %s %s?%s", got.Method, got.Path, got.Query, c.method, c.path, c.query)
	}
	checkHeader(t, got.Header, c.header)
	switch c.body {
	case "":
		if len(got.Body) != 0 {
			t.Errorf("unexpected body %s", got.Body)
		}
	case "*": // the event with the job's details
		var p struct {
			Event string
			Job   notify.JobInfo
		}
		if err := json.Unmarshal(got.Body, &p); err != nil || p.Event != c.rule.Trigger || p.Job.Name != "Cosmos.Laundromat" {
			t.Errorf("event data = %s (%v)", got.Body, err)
		}
	default:
		sameJSON(t, got.Body, c.body)
	}
	if got.Header.Get("User-Agent") != "gonzbd" {
		t.Errorf("user agent = %q", got.Header.Get("User-Agent"))
	}
	waitFor(t, "the run in the history", func() bool {
		runs, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: in.ID})
		return len(runs) == 1 && runs[0].Status == StatusOK
	})
	runs, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: in.ID})
	if r := runs[0]; r.Trigger != c.rule.Trigger || r.Action != c.rule.Action || r.Kind != c.kind || r.HTTPMethod != c.method || r.ResponseCode != 200 || r.JobName != "Cosmos.Laundromat" {
		t.Errorf("run = %+v", r)
	}

	// The connection test reads from the app and changes nothing.
	app.reset()
	res, err := e.runner.Test(e.ctx, in)
	if err != nil || !res.OK || !res.Read {
		t.Fatalf("test = %+v, %v", res, err)
	}
	st := app.all()
	if len(st) != 1 || st[0].Method != c.statusMethod || st[0].Path != c.statusPath {
		t.Fatalf("status request = %+v, want %s %s", st, c.statusMethod, c.statusPath)
	}
	checkHeader(t, st[0].Header, c.statusHeader)
	if c.statusMethod == "GET" && len(st[0].Body) != 0 {
		t.Errorf("a read sent a body: %s", st[0].Body)
	}
	if res.Info != c.wantInfo {
		t.Errorf("info = %q, want %q", res.Info, c.wantInfo)
	}
	if res.Run.Trigger != "test" || res.Run.Action != "status" {
		t.Errorf("test run = %+v", res.Run)
	}

	// A wrong key is an error the test reports, and the history keeps no secret.
	bad := newCapture(t, 401, "unauthorized")
	in.Fields = map[string]string{}
	for k, v := range fields {
		in.Fields[k] = strings.ReplaceAll(v, app.srv.URL, bad.srv.URL)
	}
	if res, _ = e.runner.Test(e.ctx, in); res.OK || res.Run.ResponseCode != 401 || res.Run.Status != StatusFailed {
		t.Errorf("a refused key: %+v", res)
	}
	all, _, _ := e.repo.Runs(e.ctx, RunFilter{})
	raw, _ := json.Marshal(all)
	for _, s := range c.secrets {
		if strings.Contains(string(raw), s) {
			t.Errorf("the history carries the secret %q: %s", s, raw)
		}
	}
	// The stored secret is masked in the API form and kept in the sealed column.
	stored, _, _ := e.repo.Get(e.ctx, in.ID)
	for _, s := range c.secrets {
		var inCfg string
		_ = e.st.Read().QueryRow(`SELECT config FROM integrations WHERE id = ?`, in.ID).Scan(&inCfg)
		if strings.Contains(inCfg, s) {
			t.Errorf("the secret %q is stored in the clear column: %s", s, inCfg)
		}
		if m := stored.Masked(); strings.Contains(mustJSON(m), s) {
			t.Errorf("the masked form shows %q", s)
		}
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

const arrStatus = `{"appName":"%s","version":"4.0.9"}`

func arrCase(kind, label, api, cmd, key string) appCase {
	return appCase{
		kind: kind, fields: map[string]string{"url": "{srv}", "api_key": key, "path_from": "/downloads/complete", "path_to": "/data/complete"}, secrets: []string{key},
		rule: Rule{JobCompleted, "rescan"}, job: "j-movie",
		method: "POST", path: api + "/command", header: map[string]string{"X-Api-Key": key, "Content-Type": "application/json"},
		body:         `{"name":"` + cmd + `","path":"/data/complete/movies/Cosmos.Laundromat"}`,
		statusMethod: "GET", statusPath: api + "/system/status", statusHeader: map[string]string{"X-Api-Key": key},
		statusBodyJSON: strings.Replace(arrStatus, "%s", label, 1), wantInfo: label + " 4.0.9",
	}
}

func TestSonarrIntegration(t *testing.T) {
	runCase(t, arrCase("sonarr", "Sonarr", "/api/v3", "DownloadedEpisodesScan", "sonarr-key-1234"))
}

func TestRadarrIntegration(t *testing.T) {
	runCase(t, arrCase("radarr", "Radarr", "/api/v3", "DownloadedMoviesScan", "radarr-key-1234"))
}

func TestLidarrIntegration(t *testing.T) {
	runCase(t, arrCase("lidarr", "Lidarr", "/api/v1", "DownloadedAlbumsScan", "lidarr-key-1234"))
}

func TestReadarrIntegration(t *testing.T) {
	runCase(t, arrCase("readarr", "Readarr", "/api/v1", "DownloadedBooksScan", "readarr-key-1234"))
}

// The refresh action of an *arr app needs no folder and also runs when a job fails.
func TestArrRefreshIntegration(t *testing.T) {
	c := arrCase("sonarr", "Sonarr", "/api/v3", "RefreshMonitoredDownloads", "sonarr-key-5678")
	c.rule, c.job, c.body = Rule{JobFailed, "refresh"}, "j-tv", `{"name":"RefreshMonitoredDownloads"}`
	runCase(t, c)
}

func TestPlexIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "plex", fields: map[string]string{"url": "{srv}", "token": "plex-token-1234", "section": "3"}, secrets: []string{"plex-token-1234"},
		rule: Rule{JobCompleted, "refresh"}, job: "j-movie",
		method: "POST", path: "/library/sections/3/refresh", query: "path=%2Fdownloads%2Fcomplete%2Fmovies%2FCosmos.Laundromat",
		header:       map[string]string{"X-Plex-Token": "plex-token-1234", "Accept": "application/json"},
		statusMethod: "GET", statusPath: "/library/sections", statusHeader: map[string]string{"X-Plex-Token": "plex-token-1234"},
		statusBodyJSON: `{"MediaContainer":{"size":4}}`, wantInfo: "Plex, 4 libraries",
	})
}

// Without a section Plex's documented "Refresh all sections" call is made.
func TestPlexIntegrationAllSections(t *testing.T) {
	runCase(t, appCase{
		kind: "plex", fields: map[string]string{"url": "{srv}", "token": "plex-token-5678"}, secrets: []string{"plex-token-5678"}, //nolint:gosec // test fixture
		rule: Rule{JobCompleted, "refresh"}, job: "j-movie",
		method: "POST", path: "/library/sections/refresh",
		header:       map[string]string{"X-Plex-Token": "plex-token-5678"}, //nolint:gosec // test fixture
		statusMethod: "GET", statusPath: "/library/sections", statusBodyJSON: `{"MediaContainer":{"size":1}}`, wantInfo: "Plex, 1 libraries",
	})
}

func TestAudiobookshelfIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "audiobookshelf", fields: map[string]string{"url": "{srv}", "api_key": "abs-token-1234", "library_id": "lib-9f2"}, secrets: []string{"abs-token-1234"},
		rule: Rule{JobCompleted, "scan"}, job: "j-tv",
		method: "POST", path: "/api/libraries/lib-9f2/scan", header: map[string]string{"Authorization": "Bearer abs-token-1234"},
		statusMethod: "GET", statusPath: "/api/libraries", statusHeader: map[string]string{"Authorization": "Bearer abs-token-1234"},
		statusBodyJSON: `{"libraries":[{"id":"lib-9f2"},{"id":"lib-2"}]}`, wantInfo: "Audiobookshelf, 2 libraries",
	})
}

func TestKomgaIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "komga", fields: map[string]string{"url": "{srv}", "api_key": "komga-key-1234", "library_id": "0ABC123"}, secrets: []string{"komga-key-1234"}, // gitleaks:allow
		rule: Rule{JobCompleted, "scan"}, job: "j-tv",
		method: "POST", path: "/api/v1/libraries/0ABC123/scan", header: map[string]string{"X-API-Key": "komga-key-1234"}, // gitleaks:allow
		statusMethod: "GET", statusPath: "/api/v2/users/me", statusHeader: map[string]string{"X-API-Key": "komga-key-1234"}, // gitleaks:allow
		statusBodyJSON: `{"email":"admin@example.org","roles":["ADMIN"]}`, wantInfo: "Komga, signed in as admin@example.org",
	})
}

func TestKavitaIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "kavita", fields: map[string]string{"url": "{srv}", "api_key": "kavita-key-1234", "path_from": "/downloads", "path_to": "/manga"}, secrets: []string{"kavita-key-1234"}, // gitleaks:allow
		rule: Rule{JobCompleted, "scan"}, job: "j-tv",
		method: "POST", path: "/api/Library/scan-folder", header: map[string]string{"Content-Type": "application/json"},
		body:         `{"apiKey":"kavita-key-1234","folderPath":"/manga/complete/tv/Cosmos.Laundromat","abortOnNoSeriesMatch":false}`, // gitleaks:allow
		statusMethod: "GET", statusPath: "/api/Plugin/version",
		statusBodyJSON: `"0.8.4.2"`, wantInfo: "Kavita 0.8.4.2",
	})
}

func TestNavidromeIntegration(t *testing.T) {
	old := newSalt
	newSalt = func() string { return "c19f3a" }
	t.Cleanup(func() { newSalt = old })
	sum := md5.Sum([]byte("navi-pass-1234c19f3a")) //nolint:gosec // the same token the Subsonic API defines
	runCase(t, appCase{
		kind: "navidrome", fields: map[string]string{"url": "{srv}", "username": "admin", "password": "navi-pass-1234"}, secrets: []string{"navi-pass-1234"},
		rule: Rule{JobCompleted, "scan"}, job: "j-movie",
		method: "GET", path: "/rest/startScan", query: "c=gonzbd&f=json&s=c19f3a&t=" + hex.EncodeToString(sum[:]) + "&u=admin&v=1.16.1",
		statusMethod: "GET", statusPath: "/rest/ping",
		statusBodyJSON: `{"subsonic-response":{"status":"ok","version":"1.16.1","type":"navidrome","serverVersion":"0.55.1"}}`, wantInfo: "navidrome 0.55.1",
	})
}

// The Subsonic API answers 200 with status "failed" for a wrong password; the run must fail.
func TestNavidromeRefusedPassword(t *testing.T) {
	e := newEnv(t)
	app := newCapture(t, 200, `{"subsonic-response":{"status":"failed","version":"1.16.1","error":{"code":40,"message":"Wrong username or password"}}}`)
	in := e.save(t, Integration{Kind: "navidrome", Name: "navi", Fields: map[string]string{"url": app.srv.URL, "username": "a", "password": "wrong-pass"}})
	res, _ := e.runner.Test(e.ctx, in)
	if res.OK || !strings.Contains(res.Run.Error, "Wrong username or password") {
		t.Errorf("a failed Subsonic answer passed: %+v", res)
	}
}

func TestAutoscanIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "autoscan", fields: map[string]string{"url": "{srv}", "username": "scan", "password": "autoscan-pw-1234", "path_from": "/downloads", "path_to": "/mnt/media"}, secrets: []string{"autoscan-pw-1234"}, //nolint:gosec // test fixture
		rule: Rule{JobCompleted, "scan"}, job: "j-movie",
		method: "POST", path: "/triggers/manual", query: "dir=%2Fmnt%2Fmedia%2Fcomplete%2Fmovies%2FCosmos.Laundromat",
		header:       map[string]string{"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte("scan:autoscan-pw-1234"))},
		statusMethod: "HEAD", statusPath: "/triggers/manual", wantInfo: "Autoscan answered",
	})
}

func TestJellyfinIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "jellyfin", fields: map[string]string{"url": "{srv}", "api_key": "jelly-key-1234"}, secrets: []string{"jelly-key-1234"},
		rule: Rule{JobCompleted, "updated"}, job: "j-tv",
		method: "POST", path: "/Library/Media/Updated", header: map[string]string{"Authorization": `MediaBrowser Token="jelly-key-1234"`, "Content-Type": "application/json"},
		body:         `{"Updates":[{"Path":"/downloads/complete/tv/Cosmos.Laundromat","UpdateType":"Created"}]}`,
		statusMethod: "GET", statusPath: "/System/Info", statusHeader: map[string]string{"Authorization": `MediaBrowser Token="jelly-key-1234"`},
		statusBodyJSON: `{"ServerName":"Den","Version":"10.10.3"}`, wantInfo: "Den 10.10.3",
	})
}

func TestJellyfinFullScanIntegration(t *testing.T) {
	c := appCase{
		kind: "jellyfin", fields: map[string]string{"url": "{srv}", "api_key": "jelly-key-5678"}, secrets: []string{"jelly-key-5678"},
		rule: Rule{JobCompleted, "refresh"}, job: "j-tv",
		method: "POST", path: "/Library/Refresh", header: map[string]string{"Authorization": `MediaBrowser Token="jelly-key-5678"`},
		statusMethod: "GET", statusPath: "/System/Info", statusBodyJSON: `{"ServerName":"Den","Version":"10.10.3"}`, wantInfo: "Den 10.10.3",
	}
	runCase(t, c)
}

func TestEmbyIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "emby", fields: map[string]string{"url": "{srv}", "api_key": "emby-key-1234", "path_from": "/downloads", "path_to": "/media"}, secrets: []string{"emby-key-1234"},
		rule: Rule{JobCompleted, "updated"}, job: "j-movie",
		method: "POST", path: "/emby/Library/Media/Updated", header: map[string]string{"X-Emby-Token": "emby-key-1234", "Content-Type": "application/json"},
		body:         `{"Updates":[{"Path":"/media/complete/movies/Cosmos.Laundromat","UpdateType":"Created"}]}`,
		statusMethod: "GET", statusPath: "/emby/System/Info", statusHeader: map[string]string{"X-Emby-Token": "emby-key-1234"},
		statusBodyJSON: `{"ServerName":"Attic","Version":"4.8.0"}`, wantInfo: "Attic 4.8.0",
	})
}

var (
	kodiPass = "pw-" + strings.Repeat("x", 9)
	kodiAuth = "Basic " + base64.StdEncoding.EncodeToString([]byte("kodi:"+kodiPass))
)

func TestKodiIntegration(t *testing.T) {
	runCase(t, appCase{
		kind: "kodi", fields: map[string]string{"url": "{srv}", "username": "kodi", "password": kodiPass}, secrets: []string{kodiPass},
		rule: Rule{JobCompleted, "scan"}, job: "j-movie",
		method: "POST", path: "/jsonrpc", header: map[string]string{"Authorization": kodiAuth, "Content-Type": "application/json"},
		body:         `{"jsonrpc":"2.0","id":1,"method":"VideoLibrary.Scan","params":{"showdialogs":false,"directory":"/downloads/complete/movies/Cosmos.Laundromat/"}}`,
		statusMethod: "POST", statusPath: "/jsonrpc", statusHeader: map[string]string{"Authorization": kodiAuth},
		statusBodyJSON: `{"jsonrpc":"2.0","result":"pong","id":1}`, wantInfo: "Kodi answered",
	})
}

func TestHomeAssistantIntegration(t *testing.T) {
	// The webhook action: no token, the ID is the secret of the URL.
	e := newEnv(t)
	app := newCapture(t, 200, `{"message":"API running."}`)
	hook := e.save(t, Integration{Kind: "homeassistant", Name: "HA hook", Fields: map[string]string{"url": app.srv.URL, "webhook_id": "gonzbd-hook-id-1234"},
		Rules: []Rule{{JobCompleted, "webhook"}}})
	fire(e.runner, JobCompleted, "j-movie")
	waitFor(t, "the webhook call", func() bool { return len(app.all()) == 1 })
	got := app.all()[0]
	if got.Method != "POST" || got.Path != "/api/webhook/gonzbd-hook-id-1234" || got.Header.Get("Authorization") != "" {
		t.Errorf("webhook = %s %s auth=%q", got.Method, got.Path, got.Header.Get("Authorization"))
	}
	var p struct {
		Event string
		Job   notify.JobInfo
	}
	if err := json.Unmarshal(got.Body, &p); err != nil || p.Event != "job.completed" || p.Job.Name != "Cosmos.Laundromat" || p.Job.OutputPath == "" {
		t.Errorf("payload = %s (%v)", got.Body, err)
	}
	waitFor(t, "the run", func() bool { r, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: hook.ID}); return len(r) == 1 })
	// Without a token there is no read-only call: the test says so and sends an event.
	app.reset()
	res, err := e.runner.Test(e.ctx, hook)
	if err != nil || !res.OK || res.Read || !strings.Contains(res.Info, "test event") {
		t.Fatalf("test = %+v %v", res, err)
	}
	if g := app.all(); len(g) != 1 || g[0].Path != "/api/webhook/gonzbd-hook-id-1234" {
		t.Errorf("test request = %+v", g)
	}
	runs, _, _ := e.repo.Runs(e.ctx, RunFilter{})
	if strings.Contains(mustJSON(runs), "gonzbd-hook-id-1234") {
		t.Errorf("the webhook ID, which is a secret, reached the history: %s", mustJSON(runs))
	}

	// The event action: a token, the event type from the trigger, job data as event data.
	runCase(t, appCase{
		kind: "homeassistant", fields: map[string]string{"url": "{srv}", "token": "homeassistant-test-token"}, secrets: []string{"homeassistant-test-token"},
		rule: Rule{JobFailed, "event"}, job: "j-tv",
		method: "POST", path: "/api/events/gonzbd_job_failed", header: map[string]string{"Authorization": "Bearer homeassistant-test-token", "Content-Type": "application/json"},
		body:         "",
		statusMethod: "GET", statusPath: "/api/", statusHeader: map[string]string{"Authorization": "Bearer homeassistant-test-token"},
		statusBodyJSON: `{"message":"API running."}`, wantInfo: "API running.",
	}.withAnyBody())
}

// withAnyBody leaves the body of the action unchecked beyond being JSON with the event.
func (c appCase) withAnyBody() appCase { c.body = "*"; return c }
