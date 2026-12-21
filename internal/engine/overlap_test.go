package engine

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestHandOffOverlapsTheFinalFsync: the job is handed to post-processing while
// the final fsync of its files is still running, and nothing records the files
// as durable until it returned: no checkpoint row and the job state unchanged
// until then, the gate pending until the commit. Fails if the hand-off waits
// for the fsync (no overlap), or if a checkpoint row is committed before the
// fsync returned (a bitmap would claim data the disk may still lose).
func TestHandOffOverlapsTheFinalFsync(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(77)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("overlap", rel)
	release := make(chan struct{})
	synced := make(chan struct{}, 64)
	handed := make(chan string, 1)
	var e *Engine
	e = v.engine(func(o *Options) {
		o.SyncFile = func(f *os.File) error {
			synced <- struct{}{}
			<-release
			return f.Sync()
		}
		o.OnDownloaded = func(_ context.Context, id string) {
			if !e.DurablePending(id) {
				t.Error("gate not pending at the hand-off")
			}
			handed <- id
		}
	})
	v.start(e)
	select {
	case <-handed:
	case <-time.After(wait):
		t.Fatal("the job was not handed off while its fsync was blocked")
	}
	select {
	case <-synced:
	case <-time.After(wait):
		t.Fatal("the final fsync never started")
	}
	count := func() int {
		var n int
		if err := v.st.Read().QueryRow(`SELECT COUNT(*) FROM download_files WHERE job_id = ?`, j.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	time.Sleep(200 * time.Millisecond)
	if n := count(); n != 0 || !e.DurablePending(j.ID) {
		t.Fatalf("%d checkpoint rows, pending=%v before the fsync returned", n, e.DurablePending(j.ID))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	if err := e.AwaitDurable(ctx, j.ID); err == nil {
		t.Fatal("AwaitDurable returned while the fsync blocked")
	}
	cancel()
	close(release)
	if err := e.AwaitDurable(context.Background(), j.ID); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != len(rel.Files) {
		t.Fatalf("%d checkpoint rows after the gate opened, want %d", n, len(rel.Files))
	}
	if e.DurablePending(j.ID) {
		t.Fatal("gate still pending")
	}
}
