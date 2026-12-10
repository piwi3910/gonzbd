package engine

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func fileCount(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return nil
	})
	return n
}

func hasState(t *testing.T, v *env, id string, s job.State) bool {
	t.Helper()
	h, err := v.repo.History(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range h {
		if x.To == s {
			return true
		}
	}
	return false
}

// TestLowDiskPause: GONZBD-55. Dropping below the floor mid-download moves the
// job to waiting_for_space with an explanation, stops fetching and deletes
// nothing; when space returns it finishes with correct output.
// Fails if: the engine ignores the floor, deletes data, keeps fetching while waiting, or never resumes.
func TestLowDiskPause(t *testing.T) {
	v := newEnv(t)
	rel := slowRelease(31, 1, 200)
	srv := oneServer(v, t, rel, nntptest.Options{Latency: 5 * time.Millisecond}, 4)
	j := v.submit("lowdisk", rel)

	var free atomic.Uint64
	free.Store(100 << 30)
	e, writes := countingEngine(v, func(o *Options) {
		o.MinFreeIncomplete = 1 << 30
		o.SpaceCheckInterval = 20 * time.Millisecond
		o.FreeSpace = func(string) (uint64, error) { return free.Load(), nil }
	})
	v.start(e)
	waitFor(t, wait, "some writes", func() bool { return writes.Load() > 20 })

	free.Store(5 << 20)
	d := v.waitState(j.ID, 5*time.Second, job.WaitingForSpace)
	if !strings.Contains(d.Explanation, "5.0 MiB free") || !strings.Contains(d.Explanation, "1.0 GiB") || !strings.Contains(d.Explanation, "waiting") {
		t.Fatalf("explanation %q", d.Explanation)
	}
	time.Sleep(200 * time.Millisecond) // in-flight fetches drain and are written
	reqs, files := totalBodyRequests(srv), fileCount(t, filepath.Join(v.inc, j.ID))
	if files == 0 {
		t.Fatal("downloaded data was deleted")
	}
	time.Sleep(300 * time.Millisecond)
	if got := totalBodyRequests(srv); got != reqs {
		t.Fatalf("fetching continued while waiting: %d -> %d requests", reqs, got)
	}
	if v.state(j.ID).State != job.WaitingForSpace {
		t.Fatalf("state changed while space was short: %s", v.state(j.ID).State)
	}
	if fileCount(t, filepath.Join(v.inc, j.ID)) != files {
		t.Fatal("files changed while waiting")
	}

	free.Store(100 << 30)
	v.waitState(j.ID, wait, job.Completed)
	if !hasState(t, v, j.ID, job.Downloading) {
		t.Fatal("never returned to downloading")
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
}

type enospcWriter struct {
	w    io.WriterAt
	left *atomic.Int64
}

func (e enospcWriter) WriteAt(p []byte, off int64) (int, error) {
	if e.left.Add(-1) >= 0 {
		return 0, &os.PathError{Op: "write", Path: "x", Err: syscall.ENOSPC}
	}
	return e.w.WriteAt(p, off)
}

// TestENOSPCRequeuesSegments: a write that runs out of space is not marked
// done; the segment is fetched again after the wait and the output is whole.
// Fails if: ENOSPC fails the job, or marks the segment done (hole in the output).
func TestENOSPCRequeuesSegments(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(32)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("enospc", rel)
	var left atomic.Int64
	left.Store(3)
	e := v.engine(func(o *Options) { o.SpaceCheckInterval = 30 * time.Millisecond })
	e.wrapWriter = func(w io.WriterAt) io.WriterAt { return enospcWriter{w: w, left: &left} }
	v.start(e)
	v.waitState(j.ID, wait, job.Completed)
	if !hasState(t, v, j.ID, job.WaitingForSpace) {
		t.Fatal("job never reported waiting_for_space")
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
}

func crossFS(mod func(*Options)) func(*Options) {
	return func(o *Options) {
		o.Publish.SameFS = func(string, string) (bool, error) { return false, nil }
		if mod != nil {
			mod(o)
		}
	}
}

// TestCrossFSEnginePublish: with the completed dir on another filesystem the
// output is staged and published, and the incomplete dir is removed only afterwards.
// Fails if: the source is removed before validation or kept after a good publish.
func TestCrossFSEnginePublish(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(33)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("xfs", rel)
	v.start(v.engine(crossFS(nil)))
	v.waitState(j.ID, wait, job.Completed)
	checkOutput(t, outputPath(t, v, j.ID), rel)
	if _, err := os.Stat(filepath.Join(v.inc, j.ID)); !os.IsNotExist(err) {
		t.Fatalf("incomplete dir should be removed after a successful publish: %v", err)
	}
	ents, _ := os.ReadDir(v.comp)
	if len(ents) != 1 {
		t.Fatalf("completed dir: %v", ents)
	}
}

// TestSourceKeptOnFailedPublish: GONZBD-58. A failed publication fails the job,
// leaves the completed dir clean and keeps every source file.
// Fails if: the engine removes the incomplete dir before or despite a failed publish.
func TestSourceKeptOnFailedPublish(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(34)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("xfsfail", rel)
	v.start(v.engine(crossFS(func(o *Options) {
		o.Publish.CopyFile = func(context.Context, string, string) error { return errors.New("copy broke") }
	})))
	d := v.waitState(j.ID, wait, job.Failed)
	if !strings.Contains(d.Explanation, "copy broke") {
		t.Fatalf("explanation %q", d.Explanation)
	}
	checkOutput(t, filepath.Join(v.inc, j.ID), rel)
	if ents, _ := os.ReadDir(v.comp); len(ents) != 0 {
		t.Fatalf("completed dir not clean: %v", ents)
	}
}

// TestCleanupScopeEngine: Cancel with deleteData removes only the job's own directory.
// Fails if: Cancel resolves a symlinked job dir or deletes siblings.
func TestCleanupScopeEngine(t *testing.T) {
	v := newEnv(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "precious"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(v.inc, 0o750); err != nil {
		t.Fatal(err)
	}
	j := v.seed("evil", true, job.Queued)
	if err := os.Symlink(outside, filepath.Join(v.inc, j.ID)); err != nil {
		t.Fatal(err)
	}
	e := v.engine(nil)
	if err := e.Cancel(context.Background(), j.ID, true); err == nil {
		t.Fatal("deleting through a symlinked job dir must be refused")
	}
	if _, err := os.Stat(filepath.Join(outside, "precious")); err != nil {
		t.Fatalf("outside file removed: %v", err)
	}
	for _, id := range []string{"../x", "..", "a/b"} {
		if err := e.Cancel(context.Background(), id, true); err == nil {
			t.Fatalf("id %q accepted", id)
		}
	}
}
