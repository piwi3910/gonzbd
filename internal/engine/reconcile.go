package engine

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/syshealth"
)

// Reconcile repairs the state a crash or shutdown left behind. Call it once
// before Run. Per job state:
//
//   - downloading: back to queued; checkpoints decide what is refetched.
//   - fetching_nzb: back to queued if the NZB was stored, else failed.
//   - verifying, repairing, extracting: no such stage exists in M1, so these
//     jobs only appear after an upgrade or downgrade. If their incomplete
//     directory exists they go back to the queue (failed, then queued, as the
//     state machine requires); otherwise they fail with an explanation. With
//     Options.PostProcessReconciles they are left for the post-processing
//     pipeline, which re-runs the interrupted stage.
//   - finalizing: completed if the publish rename already happened, requeued
//     if the data is still in IncompleteDir, failed if it is gone. With
//     Options.PostProcessReconciles a finalizing job whose data is still
//     there is left for the pipeline, which runs the publish again.
//   - completed: left alone, but listed in MissingOutput when its output path
//     is empty or gone. A job is only ever completed by the engine after the
//     rename, so this reports external damage; it never invents a completion.
//
// A published job (completed, or finalizing with its output in place) whose
// incomplete directory survived is cleaned up and listed in Cleaned.
// Directories in IncompleteDir that belong to no job are reported in Orphans
// and never deleted.
func (e *Engine) Reconcile(ctx context.Context) (ReconcileReport, error) {
	var rep ReconcileReport
	rows, err := e.o.Store.Read().QueryContext(ctx,
		`SELECT id, state, output_path, COALESCE((SELECT length(nzb) FROM job_nzbs WHERE job_id = jobs.id), 0) FROM jobs ORDER BY position, created_at, id`)
	if err != nil {
		return rep, fmt.Errorf("engine: reconcile: %w", err)
	}
	type row struct {
		id, state, out string
		nzbLen         int
	}
	var all []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.state, &r.out, &r.nzbLen); err != nil {
			_ = rows.Close()
			return rep, fmt.Errorf("engine: reconcile: %w", err)
		}
		all = append(all, r)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return rep, fmt.Errorf("engine: reconcile: %w", err)
	}
	_ = rows.Close()

	known := make(map[string]bool, len(all))
	for _, r := range all {
		known[r.id] = true
		dir := e.jobDir(r.id)
		hasDir := exists(dir)
		var err error
		switch job.State(r.state) {
		case job.Downloading:
			err = e.o.Jobs.Transition(ctx, r.id, job.Queued, "")
			rep.Requeued = append(rep.Requeued, r.id)
		case job.FetchingNZB:
			if r.nzbLen > 0 {
				err = e.o.Jobs.Transition(ctx, r.id, job.Queued, "")
				rep.Requeued = append(rep.Requeued, r.id)
			} else {
				err = e.o.Jobs.Fail(ctx, r.id, job.CodeInterrupted, "interrupted while fetching the NZB and no NZB was stored")
				rep.Failed = append(rep.Failed, r.id)
			}
		case job.Verifying, job.Repairing, job.Extracting:
			if e.archivesUnsynced(ctx, r.id, r.out) {
				err = e.requeueUnsynced(ctx, &rep, r.id, hasDir, "interrupted during "+r.state)
				break
			}
			if e.o.PostProcessReconciles {
				break
			}
			err = e.requeueOrFail(ctx, &rep, r.id, hasDir, "interrupted during "+r.state)
		case job.Finalizing:
			if e.archivesUnsynced(ctx, r.id, r.out) {
				err = e.requeueUnsynced(ctx, &rep, r.id, hasDir, "interrupted during finalizing")
			} else if r.out != "" && exists(r.out) {
				err = e.o.Jobs.Transition(ctx, r.id, job.Completed, "")
				rep.Recovered = append(rep.Recovered, r.id)
				if err == nil && hasDir {
					err = e.cleanPublished(ctx, &rep, r.id)
				}
			} else if e.o.PostProcessReconciles && hasDir {
				// The pipeline runs the publish again from the start; the
				// job never passes through failed, which a client polling
				// the API would report as a failure.
				break
			} else {
				err = e.requeueOrFail(ctx, &rep, r.id, hasDir, "interrupted during finalizing")
			}
		case job.Completed:
			if r.out == "" || !exists(r.out) {
				rep.MissingOutput = append(rep.MissingOutput, r.id)
			} else if hasDir {
				err = e.cleanPublished(ctx, &rep, r.id)
			}
		}
		if err != nil {
			return rep, fmt.Errorf("engine: reconcile job %s: %w", r.id, err)
		}
	}

	// Earlier incomplete folders (the setting changed while jobs ran) are
	// looked at too: what is in them and belongs to a job is not an orphan.
	for _, root := range e.o.Folders.IncompleteRoots() {
		entries, err := os.ReadDir(root)
		if err != nil && !os.IsNotExist(err) {
			return rep, fmt.Errorf("engine: reconcile: %w", err)
		}
		for _, en := range entries {
			// A write probe that was killed halfway leaves its file; the probe
			// files are gonzbd's own (a regular file with the probe's prefix),
			// so they are removed here instead of waiting for the next probe.
			if en.Type().IsRegular() && strings.HasPrefix(en.Name(), syshealth.ProbePrefix) {
				if os.Remove(filepath.Join(root, en.Name())) == nil {
					continue
				}
			}
			if !known[en.Name()] {
				rep.Orphans = append(rep.Orphans, filepath.Join(root, en.Name()))
			}
		}
	}
	return rep, nil
}

// cleanPublished removes the incomplete directory and download checkpoints of
// a job whose output is published: a kill between the atomic publish and
// finalize's own cleanup leaves them behind. Only that job's directory is
// touched, and only after its output was confirmed to exist.
func (e *Engine) cleanPublished(ctx context.Context, rep *ReconcileReport, id string) error {
	if err := e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM archives_unsynced WHERE job_id = ?`, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM download_files WHERE job_id = ?`, id)
		return err
	}); err != nil {
		return err
	}
	if err := e.removeJobDir(id); err != nil {
		return err
	}
	rep.Cleaned = append(rep.Cleaned, id)
	return nil
}

// archivesUnsynced reports whether the job's final checkpoint left its archive
// volumes unsynced (table archives_unsynced) and its output is not recorded
// yet: the volumes may have holes after a power loss, so the job downloads
// what its checkpoints do not record again instead of post-processing from
// them.
func (e *Engine) archivesUnsynced(ctx context.Context, id, output string) bool {
	if output != "" {
		return false
	}
	var n int
	err := e.o.Store.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM archives_unsynced WHERE job_id = ?`, id).Scan(&n)
	return err == nil && n > 0
}

// requeueUnsynced sends a job whose archives were not fsynced back to the
// queue. The checkpoint rows still record only segments that were fsynced;
// the partial output of an earlier extraction is dropped, and so is the
// marker once the job is queued: the next final checkpoint writes it again if
// it needs to.
func (e *Engine) requeueUnsynced(ctx context.Context, rep *ReconcileReport, id string, hasData bool, why string) error {
	if hasData {
		if err := os.RemoveAll(filepath.Join(e.jobDir(id), "_unpacked")); err != nil { // stages.UnpackedDir
			return err
		}
	}
	// Requeue first: a crash in between leaves a queued job with a stale marker
	// (harmless, the next final checkpoint settles it), never a job in
	// post-processing without one.
	if !hasData {
		rep.Failed = append(rep.Failed, id)
		if err := e.o.Jobs.Fail(ctx, id, job.CodeInterrupted, why+" and its downloaded data is gone"); err != nil {
			return err
		}
	} else {
		// Not through failed: a client polling the API reports a job it saw
		// failed as failed for good. waiting_for_space is the one state that
		// leads from post-processing back to the queue.
		if err := e.o.Jobs.Transition(ctx, id, job.WaitingForSpace, why+": downloading again what its checkpoints do not record, the archives were not synced"); err != nil {
			return err
		}
		if err := e.o.Jobs.Transition(ctx, id, job.Queued, ""); err != nil {
			return err
		}
		rep.Requeued = append(rep.Requeued, id)
	}
	return e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM archives_unsynced WHERE job_id = ?`, id)
		return err
	})
}

// RequeueIfArchivesUnsynced is what a retry of a failed job does before it
// post-processes the job's files again: a job whose archive volumes were not
// fsynced (see archivesUnsynced) goes back to the queue to download what its
// checkpoints do not record, and true is returned. Otherwise nothing changes.
func (e *Engine) RequeueIfArchivesUnsynced(ctx context.Context, id string) (bool, error) {
	var out string
	if err := e.o.Store.Read().QueryRowContext(ctx, `SELECT output_path FROM jobs WHERE id = ?`, id).Scan(&out); err != nil {
		return false, err
	}
	if !e.archivesUnsynced(ctx, id, out) {
		return false, nil
	}
	if err := os.RemoveAll(filepath.Join(e.jobDir(id), "_unpacked")); err != nil { // stages.UnpackedDir
		return false, err
	}
	if err := e.o.Jobs.Transition(ctx, id, job.Queued, ""); err != nil {
		return false, err
	}
	err := e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM archives_unsynced WHERE job_id = ?`, id)
		return err
	})
	if err == nil {
		e.Wake()
	}
	return true, err
}

// requeueOrFail puts an interrupted post-download job back in the queue when
// its data is still there, and fails it with an explanation when it is not.
func (e *Engine) requeueOrFail(ctx context.Context, rep *ReconcileReport, id string, hasData bool, why string) error {
	if !hasData {
		rep.Failed = append(rep.Failed, id)
		return e.o.Jobs.Fail(ctx, id, job.CodeInterrupted, why+" and its downloaded data is gone")
	}
	if err := e.o.Jobs.Fail(ctx, id, job.CodeInterrupted, why+"; requeued to resume from its data"); err != nil {
		return err
	}
	rep.Requeued = append(rep.Requeued, id)
	return e.o.Jobs.Transition(ctx, id, job.Queued, "")
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}
