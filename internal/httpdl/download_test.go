package httpdl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/outbound"
)

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // a test file
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestHTTPParallelRanges fails if a server that serves byte ranges is read by one connection, if
// the chunks land at the wrong place in the file, if a request skips the address policy or the
// outbound proxy, or if the bytes are not counted for the protocol.
func TestHTTPParallelRanges(t *testing.T) {
	data := payload(1<<20+12345, 1) // 9 chunks of 128 KiB
	srv := newFileServer(t, data, true)
	srv.set(func() { srv.delay = 20 * time.Millisecond }) // keeps connections open together
	e := newEnv(t, srv)
	e.opt.PerHost = func() int { return 4 }
	d := New(e.opt)
	j, src := e.newJob(srv.URL+"/file.bin", "")
	res, err := e.run(d, j, src)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, res.Path), data) {
		t.Fatal("the downloaded file differs from the served one")
	}
	if res.Name != "file.bin" || res.Size != int64(len(data)) {
		t.Errorf("result = %+v", res)
	}
	if p := srv.peak(); p < 2 {
		t.Errorf("the server saw %d connections at once, want parallel ranges", p)
	}
	if p := d.hostSem(strings.TrimPrefix(srv.URL, "http://")).peak; p < 2 || p > 4 {
		t.Errorf("%d connections were open at once, want 2 to 4 (parallel ranges within the per-host limit)", p)
	}
	for _, r := range srv.fileRequests() {
		if !strings.HasPrefix(r.rng, "bytes=") {
			t.Errorf("a request without a Range header: %+v", r)
		}
	}
	if got := d.Bytes(); got != int64(len(data)) {
		t.Errorf("Bytes() = %d, want %d", got, len(data))
	}
	if size, _ := e.jobs.Get(context.Background(), j.ID); size.Bytes != int64(len(data)) {
		t.Errorf("the job's size is %d, want %d", size.Bytes, len(data))
	}

	t.Run("address policy", func(t *testing.T) {
		o := e.opt
		o.Client.Guard = outbound.Guard{} // private targets are not allowed
		_, err := New(o).Run(context.Background(), e.request(j, job.HTTPSource{URL: srv.URL + "/file.bin"}))
		var fe *FailError
		if !errors.As(err, &fe) || !strings.Contains(err.Error(), "are blocked") {
			t.Fatalf("a download from a loopback address was not refused by the policy: %v", err)
		}
	})

	t.Run("outbound proxy", func(t *testing.T) {
		var viaProxy atomic.Int64
		target, _ := url.Parse(srv.URL)
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			viaProxy.Add(1)
			if !r.URL.IsAbs() {
				http.Error(w, "not a proxy request", http.StatusBadRequest)
				return
			}
			httputil.NewSingleHostReverseProxy(target).ServeHTTP(w, r)
		}))
		defer proxy.Close()
		pu, _ := url.Parse(proxy.URL)
		o := e.opt
		o.Client.Guard = outbound.Guard{
			Proxy:        func(*http.Request) (*url.URL, error) { return pu, nil },
			AllowPrivate: func(context.Context) bool { return true },
		}
		j3, src3 := e.newJob(srv.URL+"/file.bin", "")
		res, err := New(o).Run(context.Background(), e.request(j3, src3))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(readFile(t, res.Path), data) {
			t.Fatal("the file downloaded through the proxy differs")
		}
		if viaProxy.Load() == 0 {
			t.Error("no request went through the outbound proxy")
		}
	})
}

// TestHTTPNoRanges fails if a server that ignores byte ranges is not read as one plain stream, or
// if a stream that breaks halfway is not downloaded again from the start.
func TestHTTPNoRanges(t *testing.T) {
	data := payload(700<<10, 2)
	srv := newFileServer(t, data, false)
	e := newEnv(t, srv)
	e.opt.PerHost = func() int { return 4 }
	d := New(e.opt)
	j, src := e.newJob(srv.URL+"/file.bin", "")
	res, err := e.run(d, j, src)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, res.Path), data) {
		t.Fatal("the downloaded file differs from the served one")
	}
	if n := len(srv.fileRequests()); n != 1 {
		t.Errorf("a server without ranges was asked %d times, want 1 plain request", n)
	}
	if p := d.hostSem(strings.TrimPrefix(srv.URL, "http://")).peak; p != 1 {
		t.Errorf("%d connections at once for a stream, want 1", p)
	}
	if st, err := loadState(context.Background(), e.st, j.ID); err != nil || st.Ranges || st.Size != int64(len(data)) {
		t.Errorf("state = %+v, %v: a stream records its size and no ranges", st, err)
	}

	// A connection that dies halfway through the body: the download starts over and ends correct.
	var served atomic.Int64
	flaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/file.bin" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", "700000")
		if served.Add(1) == 1 {
			_, _ = w.Write(data[:300000])
			if c, _, err := w.(http.Hijacker).Hijack(); err == nil {
				_ = c.Close()
			}
			return
		}
		_, _ = w.Write(data[:700000])
	}))
	defer flaky.Close()
	j2, src2 := e.newJob(flaky.URL+"/file.bin", "")
	res, err = e.run(d, j2, src2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, res.Path), data[:700000]) || served.Load() != 2 {
		t.Errorf("the stream was not downloaded again after it broke (%d requests)", served.Load())
	}
}

// TestHTTPResume fails if a download interrupted by a restart does not continue from its
// checkpoints, fetches a finished chunk again, or continues over a remote file that changed.
func TestHTTPResume(t *testing.T) {
	data := payload(1<<20, 3) // 8 chunks
	srv := newFileServer(t, data, true)
	e := newEnv(t, srv)
	e.opt.PerHost = func() int { return 2 }
	j, src := e.newJob(srv.URL+"/file.bin?run=1", "")

	// First run: stop it after about half the file, as a shutdown does.
	ctx, cancel := context.WithCancel(context.Background())
	var got atomic.Int64
	req := e.request(j, src)
	req.Throttle = func(ctx context.Context, n int64) error {
		if got.Add(n) > 500<<10 {
			cancel()
		}
		return ctx.Err()
	}
	if _, err := New(e.opt).Run(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("the interrupted run ended with %v, want the context's error", err)
	}
	st, err := loadState(context.Background(), e.st, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	finished := 0
	for i := 0; i < len(st.Done)*8 && i < 8; i++ {
		if bitSet(st.Done, i) {
			finished++
		}
	}
	if !st.Ranges || st.ETag != `"v1"` || finished == 0 || finished == 8 {
		t.Fatalf("the checkpoint after the interruption = %+v (%d chunks finished), want some but not all", st, finished)
	}

	// Second run, a new process: only the missing chunks are requested.
	src.URL = srv.URL + "/file.bin?run=2"
	res, err := e.run(New(e.opt), j, src)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, res.Path), data) {
		t.Fatal("the resumed file differs from the served one")
	}
	// The server logs a request when its handler starts, which can be after the client of the first
	// run cancelled it and after the second run began: a chunk that was in flight when the first run
	// stopped still reaches the server, at any point of the second run. The runs name themselves in
	// the query (run=1, run=2) so that what the first run left behind is not counted for
	// the second: only a request tagged with the second run can be a fetch the resume did too much.
	var reqs []reqInfo
	for _, r := range srv.fileRequests() {
		if r.query == "run=2" {
			reqs = append(reqs, r)
		}
	}
	if len(reqs) == 0 || reqs[0].rng != "bytes=0-0" {
		t.Fatalf("the resumed run's first request is not the probe: %+v", reqs)
	}
	seen := map[int]bool{}
	for _, r := range reqs[1:] { // reqs[0] is the probe
		var from, to int
		if _, err := fmt.Sscanf(r.rng, "bytes=%d-%d", &from, &to); err != nil {
			t.Fatalf("range %q: %v", r.rng, err)
		}
		c := from / (128 << 10)
		if bitSet(st.Done, c) {
			t.Errorf("a chunk that was checkpointed as finished was requested again: %s", r.rng)
		}
		if seen[c] {
			t.Errorf("chunk %d was requested twice by the resumed run", c)
		}
		seen[c] = true
		if r.ifRange != `"v1"` {
			t.Errorf("a ranged request without If-Range: %+v", r)
		}
	}
	for c := 0; c < 8; c++ {
		if !bitSet(st.Done, c) && !seen[c] {
			t.Errorf("chunk %d was missing and not requested", c)
		}
	}

	t.Run("remote file changed", func(t *testing.T) {
		old := payload(1<<20, 4)
		srv2 := newFileServer(t, old, true)
		e2 := newEnv(t, srv2)
		e2.opt.PerHost = func() int { return 2 }
		j, src := e2.newJob(srv2.URL+"/file.bin", "")
		ctx, cancel := context.WithCancel(context.Background())
		var n atomic.Int64
		req := e2.request(j, src)
		req.Throttle = func(ctx context.Context, k int64) error {
			if n.Add(k) > 300<<10 {
				cancel()
			}
			return ctx.Err()
		}
		_, _ = New(e2.opt).Run(ctx, req)
		fresh := payload(1<<20, 5)
		srv2.set(func() { srv2.data, srv2.etag, srv2.reqs = fresh, `"v2"`, nil })
		res, err := e2.run(New(e2.opt), j, src)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(readFile(t, res.Path), fresh) {
			t.Fatal("the file mixes chunks of the old and the new remote file")
		}
		first := srv2.fileRequests()
		if len(first) < 8 {
			t.Errorf("only %d requests after a change of the remote file: every chunk must be fetched again", len(first))
		}
	})

	t.Run("server stopped answering ranges", func(t *testing.T) {
		d2 := payload(600<<10, 6)
		s := newFileServer(t, d2, true)
		e3 := newEnv(t, s)
		j, src := e3.newJob(s.URL+"/file.bin", "")
		ctx, cancel := context.WithCancel(context.Background())
		var n atomic.Int64
		req := e3.request(j, src)
		req.Throttle = func(ctx context.Context, k int64) error {
			if n.Add(k) > 200<<10 {
				cancel()
			}
			return ctx.Err()
		}
		_, _ = New(e3.opt).Run(ctx, req)
		s.set(func() { s.ranges = false })
		res, err := e3.run(New(e3.opt), j, src)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(readFile(t, res.Path), d2) {
			t.Fatal("the file downloaded as a stream after the ranges stopped differs")
		}
	})
}

// TestHTTPCheckpointNeedsDurableFile fails if the bitmap of finished chunks is committed when the
// fsync of the file failed: a chunk the database names must be on disk, so a failed fsync records
// nothing and ends the download.
func TestHTTPCheckpointNeedsDurableFile(t *testing.T) {
	data := payload(600<<10, 12)
	srv := newFileServer(t, data, true)
	e := newEnv(t, srv)
	var syncs atomic.Int64
	e.opt.SyncFile = func(*os.File) error { syncs.Add(1); return errors.New("input/output error") }
	j, src := e.newJob(srv.URL+"/file.bin", "")
	if _, err := e.run(New(e.opt), j, src); err == nil {
		t.Fatal("the download went on after the fsync of its file failed")
	}
	if syncs.Load() == 0 {
		t.Fatal("the file was never fsynced")
	}
	st, err := loadState(context.Background(), e.st, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range st.Done {
		if st.Done[i] != 0 {
			t.Fatalf("a chunk was recorded as finished although the file could not be made durable: %x", st.Done)
		}
	}
}
