package engine

import (
	"runtime"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestManyFilesCheckpointSyncsOnce: a job of many small files is made durable
// with one syncfs at its final checkpoint, not an fsync per file; the output
// is complete either way. Fails if: the engine goes back to one fsync per file
// for a checkpoint of syncfsMinFiles files or more (on Linux), or loses a file
// when it falls back.
func TestManyFilesCheckpointSyncsOnce(t *testing.T) {
	v := newEnv(t)
	rel := slowRelease(31, 3*syncfsMinFiles, 2)
	oneServer(v, t, rel, nntptest.Options{}, 4)
	j := v.submit("many", rel)
	e := v.engine(nil)
	v.start(e)
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s: %s", d.State, d.Explanation)
	}
	checkOutput(t, outputPath(t, v, j.ID), rel)
	if runtime.GOOS == "linux" && e.syncfsCalls.Load() == 0 {
		t.Fatal("no checkpoint was made durable with syncfs")
	}
}
