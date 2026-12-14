package engine

import (
	"context"
	"fmt"
)

// noteRetry says on the job how a retry starts (GONZBD-182): with the articles
// the failed run already wrote kept and only the others fetched, again from
// every server, or, when the partial files are gone or no longer match their
// checkpoints, with the whole job. The checkpoints decide; loadCheckpoints has
// already dropped the ones the files on disk do not back. Only the first start
// after a retry says it, not a later restart.
func (r *jobRun) noteRetry(ctx context.Context) {
	retried, err := r.e.o.Jobs.WasRetried(ctx, r.j.ID)
	if err != nil || !retried {
		return
	}
	kept := 0
	for _, fs := range r.files {
		kept += fs.nDone
	}
	text := fmt.Sprintf("Retry: the earlier partial files are gone or unusable, so all %d articles download again", r.total)
	if kept > 0 {
		text = fmt.Sprintf("Retry: %d of %d articles are kept from the earlier run; the other %d are fetched again from every server", kept, r.total, r.total-kept)
	}
	r.e.log.Info("engine: retry", "job", r.j.ID, "kept", kept, "total", r.total)
	if err := r.e.o.Jobs.Note(ctx, r.j.ID, text); err != nil {
		r.e.log.Warn("engine: cannot note the retry", "job", r.j.ID, "err", err)
	}
}
