package qbitapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sabapi"
	"github.com/piwi3910/gonzbd/internal/seeding"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
)

// fakeControl is the engine's Cancel as the API drives it. The API's goroutines call it while a test
// reads what it recorded, so both go through the lock.
type fakeControl struct {
	mu         sync.Mutex
	jobs       *job.Repo
	cancels    []cancelCall
	incomplete string
}

type cancelCall struct {
	ID         string
	DeleteData bool
}

func (c *fakeControl) Cancel(ctx context.Context, id string, del bool) error {
	c.mu.Lock()
	c.cancels = append(c.cancels, cancelCall{id, del})
	c.mu.Unlock()
	return c.jobs.Cancel(ctx, id)
}

func (c *fakeControl) calls() []cancelCall {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]cancelCall(nil), c.cancels...)
}

// fakeSeeding is the seeding manager as the API sees it.
type fakeSeeding struct {
	mu      sync.Mutex
	policy  seeding.Policy
	live    map[string]seeding.Live
	stopped []stopCall
}

type stopCall struct {
	ID     string
	Remove bool
}

func (f *fakeSeeding) Policy(context.Context, job.Job) seeding.Policy {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.policy
}

func (f *fakeSeeding) Live(id string) (seeding.Live, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.live[id]
	return l, ok
}

func (f *fakeSeeding) Stop(_ context.Context, id string, remove bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = append(f.stopped, stopCall{id, remove})
	return nil
}

func (f *fakeSeeding) stops() []stopCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]stopCall(nil), f.stopped...)
}

// fakeProgress is what the engine reports of downloading jobs.
type fakeProgress struct {
	mu sync.Mutex
	m  map[string]sabapi.ProgressInfo
}

func (f *fakeProgress) Progress(id string) (sabapi.ProgressInfo, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.m[id]
	return p, ok
}

func (f *fakeProgress) set(id string, p sabapi.ProgressInfo) {
	f.mu.Lock()
	f.m[id] = p
	f.mu.Unlock()
}

// fakeSubmitter records what torrents/add handed over and makes the job as intake would.
type fakeSubmitter struct {
	mu   sync.Mutex
	jobs *job.Repo
	got  []Submission
	err  error
	seq  int
}

func (f *fakeSubmitter) Submit(ctx context.Context, s Submission) ([]string, error) {
	f.mu.Lock()
	f.got = append(f.got, s)
	err := f.err
	f.seq++
	n := f.seq
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	hash := strings.Repeat(string([]byte{byte('a' + n%26)}), 40)
	src := job.TorrentSource{Input: job.TorrentMagnet, Magnet: s.URL, InfoHash: hash}
	if s.Torrent != nil {
		src = job.TorrentSource{Input: job.TorrentFile, Torrent: s.Torrent, InfoHash: hash}
	}
	js, err := f.jobs.SubmitBatch(ctx, []job.NewJob{{Name: "added-" + hash[:4], Category: s.Category, Kind: job.KindTorrent, Torrent: &src, StartPaused: s.Paused}})
	if err != nil {
		return nil, err
	}
	return []string{js[0].ID}, nil
}

func (f *fakeSubmitter) submissions() []Submission {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Submission(nil), f.got...)
}

func (f *fakeSubmitter) fail(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// auditLog collects the audit events.
type auditLog struct {
	mu sync.Mutex
	ev []AuditEvent
}

func (l *auditLog) add(e AuditEvent) {
	l.mu.Lock()
	l.ev = append(l.ev, e)
	l.mu.Unlock()
}

func (l *auditLog) events() []AuditEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]AuditEvent(nil), l.ev...)
}

// clock is a controllable time source.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type harness struct {
	t        testing.TB
	srv      *httptest.Server
	st       *store.Store
	jobs     *job.Repo
	cats     *categories.Repo
	keys     *apikeys.Repo
	set      *settings.Store
	access   *Access
	ctl      *fakeControl
	seed     *fakeSeeding
	prog     *fakeProgress
	sub      *fakeSubmitter
	audit    *auditLog
	clk      *clock
	main     string
	complete string
	incompl  string
	global   settings.SeedingDefaults
}

func newHarness(t testing.TB, opts ...func(*Options)) *harness {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	h := &harness{
		t: t, st: st, jobs: job.NewRepo(st), cats: categories.NewRepo(st), keys: apikeys.NewRepo(st), set: settings.New(st),
		seed: &fakeSeeding{live: map[string]seeding.Live{}, policy: seeding.Policy{Enabled: true, Ratio: 1}},
		prog: &fakeProgress{m: map[string]sabapi.ProgressInfo{}}, audit: &auditLog{},
		clk:      &clock{t: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)},
		complete: t.TempDir(), incompl: t.TempDir(), global: settings.SeedingDefaults{Enabled: true, Ratio: 1},
	}
	h.ctl = &fakeControl{jobs: h.jobs, incomplete: h.incompl}
	h.sub = &fakeSubmitter{jobs: h.jobs}
	if h.main, err = h.keys.Get(ctx, apikeys.ScopeMain); err != nil {
		t.Fatal(err)
	}
	for _, c := range []categories.Category{
		{Name: "tv", Dir: "tv", PostProcess: 3},
		{Name: "movies", Dir: "movies", PostProcess: 3, SeedRatio: ptr(2.5), SeedMinutes: ptr(0)},
	} {
		if err := h.cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if h.access, err = NewAccess(ctx, h.set, ""); err != nil {
		t.Fatal(err)
	}
	o := Options{
		Keys: h.keys, Categories: h.cats, Jobs: h.jobs, Control: h.ctl, Seeding: h.seed, Store: Store{St: st},
		Submitter: h.sub, Access: h.access, Progress: h.prog, CompleteDir: h.complete, IncompleteDir: h.incompl,
		GlobalSeeding: func(context.Context) (settings.SeedingDefaults, error) { return h.global, nil },
		Audit:         h.audit.add, Now: h.clk.now,
		Torrents: torrentdl.New(torrentdl.Options{Jobs: h.jobs, StateDir: filepath.Join(t.TempDir(), "torrent")}),
	}
	for _, f := range opts {
		f(&o)
	}
	mux := http.NewServeMux()
	New(o).Routes(mux)
	h.access.Routes(mux)
	h.srv = httptest.NewServer(mux)
	t.Cleanup(h.srv.Close)
	return h
}

func ptr[T any](v T) *T { return &v }

// torrent records a torrent job named name with the given info hash and puts it through the states
// that lead to to (a state or "completed").
func (h *harness) torrent(name, hash, category string, bytes int64, to job.State) job.Job {
	h.t.Helper()
	ctx := context.Background()
	src := job.TorrentSource{Input: job.TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: hash}
	if bytes > 0 { // a magnet link without its metadata has no files
		src.Files = []job.TorrentFileInfo{{Index: 0, Path: name + ".mkv", Size: bytes}}
	}
	nj := job.NewJob{Name: name, Category: category, Bytes: bytes, Kind: job.KindTorrent, Torrent: &src, OutputDir: category}
	js, err := h.jobs.SubmitBatch(ctx, []job.NewJob{nj})
	if err != nil {
		h.t.Fatal(err)
	}
	id := js[0].ID
	steps := map[job.State][]job.State{
		job.Queued:      nil,
		job.Downloading: {job.Downloading},
		job.Paused:      {job.Paused},
		job.Completed:   {job.Downloading, job.Finalizing, job.Completed},
		job.Failed:      {job.Downloading, job.Failed},
	}
	for _, s := range steps[to] {
		why := ""
		if job.RequiresExplanation(s) {
			why = "test"
		}
		if err := h.jobs.Transition(ctx, id, s, why); err != nil {
			h.t.Fatal(err)
		}
	}
	return js[0]
}

// published records where the job's output is, creating the folder with a file in it.
func (h *harness) published(j job.Job, category string) string {
	h.t.Helper()
	dir := filepath.Join(h.complete, category, j.Name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, j.Name+".mkv"), []byte("video"), 0o600); err != nil {
		h.t.Fatal(err)
	}
	err := h.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE jobs SET output_path = ? WHERE id = ?`, dir, j.ID)
		return err
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return dir
}

// seeding records the seeding of a job: seeding, or done with the reason.
func (h *harness) seeding(j job.Job, size, uploaded int64, endReason string, started time.Time) {
	h.t.Helper()
	ctx := context.Background()
	if err := h.jobs.StartSeed(ctx, j.ID, filepath.Join(h.incompl, j.ID), size); err != nil {
		h.t.Fatal(err)
	}
	err := h.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE job_seed SET uploaded = ?, started_at = ? WHERE job_id = ?`, uploaded, started.UTC().Format(time.RFC3339Nano), j.ID)
		return err
	})
	if err != nil {
		h.t.Fatal(err)
	}
	if endReason != "" {
		if err := h.jobs.EndSeed(ctx, j.ID, uploaded, endReason); err != nil {
			h.t.Fatal(err)
		}
		err := h.st.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE job_seed SET ended_at = ? WHERE job_id = ?`, started.Add(90*time.Minute).UTC().Format(time.RFC3339Nano), j.ID)
			return err
		})
		if err != nil {
			h.t.Fatal(err)
		}
	}
}

// client is an HTTP client with a cookie jar, as Sonarr and Radarr keep one.
type client struct {
	h  *harness
	hc *http.Client
}

func (h *harness) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{h: h, hc: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
}

type reply struct {
	Status int
	Body   string
	Header http.Header
}

func (c *client) do(method, path string, form url.Values, hdr map[string]string) reply {
	c.h.t.Helper()
	var body io.Reader
	target := c.h.srv.URL + path
	if method == http.MethodGet && form != nil {
		target += "?" + form.Encode()
	} else if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(context.Background(), method, target, body)
	if err != nil {
		c.h.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		c.h.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, string(b), resp.Header}
}

func (c *client) get(path string, kv ...string) reply {
	return c.do(http.MethodGet, path, vals(kv...), nil)
}

func (c *client) post(path string, kv ...string) reply {
	return c.do(http.MethodPost, path, vals(kv...), nil)
}

func vals(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

// login signs in with the main key as the password, which every test may do.
func (c *client) login() {
	c.h.t.Helper()
	if r := c.post("/api/v2/auth/login", "username", "x", "password", c.h.main); r.Body != "Ok." {
		c.h.t.Fatalf("login: %d %q", r.Status, r.Body)
	}
}

// upload posts torrents/add as a multipart form with the torrent file in field "torrents".
func (c *client) upload(file []byte, kv ...string) reply {
	c.h.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("torrents", "a.torrent")
	_, _ = fw.Write(file)
	for i := 0; i+1 < len(kv); i += 2 {
		_ = mw.WriteField(kv[i], kv[i+1])
	}
	_ = mw.Close()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, c.h.srv.URL+"/api/v2/torrents/add", &buf)
	if err != nil {
		c.h.t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("User-Agent", "Sonarr/4.0.20.3014 (alpine 3.20)")
	resp, err := c.hc.Do(req)
	if err != nil {
		c.h.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, string(b), resp.Header}
}

// jsonOf decodes a reply that must be JSON.
func jsonOf[T any](t testing.TB, r reply) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(r.Body), &v); err != nil {
		t.Fatalf("not JSON (HTTP %d): %v\n%s", r.Status, err, r.Body)
	}
	return v
}
