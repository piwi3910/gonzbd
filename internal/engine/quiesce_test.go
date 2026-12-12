package engine

import (
	"context"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestQuiesce: GONZBD-137. Quiesce stops a running download after its final
// checkpoint, leaves the job downloading (as a shutdown would), keeps jobs
// from starting; after Reconcile and Unquiesce the job runs on from its
// checkpoints and completes.
// Fails if a run keeps writing after Quiesce returns, the job's state is
// changed by it, a queued job starts while quiesced, or the job cannot finish.
func TestQuiesce(t *testing.T) {
	v := newEnv(t)
	rel := bandwidthRelease(41, 12)
	oneServer(v, t, rel, nntptest.Options{}, 3)
	j := v.submit("quiesce", rel)
	e := v.engine(nil)
	e.SetBandwidthLimit(2 << 20) // slow enough to catch it running
	v.start(e)
	v.waitState(j.ID, wait, job.Downloading)
	ctx := context.Background()
	if err := e.Quiesce(ctx); err != nil {
		t.Fatal(err)
	}
	if got := v.state(j.ID); got.State != job.Downloading {
		t.Fatalf("state after Quiesce = %s, want downloading (left for Reconcile)", got.State)
	}
	e.mu.Lock()
	running := len(e.running)
	e.mu.Unlock()
	if running != 0 {
		t.Fatalf("%d runs after Quiesce", running)
	}
	other := v.submit("other", bandwidthRelease(42, 1))
	time.Sleep(600 * time.Millisecond)
	if got := v.state(other.ID); got.State != job.Queued {
		t.Fatalf("a job started while quiesced: %s", got.State)
	}
	rep, err := e.Reconcile(ctx)
	if err != nil || len(rep.Requeued) != 1 || rep.Requeued[0] != j.ID {
		t.Fatalf("reconcile: %+v %v", rep, err)
	}
	e.SetBandwidthLimit(0)
	e.Unquiesce()
	v.waitState(j.ID, 20*time.Second, job.Completed)
}
