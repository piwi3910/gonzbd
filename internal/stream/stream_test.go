package stream

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

type fakeJobs struct {
	mu     sync.Mutex
	state  job.State
	output string
	placed []string
}

func (f *fakeJobs) Get(_ context.Context, id string) (job.Job, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id != "j1" {
		return job.Job{}, job.ErrNotFound
	}
	return job.Job{ID: id, State: f.state}, nil
}

func (f *fakeJobs) OutputPath(context.Context, string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.output, nil
}

func (f *fakeJobs) OutputFiles(context.Context, string) ([]string, error) { return f.placed, nil }

func (f *fakeJobs) finish(out string) {
	f.mu.Lock()
	f.state, f.output = job.Completed, out
	f.mu.Unlock()
}

func TestParseRange(t *testing.T) {
	// Fails if a range is read wrongly: the 416 cases, suffix, open end, clamping, and the
	// headers that ask for the whole file.
	cases := []struct {
		h          string
		size       int64
		s, e       int64
		whole, ok  bool
		why        string
		allowEmpty bool
	}{
		{"", 100, 0, 99, true, true, "no header", false},
		{"bytes=0-9", 100, 0, 9, false, true, "first ten", false},
		{"bytes=90-", 100, 90, 99, false, true, "open end", false},
		{"bytes=90-500", 100, 90, 99, false, true, "clamped", false},
		{"bytes=-10", 100, 90, 99, false, true, "suffix", false},
		{"bytes=-500", 100, 0, 99, false, true, "suffix longer than the file", false},
		{"bytes=100-", 100, 0, 0, false, false, "starts at the end", false},
		{"bytes=5-2", 100, 0, 0, false, false, "reversed", false},
		{"bytes=x-", 100, 0, 0, false, false, "garbage", false},
		{"bytes=-0", 100, 0, 0, false, false, "empty suffix", false},
		{"bytes=0-1,5-6", 100, 0, 99, true, true, "several ranges are served whole", false},
		{"items=0-1", 100, 0, 99, true, true, "another unit is ignored", false},
	}
	for _, c := range cases {
		s, e, whole, ok := parseRange(c.h, c.size)
		if ok != c.ok || whole != c.whole || (ok && (s != c.s || e != c.e)) {
			t.Errorf("%s (%q): got %d-%d whole=%v ok=%v", c.why, c.h, s, e, whole, ok)
		}
	}
}

func newDisk(t *testing.T, files map[string][]byte) (root string) {
	t.Helper()
	root = t.TempDir()
	for n, b := range files {
		p := filepath.Join(root, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func serve(t *testing.T, s *Service) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Serve(w, r, r.URL.Query().Get("job"), r.URL.Query().Get("name"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func fetch(t *testing.T, srv *httptest.Server, name, method string, hdr map[string]string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+"/?job=j1&name="+url.QueryEscape(name), nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp, b
}

// TestStreamServesFinishedFiles: GONZBD-205. A finished job's media file is served with range
// support, headers and the path guards of a job's folder.
// Fails if: a range or HEAD answers wrongly, If-Range ignores a stale validator, a symlink or
// a name that leaves the job's output is served, a non-media file or a file another job
// placed in a shared folder is served.
func TestStreamServesFinishedFiles(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789"), 1000)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.mkv"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := newDisk(t, map[string][]byte{"Show/ep1.mkv": data, "Show/notes.txt": []byte("x"), "Show/ep2.mp4": data})
	if err := os.Symlink(outside, filepath.Join(root, "Show", "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.mkv"), filepath.Join(root, "Show", "leak.mkv")); err != nil {
		t.Fatal(err)
	}
	jobs := &fakeJobs{state: job.Completed, output: filepath.Join(root, "Show")}
	svc := New(Options{Jobs: jobs})
	srv := serve(t, svc)

	resp, body := fetch(t, srv, "ep1.mkv", "GET", nil)
	if resp.StatusCode != 200 || !bytes.Equal(body, data) || resp.Header.Get("Content-Type") != "video/x-matroska" || resp.Header.Get("Accept-Ranges") != "bytes" {
		t.Fatalf("whole file: %d %v (%d bytes)", resp.StatusCode, resp.Header, len(body))
	}
	etag := resp.Header.Get("ETag")
	resp, body = fetch(t, srv, "ep1.mkv", "GET", map[string]string{"Range": "bytes=5-14"})
	if resp.StatusCode != 206 || string(body) != "56789"+"01234" || resp.Header.Get("Content-Range") != "bytes 5-14/10000" || resp.Header.Get("Content-Length") != "10" {
		t.Fatalf("range: %d %v %q", resp.StatusCode, resp.Header, body)
	}
	resp, body = fetch(t, srv, "ep1.mkv", "GET", map[string]string{"Range": "bytes=-3"})
	if resp.StatusCode != 206 || string(body) != "789" {
		t.Fatalf("suffix: %d %q", resp.StatusCode, body)
	}
	resp, body = fetch(t, srv, "ep1.mkv", "GET", map[string]string{"Range": "bytes=5-14", "If-Range": etag})
	if resp.StatusCode != 206 || len(body) != 10 {
		t.Fatalf("If-Range with the current validator: %d", resp.StatusCode)
	}
	resp, body = fetch(t, srv, "ep1.mkv", "GET", map[string]string{"Range": "bytes=5-14", "If-Range": `"stale"`})
	if resp.StatusCode != 200 || len(body) != len(data) {
		t.Fatalf("If-Range with a stale validator: %d, %d bytes", resp.StatusCode, len(body))
	}
	resp, body = fetch(t, srv, "ep1.mkv", "HEAD", nil)
	if resp.StatusCode != 200 || len(body) != 0 || resp.Header.Get("Content-Length") != "10000" {
		t.Fatalf("HEAD: %d %v", resp.StatusCode, resp.Header)
	}
	if resp, _ = fetch(t, srv, "ep1.mkv", "GET", map[string]string{"Range": "bytes=10000-"}); resp.StatusCode != 416 {
		t.Fatalf("range past the end: %d", resp.StatusCode)
	}
	if resp, _ = fetch(t, srv, "ep1.mkv", "POST", nil); resp.StatusCode != 405 {
		t.Fatalf("POST: %d", resp.StatusCode)
	}
	for name, want := range map[string]int{
		"../ep1.mkv": 400, "/etc/hosts.mkv": 400, "link/secret.mkv": 400, "leak.mkv": 400, "notes.txt": 415, "gone.mkv": 404, "a\\b.mkv": 400,
	} {
		if resp, _ = fetch(t, srv, name, "GET", nil); resp.StatusCode != want {
			t.Errorf("%q: %d, want %d", name, resp.StatusCode, want)
		}
	}
	// A folder shared with other jobs: only what this job placed.
	jobs.placed = []string{"ep2.mp4"}
	if resp, _ = fetch(t, srv, "ep1.mkv", "GET", nil); resp.StatusCode != 404 {
		t.Errorf("a file another job placed: %d, want 404", resp.StatusCode)
	}
	if resp, _ = fetch(t, srv, "ep2.mp4", "GET", nil); resp.StatusCode != 200 {
		t.Errorf("a file this job placed: %d", resp.StatusCode)
	}
	// Another job id.
	req, _ := http.NewRequest("GET", srv.URL+"/?job=nope&name=ep1.mkv", nil)
	r2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = r2.Body.Close()
	if r2.StatusCode != 404 {
		t.Errorf("unknown job: %d", r2.StatusCode)
	}
}

// fakeLive serves a file that "downloads": ready grows as the test says.
type fakeLive struct {
	mu     sync.Mutex
	path   string
	size   int64
	ready  int64 // bytes [0, ready) are written
	gone   bool
	wants  []int64
	nWant  int
	closed bool
}

func (f *fakeLive) StreamLookup(_, name string) (LiveFile, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if name != "movie.mkv" || f.gone {
		return nil, false
	}
	return f, true
}
func (f *fakeLive) StreamList(string) ([]LiveInfo, bool) { return nil, false }
func (f *fakeLive) Path() string                         { return f.path }
func (f *fakeLive) Size() int64                          { return f.size }
func (f *fakeLive) Ready(off, n int64) (int64, State) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone && f.ready < f.size {
		return 0, StateGone
	}
	if off >= f.ready {
		return 0, StateWaiting
	}
	return min(n, f.ready-off), StateOK
}
func (f *fakeLive) Want(from, _ int64) {
	f.mu.Lock()
	f.wants = append(f.wants, from)
	f.nWant++
	f.mu.Unlock()
}
func (f *fakeLive) Release() { f.mu.Lock(); f.closed = true; f.mu.Unlock() }

// waitReleased waits, bounded, until Release was called; the caller then asserts on it.
func (f *fakeLive) waitReleased(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		f.mu.Lock()
		c := f.closed
		f.mu.Unlock()
		if c {
			return
		}
		time.Sleep(time.Millisecond)
	}
}
func (f *fakeLive) set(ready int64, gone bool) {
	f.mu.Lock()
	f.ready, f.gone = ready, gone
	f.mu.Unlock()
}

// TestStreamWaitsForBytes: GONZBD-205. A response never carries a byte that is not written: it
// streams what is ready, waits for the rest, asks the download for the bytes it needs, ends
// the wait when the client goes away, gives up after the bound, and follows the file to the
// output folder when the job completes while it streams.
// Fails if: an unwritten byte is sent, the response does not wait, the wait is unbounded, a
// disconnect leaves the boost, or the stream breaks at completion.
func TestStreamWaitsForBytes(t *testing.T) {
	data := make([]byte, 100_000)
	for i := range data {
		data[i] = byte(i * 7)
	}
	dir := t.TempDir()
	live := filepath.Join(dir, "movie.mkv")
	// The file on disk is full size, but the bytes beyond what is "written" are junk.
	junk := bytes.Repeat([]byte{0xEE}, len(data))
	if err := os.WriteFile(live, junk, 0o600); err != nil {
		t.Fatal(err)
	}
	write := func(upTo int) {
		f, err := os.OpenFile(live, os.O_WRONLY, 0) //nolint:gosec // a test file
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		if _, err := f.WriteAt(data[:upTo], 0); err != nil {
			t.Fatal(err)
		}
	}
	fl := &fakeLive{path: live, size: int64(len(data))}
	jobs := &fakeJobs{state: job.Downloading}
	svc := New(Options{Live: fl, Jobs: jobs, Wait: 2 * time.Second, Poll: 5 * time.Millisecond})
	srv := serve(t, svc)

	// The bytes arrive in two steps while the response is open.
	go func() {
		time.Sleep(100 * time.Millisecond)
		write(40_000)
		fl.set(40_000, false)
		time.Sleep(150 * time.Millisecond)
		write(len(data))
		fl.set(int64(len(data)), false)
	}()
	start := time.Now()
	resp, body := fetch(t, srv, "movie.mkv", "GET", map[string]string{"Range": "bytes=0-79999"})
	if resp.StatusCode != 206 || !bytes.Equal(body, data[:80_000]) {
		t.Fatalf("status %d, %d bytes, equal=%v", resp.StatusCode, len(body), bytes.Equal(body, data[:len(body)]))
	}
	if d := time.Since(start); d < 200*time.Millisecond {
		t.Errorf("the response took %v: it did not wait for the bytes", d)
	}
	// The handler releases the boost in a defer that runs after the last byte is written, so
	// the client can have the whole body before Release is called: wait for it, bounded.
	fl.waitReleased(t)
	fl.mu.Lock()
	if len(fl.wants) == 0 || !fl.closed {
		t.Errorf("wants %v, released %v: the download was not told, or the boost was kept", fl.wants, fl.closed)
	}
	fl.mu.Unlock()

	// Nothing arrives: the wait is bounded and ends in a 504 before any byte.
	fl2 := &fakeLive{path: live, size: int64(len(data))}
	svc2 := New(Options{Live: fl2, Jobs: jobs, Wait: 150 * time.Millisecond, Poll: 5 * time.Millisecond})
	srv2 := serve(t, svc2)
	start = time.Now()
	resp, _ = fetch(t, srv2, "movie.mkv", "GET", map[string]string{"Range": "bytes=50000-"})
	if resp.StatusCode != http.StatusGatewayTimeout || time.Since(start) > 2*time.Second {
		t.Errorf("a wait for bytes that never come: %d after %v", resp.StatusCode, time.Since(start))
	}

	// The client goes away while the response waits: the boost is dropped.
	fl3 := &fakeLive{path: live, size: int64(len(data))}
	svc3 := New(Options{Live: fl3, Jobs: jobs, Wait: 10 * time.Second, Poll: 5 * time.Millisecond})
	srv3 := serve(t, svc3)
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", srv3.URL+"/?job=j1&name=movie.mkv", nil)
	req.Header.Set("Range", "bytes=60000-")
	done := make(chan struct{})
	go func() {
		if r, err := http.DefaultClient.Do(req); err == nil {
			_ = r.Body.Close()
		}
		close(done)
	}()
	time.Sleep(100 * time.Millisecond)
	cancel()
	<-done
	deadline := time.Now().Add(2 * time.Second)
	for {
		fl3.mu.Lock()
		c := fl3.closed
		fl3.mu.Unlock()
		if c {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the boost is still there after the client left")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// The job completes while a response streams: the rest comes from the output folder.
	out := filepath.Join(dir, "out")
	if err := os.MkdirAll(out, 0o750); err != nil {
		t.Fatal(err)
	}
	fl4 := &fakeLive{path: live, size: int64(len(data))}
	fl4.set(30_000, false)
	jobs2 := &fakeJobs{state: job.Downloading}
	svc4 := New(Options{Live: fl4, Jobs: jobs2, Wait: 3 * time.Second, Poll: 5 * time.Millisecond})
	srv4 := serve(t, svc4)
	write(30_000)
	go func() {
		time.Sleep(150 * time.Millisecond)
		// Post-processing finishes: the file is renamed into the output folder, now complete.
		write(len(data))
		if err := os.Rename(live, filepath.Join(out, "Movie (2020).mkv")); err != nil {
			t.Error(err)
		}
		fl4.set(30_000, true) // the run ended
		jobs2.finish(out)
	}()
	resp, body = fetch(t, srv4, "movie.mkv", "GET", nil)
	if resp.StatusCode != 200 || !bytes.Equal(body, data) {
		t.Fatalf("across completion: %d, %d bytes, equal=%v", resp.StatusCode, len(body), bytes.Equal(body, data[:min(len(body), len(data))]))
	}
}
