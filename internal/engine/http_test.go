package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/httpdl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/outbound"
)

func httpData(n int, seed int64) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b) //nolint:gosec // test data
	return b
}

// httpServer serves data with byte ranges at /f.bin.
func httpServer(t *testing.T, data *atomic.Pointer[[]byte], hits *atomic.Int64) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/f.bin" {
			http.NotFound(w, r)
			return
		}
		if hits != nil {
			hits.Add(1)
		}
		w.Header().Set("ETag", `"e1"`)
		http.ServeContent(w, r, "f.bin", time.Time{}, bytes.NewReader(*data.Load()))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (v *env) httpDownloader() *httpdl.Downloader {
	return httpdl.New(httpdl.Options{
		Store: v.st, Jobs: v.repo, ChunkSize: 64 << 10, Backoff: time.Millisecond,
		Client:  httpdl.ClientOptions{Guard: outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}},
		PerHost: func() int { return 4 },
	})
}

func (v *env) submitHTTP(name, url, checksum string) job.Job {
	v.t.Helper()
	js, err := v.repo.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Kind: job.KindHTTP, HTTP: &job.HTTPSource{URL: url, Checksum: checksum}}})
	if err != nil {
		v.t.Fatal(err)
	}
	return js[0]
}

// TestHTTPJobRunsThroughTheEngine fails if an http job does not go through the queue, download into
// its job folder, publish with the rest of the engine's rules and complete, or leaves its chunk
// progress behind after publishing.
func TestHTTPJobRunsThroughTheEngine(t *testing.T) {
	v := newEnv(t)
	data := httpData(500_000, 1)
	var p atomic.Pointer[[]byte]
	p.Store(&data)
	srv := httpServer(t, &p, nil)
	j := v.submitHTTP("A Web File", srv.URL+"/f.bin", "")
	v.start(v.engine(func(o *Options) { o.HTTP = v.httpDownloader() }))
	done := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	got, err := os.ReadFile(filepath.Join(v.comp, "A Web File", "f.bin")) //nolint:gosec // test path
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("published file: %v, equal %v", err, bytes.Equal(got, data))
	}
	if done.Bytes != int64(len(data)) {
		t.Errorf("the job records %d bytes, want %d", done.Bytes, len(data))
	}
	var n int
	if err := v.st.Read().QueryRow(`SELECT length(done) + size FROM job_http WHERE job_id = ?`, j.ID).Scan(&n); err != nil || n != 0 {
		t.Errorf("the progress of a published job is still recorded (%d, %v)", n, err)
	}
}

// TestHTTPChecksumPublishesNothing fails if a job whose download does not match its checksum is
// handed to post-processing or published, or does not fail with the checksum reason.
func TestHTTPChecksumPublishesNothing(t *testing.T) {
	v := newEnv(t)
	data := httpData(300_000, 2)
	var p atomic.Pointer[[]byte]
	p.Store(&data)
	srv := httpServer(t, &p, nil)
	wrong := sha256.Sum256([]byte("not it"))
	j := v.submitHTTP("Bad Sum", srv.URL+"/f.bin", "sha256:"+hex.EncodeToString(wrong[:]))
	var handed atomic.Int64
	v.start(v.engine(func(o *Options) {
		o.HTTP = v.httpDownloader()
		o.OnDownloaded = func(context.Context, string) { handed.Add(1) }
	}))
	done := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if done.State != job.Failed || done.Reason.Code != job.ReasonChecksumMismatch {
		t.Fatalf("state %s reason %q (%s), want failed with the checksum reason", done.State, done.Reason.Code, done.Explanation)
	}
	if handed.Load() != 0 {
		t.Error("a download that failed its checksum was handed to post-processing")
	}
	if entries, _ := os.ReadDir(v.comp); len(entries) != 0 {
		t.Errorf("something was published: %v", entries)
	}
}

// TestHTTPLimits fails if the bandwidth limit of the direct group (bandwidth_limit.direct) does not hold
// the downloads of the engine back, or the global limit stops applying to them.
func TestHTTPLimits(t *testing.T) {
	data := httpData(400_000, 3)
	var p atomic.Pointer[[]byte]
	p.Store(&data)
	run := func(t *testing.T, mod func(*Engine, *Options)) time.Duration {
		v := newEnv(t)
		srv := httpServer(t, &p, nil)
		j := v.submitHTTP("Limited", srv.URL+"/f.bin", "")
		eng := v.engine(func(o *Options) { o.HTTP = v.httpDownloader(); mod(nil, o) })
		mod(eng, nil)
		v.start(eng)
		start := time.Now()
		if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		return time.Since(start)
	}
	free := run(t, func(*Engine, *Options) {})
	// 400 KB at 150 KB/s takes close to two seconds more than without a limit.
	byProtocol := run(t, func(_ *Engine, o *Options) {
		if o != nil {
			o.Limits = func() SpeedLimits { return SpeedLimits{Direct: 150_000} }
		}
	})
	if byProtocol < free+time.Second || byProtocol < 1500*time.Millisecond {
		t.Errorf("with a direct limit of 150 KB/s the download took %v (%v without): the limit did not apply", byProtocol, free)
	}
	byGlobal := run(t, func(e *Engine, _ *Options) {
		if e != nil {
			e.SetBandwidthLimit(150_000)
		}
	})
	if byGlobal < free+time.Second || byGlobal < 1500*time.Millisecond {
		t.Errorf("with the global limit of 150 KB/s the download took %v (%v without): the limit did not apply to web files", byGlobal, free)
	}
}

// TestHTTPJobResumesAfterShutdown fails if a job stopped while it downloads is not queued again, or
// downloads the chunks that were checkpointed again after the restart.
func TestHTTPJobResumesAfterShutdown(t *testing.T) {
	v := newEnv(t)
	data := httpData(2_000_000, 4)
	var p atomic.Pointer[[]byte]
	p.Store(&data)
	var hits atomic.Int64
	srv := httpServer(t, &p, &hits)
	j := v.submitHTTP("Resumed", srv.URL+"/f.bin", "")
	slow := func(o *Options) {
		o.HTTP = v.httpDownloader()
		o.Limits = func() SpeedLimits { return SpeedLimits{Direct: 600_000} }
	}
	stop := v.start(v.engine(slow))
	deadline := time.Now().Add(wait)
	for {
		var done []byte
		_ = v.st.Read().QueryRow(`SELECT done FROM job_http WHERE job_id = ?`, j.ID).Scan(&done)
		if bytes.ContainsFunc(done, func(r rune) bool { return r != 0 }) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no checkpoint was written")
		}
		time.Sleep(20 * time.Millisecond)
	}
	stop()
	if st := v.state(j.ID).State; st != job.Queued {
		t.Fatalf("after the shutdown the job is %s, want queued", st)
	}
	before := hits.Load()
	v.reopen()
	v.start(v.engine(func(o *Options) { o.HTTP = v.httpDownloader() }))
	done := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	got, _ := os.ReadFile(filepath.Join(v.comp, "Resumed", "f.bin")) //nolint:gosec // test path
	if !bytes.Equal(got, data) {
		t.Fatal("the resumed file differs")
	}
	// 2 MB in 64 KiB chunks is 31 chunks; the restart asks for one byte first, then only for the missing ones.
	if after := hits.Load() - before; after > 31 {
		t.Errorf("the restart made %d requests: the checkpointed chunks were fetched again", after)
	}
}
