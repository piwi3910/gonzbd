package sabapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/piwi3910/gonzo/internal/apikeys"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
)

const testNZB = `<?xml version="1.0" encoding="UTF-8"?>
<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">
  <file poster="p@example.com" date="1700000000" subject="[1/1] - &quot;show.mkv&quot; yEnc (1/1)">
    <groups><group>alt.binaries.tv</group></groups>
    <segments><segment bytes="500000" number="1">part1@news.example</segment></segments>
  </file>
</nzb>`

// fakeControl mimics what the engine controller does on Cancel: it moves the
// job to cancelled and, with deleteData, removes the incomplete directory.
type fakeControl struct {
	mu         sync.Mutex
	jobs       *job.Repo
	incomplete string
	paused     bool
	cancels    []cancelCall
}

type cancelCall struct {
	ID         string
	DeleteData bool
}

func (c *fakeControl) PauseDownloads(p bool) {
	c.mu.Lock()
	c.paused = p
	c.mu.Unlock()
}

func (c *fakeControl) Cancel(ctx context.Context, id string, del bool) error {
	c.mu.Lock()
	c.cancels = append(c.cancels, cancelCall{id, del})
	c.mu.Unlock()
	if err := c.jobs.Cancel(ctx, id); err != nil {
		return err
	}
	if del {
		return storage.RemoveJobDir(c.incomplete, id)
	}
	return nil
}

type fakeProgress map[string]ProgressInfo

func (f fakeProgress) Progress(id string) (ProgressInfo, bool) { p, ok := f[id]; return p, ok }

type harness struct {
	t          testing.TB
	srv        *httptest.Server
	handler    http.Handler
	st         *store.Store
	jobs       *job.Repo
	cats       *categories.Repo
	set        *settings.Store
	ctl        *fakeControl
	prog       fakeProgress
	main, nzb  string
	complete   string
	incomplete string
	fetched    map[string][]byte // addurl bodies by URL
	// plan is what the retry plan answers; nil leaves the plan out of the answer.
	plan func(job.Job) (job.RetryPlan, error)
	// watch is the watched folder addlocalfile may read from.
	watch string
	// disk answers the free and total bytes of a folder; nil reads the real filesystem.
	disk DiskSpace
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
		t: t, st: st, jobs: job.NewRepo(st), cats: categories.NewRepo(st), set: settings.New(st),
		prog: fakeProgress{}, complete: t.TempDir(), incomplete: t.TempDir(), fetched: map[string][]byte{},
	}
	h.ctl = &fakeControl{jobs: h.jobs, incomplete: h.incomplete}
	keys := apikeys.NewRepo(st)
	if h.main, err = keys.Get(ctx, apikeys.ScopeMain); err != nil {
		t.Fatal(err)
	}
	if h.nzb, err = keys.Get(ctx, apikeys.ScopeNZB); err != nil {
		t.Fatal(err)
	}
	for _, c := range []categories.Category{
		{Name: "tv", Dir: "tv", Priority: 0, PostProcess: 3},
		{Name: "movies", Dir: "movies", Priority: 2, PostProcess: 2},
	} {
		if err := h.cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	o := Options{
		Keys: keys, Categories: h.cats, Jobs: h.jobs, Control: h.ctl, Settings: h.set,
		History: StoreHistory{St: st}, Progress: h.prog,
		Submitter: &BasicSubmitter{Jobs: h.jobs, Categories: h.cats, Fetch: func(_ context.Context, u string) ([]byte, string, error) {
			b, ok := h.fetched[u]
			if !ok {
				return nil, "", io.ErrUnexpectedEOF
			}
			return b, "from-url.nzb", nil
		}},
		CompleteDir: h.complete, IncompleteDir: h.incomplete,
		DiskSpace: func(p string) (uint64, uint64, error) {
			if h.disk != nil {
				return h.disk(p)
			}
			return osDiskSpace(p)
		},
		Store: st, WatchDir: func(context.Context) string { return h.watch },
		RetryPlan: func(_ context.Context, j job.Job) (job.RetryPlan, error) {
			if h.plan == nil {
				return job.RetryPlan{}, errors.New("no plan")
			}
			return h.plan(j)
		},
	}
	for _, f := range opts {
		f(&o)
	}
	api := New(o)
	mux := http.NewServeMux()
	api.Routes(muxAdapter{mux})
	h.handler = mux
	h.srv = httptest.NewServer(mux)
	t.Cleanup(h.srv.Close)
	return h
}

type muxAdapter struct{ m *http.ServeMux }

func (a muxAdapter) Handle(p string, h http.Handler) { a.m.Handle(p, h) }

// call performs GET /api?... with the main key unless key is overridden in q.
func (h *harness) call(q url.Values) []byte {
	h.t.Helper()
	if _, ok := q["apikey"]; !ok {
		q.Set("apikey", h.main)
	}
	q.Set("output", "json")
	resp, err := http.Get(h.srv.URL + "/api?" + q.Encode())
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		h.t.Fatalf("HTTP %d for %v", resp.StatusCode, q)
	}
	b, _ := io.ReadAll(resp.Body)
	return b
}

func vals(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

// uploadNZB posts an addfile multipart upload with the NZB in field.
func (h *harness) upload(field, filename, body string, q url.Values) []byte {
	h.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile(field, filename)
	_, _ = fw.Write([]byte(body))
	_ = mw.Close()
	if _, ok := q["apikey"]; !ok {
		q.Set("apikey", h.main)
	}
	q.Set("mode", "addfile")
	q.Set("output", "json")
	resp, err := http.Post(h.srv.URL+"/api?"+q.Encode(), mw.FormDataContentType(), &buf)
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return b
}

// ---- mirrors of Sonarr's and Radarr's response classes ----

type errResp struct {
	Status any    `json:"status"`
	Error  string `json:"error"`
}

type addResp struct {
	Status bool     `json:"status"`
	IDs    []string `json:"nzo_ids"`
	Error  string   `json:"error"`
}

type queueItem struct {
	Status     string `json:"status"`
	Index      int    `json:"index"`
	Timeleft   string `json:"timeleft"`
	MB         string `json:"mb"`
	Filename   string `json:"filename"`
	Priority   string `json:"priority"`
	Cat        string `json:"cat"`
	MBLeft     string `json:"mbleft"`
	Percentage string `json:"percentage"`
	NzoID      string `json:"nzo_id"`
}

type queueResp struct {
	Queue struct {
		Status string      `json:"status"`
		Paused bool        `json:"paused"`
		Speed  string      `json:"speed"`
		Total  int         `json:"noofslots_total"`
		Slots  []queueItem `json:"slots"`
	} `json:"queue"`
}

type historyItem struct {
	FailMessage  string `json:"fail_message"`
	Bytes        int64  `json:"bytes"`
	Category     string `json:"category"`
	NzbName      string `json:"nzb_name"`
	DownloadTime int    `json:"download_time"`
	Storage      string `json:"storage"`
	Status       string `json:"status"`
	NzoID        string `json:"nzo_id"`
	Name         string `json:"name"`
}

type historyResp struct {
	History struct {
		NoOfSlots int           `json:"noofslots"`
		Slots     []historyItem `json:"slots"`
	} `json:"history"`
}

// sonarrStatuses is SabnzbdDownloadStatus in Sonarr and Radarr; the clients
// parse the status by enum name, so anything else breaks them.
var sonarrStatuses = map[string]bool{
	"Grabbing": true, "Queued": true, "Paused": true, "Checking": true, "Downloading": true,
	"QuickCheck": true, "Verifying": true, "Repairing": true, "Fetching": true, "Extracting": true,
	"Moving": true, "Running": true, "Completed": true, "Failed": true, "Deleted": true, "Propagating": true,
}

var sonarrPriorities = map[string]bool{"Default": true, "Paused": true, "Low": true, "Normal": true, "High": true, "Force": true}

// parseTimeLeft is SabnzbdQueueTimeConverter: H:M:S or D:H:M:S, all ints.
func parseTimeLeft(t *testing.T, s string) int {
	t.Helper()
	parts := strings.Split(s, ":")
	if len(parts) != 3 && len(parts) != 4 {
		t.Fatalf("timeleft %q is neither H:MM:SS nor D:HH:MM:SS", s)
	}
	secs := 0
	mult := []int{1, 60, 3600, 86400}
	for i := range parts {
		n, err := strconv.Atoi(parts[len(parts)-1-i])
		if err != nil {
			t.Fatalf("timeleft %q: %v", s, err)
		}
		secs += n * mult[i]
	}
	return secs
}

func decimal(t *testing.T, s string) float64 {
	t.Helper()
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("%q is not a decimal: %v", s, err)
	}
	return f
}

func decode[T any](t *testing.T, b []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
	return v
}

func wantError(t *testing.T, b []byte, msg string) {
	t.Helper()
	e := decode[errResp](t, b)
	if e.Status != false || e.Error != msg {
		t.Fatalf("got %s, want status false error %q", b, msg)
	}
}

var nzoRe = regexp.MustCompile(`^SABnzbd_nzo_[0-9a-f]{16}$`)

// mkJob creates a job and walks it to state along valid transitions.
func (h *harness) mkJob(name, category string, state job.State) job.Job {
	h.t.Helper()
	ctx := context.Background()
	j, err := h.jobs.Create(ctx, job.NewJob{Name: name, Category: category, Bytes: 100 << 20, NZB: []byte(testNZB)})
	if err != nil {
		h.t.Fatal(err)
	}
	paths := map[job.State][]job.State{
		job.Submitted:       {},
		job.FetchingNZB:     {job.FetchingNZB},
		job.Queued:          {job.Queued},
		job.Downloading:     {job.Queued, job.Downloading},
		job.Paused:          {job.Queued, job.Paused},
		job.WaitingForSpace: {job.Queued, job.Downloading, job.WaitingForSpace},
		job.Verifying:       {job.Queued, job.Downloading, job.Verifying},
		job.Repairing:       {job.Queued, job.Downloading, job.Verifying, job.Repairing},
		job.Extracting:      {job.Queued, job.Downloading, job.Verifying, job.Extracting},
		job.Finalizing:      {job.Queued, job.Downloading, job.Verifying, job.Extracting, job.Finalizing},
		job.Completed:       {job.Queued, job.Downloading, job.Verifying, job.Extracting, job.Finalizing, job.Completed},
		job.Failed:          {job.Queued, job.Downloading, job.Failed},
		job.Cancelled:       {job.Queued, job.Cancelled},
	}
	path, ok := paths[state]
	if !ok {
		h.t.Fatalf("no path to %s", state)
	}
	for _, s := range path {
		why := ""
		if job.RequiresExplanation(s) {
			why = "not enough articles"
		}
		if err := h.jobs.Transition(ctx, j.ID, s, why); err != nil {
			h.t.Fatal(err)
		}
	}
	return j
}

func (h *harness) setOutput(id, path string) {
	h.t.Helper()
	err := h.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE jobs SET output_path = ? WHERE id = ?`, path, id)
		return err
	})
	if err != nil {
		h.t.Fatal(err)
	}
}

func mustMkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "file.mkv"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }
