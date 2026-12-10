package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// errPublishInterrupted means the engine shut down while a publish waited for
// space in CompleteDir. The job stays in waiting_for_space with its data.
var errPublishInterrupted = errors.New("engine: publish interrupted while waiting for space")

// publish moves a downloaded job into CompleteDir (M1: no post-processing).
//
// On one filesystem the job directory is renamed, which copies nothing. On
// another it is staged inside CompleteDir, validated and renamed there; see
// storage.Publish. The destination is recorded just before the final rename,
// so startup reconciliation can tell a finished publish from one that never
// ran. The job's directory in IncompleteDir is removed only after a
// successful cross-filesystem publish; on any failure it is left untouched
// so the job can be retried.
//
// ctx carries the database writes; runCtx ends when the engine shuts down and
// interrupts a wait for free space.
func (e *Engine) publish(ctx, runCtx context.Context, j job.Job) error {
	if err := e.o.Jobs.Transition(ctx, j.ID, job.Finalizing, ""); err != nil {
		return err
	}
	src, err := storage.JobDir(e.o.IncompleteDir, j.ID)
	if err != nil {
		return err
	}
	opts := e.o.Publish
	if err := ensureDir(e.o.CompleteDir); err != nil {
		return err
	}
	sameFS := opts.SameFS
	if sameFS == nil {
		sameFS = storage.SameFilesystem
	}
	same, err := sameFS(src, e.o.CompleteDir)
	if err != nil {
		return err
	}
	if !same {
		if err := e.waitCompleteSpace(ctx, runCtx, j, src); err != nil {
			return err
		}
	}
	opts.BeforeCommit = func(dest string) error {
		return e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE jobs SET output_path = ? WHERE id = ?`, dest, j.ID)
			return err
		})
	}
	if _, err := storage.Publish(ctx, src, e.o.CompleteDir, storage.SafeName(j.Name, j.ID), opts); err != nil {
		return err
	}
	if !same {
		// Only now, with the output validated and renamed into place, is the
		// source no longer needed.
		if err := storage.RemoveJobDir(e.o.IncompleteDir, j.ID); err != nil {
			e.log.Warn("engine: removing published job data", "job", j.ID, "err", err)
		}
	}
	if err := e.deleteCheckpoints(ctx, j.ID); err != nil {
		e.log.Warn("engine: deleting checkpoints", "job", j.ID, "err", err)
	}
	return e.o.Jobs.Transition(ctx, j.ID, job.Completed, "")
}

// waitCompleteSpace blocks a cross-filesystem publish until CompleteDir has
// room for the job's data plus the MinFreeComplete floor. While it waits the
// job is in waiting_for_space; nothing is deleted.
func (e *Engine) waitCompleteSpace(ctx, runCtx context.Context, j job.Job, src string) error {
	need, err := storage.TreeSize(src)
	if err != nil {
		return err
	}
	need += max(e.o.MinFreeComplete, 0)
	waiting := false
	for {
		free, ferr := e.space.free(e.o.CompleteDir)
		if ferr != nil || int64(min(free, 1<<62)) >= need { //nolint:gosec // clamped
			break // enough room, or unmeasurable: let the copy try
		}
		if !waiting {
			why := fmt.Sprintf("only %s free on %s, need %s to copy the output; waiting",
				storage.FormatBytes(free), e.o.CompleteDir, storage.FormatBytes(uint64(need))) //nolint:gosec // non-negative
			if err := e.o.Jobs.Transition(ctx, j.ID, job.WaitingForSpace, why); err != nil {
				return err
			}
			waiting = true
		}
		t := time.NewTimer(e.spaceInterval())
		select {
		case <-t.C:
		case <-runCtx.Done():
			t.Stop()
			return errPublishInterrupted
		}
	}
	if waiting {
		return e.o.Jobs.Transition(ctx, j.ID, job.Finalizing, "")
	}
	return nil
}

func ensureDir(p string) error {
	return os.MkdirAll(p, 0o755) //nolint:gosec // output must be readable by other tools
}
