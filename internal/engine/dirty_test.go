package engine

import (
	"os"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/nntptest"
)

// TestDeriveDirtyBound: the bound of a job's unsynced data follows the memory
// the file system may hold dirty and never drops below the fixed bound.
// Fails if: ZFS takes more than 40 % of zfs_dirty_data_max (writers would run
// into ZFS's own delay), a page-cache file system takes more than a quarter
// of the container's memory or more than half of vm.dirty_ratio of it, the
// bound exceeds 4 GiB, or an unknown limit moves it off the floor.
func TestDeriveDirtyBound(t *testing.T) {
	const base = 640 << 20
	for _, c := range []struct {
		name string
		in   dirtyInputs
		want int64
	}{
		{"nothing known", dirtyInputs{}, base},
		{"zfs, 4 GiB of dirty data", dirtyInputs{zfsDirtyMax: 4 << 30, memLimit: 2 << 30}, 4 << 30 / 100 * 40},
		{"zfs, small dirty max", dirtyInputs{zfsDirtyMax: 1 << 30}, base},
		{"zfs ignores the container limit", dirtyInputs{zfsDirtyMax: 4 << 30, memLimit: 512 << 20}, 4 << 30 / 100 * 40},
		{"page cache, 2 GiB container", dirtyInputs{memLimit: 2 << 30, dirtyRatio: 20}, base},
		{"page cache, 16 GiB container", dirtyInputs{memLimit: 16 << 30, dirtyRatio: 20}, 16 << 30 / 100 * 10},
		{"page cache, default ratio", dirtyInputs{memLimit: 16 << 30}, 16 << 30 / 100 * 10},
		{"page cache, low ratio stays at the floor", dirtyInputs{memLimit: 16 << 30, dirtyRatio: 5}, base},
		{"page cache, a quarter of the limit at most", dirtyInputs{memLimit: 16 << 30, dirtyRatio: 90}, 4 << 30},
		{"capped at 4 GiB", dirtyInputs{memLimit: 256 << 30, dirtyRatio: 40}, 4 << 30},
		{"zfs with a huge dirty max is capped", dirtyInputs{zfsDirtyMax: 64 << 30}, 4 << 30},
	} {
		if got := deriveDirtyBound(c.in, base); got != c.want {
			t.Errorf("%s: bound %d, want %d", c.name, got, c.want)
		}
	}
}

// TestDirtyBytesOption: a set DirtyBytes is the bound (not below the fixed
// bound), a negative one keeps the fixed bound.
// Fails if: an explicit bound is ignored or lowered below the floor.
func TestDirtyBytesOption(t *testing.T) {
	e := New(Options{DirtyBytes: 3 << 30})
	if got := e.dirtyBound(t.TempDir()); got != 3<<30 {
		t.Errorf("DirtyBytes 3 GiB: bound %d", got)
	}
	e = New(Options{DirtyBytes: 1 << 20})
	if got, want := e.dirtyBound(t.TempDir()), int64(512<<20+2*64<<20); got != want {
		t.Errorf("DirtyBytes 1 MiB: bound %d, want the floor %d", got, want)
	}
	e = New(Options{DirtyBytes: -1})
	if got, want := e.dirtyBound(t.TempDir()), int64(512<<20+2*64<<20); got != want {
		t.Errorf("DirtyBytes -1: bound %d, want %d", got, want)
	}
}

// plateau runs a job whose fsyncs block until released and returns how many
// segments were written while they did, then lets the job finish. flushDelay
// holds back the start of each checkpoint, as a loaded runner does.
func plateau(t *testing.T, dirty int64, seed int64, flushDelay time.Duration) int {
	t.Helper()
	v := newEnv(t)
	rel := nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{
		Name: "dirty", ArticleSize: 50_000, Files: []nntptest.FileSpec{{Name: "d.bin", Size: 4_000_000}},
	})
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("dirty", rel)
	u := &usage{}
	gate := make(chan struct{})
	e := v.engine(func(o *Options) {
		o.Usage, o.FsyncLag, o.FsyncLagBytes, o.CheckpointBytes = u, time.Hour, 100_000, 50_000
		o.CheckpointInterval = time.Hour // the wait of a held writer is one interval
		o.DirtyBytes = dirty
		o.SyncFile = func(f *os.File) error { <-gate; return f.Sync() }
	})
	if flushDelay > 0 {
		e.beforeFlush = func() { time.Sleep(flushDelay) }
	}
	v.start(e)
	waitFor(t, wait, "the writers to stop", func() bool {
		a := u.count(dl.OK)
		time.Sleep(300 * time.Millisecond)
		return a > 0 && u.count(dl.OK) == a
	})
	n := u.count(dl.OK)
	close(gate)
	v.waitState(j.ID, wait, "completed")
	return n
}

// TestWritersRunToTheDirtyBound: while the fsyncs of a checkpoint are slow the
// writers keep going until the bound, and wait there.
// Fails if: the bound is not the one that holds the writers (a larger
// DirtyBytes does not let more segments through, or the writers run on
// without limit).
func TestWritersRunToTheDirtyBound(t *testing.T) {
	small := plateau(t, -1, 601, 0)
	large := plateau(t, 1_000_000, 602, 0)
	if small*50_000 > 600_000 {
		t.Errorf("fixed bound: %d segments written while fsync blocked", small)
	}
	if large <= small+8 {
		t.Errorf("1 MB bound let %d segments through against %d with the fixed bound of 200 kB", large, small)
	}
	if large*50_000 > 1_000_000+600_000 {
		t.Errorf("1 MB bound: %d segments written while fsync blocked, the writers did not wait", large)
	}
}

// TestSlowCheckpointKeepsTheDirtyBound: a checkpoint that starts late, after
// the writers have already reached the bound, takes the lagged segments over
// and then blocks in its fsync. Those bytes are not durable yet, so they keep
// counting and the writers keep waiting; they do not get a second bound's
// worth of segments.
// Fails if: bytes handed to a flush stop counting against the dirty bound
// before its fsyncs return (the writers then run to twice the bound).
func TestSlowCheckpointKeepsTheDirtyBound(t *testing.T) {
	for i, d := range []time.Duration{20 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond} {
		if n := plateau(t, 1_000_000, int64(610+i), d); n*50_000 > 1_000_000+600_000 {
			t.Errorf("flush delayed by %v: %d segments written while fsync blocked, the writers did not wait", d, n)
		}
	}
}
