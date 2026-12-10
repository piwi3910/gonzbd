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
