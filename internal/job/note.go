package job

import (
	"context"
	"database/sql"
	"fmt"
)

// Note replaces the explanation of a job in a state that does not need one,
// without a state change or a history row, and tells the observers. The engine
// uses it to say how a retry starts. The next transition sets the explanation
// again.
func (r *Repo) Note(ctx context.Context, id, text string) error {
	var n int64
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE jobs SET explanation = ? WHERE id = ? AND state NOT IN ('failed', 'waiting_for_space', 'paused')`, text, id)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	if err != nil {
		return fmt.Errorf("job: note %s: %w", id, err)
	}
	if n > 0 {
		r.changed(ctx, id)
	}
	return nil
}

// WasRetried reports whether the job's latest start of work followed a retry:
// its last two transitions are failed -> queued and queued -> downloading.
func (r *Repo) WasRetried(ctx context.Context, id string) (bool, error) {
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT from_state, to_state FROM job_history WHERE job_id = ? ORDER BY seq DESC LIMIT 2`, id)
	if err != nil {
		return false, fmt.Errorf("job: was retried %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	var pairs [][2]string
	for rows.Next() {
		var p [2]string
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			return false, err
		}
		pairs = append(pairs, p)
	}
	return len(pairs) == 2 && pairs[0] == [2]string{"queued", "downloading"} && pairs[1] == [2]string{"failed", "queued"}, rows.Err()
}
