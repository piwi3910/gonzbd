package engine

import (
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/nntptest"
)

// stampedUsage stamps each OK article when the engine reports it. The engine
// reports an article before it sets the segment's doneAt, so the n-th stamp is
// never later than the instant the lag of the n-th committed segment starts.
type stampedUsage struct {
	usage
	smu    sync.Mutex
	okTime []time.Time
}

func (u *stampedUsage) Record(server string, n int64, o dl.Outcome) {
	if o == dl.OK {
		u.smu.Lock()
		u.okTime = append(u.okTime, time.Now())
		u.smu.Unlock()
	}
	u.usage.Record(server, n, o)
}

func (u *stampedUsage) finishedAt(n int) (time.Time, bool) {
	u.smu.Lock()
	defer u.smu.Unlock()
	if n < 1 || n > len(u.okTime) {
		return time.Time{}, false
	}
	return u.okTime[n-1], true
}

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
	u := &stampedUsage{}
	var syncedOK atomic.Int64 // segments finished when the latest fsync started
	e := v.engine(func(o *Options) {
		o.Usage, o.FsyncLag = u, lag
		o.SyncFile = func(f *os.File) error {
			syncedOK.Store(int64(u.count(dl.OK)))
			return f.Sync()
		}
	})
	v.start(e)
	// The engine's own stamp says when the n-th segment finished: exact, and
	// never after the start of its lag. A poller cannot say that: a poll that
	// runs late sees a finish late and makes the segment look younger than it
	// is, which a stalled poller on a loaded runner did (555 ms of 600, with a
	// tolerance of 30). Only the record is looked at by polling, and a late
	// poll can make that look older, never younger.
	committed := map[int]time.Time{} // when n segments were first seen recorded
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if u.count(dl.OK) >= 40 {
			break
		}
		_, done := checkpointDone(t, v, j.ID)
		now := time.Now() // after the read: the record is at most this old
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
		f, ok := u.finishedAt(n)
		if !ok {
			t.Fatalf("segment %d recorded but fewer finished", n)
		}
		if d := c.Sub(f); d < lag {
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
