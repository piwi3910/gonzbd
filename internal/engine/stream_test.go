package engine

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

// streamingRelease builds a release of awkward articles: lines that all start
// with a dot, heavy escaping, single-part articles (no =ypart), a part without
// pcrc32 in its =yend line, a one-byte file and a multi-part file with a short
// last part.
func streamingRelease(t *testing.T) nntptest.Release {
	t.Helper()
	crit := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = []byte{214, 224, 227, '=' - 42, '.' - 42, 7}[i%6]
		}
		return b
	}
	dots := bytes.Repeat([]byte{'.' - 42}, 90_000)
	rel := nntptest.GenerateRelease(77, nntptest.ReleaseSpec{
		Name: "awkward", ArticleSize: 30_000,
		Files: []nntptest.FileSpec{
			{Name: "dots.bin", Data: dots},
			{Name: "escapes.bin", Data: crit(65_000)},
			{Name: "single.bin", Size: 12_345},
			{Name: "nocrc.bin", Size: 61_000},
			{Name: "one.bin", Data: []byte{0x42}},
			{Name: "odd.bin", Size: 100_001},
		},
	})
	data := map[string][]byte{}
	for _, f := range rel.Files {
		data[f.Name] = f.Data
	}
	// single.bin as a real single-part article: no =ypart, crc32 in =yend.
	id := rel.IDs["single.bin"][0]
	rel.Articles[id] = yenc.Encode(yenc.PartInfo{Name: "single.bin", FileSize: int64(len(data["single.bin"]))}, data["single.bin"])
	// nocrc.bin: =yend carries a size but no pcrc32.
	pcrc := regexp.MustCompile(` pcrc32=[0-9a-f]{8}`)
	for _, id := range rel.IDs["nocrc.bin"] {
		rel.Articles[id] = pcrc.ReplaceAll(rel.Articles[id], nil)
	}
	return rel
}

// TestStreamedArticleMatchesBuffered: GONZBD-121. Whole jobs of awkward
// articles come out byte-identical whether the engine streams them off the
// connection or takes the buffered fallback; they exercise dot-stuffed lines,
// escapes, single-part articles, a =yend without pcrc32 and a segment size in
// the NZB that is wrong.
// Fails if: the streamed path writes a chunk at the wrong offset, drops or
// duplicates bytes at a chunk boundary, or rejects an article the buffered
// decoder accepts.
func TestStreamedArticleMatchesBuffered(t *testing.T) {
	rel := streamingRelease(t)
	rel.NZB = segmentBytes.ReplaceAll(rel.NZB, []byte("${1}777${2}")) // declared sizes are wrong
	for _, mode := range []string{"streamed", "buffered"} {
		t.Run(mode, func(t *testing.T) {
			v := newEnv(t)
			oneServer(v, t, rel, nntptest.Options{}, 4)
			if mode == "buffered" {
				forceBuffered(v)
			}
			j := v.submit("awkward", rel)
			e := v.engine(nil)
			v.start(e)
			if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
				t.Fatalf("state %s: %s", d.State, d.Explanation)
			}
			checkOutput(t, outputPath(t, v, j.ID), rel)
			if mode == "streamed" && e.bufsOut.Load() != 0 {
				t.Fatalf("the streamed path took %d article buffers", e.bufsOut.Load())
			}
		})
	}
}

// TestStreamedHoldsNoArticleBuffer: GONZBD-121. While articles stream, the
// engine holds at most a chunk per connection, never an article.
// Fails if: a code path buffers whole articles again (the peak of decoded bytes
// held between decode and write rises to articles in size).
func TestStreamedHoldsNoArticleBuffer(t *testing.T) {
	v := newEnv(t)
	rel := nntptest.GenerateRelease(78, nntptest.ReleaseSpec{
		Name: "big", ArticleSize: 750_000, Files: []nntptest.FileSpec{{Name: "big.bin", Size: 750_000 * 12}},
	})
	oneServer(v, t, rel, nntptest.Options{}, 6)
	j := v.submit("big", rel)
	e := v.engine(nil)
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
	// Chunks in flight: one per connection, the writers' queue and the writers.
	bound := int64(6+writers*chunkQueueDepth+writers) * streamHold
	if peak := e.peakBuffered.Load(); peak == 0 || peak > bound {
		t.Fatalf("peak %d bytes held between decode and write, want 0 < peak <= %d", peak, bound)
	}
	if e.bufsOut.Load() != 0 {
		t.Fatalf("%d article buffers taken on the streamed path", e.bufsOut.Load())
	}
}

// twoServers sets a primary serving primary and a fallback serving fallback.
func twoServers(v *env, t *testing.T, primary, fallback nntptest.Release, buffered bool) (p, f *nntptest.Server) {
	t.Helper()
	p = nntptest.NewServer(t, nntptest.Options{Articles: primary.Articles})
	f = nntptest.NewServer(t, nntptest.Options{Articles: fallback.Articles})
	var pf, ff dl.Fetcher = newConnFetcher(t, p.Addr(), 4), newConnFetcher(t, f.Addr(), 2)
	if buffered {
		pf, ff = bodyOnly{pf}, bodyOnly{ff}
	}
	v.servers.set(
		dl.Server{ID: "s1", Name: "s1", Slots: 4, Fetcher: pf},
		dl.Server{ID: "s2", Name: "s2", Slots: 2, Fallback: true, Fetcher: ff},
	)
	return p, f
}

// TestStreamedCRCMismatchRefetched: GONZBD-121. A corrupt article is written
// chunk by chunk before its CRC is known; it must then be fetched again from
// the other server, the output must be right, and the inline PAR2 verifier
// must not have been given the corrupt bytes.
// Fails if: the bad article is counted as done or covered, its pieces reach the
// inline verifier (the slice would be judged damaged and the job would fetch
// recovery blocks), the retry does not overwrite the garbage, or the
// fallback is never asked.
func TestStreamedCRCMismatchRefetched(t *testing.T) {
	for _, buffered := range []bool{false, true} {
		t.Run(fmt.Sprintf("buffered=%v", buffered), func(t *testing.T) {
			v := newEnv(t)
			pr := newP2Release(t, 91, threeFiles, []int{2, 4}, 30_000, nil, nil)
			bad := pr.rel
			bad.Articles = maps.Clone(pr.rel.Articles)
			nntptest.CorruptArticle(bad, "a.bin", 2)
			nntptest.CorruptArticle(bad, "c.bin", 5)
			primary, fallback := twoServers(v, t, bad, pr.rel, buffered)
			j := v.submit("refetch", pr.rel)
			u := &usage{}
			pe := newP2Env(t, v, func(o *Options) { o.Usage = u })
			v.start(pe.e)
			st := pe.wait(t, j.ID)
			if !st.Healthy() || st.BadBlocks != 0 || !st.InlineComplete || st.RecoveryFetched != 0 {
				t.Fatalf("state %+v, want healthy, inline complete, no recovery: the corrupt article was fed to the verifier or not replaced", st)
			}
			dir := filepath.Join(v.inc, j.ID)
			for name, want := range pr.orig {
				got, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // test
				if err != nil || !bytes.Equal(got, want) {
					t.Fatalf("%s: content differs (err %v): garbage of a bad article was left in the file", name, err)
				}
			}
			ids := pr.ids["a.bin"]
			if n := primary.Stats().BodyRequests[ids[1]]; n == 0 {
				t.Fatal("the primary was never asked for the corrupt article")
			}
			if n := fallback.Stats().BodyRequests[ids[1]]; n == 0 {
				t.Fatal("the fallback was never asked for the corrupt article")
			}
			if u.count(dl.Failed) < 2 {
				t.Fatalf("%d failed articles recorded, want the 2 corrupt ones", u.count(dl.Failed))
			}
		})
	}
}

// TestStreamedBadArticleNeverCounted: GONZBD-121. When every server only has a
// corrupt copy, the garbage written for it stays in the file but the segment
// is never done: it is not in the checkpoint, and the job does not publish.
// Fails if: a verified-late article is checkpointed or counted as covered, or
// a job with an unverifiable article is published as complete.
func TestStreamedBadArticleNeverCounted(t *testing.T) {
	for _, buffered := range []bool{false, true} {
		t.Run(fmt.Sprintf("buffered=%v", buffered), func(t *testing.T) {
			v := newEnv(t)
			rel := smallRelease(92)
			bad := rel
			bad.Articles = maps.Clone(rel.Articles)
			nntptest.CorruptArticle(bad, "a.bin", 3)
			srv := nntptest.NewServer(t, nntptest.Options{Articles: bad.Articles})
			var f dl.Fetcher = newConnFetcher(t, srv.Addr(), 4)
			if buffered {
				f = bodyOnly{f}
			}
			v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: 4, Fetcher: f})
			j := v.submit("bad", rel)
			e := v.engine(nil)
			v.start(e)
			d := v.waitState(j.ID, wait, job.Completed, job.Failed)
			if d.State != job.Failed {
				t.Fatalf("job with an article that never verifies ended %s", d.State)
			}
			per, total := checkpointDone(t, v, j.ID)
			all := len(rel.Articles)
			if total != all-1 {
				t.Fatalf("%d of %d segments checkpointed, want all but the corrupt one (%v)", total, all, per)
			}
			if _, err := os.Stat(filepath.Join(v.comp, "bad")); err == nil {
				t.Fatal("output was published")
			}
		})
	}
}

// TestStreamedPartRangeCannotOverwriteAnotherPart: GONZBD-121. An article whose
// =ypart header names a range another part owns (a damaged header) is
// rejected before it writes there; the earlier part's data stays.
// Fails if: a streamed article may write into a range that a verified part
// holds, which the buffered path never allowed because it wrote only after
// the CRC matched and an unrelated bad article cannot be told from this one.
func TestStreamedPartRangeCannotOverwriteAnotherPart(t *testing.T) {
	v := newEnv(t)
	rel := nntptest.GenerateRelease(93, nntptest.ReleaseSpec{
		Name: "overlap", ArticleSize: 20_000, Files: []nntptest.FileSpec{{Name: "o.bin", Size: 40_000}},
	})
	ids := rel.IDs["o.bin"]
	// Part 2 claims part 1's range: the data is its own, the CRC fits it.
	rel.Articles[ids[1]] = bytes.Replace(rel.Articles[ids[1]], []byte("=ypart begin=20001 end=40000"), []byte("=ypart begin=1 end=20000"), 1)
	if bytes.Equal(rel.Articles[ids[1]], rel.Articles[ids[0]]) || !bytes.Contains(rel.Articles[ids[1]], []byte("=ypart begin=1 end=20000")) {
		t.Fatal("test article not rewritten")
	}
	oneServer(v, t, rel, nntptest.Options{}, 1) // one slot: part 1 first, then part 2
	j := v.submit("overlap", rel)
	e := v.engine(nil)
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Failed {
		t.Fatalf("job ended %s, want failed: the second part has no place to go", d.State)
	}
	got, err := os.ReadFile(filepath.Join(v.inc, j.ID, "o.bin")) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got[:20_000], rel.Files[0].Data[:20_000]) {
		t.Fatal("part 1's verified data was overwritten by a part that claimed its range")
	}
}

// failNth fails the n-th write with ENOSPC and passes the others.
type failNth struct {
	w     io.WriterAt
	n     int64
	count *atomic.Int64
}

func (f failNth) WriteAt(p []byte, off int64) (int, error) {
	if f.count.Add(1) == f.n {
		return 0, &os.PathError{Op: "write", Path: "x", Err: syscall.ENOSPC}
	}
	return f.w.WriteAt(p, off)
}

// TestStreamedENOSPCMidArticle: GONZBD-121. A write that runs out of space in
// the middle of an article (after earlier chunks were written) puts the
// segment back, nothing of it counted, and the job completes after the wait.
// Fails if: a chunk-level ENOSPC fails the job, marks the segment done, or
// leaves its range claimed so the refetch is refused.
func TestStreamedENOSPCMidArticle(t *testing.T) {
	v := newEnv(t)
	rel := nntptest.GenerateRelease(94, nntptest.ReleaseSpec{
		Name: "space", ArticleSize: 200_000, Files: []nntptest.FileSpec{{Name: "s.bin", Size: 1_000_000}},
	})
	oneServer(v, t, rel, nntptest.Options{}, 1)
	j := v.submit("space", rel)
	var count atomic.Int64
	e := v.engine(func(o *Options) { o.SpaceCheckInterval = 30 * time.Millisecond })
	// Write 4 is the second chunk of the article that is the first or second
	// one in flight; with 200 KB articles and 64 KiB reads it is mid-article.
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return failNth{w: w, n: 4, count: &count} }
	v.start(e)
	v.waitState(j.ID, wait, job.Completed)
	if !hasState(t, v, j.ID, job.WaitingForSpace) {
		t.Fatal("job never reported waiting_for_space")
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
}
