package engine

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestReconcileLeavesPostProcessingJobsToPipeline fails if Reconcile requeues
// verifying/repairing/extracting jobs while a post-processing pipeline is
// configured to re-run them.
func TestReconcileLeavesPostProcessingJobsToPipeline(t *testing.T) {
	v := newEnv(t)
	ver := v.seed("ver", true, job.Queued, job.Downloading, job.Verifying)
	v.mkdata(ver.ID)
	ext := v.seed("ext", true, job.Queued, job.Downloading, job.Verifying, job.Extracting)
	v.mkdata(ext.ID)
	dl := v.seed("dl", true, job.Queued, job.Downloading)
	v.mkdata(dl.ID)
	if _, err := v.engine(func(o *Options) { o.PostProcessReconciles = true }).Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if v.state(ver.ID).State != job.Verifying || v.state(ext.ID).State != job.Extracting || v.state(dl.ID).State != job.Queued {
		t.Fatalf("states: %s %s %s", v.state(ver.ID).State, v.state(ext.ID).State, v.state(dl.ID).State)
	}
}

// TestReconcileKeepsInterruptedFinalizeOutOfFailed fails if Reconcile sends a
// finalizing job whose publish never ran through failed on its way back to the
// queue: the API is already listening during startup, and a client that
// polls it reports a job it saw failed (reason system.interrupted) as failed
// for good, although the job went on to complete.
func TestReconcileKeepsInterruptedFinalizeOutOfFailed(t *testing.T) {
	v := newEnv(t)
	fin := v.seed("fin", true, job.Queued, job.Downloading, job.Finalizing)
	v.mkdata(fin.ID)
	gone := v.seed("gone", true, job.Queued, job.Downloading, job.Finalizing)
	if _, err := v.engine(func(o *Options) { o.PostProcessReconciles = true }).Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := v.state(fin.ID).State; got != job.Finalizing {
		t.Fatalf("finalizing job with its data is %s, want it left for the pipeline", got)
	}
	hist, err := v.repo.History(context.Background(), fin.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hist {
		if h.To == job.Failed {
			t.Fatalf("job passed through failed: %+v", hist)
		}
	}
	if got := v.state(gone.ID).State; got != job.Failed {
		t.Fatalf("finalizing job without data is %s, want failed", got)
	}
}
