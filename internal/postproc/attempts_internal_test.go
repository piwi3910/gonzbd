package postproc

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

// TestCloseInterruptedOnlyWritesWhenThereIsAnUnfinishedAttempt: closing the
// attempts that a restart left behind is a read when there are none, and a
// commit only when there is one. Fails if a stage that starts cleanly pays a
// commit for it (every commit waits for the disk), or if a really interrupted
// attempt is no longer closed and counted.
func TestCloseInterruptedOnlyWritesWhenThereIsAnUnfinishedAttempt(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	jobs := job.NewRepo(st)
	j, err := jobs.Create(ctx, job.NewJob{Name: "j", NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	p := New(Options{Jobs: jobs, Store: st})

	total0, _ := st.Commits()
	if n, err := p.closeInterrupted(ctx, j.ID, "extract"); err != nil || n != 0 {
		t.Fatalf("closeInterrupted = %d, %v on a job without attempts", n, err)
	}
	if total, _ := st.Commits(); total != total0 {
		t.Fatalf("closeInterrupted committed %d times with nothing to close", total-total0)
	}

	if _, _, err := p.beginAttempt(ctx, j.ID, "extract"); err != nil { // never finished: the process stopped
		t.Fatal(err)
	}
	total0, _ = st.Commits()
	if n, err := p.closeInterrupted(ctx, j.ID, "extract"); err != nil || n != 1 {
		t.Fatalf("closeInterrupted = %d, %v, want the one unfinished attempt", n, err)
	}
	if total, _ := st.Commits(); total-total0 != 1 {
		t.Fatalf("closing one attempt took %d commits, want 1", total-total0)
	}
	if n, _ := p.closeInterrupted(ctx, j.ID, "extract"); n != 0 {
		t.Fatalf("an attempt was closed twice (%d)", n)
	}
}
