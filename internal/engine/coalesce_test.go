package engine

import (
	"io"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// recWriter records every write to a file.
type recWriter struct {
	w  io.WriterAt
	mu *sync.Mutex
	l  *[]span
}

func (r recWriter) WriteAt(p []byte, off int64) (int, error) {
	r.mu.Lock()
	*r.l = append(*r.l, span{off, off + int64(len(p))})
	r.mu.Unlock()
	return r.w.WriteAt(p, off)
}

// TestCoalescedWritesAreAlignedWindows: the articles of a file arrive out of
// order (many connections, jittery latency) and are written as whole windows,
// aligned to the window size, instead of one write per decoded chunk.
// Fails if: chunks are written as they arrive (many writes of article size or
// less), a window is written at an unaligned offset, or the bytes are not
// identical to the original.
func TestCoalescedWritesAreAlignedWindows(t *testing.T) {
	v := newEnv(t)
	const size = 8 << 20
	rel := nntptest.GenerateRelease(401, nntptest.ReleaseSpec{
		Name: "co", ArticleSize: 384_000, Files: []nntptest.FileSpec{{Name: "co.bin", Size: size}},
	})
	oneServer(v, t, rel, nntptest.Options{Latency: 2 * time.Millisecond}, 8)
	j := v.submit("co", rel)
	var (
		mu sync.Mutex
		ws []span
	)
	e := v.engine(func(o *Options) { o.WriteWindow = 1 << 20 })
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return recWriter{w: w, mu: &mu, l: &ws} }
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
	mu.Lock()
	defer mu.Unlock()
	sort.Slice(ws, func(i, k int) bool { return ws[i].b < ws[k].b })
	// A window that could not fill before the budget forced it out may be
	// short; the rest must be whole, aligned windows.
	whole := 0
	for _, w := range ws {
		if w.b%(1<<20) == 0 && w.e-w.b == 1<<20 {
			whole++
		}
	}
	if whole < size>>20-2 || len(ws) > 2*(size>>20) {
		t.Fatalf("%d writes, %d of them whole 1 MiB windows, want about %d of them: %v", len(ws), whole, size>>20, ws)
	}
}

// TestCoalescedSegmentCountsAfterWrite: a segment is counted (usage, bitmap)
// only once its bytes are in a completed write, though the connection has
// finished the article long before.
// Fails if: a segment is reported OK, or checkpointed, while its window is
// still waiting for the disk.
func TestCoalescedSegmentCountsAfterWrite(t *testing.T) {
	v := newEnv(t)
	rel := nntptest.GenerateRelease(402, nntptest.ReleaseSpec{
		Name: "gate", ArticleSize: 100_000, Files: []nntptest.FileSpec{{Name: "g.bin", Size: 600_000}},
	})
	srv := oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("gate", rel)
	u := &usage{}
	gate := make(chan struct{})
	e := v.engine(func(o *Options) { o.Usage = u; o.CheckpointInterval = 50 * time.Millisecond; o.WriteWindow = 1 << 20 })
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return gated{w: w, gate: gate} }
	v.start(e)
	waitFor(t, wait, "all articles fetched", func() bool { return totalBodyRequests(srv) >= 6 })
	time.Sleep(300 * time.Millisecond)
	if n := u.count(dl.OK); n != 0 {
		t.Fatalf("%d segments counted while no write had completed", n)
	}
	if _, total := checkpointDone(t, v, j.ID); total != 0 {
		t.Fatalf("%d segments checkpointed while no write had completed", total)
	}
	close(gate)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
}

type gated struct {
	w    io.WriterAt
	gate <-chan struct{}
}

func (g gated) WriteAt(p []byte, off int64) (int, error) {
	<-g.gate
	return g.w.WriteAt(p, off)
}

// TestCoalescedGapIsWrittenOut: an article that is missing leaves a window
// that never fills; the rest of its bytes are still written and the other
// segments counted, without waiting for the end of the run.
// Fails if: a window with a gap is held back, so the segments next to the
// missing one are never written.
func TestCoalescedGapIsWrittenOut(t *testing.T) {
	v := newEnv(t)
	rel := nntptest.GenerateRelease(403, nntptest.ReleaseSpec{
		Name: "gap", ArticleSize: 100_000, Files: []nntptest.FileSpec{{Name: "gap.bin", Size: 1_000_000}},
	})
	delete(rel.Articles, rel.IDs["gap.bin"][4])
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("gap", rel)
	v.start(v.engine(nil))
	v.waitState(j.ID, wait, job.Completed, job.Failed)
	if per, total := checkpointDone(t, v, j.ID); total != 9 {
		t.Fatalf("%d segments checkpointed (%v), want 9", total, per)
	}
}
