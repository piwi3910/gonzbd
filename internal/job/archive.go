package job

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ManualCompletion is the explanation a job marked completed by hand keeps.
const ManualCompletion = "Marked as completed by hand"

// markCompletedTx turns a failed job into a completed one, as the user's
// word that its output is fine (GONZBD-189). The job's files and its
// recorded output path stay as they are: nothing moves or goes. The
// transition is recorded in the job's history like any other. A job that
// duplicated this one as a backup is cancelled, since the original now counts
// as done.
func (r *Repo) markCompletedTx(ctx context.Context, tx *sql.Tx, id string) error {
	now := ts(r.now())
	if _, err := tx.ExecContext(ctx,
		`UPDATE jobs SET state = 'completed', explanation = ?, updated_at = ?, failure_code = '', reason_code = '', reason_params = '', archived_at = '',
		   manual_completed_at = ?, notify_on_completion = 1 WHERE id = ? AND state = 'failed'`,
		ManualCompletion, now, now, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, 'failed', 'completed', ?, ?)`,
		id, ManualCompletion, now); err != nil {
		return err
	}
	_, err := r.settleBackupsTx(ctx, tx, id, Completed)
	return err
}

// setArchivedTx moves a terminal job into the archive or back. The job's
// last update stays, so it keeps its place in the archive's order.
func (r *Repo) setArchivedTx(ctx context.Context, tx *sql.Tx, id string, on bool) error {
	at := ""
	if on {
		at = ts(r.now())
	}
	_, err := tx.ExecContext(ctx, `UPDATE jobs SET archived_at = ? WHERE id = ?`, at, id)
	return err
}

// ArchiveBefore moves every terminal job last updated before t that is not
// archived yet into the archive, and returns how many moved. It changes
// nothing on disk.
func (r *Repo) ArchiveBefore(ctx context.Context, t time.Time) (int, error) {
	var n int
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE jobs SET archived_at = ? WHERE archived_at = '' AND updated_at < ?
			   AND state IN ('completed','failed','cancelled')`, ts(r.now()), t.UTC().Format(boundFmt))
		if err != nil {
			return err
		}
		c, err := res.RowsAffected()
		n = int(c)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("job: archive: %w", err)
	}
	return n, nil
}
