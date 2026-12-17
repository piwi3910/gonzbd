package engine

import (
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func lagRelease(seed int64) nntptest.Release {
	return nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{
		Name: "lag", ArticleSize: 50_000, Files: []nntptest.FileSpec{{Name: "l.bin", Size: 4_000_000}},
	})
}

// TestLaggedCheckpointHoldsSegmentsBack: with an FsyncLag a checkpoint records
// a segment only once it finished at least the lag ago, and the fsync that
// precedes a record has started after the segment was written.
// Fails if: a bitmap names a segment younger than the lag, or one that was
// written after the latest fsync started (the order of GONZBD-ADR-10 broken).
func TestLaggedCheckpointHoldsSegmentsBack(t *testing.T) {
	const lag = 600 * time.Millisecond
	v := newEnv(t)
	rel := lagRelease(411)
	oneServer(v, t, rel, nntptest.Options{Latency: 120 * time.Millisecond}, 2)
	j := v.submit("lag", rel)
	u := &usage{}
	var syncedOK atomic.Int64 // segments finished when the latest fsync started
	e := v.engine(func(o *Options) {
		o.Usage, o.FsyncLag = u, lag
		o.SyncFile = func(f *os.File) error {
			syncedOK.Store(int64(u.count(dl.OK)))
			return f.Sync()
		}
	})
	v.start(e)
	finished := map[int]time.Time{} // when n segments were first seen finished
	committed := map[int]time.Time{}
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		now := time.Now()
		ok := u.count(dl.OK)
		if ok >= 40 {
			break
		}
		for n := 1; n <= ok; n++ {
			if _, seen := finished[n]; !seen {
				finished[n] = now
			}
		}
		_, done := checkpointDone(t, v, j.ID)
		if sy := int(syncedOK.Load()); done > sy {
			t.Fatalf("bitmap names %d segments, the latest fsync started with %d finished", done, sy)
		}
		for n := 1; n <= done; n++ {
			if _, seen := committed[n]; !seen {
				committed[n] = now
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(committed) == 0 {
		t.Fatal("no segment was recorded in the time given")
	}
	for n, c := range committed {
		if d := c.Sub(finished[n]); d < lag-30*time.Millisecond {
			t.Fatalf("segment %d recorded %v after it finished, lag %v", n, d, lag)
		}
	}
}

// TestLaggedFinalCheckpointCommitsEverything: the lag never costs a segment at
// a graceful stop.
// Fails if: the final checkpoint leaves finished segments out of the bitmap,
// so a restart downloads them again.
func TestLaggedFinalCheckpointCommitsEverything(t *testing.T) {
	v := newEnv(t)
	rel := lagRelease(412)
	oneServer(v, t, rel, nntptest.Options{Latency: 25 * time.Millisecond}, 2)
	j := v.submit("lag", rel)
	u := &usage{}
	e := v.engine(func(o *Options) { o.Usage, o.FsyncLag = u, time.Hour })
	stop := v.start(e)
	waitFor(t, wait, "some segments", func() bool { return u.count(dl.OK) >= 10 })
	if _, done := checkpointDone(t, v, j.ID); done != 0 {
		t.Fatalf("%d segments recorded within the lag", done)
	}
	stop()
	if _, done := checkpointDone(t, v, j.ID); done != u.count(dl.OK) || done < 10 {
		t.Fatalf("%d segments recorded at the stop, %d finished", done, u.count(dl.OK))
	}
}

// TestLaggedBacklogBoundCommitsEarly: more uncommitted data than FsyncLagBytes
// is committed before its lag is over, so the dirty data stays bounded.
// Fails if: the lag lets the unrecorded backlog grow past the bound.
func TestLaggedBacklogBoundCommitsEarly(t *testing.T) {
	v := newEnv(t)
	rel := lagRelease(413)
	oneServer(v, t, rel, nntptest.Options{Latency: 5 * time.Millisecond}, 4)
	j := v.submit("lag", rel)
	u := &usage{}
	e := v.engine(func(o *Options) {
		o.Usage, o.FsyncLag, o.FsyncLagBytes, o.CheckpointBytes = u, time.Hour, 200_000, 100_000
	})
	v.start(e)
	waitFor(t, wait, "a record within the bound", func() bool {
		_, done := checkpointDone(t, v, j.ID)
		return done > 0
	})
	if got := u.count(dl.OK); got < 4 {
		t.Fatalf("only %d segments finished", got)
	}
}
