package engine

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntptest"
)

const wait = 30 * time.Second

func smallRelease(seed int64) nntptest.Release {
	return nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{
		Name: "rel", ArticleSize: 100_000,
		Files: []nntptest.FileSpec{{Name: "a.bin", Size: 700_000}, {Name: "b.bin", Size: 300_000}, {Name: "c.bin", Size: 1_050_000}},
	})
}

func oneServer(v *env, t *testing.T, rel nntptest.Release, o nntptest.Options, slots int) *nntptest.Server {
	o.Articles = rel.Articles
	srv := nntptest.NewServer(t, o)
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: slots, Fetcher: newConnFetcher(t, srv.Addr(), slots)})
	return srv
}

// TestE2EHealthyDownload: GONZBD-19. A multi-file release downloads, is
// published byte-identical and the job completes.
// Fails if: decoded parts are written at the wrong offset, publishing is skipped, or Completed is set before the rename.
func TestE2EHealthyDownload(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(1)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("My Release", rel)
	v.start(v.engine(nil))

	done := v.waitState(j.ID, wait, job.Completed, job.Failed)
	if done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	out := filepath.Join(v.comp, "My Release")
	checkOutput(t, out, rel)
	if got := outputPath(t, v, j.ID); got != out {
		t.Fatalf("output_path %q, want %q", got, out)
	}
	if _, err := os.Stat(filepath.Join(v.inc, j.ID)); !os.IsNotExist(err) {
		t.Fatalf("incomplete dir still present: %v", err)
	}
	if _, total := checkpointDone(t, v, j.ID); total != 0 {
		t.Fatalf("checkpoints left after publish: %d", total)
	}
}

// TestPublishAddsSuffixWhenOutputExists: an existing output is never overwritten.
// Fails if: publish renames onto an existing directory name.
func TestPublishAddsSuffixWhenOutputExists(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(2)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	if err := os.MkdirAll(filepath.Join(v.comp, "Same Name"), 0o750); err != nil {
		t.Fatal(err)
	}
	j := v.submit("Same Name", rel)
	v.start(v.engine(nil))
	v.waitState(j.ID, wait, job.Completed)
	checkOutput(t, filepath.Join(v.comp, "Same Name (2)"), rel)
}

// TestWriteThroughputMetric: the writer counts the bytes it puts into files.
// Fails if: the counter stays zero, or counts something other than the bytes
// of the finished files.
func TestWriteThroughputMetric(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(61)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("wt", rel)
	eng := v.engine(nil)
	v.start(eng)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	const total = 700_000 + 300_000 + 1_050_000
	if got := eng.Stats().WrittenBytes; got != total {
		t.Fatalf("WrittenBytes = %d, want %d", got, total)
	}
}

// TestFallbackNoDuplicateFetch: GONZBD-18. Articles the primary lacks come
// from the fallback, and no article is ever in flight on two servers.
// Fails if: a missing article is also sent to the fallback while still in flight on the primary, or fallbacks get articles the primary has.
func TestFallbackNoDuplicateFetch(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(3)
	ids := sortedIDs(rel)
	missing := map[string]bool{}
	for i := 0; i < len(ids); i += 4 {
		missing[ids[i]] = true
	}
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing, Latency: 2 * time.Millisecond})
	fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 2 * time.Millisecond})
	tr := &tracker{}
	v.servers.set(
		dl.Server{ID: "primary", Slots: 4, Fetcher: trackedFetcher{newConnFetcher(t, primary.Addr(), 4), tr}},
		dl.Server{ID: "fallback", Fallback: true, Slots: 4, Fetcher: trackedFetcher{newConnFetcher(t, fallback.Addr(), 4), tr}},
	)
	j := v.submit("fb", rel)
	v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "fb"), rel)

	tr.mu.Lock()
	defer tr.mu.Unlock()
	if len(tr.violations) > 0 {
		t.Fatalf("articles in flight on two servers at once: %v", tr.violations)
	}
	pr, fr := primary.Stats().BodyRequests, fallback.Stats().BodyRequests
	for _, id := range ids {
		if pr[id] != 1 {
			t.Fatalf("primary asked for %s %d times, want 1", id, pr[id])
		}
		want := 0
		if missing[id] {
			want = 1
		}
		if fr[id] != want {
			t.Fatalf("fallback asked for %s %d times, want %d", id, fr[id], want)
		}
	}
}

// TestRecoveredArticlesCounted: articles the primary reports missing and the
// fallback then delivers are reported to the usage sink as recovered by the
// fallback, and nothing else is.
// Fails if: the recovered count is not exactly the missing articles, or it is credited to the wrong server.
func TestRecoveredArticlesCounted(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(3)
	ids := sortedIDs(rel)
	missing := map[string]bool{}
	for i := 0; i < len(ids); i += 4 {
		missing[ids[i]] = true
	}
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing})
	fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	v.servers.set(
		dl.Server{ID: "primary", Slots: 4, Fetcher: newConnFetcher(t, primary.Addr(), 4)},
		dl.Server{ID: "fallback", Fallback: true, Slots: 4, Fetcher: newConnFetcher(t, fallback.Addr(), 4)},
	)
	u := &usage{}
	j := v.submit("rec", rel)
	v.start(v.engine(func(o *Options) { o.Usage = u }))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	if got := u.recovered("fallback"); got != len(missing) || u.recovered("primary") != 0 {
		t.Fatalf("recovered: fallback %d (want %d), primary %d (want 0)", got, len(missing), u.recovered("primary"))
	}
}

// TestMissingEverywhereFailsJob: an article is missing only after every
// eligible server said so; the job then fails with counts and still writes
// the file with zeros in the gap.
// Fails if: dead articles are skipped without the failure explanation, or gaps are not zero-filled.
func TestMissingEverywhereFailsJob(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(4)
	ids := sortedIDs(rel)
	gone := map[string]bool{ids[0]: true, ids[5]: true}
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: gone})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: gone})
	v.servers.set(
		dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)},
		dl.Server{ID: "b", Slots: 2, Priority: 1, Fetcher: newConnFetcher(t, b.Addr(), 2)},
	)
	j := v.submit("gone", rel)
	v.start(v.engine(nil))
	d := v.waitState(j.ID, wait, job.Completed, job.Failed)
	want := fmt.Sprintf("2 of %d articles missing on all servers", len(ids))
	if d.State != job.Failed || d.Explanation != want {
		t.Fatalf("state %s %q, want failed %q", d.State, d.Explanation, want)
	}
	if d.Reason.Code != job.ReasonArticlesMissing || fmt.Sprint(d.Reason.Params["missing"]) != "2" || fmt.Sprint(d.Reason.Params["total"]) != fmt.Sprint(len(ids)) {
		t.Fatalf("reason = %+v, want %s with missing 2 of %d", d.Reason, job.ReasonArticlesMissing, len(ids))
	}
	for _, f := range rel.Files {
		st, err := os.Stat(filepath.Join(v.inc, j.ID, f.Name))
		if err != nil || st.Size() != int64(len(f.Data)) {
			t.Fatalf("%s: %v size %v, want %d", f.Name, err, st, len(f.Data))
		}
	}
}

// TestOnMissingCountsPerServer: when a download ends the engine reports how
// many articles each server said were missing, so the history can show which
// provider lacked what.
// Fails if: the counts are credited to the wrong server, or a server that
// missed nothing is listed.
func TestOnMissingCountsPerServer(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(4)
	ids := sortedIDs(rel)
	gone := map[string]bool{ids[0]: true, ids[5]: true}
	// Server a also lacks one article that b has.
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: map[string]bool{ids[0]: true, ids[5]: true, ids[3]: true}})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: gone})
	v.servers.set(
		dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)},
		dl.Server{ID: "b", Slots: 2, Priority: 1, Fetcher: newConnFetcher(t, b.Addr(), 2)},
	)
	type report struct {
		total int
		by    map[string]int
	}
	got := make(chan report, 1)
	j := v.submit("missing", rel)
	v.start(v.engine(func(o *Options) {
		o.OnMissing = func(_ context.Context, id string, total int, by map[string]int) {
			if id == j.ID {
				got <- report{total, by}
			}
		}
	}))
	v.waitState(j.ID, wait, job.Completed, job.Failed)
	select {
	case r := <-got:
		if r.total != len(ids) || r.by["a"] != 3 || r.by["b"] != 2 || len(r.by) != 2 {
			t.Fatalf("report %+v, want total %d, a:3 b:2", r, len(ids))
		}
	case <-time.After(wait):
		t.Fatal("OnMissing was not called")
	}
}

// flaky fails the first n calls for the listed ids with a transient error.
type flaky struct {
	inner dl.Fetcher
	ids   map[string]bool
	n     int
	mu    chan struct{}
	calls map[string][]time.Time
}

func (f *flaky) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	if f.ids[id] {
		f.mu <- struct{}{}
		f.calls[id] = append(f.calls[id], time.Now())
		k := len(f.calls[id])
		<-f.mu
		if k <= f.n {
			return dst, fmt.Errorf("read: %w", io.ErrUnexpectedEOF)
		}
	}
	return f.inner.Body(ctx, id, dst)
}

// TestTransientErrorsRetryBounded: GONZBD-18. Transient errors are retried
// with backoff up to MaxAttempts on the same server and never count as missing.
// Fails if: retries are unbounded, skip the backoff, or a transient error is recorded as Missing.
func TestTransientErrorsRetryBounded(t *testing.T) {
	const maxAttempts = 3
	backoff := 20 * time.Millisecond
	flakyEnv := func(t *testing.T, failures int) (*env, *flaky, *usage, job.Job, nntptest.Release) {
		v := newEnv(t)
		rel := smallRelease(5)
		srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		ids := sortedIDs(rel)
		f := &flaky{
			inner: newConnFetcher(t, srv.Addr(), 3), ids: map[string]bool{ids[1]: true, ids[7]: true},
			n: failures, mu: make(chan struct{}, 1), calls: map[string][]time.Time{},
		}
		v.servers.set(dl.Server{ID: "s", Slots: 3, Fetcher: f})
		u := &usage{}
		j := v.submit("flaky", rel)
		v.start(v.engine(func(o *Options) { o.MaxAttempts = maxAttempts; o.Backoff = backoff; o.Usage = u }))
		return v, f, u, j, rel
	}

	t.Run("recovers within MaxAttempts", func(t *testing.T) {
		v, f, u, j, rel := flakyEnv(t, maxAttempts-1)
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		checkOutput(t, filepath.Join(v.comp, "flaky"), rel)
		for id, calls := range f.calls {
			if len(calls) != maxAttempts {
				t.Fatalf("%s fetched %d times, want %d", id, len(calls), maxAttempts)
			}
			if gap := calls[1].Sub(calls[0]); gap < backoff {
				t.Fatalf("%s: retry after %v, want at least the %v backoff", id, gap, backoff)
			}
			if gap := calls[2].Sub(calls[1]); gap < 2*backoff {
				t.Fatalf("%s: second retry after %v, want exponential (>= %v)", id, gap, 2*backoff)
			}
		}
		if m := u.count(dl.Missing); m != 0 {
			t.Fatalf("%d transient errors recorded as missing", m)
		}
	})

	t.Run("gives up after MaxAttempts without counting missing", func(t *testing.T) {
		v, f, u, j, _ := flakyEnv(t, 1000)
		d := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if d.State != job.Failed || !strings.Contains(d.Explanation, "2 of ") || !strings.Contains(d.Explanation, "could not be fetched") || strings.Contains(d.Explanation, "missing on all") {
			t.Fatalf("state %s %q", d.State, d.Explanation)
		}
		for id, calls := range f.calls {
			if len(calls) != maxAttempts {
				t.Fatalf("%s fetched %d times, want exactly %d", id, len(calls), maxAttempts)
			}
		}
		if m := u.count(dl.Missing); m != 0 {
			t.Fatalf("%d transient errors recorded as missing", m)
		}
	})

	t.Run("server drops connections", func(t *testing.T) {
		// Every article is cut off mid-body on its first two tries and served on
		// the third, so the retry budget (8) covers it whatever the timing.
		// A per-connection byte budget (DropAfterBytes) made this flaky: each
		// connection then served one article and died on the next, so which
		// tries failed depended on how the workers interleaved over the slots,
		// and one article could land on a dying connection eight times running.
		const drops = 2
		v := newEnv(t)
		rel := smallRelease(6)
		srv := oneServer(v, t, rel, nntptest.Options{DropBody: func(_ string, n int) bool { return n < drops }}, 3)
		j := v.submit("drops", rel)
		v.start(v.engine(func(o *Options) { o.MaxAttempts = 8 }))
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		checkOutput(t, filepath.Join(v.comp, "drops"), rel)
		for id, n := range srv.Stats().BodyRequests {
			if n != drops+1 {
				t.Fatalf("%s asked %d times, want %d (%d dropped, then served)", id, n, drops+1, drops)
			}
		}
	})
}

// TestJobWaitsWithoutEligibleServer: GONZBD-18. With no eligible server the
// job keeps downloading (is not failed) and finishes once one appears.
// Fails if: an empty server list fails the job or finishes it with every article dead.
func TestJobWaitsWithoutEligibleServer(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(7)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	j := v.submit("wait", rel)
	v.start(v.engine(nil))
	v.waitState(j.ID, wait, job.Downloading)
	time.Sleep(700 * time.Millisecond)
	if d := v.state(j.ID); d.State != job.Downloading {
		t.Fatalf("state %s (%q) without servers, want downloading", d.State, d.Explanation)
	}
	v.servers.set(dl.Server{ID: "late", Slots: 4, Fetcher: newConnFetcher(t, srv.Addr(), 4)})
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "wait"), rel)
}

// TestServerRemovedStopsGettingWork: a server that stops being eligible gets
// no further assignments while the rest of the job continues elsewhere.
// Fails if: workers keep using a server after Eligible() dropped it.
func TestServerRemovedStopsGettingWork(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(8)
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 5 * time.Millisecond})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	sa := dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)}
	sb := dl.Server{ID: "b", Slots: 2, Priority: 1, Fetcher: newConnFetcher(t, b.Addr(), 2)}
	v.servers.set(sa, sb)
	j := v.submit("drop-a", rel)
	v.start(v.engine(nil))
	waitFor(t, wait, "first article from a", func() bool { return totalBodyRequests(a) > 0 })
	v.servers.set(sb)
	time.Sleep(50 * time.Millisecond) // let requests already sent finish
	before := totalBodyRequests(a)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	if after := totalBodyRequests(a); after > before+2 {
		t.Fatalf("removed server received %d more requests", after-before)
	}
	checkOutput(t, filepath.Join(v.comp, "drop-a"), rel)
}

// TestBackpressureSlowStorage: GONZBD-19. Slow writes hold fetching back so
// buffered decoded bytes never exceed MemoryBudget.
// Fails if: the memory semaphore is removed or acquired after the fetch instead of before.
func TestBackpressureSlowStorage(t *testing.T) {
	rel := nntptest.GenerateRelease(9, nntptest.ReleaseSpec{
		Name: "bp", ArticleSize: 64_000, Files: []nntptest.FileSpec{{Name: "big.bin", Size: 64_000 * 64}},
	})
	const budget = 256_000
	run := func(delay time.Duration) (elapsed time.Duration, e *Engine, srv *nntptest.Server, written *atomic.Int64, maxLead int) {
		v := newEnv(t)
		srv = oneServer(v, t, rel, nntptest.Options{}, 8)
		written = &atomic.Int64{}
		var calls atomic.Int64
		e = v.engine(func(o *Options) { o.MemoryBudget = budget })
		e.wrapWriter = func(w io.WriterAt) io.WriterAt {
			return countingWriter{w: w, delay: delay, bytes: &atomic.Int64{}, n: &calls}
		}
		j := v.submit("bp", rel)
		start := time.Now()
		v.start(e)
		stop := make(chan struct{})
		leadCh := make(chan int, 1)
		go func() {
			m := 0
			for {
				select {
				case <-stop:
					leadCh <- m
					return
				case <-time.After(2 * time.Millisecond):
					m = max(m, totalBodyRequests(srv)-int(calls.Load()))
				}
			}
		}()
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		close(stop)
		return time.Since(start), e, srv, written, <-leadCh
	}

	fast, _, _, _, _ := run(0)
	slow, e, _, _, lead := run(15 * time.Millisecond)
	if peak := e.peakBuffered.Load(); peak > budget || peak == 0 {
		t.Fatalf("peak buffered %d bytes, want 0 < peak <= %d", peak, budget)
	}
	// Each article's NZB size is slightly above 64_000, so at most 3 fit the budget.
	if lead > 5 {
		t.Fatalf("fetches ran %d articles ahead of storage, budget allows about 3", lead)
	}
	if slow < 300*time.Millisecond || slow < 2*fast {
		t.Fatalf("slow storage took %v vs %v unthrottled: download rate did not drop", slow, fast)
	}
}

// TestProgressAggregated: GONZBD-19. Thousands of articles produce a bounded
// number of progress events.
// Fails if: progress is published per article instead of on the interval.
func TestProgressAggregated(t *testing.T) {
	v := newEnv(t)
	rel := nntptest.GenerateRelease(10, nntptest.ReleaseSpec{
		Name: "many", ArticleSize: 200, Files: []nntptest.FileSpec{{Name: "m.bin", Size: 200 * 3000}},
	})
	oneServer(v, t, rel, nntptest.Options{}, 8)
	ev := &events{}
	j := v.submit("many", rel)
	start := time.Now()
	v.start(v.engine(func(o *Options) { o.Events = ev; o.ProgressInterval = 100 * time.Millisecond }))
	if d := v.waitState(j.ID, 2*wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	elapsed := time.Since(start)
	limit := int64(elapsed/(100*time.Millisecond)) + 3
	if n := ev.n.Load(); n > limit || n < 1 {
		t.Fatalf("%d progress events in %v for 3000 articles, want 1..%d", n, elapsed, limit)
	}
}

// partial runs the job until at least stopAt segments are written, then stops
// the engine. It returns how many writes had happened by then.
func partial(t *testing.T, v *env, e *Engine, id string, writes *atomic.Int64, stopAt int64) int64 {
	t.Helper()
	stop := v.start(e)
	waitFor(t, wait, "partial progress", func() bool { return writes.Load() >= stopAt })
	// The batch flush runs asynchronously; let the first one commit so a
	// crash-like stop leaves some segments checkpointed and some not.
	waitFor(t, wait, "a committed checkpoint", func() bool { _, n := checkpointDone(t, v, id); return n > 0 })
	stop()
	return writes.Load()
}

func slowRelease(seed int64, files, articlesPerFile int) nntptest.Release {
	var fs []nntptest.FileSpec
	for i := range files {
		fs = append(fs, nntptest.FileSpec{Name: fmt.Sprintf("f%d.bin", i), Size: 20_000 * articlesPerFile})
	}
	return nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{Name: "crash", ArticleSize: 20_000, Files: fs})
}

func countingEngine(v *env, mod func(*Options)) (*Engine, *atomic.Int64) {
	var writes, bytes atomic.Int64
	e := v.engine(mod)
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &writes} }
	return e, &writes
}

// TestCrashRecoveryMidDownload: GONZBD-20. After a stop (graceful and
// crash-like) a new engine resumes from checkpoints and refetches exactly the
// segments that were not checkpointed.
// Fails if: resume ignores checkpoints (refetches everything), trusts uncheckpointed segments, or loses the final flush on graceful shutdown.
func TestCrashRecoveryMidDownload(t *testing.T) {
	for _, crash := range []bool{false, true} {
		t.Run(fmt.Sprintf("crash=%v", crash), func(t *testing.T) {
			v := newEnv(t)
			rel := slowRelease(11, 1, 200)
			n := len(rel.Articles)
			// The server answers the first stopAt articles and holds every later
			// request until the first run is stopped. A run that is stopped by
			// the clock instead races the download: on a slow fsync the
			// whole release is written before the first checkpoint commits and
			// the job completes (no rows left, "0 checkpointed, 200 written"),
			// and an article cut off mid-write counts as a write that no
			// checkpoint can cover ("70 checkpointed, 71 written").
			const stopAt = 70
			var served atomic.Int64
			hold := make(chan struct{})
			var release sync.Once
			open := func() { release.Do(func() { close(hold) }) }
			t.Cleanup(open)
			srv := oneServer(v, t, nntptest.Release{Articles: nil}, nntptest.Options{
				Latency: 8 * time.Millisecond,
				ArticleFunc: func(id string) ([]byte, bool) {
					body, ok := rel.Articles[id]
					if ok && served.Add(1) > stopAt {
						<-hold
					}
					return body, ok
				},
			}, 4)
			j := v.submit("crash", rel)
			e1 := v.engine(func(o *Options) {
				o.CheckpointBatch = 60 // the only periodic flush in this test
				o.CheckpointInterval = time.Hour
			})
			e1.crash = crash
			stop := v.start(e1)
			// Done segments, not chunk writes: an article can be written in
			// several chunks and a write of one that is cut off by the stop
			// is not a segment any checkpoint can cover.
			waitFor(t, wait, "every served article done", func() bool { return doneSegments(e1) >= stopAt })
			waitFor(t, wait, "a committed checkpoint", func() bool { _, n := checkpointDone(t, v, j.ID); return n > 0 })
			written := int64(doneSegments(e1)) // the rest is held, so this is final
			stop()
			open()
			time.Sleep(100 * time.Millisecond) // requests cancelled mid-flight are still counted by the server
			first := totalBodyRequests(srv)

			v.reopen()
			_, checkpointed := checkpointDone(t, v, j.ID)
			if crash && (checkpointed == 0 || int64(checkpointed) >= written) {
				t.Fatalf("crash run: %d checkpointed of %d written; want some checkpointed and some not", checkpointed, written)
			}
			if !crash && int64(checkpointed) != written {
				t.Fatalf("graceful run: %d checkpointed, %d written; final flush must cover every write", checkpointed, written)
			}
			wantState := job.Queued
			if crash {
				wantState = job.Downloading
			}
			if s := v.state(j.ID).State; s != wantState {
				t.Fatalf("state after stop %s, want %s", s, wantState)
			}

			e2 := v.engine(nil)
			rep, err := e2.Reconcile(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if crash && len(rep.Requeued) != 1 {
				t.Fatalf("reconcile report %+v", rep)
			}
			v.start(e2)
			if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
				t.Fatalf("state %s: %s", d.State, d.Explanation)
			}
			checkOutput(t, filepath.Join(v.comp, "crash"), rel)
			if second := totalBodyRequests(srv) - first; second != n-checkpointed {
				t.Fatalf("resume fetched %d articles, want %d (all %d minus %d checkpointed)", second, n-checkpointed, n, checkpointed)
			}
		})
	}
}

// TestCheckpointBatchingAndValidation: GONZBD-20. Checkpoint transactions are
// batched, and a checkpoint whose file was truncated or deleted is not reused.
// Fails if: a transaction is committed per segment, or validation only checks that the row exists.
func TestCheckpointBatchingAndValidation(t *testing.T) {
	t.Run("batched", func(t *testing.T) {
		v := newEnv(t)
		rel := slowRelease(12, 1, 200)
		// A slow fsync (a loaded runner, an eMMC disk) holds the checkpointer
		// in its first flush while the rest downloads, so a count of
		// transactions that depends on timing is 1 on such a machine. The
		// byte bound makes the writers wait for the checkpointer once twice
		// 50 segments are unflushed, which fixes the lower bound whatever the
		// fsync costs; the sleep below is that slow machine, on every run.
		oneServer(v, t, rel, nntptest.Options{Latency: 2 * time.Millisecond}, 4)
		j := v.submit("batch", rel)
		e := v.engine(func(o *Options) {
			o.CheckpointBatch = 50
			o.CheckpointBytes = 50 * 20_000
			o.CheckpointInterval = time.Hour
			o.SyncFile = func(f *os.File) error { time.Sleep(100 * time.Millisecond); return f.Sync() }
		})
		v.start(e)
		v.waitState(j.ID, wait, job.Completed)
		if n := e.ckptWrites.Load(); n < 2 || n > 8 {
			t.Fatalf("%d checkpoint transactions for 200 segments with batch 50, want 2..8", n)
		}
	})

	for _, tc := range []struct {
		name   string
		damage func(path string) error
	}{
		{"truncated", func(p string) error { return os.Truncate(p, 1000) }},
		{"deleted", os.Remove},
	} {
		t.Run("invalid checkpoint "+tc.name, func(t *testing.T) {
			v := newEnv(t)
			rel := slowRelease(13, 2, 100)
			n := len(rel.Articles)
			srv := oneServer(v, t, rel, nntptest.Options{Latency: 5 * time.Millisecond}, 4)
			j := v.submit("val", rel)
			e1, writes := countingEngine(v, nil)
			partial(t, v, e1, j.ID, writes, 40)
			time.Sleep(100 * time.Millisecond)
			v.reopen()
			perFile, _ := checkpointDone(t, v, j.ID)
			if perFile[0] == 0 {
				t.Fatal("no checkpoint for file 0 to invalidate")
			}
			if err := tc.damage(filepath.Join(v.inc, j.ID, "f0.bin")); err != nil {
				t.Fatal(err)
			}
			first := totalBodyRequests(srv)
			v.start(v.engine(nil))
			if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
				t.Fatalf("state %s: %s", d.State, d.Explanation)
			}
			checkOutput(t, filepath.Join(v.comp, "val"), rel)
			if second := totalBodyRequests(srv) - first; second != n-perFile[1] {
				t.Fatalf("resume fetched %d articles, want %d: the damaged file's checkpoint must be discarded", second, n-perFile[1])
			}
		})
	}
}

func bandwidthRelease(seed int64, mb int) nntptest.Release {
	return nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{
		Name: "bw", ArticleSize: 100_000, Files: []nntptest.FileSpec{{Name: "bw.bin", Size: mb << 20}},
	})
}

// TestBandwidthLimit: GONZBD-21. Measured decoded throughput over the 30 s
// window the acceptance criterion names (after a 1 s warm-up) stays within
// 5% of the cap. The cap is 1 MiB/s so the release stays small.
//
// The limiter holds a ceiling and never makes up time: credit is capped at
// limiterBurst, so the seconds a stopped process did not run are not
// delivered later. A shared CI runner does stop the process for a second or
// two now and then (a stall of 1.8 s took 4.7% of the window in a replay with
// SIGSTOP, the 94.09% seen on the arm64 runner), which says nothing about the
// limiter. The test watches for such stalls with its own sampling loop,
// which stands still with the workers, and takes the time lost beyond the
// burst out of the window; the time is logged.
// Fails if: the limiter is bypassed, charges the wrong byte count, or the cap is applied per worker instead of globally.
func TestBandwidthLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 32 seconds")
	}
	const cap = 1 << 20
	v := newEnv(t)
	rel := bandwidthRelease(14, 40)
	oneServer(v, t, rel, nntptest.Options{}, 3)
	v.submit("bw", rel)
	var bytes, n atomic.Int64
	e := v.engine(nil)
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &n} }
	e.SetBandwidthLimit(cap)
	v.start(e)
	checkCappedRate(t, cap, &bytes, &n)
}

// checkCappedRate measures the decoded throughput over the 30 s window of
// GONZBD-21 (after a 1 s warm-up), less the time the process stood still, and
// fails unless it is within 5% of cap.
func checkCappedRate(t *testing.T, cap float64, bytes, n *atomic.Int64) {
	t.Helper()
	const (
		window = 30 * time.Second
		tick   = 10 * time.Millisecond
		// A tick this late means the process was not running, not that it was busy: the limiter's
		// own waits are 100 ms steps and its credit lasts limiterBurst.
		stallAfter = 100 * time.Millisecond
	)
	waitFor(t, wait, "first write", func() bool { return n.Load() > 0 })
	time.Sleep(time.Second)
	b0, t0 := bytes.Load(), time.Now()
	var stalled time.Duration
	for last := t0; time.Since(t0) < window; {
		time.Sleep(tick)
		now := time.Now()
		if gap := now.Sub(last); gap > stallAfter {
			stalled += gap - tick - time.Duration(limiterBurst*float64(time.Second))
		}
		last = now
	}
	b1, t1 := bytes.Load(), time.Now()
	measured := t1.Sub(t0) - stalled
	rate := float64(b1-b0) / measured.Seconds()
	t.Logf("measured %.0f B/s against a cap of %.0f (%.2f%%) over %v, less %v the process stood still", rate, cap, 100*rate/cap, t1.Sub(t0), stalled)
	if rate < cap*0.95 || rate > cap*1.05 {
		t.Fatalf("throughput %.0f B/s, want within 5%% of %.0f", rate, cap)
	}
}

// missingEvery returns the ids of every k-th article of rel, in id order.
func missingEvery(rel nntptest.Release, k int) map[string]bool {
	missing := map[string]bool{}
	for i, id := range sortedIDs(rel) {
		if i%k == 0 {
			missing[id] = true
		}
	}
	return missing
}

// TestLimiterChargesDeliveredBytesOnly: GONZBD-263. With a quarter of the
// articles missing on the primary, the limiters end the job charged with the
// bytes that were delivered and written, and nothing for the articles the
// primary did not have.
// Fails if: an article that ends missing, requeued or turned away keeps the charge it took before its request, so it is charged again on the server that delivers it.
func TestLimiterChargesDeliveredBytesOnly(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(41)
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missingEvery(rel, 4)})
	fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	v.servers.set(
		dl.Server{ID: "primary", Slots: 4, Fetcher: newConnFetcher(t, primary.Addr(), 4)},
		dl.Server{ID: "fallback", Fallback: true, Slots: 4, Fetcher: newConnFetcher(t, fallback.Addr(), 4)},
	)
	j := v.submit("charged", rel)
	var bytes, n atomic.Int64
	e := v.engine(nil)
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &n} }
	// Rates far above what the test moves: every article is charged, none waits.
	e.lim.setRate(1 << 40)
	e.usenetLim.setRate(1 << 40)
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, filepath.Join(v.comp, "charged"), rel)
	written := bytes.Load()
	if got := e.lim.taken.Load(); got != written {
		t.Fatalf("global limiter charged %d bytes, %d were written", got, written)
	}
	if got := e.usenetLim.taken.Load(); got != written {
		t.Fatalf("Usenet limiter charged %d bytes, %d were written", got, written)
	}
}

// TestBandwidthLimitWithRequeues: GONZBD-263. With a third of the articles
// missing on the primary, so that each of them goes back to the queue and is
// fetched from the fallback, the decoded throughput under a 1 MiB/s cap still
// stays within 5% of the cap.
// Fails if: a requeued or missing article is charged twice, which holds the rate below the cap.
func TestBandwidthLimitWithRequeues(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 32 seconds")
	}
	const cap = 1 << 20
	v := newEnv(t)
	rel := bandwidthRelease(42, 40)
	primary := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missingEvery(rel, 3)})
	fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	v.servers.set(
		dl.Server{ID: "primary", Slots: 3, Fetcher: newConnFetcher(t, primary.Addr(), 3)},
		dl.Server{ID: "fallback", Fallback: true, Slots: 3, Fetcher: newConnFetcher(t, fallback.Addr(), 3)},
	)
	v.submit("bwrq", rel)
	var bytes, n atomic.Int64
	e := v.engine(nil)
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &n} }
	e.SetBandwidthLimit(cap)
	v.start(e)
	checkCappedRate(t, cap, &bytes, &n)
	if len(fallback.Stats().BodyRequests) == 0 {
		t.Fatal("no article went to the fallback: the test did not requeue anything")
	}
}

// TestBandwidthLimitChangeApplies: GONZBD-21. Changing the limit mid-download
// takes effect within 2 seconds.
// Fails if: the limit is read once per job, or waiters sleep for their whole computed delay instead of re-reading the rate.
func TestBandwidthLimitChangeApplies(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 5 seconds")
	}
	v := newEnv(t)
	rel := bandwidthRelease(15, 40)
	oneServer(v, t, rel, nntptest.Options{}, 3)
	v.submit("bw2", rel)
	var bytes, n atomic.Int64
	e := v.engine(nil)
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return countingWriter{w: w, bytes: &bytes, n: &n} }
	e.SetBandwidthLimit(1 << 20)
	v.start(e)
	waitFor(t, wait, "first write", func() bool { return n.Load() > 0 })
	time.Sleep(500 * time.Millisecond)
	b0 := bytes.Load()
	time.Sleep(2 * time.Second)
	if slow := bytes.Load() - b0; slow > 2<<20+2<<20/2 {
		t.Fatalf("%d bytes in 2s under a 1 MiB/s cap", slow)
	}
	e.SetBandwidthLimit(0)
	b1, t1 := bytes.Load(), time.Now()
	time.Sleep(2 * time.Second)
	if fast := bytes.Load() - b1; fast < 6<<20 {
		t.Fatalf("only %d bytes within %v of lifting the cap, want at least 6 MiB (old cap allows 2 MiB)", fast, time.Since(t1))
	}
}

// TestPauseDownloads: pausing stops new fetches, in-flight ones finish, the
// job stays downloading and resumes afterwards.
// Fails if: workers ignore the pause gate.
func TestPauseDownloads(t *testing.T) {
	v := newEnv(t)
	rel := slowRelease(16, 1, 200)
	srv := oneServer(v, t, rel, nntptest.Options{Latency: 5 * time.Millisecond}, 4)
	j := v.submit("pause", rel)
	e := v.engine(nil)
	v.start(e)
	waitFor(t, wait, "first fetches", func() bool { return totalBodyRequests(srv) > 5 })
	e.PauseDownloads(true)
	time.Sleep(100 * time.Millisecond)
	at := totalBodyRequests(srv)
	time.Sleep(300 * time.Millisecond)
	if now := totalBodyRequests(srv); now != at {
		t.Fatalf("%d fetches issued while paused", now-at)
	}
	if s := v.state(j.ID).State; s != job.Downloading {
		t.Fatalf("paused job state %s, want downloading", s)
	}
	e.PauseDownloads(false)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
}

// TestCancel: Cancel stops the job and deletes its data only on request.
// Fails if: Cancel deletes data unasked, leaves data when asked, or leaves the job running.
func TestCancel(t *testing.T) {
	for _, del := range []bool{false, true} {
		t.Run(fmt.Sprintf("deleteData=%v", del), func(t *testing.T) {
			v := newEnv(t)
			rel := slowRelease(17, 1, 200)
			oneServer(v, t, rel, nntptest.Options{Latency: 5 * time.Millisecond}, 4)
			j := v.submit("cancel", rel)
			e, writes := countingEngine(v, nil)
			v.start(e)
			waitFor(t, wait, "some writes", func() bool { return writes.Load() > 10 })
			if err := e.Cancel(context.Background(), j.ID, del); err != nil {
				t.Fatal(err)
			}
			if s := v.state(j.ID).State; s != job.Cancelled {
				t.Fatalf("state %s", s)
			}
			_, err := os.Stat(filepath.Join(v.inc, j.ID))
			if del && !os.IsNotExist(err) || !del && err != nil {
				t.Fatalf("deleteData=%v but stat of job dir gave %v", del, err)
			}
			time.Sleep(300 * time.Millisecond)
			if _, total := checkpointDone(t, v, j.ID); total != 0 {
				t.Fatal("checkpoints survived cancel")
			}
		})
	}
}

// seed creates a job in the given state by walking the state machine.
func (v *env) seed(name string, withNZB bool, path ...job.State) job.Job {
	v.t.Helper()
	nz := []byte(nil)
	if withNZB {
		nz = smallRelease(99).NZB
	}
	j, err := v.repo.Create(context.Background(), job.NewJob{Name: name, NZB: nz})
	if err != nil {
		v.t.Fatal(err)
	}
	v.advance(j.ID, path...)
	return j
}

func (v *env) mkdata(id string) {
	v.t.Helper()
	d := filepath.Join(v.inc, id)
	if err := os.MkdirAll(d, 0o750); err != nil {
		v.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "part.bin"), []byte("x"), 0o600); err != nil {
		v.t.Fatal(err)
	}
}

// TestPausedJobStopsWithinOneSecond: pausing a downloading job through the
// job repo (as the API does) stops its fetches within 1 s and keeps it
// paused; resuming finishes it from the checkpoint with correct output.
// Fails if: the engine stops re-reading running jobs' state, or requeues a
// job that was paused from outside.
func TestPausedJobStopsWithinOneSecond(t *testing.T) {
	v := newEnv(t)
	rel := slowRelease(18, 1, 300)
	// 300 articles at 20 ms over 2 slots take ~3 s, so the pause must land
	// mid-download.
	srv := oneServer(v, t, rel, nntptest.Options{Latency: 20 * time.Millisecond}, 2)
	j := v.submit("pause-job", rel)
	e := v.engine(nil)
	v.start(e)
	waitFor(t, wait, "first fetches", func() bool { return totalBodyRequests(srv) > 5 })
	if err := v.repo.Pause(context.Background(), j.ID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	at := totalBodyRequests(srv)
	time.Sleep(500 * time.Millisecond)
	if now := totalBodyRequests(srv); now != at {
		t.Fatalf("%d fetches issued more than 1 s after the job was paused", now-at)
	}
	if at >= len(rel.Articles) {
		t.Fatalf("all %d articles were fetched although the job was paused", at)
	}
	if s := v.state(j.ID).State; s != job.Paused {
		t.Fatalf("state %s after pause, want paused", s)
	}
	if err := v.repo.Resume(context.Background(), j.ID); err != nil {
		t.Fatal(err)
	}
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
}

// doneSegments counts the segments the running jobs of e have written and marked done.
func doneSegments(e *Engine) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for r := range e.runs {
		r.mu.Lock()
		for _, f := range r.files {
			n += f.nDone
		}
		r.mu.Unlock()
	}
	return n
}
