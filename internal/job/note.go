package job

import (
	"context"
	"database/sql"
	"fmt"
)

// RetryPlan is what a retry of a failed job would do: of Total articles, Kept
// are backed by the earlier run's files and the rest are fetched again. Kept
// is 0 when the whole job downloads again (GONZBD-212).
type RetryPlan struct {
	Kept  int
	Total int
}

// Download is how many articles the retry fetches.
func (p RetryPlan) Download() int { return p.Total - p.Kept }

// Full reports whether the retry downloads the whole job again.
func (p RetryPlan) Full() bool { return p.Kept == 0 }

// Text says what the retry does in a sentence, for a toast or a reply.
func (p RetryPlan) Text() string {
	if p.Full() {
		return fmt.Sprintf("The earlier files are gone or unusable, so all %d articles download again.", p.Total)
	}
	return fmt.Sprintf("%d of %d articles are kept; %d will download.", p.Kept, p.Total, p.Download())
}

// Note replaces the explanation of a job in a state that does not need one,
// without a state change or a history row, and tells the observers. The engine
// uses it to say how a retry starts. The next transition sets the explanation
// again.
func (r *Repo) Note(ctx context.Context, id, text string) error {
	var n int64
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		cond, cargs := ownerCond(ctx)
		//nolint:gosec // cond is a fixed fragment with a ? placeholder; the values are bound
		res, err := tx.ExecContext(ctx,
			`UPDATE jobs SET explanation = ? WHERE id = ? AND state NOT IN ('failed', 'waiting_for_space', 'paused')`+cond, append([]any{text, id}, cargs...)...)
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
	if err := r.visible(ctx, id); err != nil {
		return false, err
	}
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
