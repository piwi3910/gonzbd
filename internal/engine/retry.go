package engine

import (
	"context"
	"errors"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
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

// RetryPlan says what a retry of the failed job j would do right now, before
// it is queued (GONZBD-212): how many of the NZB's articles the earlier run's
// partial files still back, which are kept, and how many would be fetched
// again. Kept is 0 when the files are gone or no longer match their
// checkpoints: the retry then downloads the whole job. It reads the
// checkpoints and the files the way loadCheckpoints will and changes nothing.
func (e *Engine) RetryPlan(ctx context.Context, j job.Job) (job.RetryPlan, error) {
	if j.Kind == job.KindHTTP || j.Kind == job.KindDebrid || j.Kind == job.KindRemote || j.Kind == job.KindTorrent {
		return job.RetryPlan{}, nil // a retry resumes from the chunks on disk, or starts over; there are no articles
	}
	data, err := e.o.Jobs.NZB(ctx, j.ID)
	if err != nil {
		return job.RetryPlan{}, err
	}
	if len(data) == 0 {
		return job.RetryPlan{}, errors.New("job has no NZB")
	}
	docs, err := nzb.OpenBytes(j.Name+".nzb", data)
	if err != nil {
		return job.RetryPlan{}, fmt.Errorf("parse NZB: %w", err)
	}
	r := &jobRun{e: e, j: j, dir: e.jobDir(j.ID)}
	plan := job.RetryPlan{}
	for _, lf := range Layout(docs) {
		fs := newFileState(len(r.files), lf.Name, lf.File)
		fs.segs = make([]*segState, len(lf.File.Segments)) // only their number is read
		r.files = append(r.files, fs)
		plan.Total += len(fs.segs)
	}
	rows, err := e.o.Store.Read().QueryContext(ctx,
		`SELECT idx, name, size, total_segments, bitmap FROM download_files WHERE job_id = ?`, j.ID)
	if err != nil {
		return plan, fmt.Errorf("load checkpoints: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c ckptRow
		if err := rows.Scan(&c.idx, &c.name, &c.size, &c.total, &c.bitmap); err != nil {
			return plan, fmt.Errorf("load checkpoints: %w", err)
		}
		if r.validate(c) != "" {
			continue
		}
		for i := range r.files[c.idx].segs {
			if bitSet(c.bitmap, i) {
				plan.Kept++
			}
		}
	}
	return plan, rows.Err()
}
