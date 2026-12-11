package engine

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

var errRefused = &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}

// outageFetcher fails every request with a connection error while down is set.
type outageFetcher struct {
	inner dl.Fetcher
	down  atomic.Bool
	calls atomic.Int64 // requests made while down
}

func (f *outageFetcher) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	if f.down.Load() {
		f.calls.Add(1)
		return dst, errRefused
	}
	return f.inner.Body(ctx, id, dst)
}

func TestConnectionErrorClassification(t *testing.T) {
	for _, c := range []struct {
		err  error
		want bool
	}{
		{errRefused, true},
		{io.ErrUnexpectedEOF, true},
		{context.DeadlineExceeded, true},
		{nntp.ErrArticleNotFound, false},
		{&nntp.Error{Code: 502}, false},
		{&nntp.Error{Code: 400}, false},
		{context.Canceled, false},
		{errors.New("yenc: bad"), false},
	} {
		if got := nntp.IsConnectionError(c.err); got != c.want {
			t.Errorf("IsConnectionError(%v) = %v, want %v", c.err, got, c.want)
		}
	}
}

func TestHealthCooloffBacksOffAndResets(t *testing.T) {
	now := time.Unix(1000, 0)
	h := newHealth(slog.New(slog.NewTextHandler(io.Discard, nil)), 3, 2*time.Second, 10*time.Second, time.Hour)
	h.now = func() time.Time { return now }
	snap := []dl.Server{{ID: "a"}, {ID: "b"}}

	h.failed("a", "a", nil)
	h.failed("a", "a", nil)
	if h.isDown("a") {
		t.Fatal("down after two failures")
	}
	h.failed("a", "a", nil)
	if !h.isDown("a") || !h.gated("a", snap) {
		t.Fatal("not down/gated after three failures")
	}
	if h.gated("a", snap[:1]) {
		t.Fatal("a sole server must never be gated")
	}
	if h.admit("a") {
		t.Fatal("admitted during the cool-off")
	}
	// Each failed probe doubles the cool-off, up to the cap.
	for _, want := range []time.Duration{4, 8, 10, 10} {
		now = now.Add(h.cool(h.m["a"].level))
		if !h.admit("a") {
			t.Fatal("probe not admitted after the cool-off")
		}
		if h.admit("a") {
			t.Fatal("second probe admitted while one is out")
		}
		h.failed("a", "a", nil)
		if got := h.m["a"].until.Sub(now); got != want*time.Second {
			t.Fatalf("cool-off %v, want %v", got, want*time.Second)
		}
	}
	gen := h.gen.Load()
	h.ok("a", "a")
	if h.isDown("a") || h.gen.Load() == gen || h.bad.Load() != 0 {
		t.Fatal("success did not reset the server")
	}
}

func TestOutageFailsOverPromptly(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(11)
	n := len(rel.Articles)
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 2 * time.Millisecond})
	pf := &outageFetcher{inner: newConnFetcher(t, primary.Addr(), 8)}
	pf.down.Store(true)
	v.servers.set(
		dl.Server{ID: "primary", Slots: 8, Fetcher: pf},
		dl.Server{ID: "fallback", Fallback: true, Slots: 8, Fetcher: newConnFetcher(t, fallback.Addr(), 8)},
	)
	j := v.submit("outage", rel)
	t0 := time.Now()
	v.start(v.engine(func(o *Options) { o.Backoff = 200 * time.Millisecond; o.DownBase = time.Minute }))
	if d := v.waitState(j.ID, 20*time.Second, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	took := time.Since(t0)
	checkOutput(t, filepath.Join(v.comp, "outage"), rel)
	t.Logf("%d articles with the primary down: %v, %d primary attempts (unbounded retry would be %d)", n, took, pf.calls.Load(), n*3)
	// Three failures mark it down, plus at most one in-flight attempt per slot.
	if c := pf.calls.Load(); c > 3+8 {
		t.Errorf("%d attempts against the downed primary, want a small constant", c)
	}
	if took > 2*time.Second {
		t.Errorf("fallback took %v; retries against the down primary were not skipped", took)
	}
	if got := len(fallback.Stats().BodyRequests); got != n {
		t.Errorf("fallback served %d articles, want %d", got, n)
	}
}

// With a second server up, articles it cannot supply wait for the down
// primary instead of failing, and finish once a probe finds it back.
func TestDownServerRecoversViaProbe(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(12)
	ids := sortedIDs(rel)
	missing := map[string]bool{}
	for i := 0; i < len(ids); i += 5 {
		missing[ids[i]] = true
	}
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing})
	pf := &outageFetcher{inner: newConnFetcher(t, primary.Addr(), 4)}
	pf.down.Store(true)
	v.servers.set(
		dl.Server{ID: "primary", Slots: 4, Fetcher: pf},
		dl.Server{ID: "fallback", Fallback: true, Slots: 4, Fetcher: newConnFetcher(t, fallback.Addr(), 4)},
	)
	j := v.submit("probe", rel)
	e := v.engine(func(o *Options) { o.DownBase = 100 * time.Millisecond; o.DownMax = 200 * time.Millisecond })
	v.start(e)

	waitFor(t, 10*time.Second, "primary to be marked down", func() bool {
		for _, h := range e.ServerHealth() {
			if h.ID == "primary" && h.Down {
				return true
			}
		}
		return false
	})
	time.Sleep(600 * time.Millisecond) // several cool-offs
	if st := v.state(j.ID).State; st != job.Downloading {
		t.Fatalf("job is %s while the only source of some articles is down, want downloading", st)
	}
	pf.down.Store(false)
	if d := v.waitState(j.ID, 20*time.Second, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "probe"), rel)
	for _, h := range e.ServerHealth() {
		if h.Down {
			t.Errorf("%s still down after it served", h.ID)
		}
	}
}

// A sole server is never gated: a short outage rides on the ordinary retry
// policy and the cool-off fails nothing.
func TestSoleServerOutageStillRetries(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(13)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	pf := &outageFetcher{inner: newConnFetcher(t, srv.Addr(), 4)}
	pf.down.Store(true)
	v.servers.set(dl.Server{ID: "only", Slots: 4, Fetcher: pf})
	j := v.submit("sole", rel)
	v.start(v.engine(func(o *Options) { o.MaxAttempts = 100; o.Backoff = 20 * time.Millisecond }))
	waitFor(t, 5*time.Second, "retries to start", func() bool { return pf.calls.Load() > 10 })
	pf.down.Store(false)
	if d := v.waitState(j.ID, 20*time.Second, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "sole"), rel)
}

// Past the give-up bound a down server no longer holds articles back: the
// ones only it could supply fail through the ordinary retry policy.
func TestDownServerGivesUpClearly(t *testing.T) {
	now := time.Unix(1000, 0)
	h := newHealth(slog.New(slog.NewTextHandler(io.Discard, nil)), 3, 2*time.Second, 10*time.Second, 10*time.Minute)
	h.now = func() time.Time { return now }
	snap := []dl.Server{{ID: "a"}, {ID: "b"}}
	for range 3 {
		h.failed("a", "Primary", nil)
	}
	now = now.Add(9 * time.Minute)
	if !h.gated("a", snap) {
		t.Fatal("not gated before the give-up bound")
	}
	now = now.Add(2 * time.Minute)
	if h.gated("a", snap) {
		t.Fatal("still gated past the give-up bound")
	}
	if got := h.outage(); got != "server Primary unreachable for 11m0s" {
		t.Fatalf("outage = %q", got)
	}

	// End to end: the fallback lacks some articles, the primary never returns.
	v := newEnv(t)
	rel := smallRelease(14)
	ids := sortedIDs(rel)
	missing := map[string]bool{}
	for i := 0; i < len(ids); i += 5 {
		missing[ids[i]] = true
	}
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing})
	pf := &outageFetcher{inner: newConnFetcher(t, primary.Addr(), 4)}
	pf.down.Store(true)
	v.servers.set(
		dl.Server{ID: "primary", Name: "Primary", Slots: 4, Fetcher: pf},
		dl.Server{ID: "fallback", Fallback: true, Slots: 4, Fetcher: newConnFetcher(t, fallback.Addr(), 4)},
	)
	j := v.submit("giveup", rel)
	e := v.engine(func(o *Options) {
		o.DownBase = 50 * time.Millisecond
		o.DownMax = 100 * time.Millisecond
		o.DownGiveUp = 300 * time.Millisecond
	})
	v.start(e)
	d := v.waitState(j.ID, 20*time.Second, job.Completed, job.Failed)
	if d.State != job.Failed {
		t.Fatalf("state %s, want failed", d.State)
	}
	if !strings.Contains(d.Explanation, "server Primary unreachable") || !strings.Contains(d.Explanation, "articles") {
		t.Errorf("explanation does not name the outage: %q", d.Explanation)
	}
}

// The reason a server is down is shown to operators: credentials in the
// connection error must not reach the snapshot.
func TestHealthSnapshotRedactsLastError(t *testing.T) {
	h := newHealth(slog.New(slog.DiscardHandler), 2, time.Second, time.Minute, 0)
	now := time.Unix(1000, 0)
	h.now = func() time.Time { return now }
	err := errors.New("dial nntps://alice:s3cretpw@news.example.com:563: connection refused password=hunter2")
	h.failed("a", "A", err)
	h.failed("a", "A", err)
	snap := h.snapshot()
	if len(snap) != 1 || !snap[0].Down || snap[0].Failures != 2 {
		t.Fatalf("snapshot %+v", snap)
	}
	got := snap[0]
	for _, secret := range []string{"alice", "s3cretpw", "hunter2"} {
		if strings.Contains(got.LastError, secret) {
			t.Errorf("LastError leaks %q: %s", secret, got.LastError)
		}
	}
	if !strings.Contains(got.LastError, "connection refused") {
		t.Errorf("LastError lost the reason: %s", got.LastError)
	}
	if !got.Since.Equal(now) || !got.NextRetry.Equal(now.Add(time.Second)) {
		t.Errorf("since %v next %v", got.Since, got.NextRetry)
	}
}
