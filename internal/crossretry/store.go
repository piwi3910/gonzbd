package crossretry

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// States of an Attempt.
const (
	StateSearching = "searching" // claimed; the search is running
	StateAdded     = "added"     // a release was found and added as a new job
	StateNoMatch   = "no_match"  // nothing was added; Code says why
	StateError     = "error"     // the search or the add failed; Code says why
)

// Attempt is the record of looking for one failed job in one protocol.
type Attempt struct {
	JobID  string         `json:"job_id"`
	Target string         `json:"target"`
	State  string         `json:"state"`
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
	// NewJobID is the job that was added; empty when none was or it was deleted since.
	NewJobID string `json:"new_job_id,omitempty"`
	// Title is the release that was added.
	Title string    `json:"title,omitempty"`
	At    time.Time `json:"at"`
}

// Attempts keeps the attempts. A row per failed job and target protocol is what makes the search
// run at most once for each.
type Attempts struct {
	st  *store.Store
	now func() time.Time
}

// NewAttempts returns the attempts kept in st.
func NewAttempts(st *store.Store) *Attempts { return &Attempts{st: st, now: time.Now} }

// Claim records that the search of jobID in target starts. It reports false when one was claimed
// before, whatever became of it: the search never runs twice.
func (a *Attempts) Claim(ctx context.Context, jobID, target string) (bool, error) {
	var claimed bool
	err := a.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO cross_retry(job_id, target, state, created_at, job_name, job_kind)
			VALUES (?, ?, ?, ?, COALESCE((SELECT name FROM jobs WHERE id = ?), ''), COALESCE((SELECT kind FROM jobs WHERE id = ?), 'nzb'))`,
			jobID, target, StateSearching, a.now().Unix(), jobID, jobID)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		claimed = n > 0
		return err
	})
	return claimed, err
}

// Finish records the outcome of a claimed search.
func (a *Attempts) Finish(ctx context.Context, jobID, target, state, code string, params map[string]any, newJobID, title string) error {
	b, err := json.Marshal(params)
	if err != nil || params == nil {
		b = []byte("{}")
	}
	var nj any
	if newJobID != "" {
		nj = newJobID
	}
	return a.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE cross_retry SET state = ?, code = ?, params = ?, new_job_id = ?, title = ?,
			new_name = COALESCE((SELECT name FROM jobs WHERE id = ?), ''), new_kind = COALESCE((SELECT kind FROM jobs WHERE id = ?), '')
			WHERE job_id = ? AND target = ?`,
			state, code, string(b), nj, title, nj, nj, jobID, target)
		return err
	})
}

// Interrupted marks the searches a stop left running as failed, so each reads as what happened and is
// not tried again.
func (a *Attempts) Interrupted(ctx context.Context) error {
	return a.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE cross_retry SET state = ?, code = ? WHERE state = ?`, StateError, CodeInterrupted, StateSearching)
		return err
	})
}

// Added counts the releases added for jobID.
func (a *Attempts) Added(ctx context.Context, jobID string) (int, error) {
	var n int
	err := a.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM cross_retry WHERE job_id = ? AND state = ?`, jobID, StateAdded).Scan(&n)
	return n, err
}

// For lists the attempts made for failed job jobID, oldest first.
func (a *Attempts) For(ctx context.Context, jobID string) ([]Attempt, error) {
	rows, err := a.st.Read().QueryContext(ctx, `SELECT job_id, target, state, code, params, COALESCE(new_job_id, ''), title, created_at
		FROM cross_retry WHERE job_id = ? ORDER BY created_at, target`, jobID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Attempt{}
	for rows.Next() {
		var x Attempt
		var params string
		var at int64
		if err := rows.Scan(&x.JobID, &x.Target, &x.State, &x.Code, &params, &x.NewJobID, &x.Title, &at); err != nil {
			return nil, err
		}
		if params != "" && params != "{}" {
			_ = json.Unmarshal([]byte(params), &x.Params)
		}
		x.At = time.Unix(at, 0).UTC()
		out = append(out, x)
	}
	return out, rows.Err()
}

// RetryOf returns the attempt that added job newJobID: the failed job it replaces. ok is false for a
// job that was not added this way.
func (a *Attempts) RetryOf(ctx context.Context, newJobID string) (Attempt, bool, error) {
	var x Attempt
	var params string
	var at int64
	err := a.st.Read().QueryRowContext(ctx, `SELECT job_id, target, state, code, params, new_job_id, title, created_at
		FROM cross_retry WHERE new_job_id = ?`, newJobID).Scan(&x.JobID, &x.Target, &x.State, &x.Code, &params, &x.NewJobID, &x.Title, &at)
	if err == sql.ErrNoRows {
		return Attempt{}, false, nil
	}
	if err != nil {
		return Attempt{}, false, err
	}
	if params != "" && params != "{}" {
		_ = json.Unmarshal([]byte(params), &x.Params)
	}
	x.At = time.Unix(at, 0).UTC()
	return x, true, nil
}
