package engine

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/nzb"
)

// sizeCheck wraps a fetcher and records, per fetch, whether the buffer it was
// handed had room for the declared size and whether the body then fit in it
// without the reader reallocating.
type sizeCheck struct {
	inner    dl.Fetcher
	declared map[string]int64
	fetches  atomic.Int64
	tooSmall atomic.Int64 // buffer handed over smaller than declared + headroom
	grown    atomic.Int64 // body ended up in a different array than the buffer
}

func (f *sizeCheck) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	f.fetches.Add(1)
	if int64(cap(dst)) < f.declared[id]+bufHeadroom {
		f.tooSmall.Add(1)
	}
	out, err := f.inner.Body(ctx, id, dst)
	if err == nil && len(out) > 0 && cap(dst) > 0 && &out[0] != &dst[:1][0] {
		f.grown.Add(1)
	}
	return out, err
}

func declaredBytes(t *testing.T, raw []byte) map[string]int64 {
	t.Helper()
	nz, err := nzb.Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]int64{}
	for _, f := range nz.Files {
		for _, s := range f.Segments {
			m[s.MessageID] = s.Bytes
		}
	}
	return m
}

// waitBuffersReturned fails unless every article buffer taken from the pool
// has been given back.
func waitBuffersReturned(t *testing.T, e *Engine) {
	t.Helper()
	waitFor(t, 5*time.Second, "article buffers returned to the pool", func() bool { return e.bufsOut.Load() == 0 })
}

// forceBuffered makes the engine fetch through Body (a fetcher without
// BodyStream), which is the path that still uses pooled article buffers.
func forceBuffered(v *env) {
	srvs := v.servers.Eligible()
	for i := range srvs {
		srvs[i].Fetcher = bodyOnly{srvs[i].Fetcher}
	}
	v.servers.set(srvs...)
}

// TestArticleBufferPresizedFromDeclaredBytes: GONZBD-118. On the buffered
// fallback (fetchers without BodyStream) the reader gets a buffer sized from
// the segment's NZB size, so a well-formed article never makes it grow.
// Fails if: the buffer is not presized (the reader appends its way up from
// nothing), or the headroom no longer covers the yEnc header and trailer.
func TestArticleBufferPresizedFromDeclaredBytes(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(31)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	sc := &sizeCheck{declared: declaredBytes(t, rel.NZB)}
	for _, s := range v.servers.Eligible() {
		sc.inner = s.Fetcher
	}
	srv := v.servers.Eligible()[0]
	srv.Fetcher = sc
	v.servers.set(srv)
	j := v.submit("presized", rel)
	e := v.engine(nil)
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	if sc.fetches.Load() == 0 {
		t.Fatal("fetcher never called")
	}
	if n := sc.tooSmall.Load(); n != 0 {
		t.Errorf("%d of %d fetches got a buffer smaller than declared size plus headroom", n, sc.fetches.Load())
	}
	if n := sc.grown.Load(); n != 0 {
		t.Errorf("%d of %d bodies outgrew their presized buffer", n, sc.fetches.Load())
	}
	waitBuffersReturned(t, e)
}

var segmentBytes = regexp.MustCompile(`(<segment[^>]*\bbytes=")\d+(")`)

// TestUnderDeclaredSegmentsStillDownload: GONZBD-118. An NZB whose segment
// sizes are far too small (or zero) makes no difference to the streaming path
// and makes the buffers of the buffered fallback start small; the reader grows
// them and the output is still byte-identical.
// Fails if: the grow fallback loses or corrupts bytes, or the grown buffer is
// not returned to the pool.
func TestUnderDeclaredSegmentsStillDownload(t *testing.T) {
	for _, declared := range []string{"1", "0", "5000"} {
		t.Run("declared="+declared, func(t *testing.T) {
			testUnderDeclared(t, declared, false)
		})
		t.Run("buffered declared="+declared, func(t *testing.T) {
			testUnderDeclared(t, declared, true)
		})
	}
}

func testUnderDeclared(t *testing.T, declared string, buffered bool) {
	t.Helper()
	v := newEnv(t)
	rel := smallRelease(32)
	rel.NZB = segmentBytes.ReplaceAll(rel.NZB, []byte("${1}"+declared+"${2}"))
	if !strings.Contains(string(rel.NZB), `bytes="`+declared+`"`) {
		t.Fatal("NZB not rewritten")
	}
	oneServer(v, t, rel, nntptest.Options{}, 4)
	if buffered {
		forceBuffered(v)
	}
	j := v.submit("under", rel)
	e := v.engine(nil)
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
	waitBuffersReturned(t, e)
}

// TestArticleBuffersBalance: GONZBD-118. Every buffer the buffered fallback
// takes for an article is returned, whichever way the article ends: written,
// corrupt, or cut off by a cancel.
// Fails if: an error, CRC-failure or ctx-cancel path forgets the pool Put (the
// accounting stays above zero), or a corrupt article is written as good data.
func TestArticleBuffersBalance(t *testing.T) {
	t.Run("completed", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(33)
		oneServer(v, t, rel, nntptest.Options{}, 4)
		forceBuffered(v)
		j := v.submit("ok", rel)
		e := v.engine(nil)
		v.start(e)
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		waitBuffersReturned(t, e)
	})
	t.Run("corrupt article", func(t *testing.T) {
		v := newEnv(t)
		rel := smallRelease(34)
		nntptest.CorruptArticle(rel, "a.bin", 2)
		oneServer(v, t, rel, nntptest.Options{}, 4)
		forceBuffered(v)
		j := v.submit("bad", rel)
		e := v.engine(nil)
		v.start(e)
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State == job.Completed {
			t.Fatal("job with a corrupt article completed")
		}
		waitBuffersReturned(t, e)
	})
	t.Run("cancel mid-download", func(t *testing.T) {
		v := newEnv(t)
		rel := slowRelease(35, 1, 200)
		oneServer(v, t, rel, nntptest.Options{Latency: 5 * time.Millisecond}, 8)
		forceBuffered(v)
		j := v.submit("cancel", rel)
		e, writes := countingEngine(v, nil)
		v.start(e)
		waitFor(t, wait, "some writes", func() bool { return writes.Load() > 10 })
		if e.bufsOut.Load() == 0 {
			t.Fatal("no article buffer in use while downloading: the accounting is not wired")
		}
		if err := e.Cancel(context.Background(), j.ID, true); err != nil {
			t.Fatal(err)
		}
		waitBuffersReturned(t, e)
	})
}
