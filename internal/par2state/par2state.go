// Package par2state records what the download engine learned about a job's
// PAR2 set, so the post-processing stages can act on it without re-reading
// files: the engine writes it during download (inline verification), the
// verify and repair stages read it.
package par2state

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// State is a job's PAR2 state.
type State struct {
	HasPar2           bool // the NZB contains a PAR2 set
	InlineComplete    bool // every input slice was CRC-verified inline during download
	TotalBlocks       int  // input slices in the set
	BadBlocks         int  // slices found missing or damaged inline
	RecoveryAvailable int  // recovery slices listed in the NZB
	RecoveryFetched   int  // recovery slices downloaded so far
	UpdatedAt         time.Time
}

// Healthy reports whether the inline verification proved every slice good,
// so no verify pass over the files is needed.
func (s State) Healthy() bool { return s.HasPar2 && s.InlineComplete && s.BadBlocks == 0 }

// ErrNotFound is returned by Load when nothing was recorded for the job.
var ErrNotFound = errors.New("par2state: no PAR2 state for job")

// Repo reads and writes job PAR2 state.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

// Save upserts the job's state.
func (r *Repo) Save(ctx context.Context, jobID string, s State) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO job_par2(job_id, has_par2, inline_complete, total_blocks, bad_blocks, recovery_available, recovery_fetched, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(job_id) DO UPDATE SET has_par2 = excluded.has_par2, inline_complete = excluded.inline_complete,
 total_blocks = excluded.total_blocks, bad_blocks = excluded.bad_blocks, recovery_available = excluded.recovery_available,
 recovery_fetched = excluded.recovery_fetched, updated_at = excluded.updated_at`,
			jobID, s.HasPar2, s.InlineComplete, s.TotalBlocks, s.BadBlocks, s.RecoveryAvailable, s.RecoveryFetched,
			time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}

// Load returns the job's state, or ErrNotFound.
func (r *Repo) Load(ctx context.Context, jobID string) (State, error) {
	var s State
	var at string
	err := r.st.Read().QueryRowContext(ctx, `SELECT has_par2, inline_complete, total_blocks, bad_blocks, recovery_available, recovery_fetched, updated_at
FROM job_par2 WHERE job_id = ?`, jobID).Scan(&s.HasPar2, &s.InlineComplete, &s.TotalBlocks, &s.BadBlocks, &s.RecoveryAvailable, &s.RecoveryFetched, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return State{}, ErrNotFound
	}
	if err != nil {
		return State{}, err
	}
	s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, at)
	return s, nil
}
