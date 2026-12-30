package httpdl

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/store"
)

// payload is n bytes that differ from place to place, so a chunk written at the wrong offset shows.
func payload(n int, seed int64) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b) //nolint:gosec // test data
	return b
}

func sha256hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// fileServer serves one file the way a download server does, and counts what it is asked.
type fileServer struct {
	*httptest.Server
	mu       sync.Mutex
	data     []byte
	ranges   bool
	etag     string
	headers  map[string]string // extra response headers of the file
	sidecar  map[string]string // path -> body, for checksum files
	reqs     []reqInfo
	cur      int
	maxCur   int
	delay    time.Duration
	status   int // when set, every request of the file answers it
	failNext int // the next this many requests of the file answer 503, then it serves normally
}

type reqInfo struct {
	path, query, rng, ifRange, auth, cookie, custom string
}

func newFileServer(t *testing.T, data []byte, ranges bool) *fileServer {
	t.Helper()
	fs := &fileServer{data: data, ranges: ranges, etag: `"v1"`, headers: map[string]string{}, sidecar: map[string]string{}}
	fs.Server = httptest.NewServer(http.HandlerFunc(fs.serve))
	t.Cleanup(fs.Close)
	return fs
}

func (fs *fileServer) serve(w http.ResponseWriter, r *http.Request) {
	fs.mu.Lock()
	fs.reqs = append(fs.reqs, reqInfo{path: r.URL.Path, query: r.URL.RawQuery, rng: r.Header.Get("Range"), ifRange: r.Header.Get("If-Range"),
		auth: r.Header.Get("Authorization"), cookie: r.Header.Get("Cookie"), custom: r.Header.Get("X-Api-Key")})
	if body, ok := fs.sidecar[r.URL.Path]; ok {
		fs.mu.Unlock()
		_, _ = w.Write([]byte(body))
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/file") {
		fs.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	fs.cur++
	fs.maxCur = max(fs.maxCur, fs.cur)
	data, etag, delay, status, ranges := fs.data, fs.etag, fs.delay, fs.status, fs.ranges
	if fs.failNext > 0 {
		fs.failNext--
		status = http.StatusServiceUnavailable
	}
	hdrs := map[string]string{}
	for k, v := range fs.headers {
		hdrs[k] = v
	}
	fs.mu.Unlock()
	defer func() { fs.mu.Lock(); fs.cur--; fs.mu.Unlock() }()
	if delay > 0 {
		time.Sleep(delay)
	}
	if status != 0 {
		http.Error(w, "no", status)
		return
	}
	for k, v := range hdrs {
		w.Header().Set(k, v)
	}
	w.Header().Set("ETag", etag)
	if ranges {
		w.Header().Set("Accept-Ranges", "bytes")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
		return
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func (fs *fileServer) requests() []reqInfo {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return append([]reqInfo(nil), fs.reqs...)
}

// fileRequests are the requests for the file itself, not the checksum files.
func (fs *fileServer) fileRequests() []reqInfo {
	var out []reqInfo
	for _, r := range fs.requests() {
		if strings.HasPrefix(r.path, "/file") && !strings.Contains(r.path, ".sha") {
			out = append(out, r)
		}
	}
	return out
}

func (fs *fileServer) peak() int { fs.mu.Lock(); defer fs.mu.Unlock(); return fs.maxCur }

func (fs *fileServer) set(f func()) { fs.mu.Lock(); f(); fs.mu.Unlock() }

// env is a store with one http job, and a downloader on it.
type env struct {
	t    *testing.T
	st   *store.Store
	jobs *job.Repo
	dir  string
	srv  *fileServer
	opt  Options
}

func newEnv(t *testing.T, srv *fileServer) *env {
	t.Helper()
	tmp := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(tmp, "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{t: t, st: st, jobs: job.NewRepo(st), dir: filepath.Join(tmp, "incomplete"), srv: srv}
	e.opt = Options{
		Store: st, Jobs: e.jobs, ChunkSize: 128 << 10, Backoff: time.Millisecond, StallTimeout: 5 * time.Second,
		Client: ClientOptions{Guard: outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}},
	}
	return e
}

// newJob records an http job for url.
func (e *env) newJob(url, checksum string) (job.Job, job.HTTPSource) {
	e.t.Helper()
	src := job.HTTPSource{URL: url, Checksum: checksum}
	js, err := e.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: "dl", Kind: job.KindHTTP, HTTP: &src}})
	if err != nil {
		e.t.Fatal(err)
	}
	return js[0], src
}

func (e *env) request(j job.Job, src job.HTTPSource) Request {
	return Request{JobID: j.ID, Name: j.Name, Source: src, Dir: filepath.Join(e.dir, j.ID), ProgressInterval: 10 * time.Millisecond, CheckpointInterval: 20 * time.Millisecond}
}

func (e *env) run(d *Downloader, j job.Job, src job.HTTPSource) (Result, error) {
	return d.Run(context.Background(), e.request(j, src))
}
