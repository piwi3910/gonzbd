package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/piwi3910/gonzo/internal/apikeys"
	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/diagnose"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/mcp"
	"github.com/piwi3910/gonzo/internal/metrics"
	"github.com/piwi3910/gonzo/internal/qbitapi"
	"github.com/piwi3910/gonzo/internal/sabimport"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

type fakeControl struct {
	mu          sync.Mutex
	downloads   []bool
	post        []bool
	limits      []int64
	cancelled   []string
	deleteFlags []bool
}

func (f *fakeControl) PauseDownloads(p bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.downloads = append(f.downloads, p)
}

func (f *fakeControl) PausePostProcessing(p bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.post = append(f.post, p)
}

func (f *fakeControl) SetBandwidthLimit(n int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.limits = append(f.limits, n)
}

func (f *fakeControl) Cancel(_ context.Context, id string, del bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelled = append(f.cancelled, id)
	f.deleteFlags = append(f.deleteFlags, del)
	return nil
}

type env struct {
	api  *API
	mux  *http.ServeMux
	jobs *job.Repo
	st   *store.Store
	set  *settings.Store
	ctl  *fakeControl
	path string
}

func newEnv(t testing.TB, maxUpload int64) *env {
	t.Helper()
	path := filepath.Join(t.TempDir(), "api.db")
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{st: st, path: path, jobs: job.NewRepo(st), set: settings.New(st), ctl: &fakeControl{}, mux: http.NewServeMux()}
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, MaxUploadBytes: maxUpload})
	e.api.Routes(e.mux)
	return e
}

func (e *env) do(method, target string, body io.Reader, ct string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, body)
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

func (e *env) json(t *testing.T, method, target, body string, want int, out any) {
	t.Helper()
	rec := e.do(method, target, strings.NewReader(body), "application/json")
	if rec.Code != want {
		t.Fatalf("%s %s = %d, want %d: %s", method, target, rec.Code, want, rec.Body)
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("decode %q: %v", rec.Body, err)
		}
	}
}

const sampleNZB = `<?xml version="1.0" encoding="UTF-8"?>
<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">
  <file poster="p@example.com" date="1700000000" subject="[1/1] - &quot;a.bin&quot; yEnc (1/1)">
    <groups><group>alt.binaries.test</group></groups>
    <segments><segment bytes="1000" number="1">m1@example.com</segment></segments>
  </file>
</nzb>`

func upload(t *testing.T, fields map[string]string, files ...[2]string) (io.Reader, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	// These tests submit one sample NZB over and over; duplicate detection
	// has its own tests (TestDuplicateDetection in internal/intake).
	if _, ok := fields["allow_duplicate"]; !ok {
		_ = mw.WriteField("allow_duplicate", "true")
	}
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	for _, f := range files {
		w, err := mw.CreateFormFile("nzb", f[0])
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(f[1]))
	}
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

type submitResp struct {
	IDs  []string `json:"ids"`
	Jobs []struct {
		ID, Name, Category, State string
		Priority                  int
		Bytes                     int64
	} `json:"jobs"`
}

func TestSubmitDurableBeforeAck(t *testing.T) {
	// Fails if the 201 is sent before the job's transaction commits (or the job is not stored queued).
	e := newEnv(t, 0)
	body, ct := upload(t, map[string]string{"category": "tv", "priority": "1", "name": "My Show"}, [2]string{"x.nzb", sampleNZB})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp submitResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.IDs) != 1 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	// Hard stop: close without any flush, then reopen a fresh store on the same file.
	if err := e.st.Close(); err != nil {
		t.Fatal(err)
	}
	st2, err := store.Open(context.Background(), e.path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st2.Close() }()
	j, err := job.NewRepo(st2).Get(context.Background(), resp.IDs[0])
	if err != nil {
		t.Fatalf("acknowledged job missing after reopen: %v", err)
	}
	if j.State != job.Queued || j.Name != "My Show" || j.Category != "tv" || j.Priority != 1 || j.Bytes != 1000 {
		t.Fatalf("%+v", j)
	}
}

func TestSubmitFailureLeavesNoJob(t *testing.T) {
	// Fails if a storage failure still yields a 2xx, or leaves a job row behind.
	e := newEnv(t, 0)
	e.api.intake.SetStore(func(context.Context, []job.NewJob) ([]job.Job, error) {
		return nil, fmt.Errorf("injected before commit")
	})
	body, ct := upload(t, nil, [2]string{"x.nzb", sampleNZB})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code < 500 {
		t.Fatalf("status %d", rec.Code)
	}
	if n, _ := e.jobs.Count(context.Background(), job.ListFilter{}); n != 0 {
		t.Fatalf("%d jobs exist", n)
	}
}

func TestSubmitValidation(t *testing.T) {
	// Fails if unsupported input is accepted, a bad file lets part of a batch through, or the size cap is not enforced.
	e := newEnv(t, 4096)
	body, ct := upload(t, nil, [2]string{"ok.nzb", sampleNZB}, [2]string{"bad.nzb", "not an nzb at all"})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "bad.nzb") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if n, _ := e.jobs.Count(context.Background(), job.ListFilter{}); n != 0 {
		t.Fatalf("partial batch stored: %d", n)
	}
	body, ct = upload(t, nil)
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusBadRequest {
		t.Fatalf("no file: %d", rec.Code)
	}
	body, ct = upload(t, nil, [2]string{"big.nzb", sampleNZB + strings.Repeat(" ", 8192)})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("too large: %d %s", rec.Code, rec.Body)
	}
	// Two files in one request produce two jobs named after the files.
	body, ct = upload(t, map[string]string{"name": "ignored"}, [2]string{"a.nzb", sampleNZB}, [2]string{"b.nzb.gz", sampleNZB})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var resp submitResp
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if rec.Code != http.StatusCreated || len(resp.Jobs) != 2 || resp.Jobs[0].Name != "a" || resp.Jobs[1].Name != "b" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

type listResp struct {
	Total int `json:"total"`
	Jobs  []struct {
		ID, Name, State string
		Priority        int
	} `json:"jobs"`
}

func (r listResp) ids() []string {
	var out []string
	for _, j := range r.Jobs {
		out = append(out, j.ID)
	}
	return out
}

func TestQueueOperations(t *testing.T) {
	// Fails if reorder, pause, resume, cancel or priority changes are not persisted or not visible in the next list.
	e := newEnv(t, 0)
	var ids []string
	for i := range 4 {
		body, ct := upload(t, map[string]string{"name": fmt.Sprintf("n%d", i)}, [2]string{"x.nzb", sampleNZB})
		rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
		var resp submitResp
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		ids = append(ids, resp.IDs...)
	}
	var q listResp
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	if !slices.Equal(q.ids(), ids) || q.Total != 4 {
		t.Fatalf("initial %v", q.ids())
	}
	e.json(t, "PATCH", "/api/v1/jobs/"+ids[3], `{"position":0,"priority":3}`, 200, nil)
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	if want := []string{ids[3], ids[0], ids[1], ids[2]}; !slices.Equal(q.ids(), want) || q.Jobs[0].Priority != 3 {
		t.Fatalf("after move %v", q.ids())
	}
	e.json(t, "POST", "/api/v1/jobs/"+ids[0]+"/pause", "", 200, nil)
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	if q.Jobs[1].State != "paused" {
		t.Fatalf("not paused: %+v", q.Jobs[1])
	}
	e.json(t, "POST", "/api/v1/jobs/"+ids[0]+"/pause", "", 409, nil)
	e.json(t, "POST", "/api/v1/jobs/"+ids[0]+"/resume", "", 200, nil)
	e.json(t, "POST", "/api/v1/jobs/"+ids[1]+"/cancel", "", 200, nil)
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	if want := []string{ids[3], ids[0], ids[2]}; !slices.Equal(q.ids(), want) || q.Jobs[1].State != "queued" {
		t.Fatalf("after cancel %v %+v", q.ids(), q.Jobs)
	}
	var h listResp
	e.json(t, "GET", "/api/v1/history", "", 200, &h)
	if h.Total != 1 || h.Jobs[0].ID != ids[1] || h.Jobs[0].State != "cancelled" {
		t.Fatalf("history %+v", h)
	}
	e.json(t, "GET", "/api/v1/history?state=failed", "", 200, &h)
	if h.Total != 0 {
		t.Fatalf("state filter: %+v", h)
	}
	// Error mapping.
	e.json(t, "POST", "/api/v1/jobs/nzo_missing/pause", "", 404, nil)
	e.json(t, "PATCH", "/api/v1/jobs/"+ids[1], `{"position":0}`, 409, nil) // cancelled: not in queue
	e.json(t, "PATCH", "/api/v1/jobs/"+ids[0], `{}`, 400, nil)
	e.json(t, "PATCH", "/api/v1/jobs/"+ids[0], `{"bogus":1}`, 400, nil)
	var detail struct {
		Job         struct{ State string }
		Transitions []struct{ From, To string }
	}
	e.json(t, "GET", "/api/v1/jobs/"+ids[1], "", 200, &detail)
	if detail.Job.State != "cancelled" || len(detail.Transitions) != 3 || detail.Transitions[2].To != "cancelled" {
		t.Fatalf("%+v", detail)
	}
	e.json(t, "GET", "/api/v1/jobs/nzo_missing", "", 404, nil)
}

func TestPauseDownloadsAndPostProcessingIndependent(t *testing.T) {
	// Fails if one flag's update touches the other flag or the wrong Controller method is called.
	e := newEnv(t, 0)
	var s struct {
		D bool  `json:"downloads_paused"`
		P bool  `json:"postprocessing_paused"`
		B int64 `json:"bandwidth_limit"`
	}
	e.json(t, "PUT", "/api/v1/status", `{"downloads_paused":true}`, 200, &s)
	if !s.D || s.P {
		t.Fatalf("%+v", s)
	}
	if !slices.Equal(e.ctl.downloads, []bool{true}) || len(e.ctl.post) != 0 || len(e.ctl.limits) != 0 {
		t.Fatalf("controller: %+v", e.ctl)
	}
	e.json(t, "PUT", "/api/v1/status", `{"postprocessing_paused":true}`, 200, &s)
	if !s.D || !s.P || !slices.Equal(e.ctl.post, []bool{true}) || len(e.ctl.downloads) != 1 {
		t.Fatalf("%+v %+v", s, e.ctl)
	}
	e.json(t, "PUT", "/api/v1/status", `{"downloads_paused":false,"bandwidth_limit":5000}`, 200, &s)
	if s.D || !s.P || s.B != 5000 || !slices.Equal(e.ctl.limits, []int64{5000}) || !slices.Equal(e.ctl.downloads, []bool{true, false}) {
		t.Fatalf("%+v %+v", s, e.ctl)
	}
	e.json(t, "GET", "/api/v1/status", "", 200, &s)
	if s.D || !s.P || s.B != 5000 {
		t.Fatalf("persisted: %+v", s)
	}
	e.json(t, "PUT", "/api/v1/status", `{"bandwidth_limit":-1}`, 400, nil)
}

func TestCancelPolicy(t *testing.T) {
	// Fails if the default stops being retain, or an explicit delete_data / the policy setting is ignored.
	e := newEnv(t, 0)
	submit := func() string {
		body, ct := upload(t, nil, [2]string{"x.nzb", sampleNZB})
		var resp submitResp
		_ = json.Unmarshal(e.do(http.MethodPost, "/api/v1/jobs", body, ct).Body.Bytes(), &resp)
		return resp.IDs[0]
	}
	var ids []string
	for range 4 {
		ids = append(ids, submit())
	}
	e.json(t, "POST", "/api/v1/jobs/"+ids[0]+"/cancel", "", 200, nil)
	e.json(t, "POST", "/api/v1/jobs/"+ids[1]+"/cancel?delete_data=true", "", 200, nil)
	if err := e.set.SetCancelPolicy(context.Background(), settings.CancelDelete); err != nil {
		t.Fatal(err)
	}
	e.json(t, "POST", "/api/v1/jobs/"+ids[2]+"/cancel", "", 200, nil)
	e.json(t, "POST", "/api/v1/jobs/"+ids[3]+"/cancel?delete_data=false", "", 200, nil)
	if !slices.Equal(e.ctl.deleteFlags, []bool{false, true, true, false}) {
		t.Fatalf("delete flags %v", e.ctl.deleteFlags)
	}
	e.json(t, "POST", "/api/v1/jobs/"+ids[0]+"/cancel", "", 409, nil)
	if len(e.ctl.cancelled) != 4 {
		t.Fatalf("controller called for a terminal job: %v", e.ctl.cancelled)
	}
	e.json(t, "POST", "/api/v1/jobs/"+ids[0]+"/cancel?delete_data=maybe", "", 400, nil)
}

func TestQueueAPIPaging(t *testing.T) {
	// Fails if paging/filtering returns wrong pages or totals, or the list endpoints get slower than 100ms at p95.
	e := newEnv(t, 0)
	ctx := context.Background()
	const queued, hist = 2500, 2500
	batch := make([]job.NewJob, queued)
	for i := range batch {
		cat := "tv"
		if i%5 == 0 {
			cat = "movies"
		}
		batch[i] = job.NewJob{Name: fmt.Sprintf("Release.%05d.1080p", i), Category: cat}
	}
	if _, err := e.jobs.SubmitBatch(ctx, batch); err != nil {
		t.Fatal(err)
	}
	for i := range hist {
		j, err := e.jobs.Create(ctx, job.NewJob{Name: fmt.Sprintf("Old.%05d", i), Category: "tv"})
		if err != nil {
			t.Fatal(err)
		}
		to := job.Cancelled
		if i%2 == 0 {
			to = job.Failed
		}
		if err := e.jobs.Transition(ctx, j.ID, to, "x"); err != nil {
			t.Fatal(err)
		}
	}

	seen := map[string]bool{}
	var l listResp
	for off := 0; off < queued; off += 500 {
		e.json(t, "GET", fmt.Sprintf("/api/v1/queue?limit=500&offset=%d", off), "", 200, &l)
		if l.Total != queued || len(l.Jobs) != 500 {
			t.Fatalf("offset %d: total %d len %d", off, l.Total, len(l.Jobs))
		}
		for _, j := range l.Jobs {
			if seen[j.ID] {
				t.Fatalf("duplicate %s across pages", j.ID)
			}
			seen[j.ID] = true
		}
	}
	e.json(t, "GET", "/api/v1/queue?limit=10&offset=10&category=movies", "", 200, &l)
	if l.Total != queued/5 || l.Jobs[0].Name != "Release.00050.1080p" {
		t.Fatalf("category filter: %d %+v", l.Total, l.Jobs[0])
	}
	e.json(t, "GET", "/api/v1/queue?q=release.0123", "", 200, &l)
	if l.Total != 10 {
		t.Fatalf("search total %d", l.Total)
	}
	e.json(t, "GET", "/api/v1/history?state=failed&limit=20", "", 200, &l)
	if l.Total != hist/2 || len(l.Jobs) != 20 {
		t.Fatalf("history: %d", l.Total)
	}
	e.json(t, "GET", "/api/v1/queue?limit=0", "", 400, nil)
	e.json(t, "GET", "/api/v1/history?state=queued", "", 400, nil)

	targets := []string{
		"/api/v1/queue?limit=50",
		"/api/v1/queue?limit=50&offset=2000",
		"/api/v1/queue?limit=100&q=Release.01&category=tv",
		"/api/v1/history?limit=50",
		"/api/v1/history?limit=50&offset=2000&state=cancelled",
		"/api/v1/history?q=Old.0&limit=100",
	}
	var durs []time.Duration
	for i := range 200 {
		start := time.Now()
		rec := e.do(http.MethodGet, targets[i%len(targets)], nil, "")
		durs = append(durs, time.Since(start))
		if rec.Code != 200 {
			t.Fatalf("%s: %d", targets[i%len(targets)], rec.Code)
		}
	}
	slices.Sort(durs)
	p95 := durs[len(durs)*95/100]
	t.Logf("p95 over 200 requests on %d jobs: %v (max %v)", queued+hist, p95, durs[len(durs)-1])
	if p95 >= 100*time.Millisecond {
		t.Fatalf("p95 %v >= 100ms", p95)
	}
}

type recordingMux struct{ patterns []string }

func (m *recordingMux) Handle(p string, _ http.Handler) { m.patterns = append(m.patterns, p) }

func TestOpenAPIDocumentsEveryRoute(t *testing.T) {
	// Fails if a route is registered without an openapi.yaml entry, or the document lists a route that does not exist.
	raw, err := os.ReadFile(filepath.Join("..", "..", "api", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	documented := map[string]bool{}
	for p, item := range doc.Paths {
		for m := range item {
			switch m {
			case "get", "put", "post", "patch", "delete":
				documented[strings.ToUpper(m)+" "+p] = true
			}
		}
	}
	rm := &recordingMux{}
	New(Options{Jobs: job.NewRepo(nil), Bus: events.NewBus(time.Second)}).Routes(rm)
	// The SABnzbd import registers its own routes but is documented here too.
	sabimport.New(sabimport.Options{}).Routes(rm)
	clientimport.NewHub(nil).Routes(rm) // GONZBD-336
	// The diagnostics benchmark registers its own routes (GONZBD-83).
	diagnose.New(diagnose.Options{}).Routes(rm)
	// So do the verdict and the support bundle (GONZBD-134).
	(&diagnose.Service{}).Routes(rm)
	// Server management (and its tuning routes) is documented here as well.
	servers.NewManager(servers.NewRepo(nil), servers.ManagerOptions{}).Routes(rm)
	// The metrics snapshot (GONZBD-81) registers its own route.
	(&metrics.Sampler{}).Routes(rm)
	(&metrics.Access{}).Routes(rm, nil) // GONZBD-150
	// The MCP server's settings (GONZBD-209); the endpoint itself is outside /api/v1.
	(&mcp.Access{}).Routes(rm, mcp.New(mcp.Options{}))
	// The settings of the qBittorrent-compatible API (GONZBD-231); the API itself is at /api/v2.
	(&qbitapi.Access{}).Routes(rm)
	// So do the key management and backup routes.
	(&apikeys.Handlers{}).Routes(rm)
	(&backup.Handler{}).Routes(rm)
	// Users, sessions, passkeys and sign-in (GONZBD-138).
	auth.New(nil, auth.Options{}).Routes(rm)
	registered := map[string]bool{}
	for _, p := range rm.patterns {
		registered[p] = true
		if !documented[p] {
			t.Errorf("route %q is not in openapi.yaml", p)
		}
	}
	for d := range documented {
		if !registered[d] {
			t.Errorf("openapi.yaml documents %q but no such route is registered", d)
		}
	}
	if len(registered) < 10 {
		t.Fatalf("only %d routes recorded", len(registered))
	}
}

func TestEventsRouteServesStream(t *testing.T) {
	// Fails if /api/v1/events stops being wired to the bus handler.
	mux := http.NewServeMux()
	New(Options{Jobs: job.NewRepo(nil), Bus: events.NewBus(time.Second)}).Routes(mux)
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { mux.ServeHTTP(rec, req); close(done) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" || !strings.Contains(rec.Body.String(), "event: hello") {
		t.Fatalf("%q %q", ct, rec.Body)
	}
}
