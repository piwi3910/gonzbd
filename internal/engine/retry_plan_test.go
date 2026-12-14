package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
)

// TestRetryPlanMatchesNote: GONZBD-212. RetryPlan, read before a retry is
// queued, says what the run then does: the articles the earlier files back are
// kept and the others fetched, or, when the partial files are gone, all of them.
// Fails if the plan counts articles the files no longer back, differs from the
// note the retry puts on the job, or changes the checkpoints it only reads.
func TestRetryPlanMatchesNote(t *testing.T) {
	v := newEnv(t)
	rel, gone, a, b, j, notes := retrySetup(t, v, 43)
	e := v.engine(nil)
	stop := v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Failed {
		t.Fatalf("first run: %s %q, want failed", d.State, d.Explanation)
	}
	stop()
	total := len(sortedIDs(rel))

	failed, err := v.repo.Get(context.Background(), j.ID)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := e.RetryPlan(context.Background(), failed)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Total != total || plan.Kept != total-len(gone) || plan.Download() != len(gone) || plan.Full() {
		t.Fatalf("plan = %+v, want %d of %d kept", plan, total-len(gone), total)
	}
	if got, want := plan.Text(), fmt.Sprintf("%d of %d articles are kept; %d will download.", total-len(gone), total, len(gone)); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
	if again, _ := e.RetryPlan(context.Background(), failed); again != plan {
		t.Fatalf("reading the plan changed it: %+v then %+v", plan, again)
	}

	// Run the retry: the note it puts on the job counts what the plan said.
	v.servers.set(
		dl.Server{ID: "a", Slots: 2, Fetcher: newConnFetcher(t, a.Addr(), 2)},
		dl.Server{ID: "b", Slots: 2, Priority: 1, Fetcher: newConnFetcher(t, b.Addr(), 2)},
	)
	v.advance(j.ID, job.Queued)
	v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("retry: %s %q, want completed", d.State, d.Explanation)
	}
	want := fmt.Sprintf("Retry: %d of %d articles are kept", plan.Kept, plan.Total)
	if n := notes(); len(n) == 0 || !strings.HasPrefix(n[0], want) {
		t.Fatalf("retry notes %q, want one starting %q", n, want)
	}
}

// TestRetryPlanFull: with the partial files removed the plan is a full download.
func TestRetryPlanFull(t *testing.T) {
	v := newEnv(t)
	rel, _, _, _, j, _ := retrySetup(t, v, 44)
	e := v.engine(nil)
	stop := v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Failed {
		t.Fatalf("first run: %s %q, want failed", d.State, d.Explanation)
	}
	stop()
	dir := filepath.Join(v.inc, j.ID)
	ents, err := os.ReadDir(dir)
	if err != nil || len(ents) == 0 {
		t.Fatalf("the failed run left %v (%v)", ents, err)
	}
	for _, f := range ents {
		if err := os.Remove(filepath.Join(dir, f.Name())); err != nil {
			t.Fatal(err)
		}
	}
	failed, _ := v.repo.Get(context.Background(), j.ID)
	plan, err := e.RetryPlan(context.Background(), failed)
	if err != nil {
		t.Fatal(err)
	}
	total := len(sortedIDs(rel))
	if !plan.Full() || plan.Total != total || plan.Download() != total {
		t.Fatalf("plan = %+v, want a full download of %d", plan, total)
	}
	if !strings.Contains(plan.Text(), "all ") {
		t.Fatalf("text = %q", plan.Text())
	}
}
