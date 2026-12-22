// Package par2state records what the download engine learned about a job's
// PAR2 set, so the post-processing stages can act on it without re-reading
// files: the engine writes it during download (inline verification), the
// verify and repair stages read it.
package par2state

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/par2"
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
	// Inline is the per-slice status the inline verification ended with. It is
	// kept in memory only, next to the row, so that the repair can skip the
	// full verify of a damaged set: nil after a restart, then a verify pass
	// decides what is bad.
	Inline *par2.InlineReport
}

// Healthy reports whether the inline verification proved every slice good,
// so no verify pass over the files is needed.
func (s State) Healthy() bool { return s.HasPar2 && s.InlineComplete && s.BadBlocks == 0 }

// ErrNotFound is returned by Load when nothing was recorded for the job.
var ErrNotFound = errors.New("par2state: no PAR2 state for job")

// maxInline bounds the inline reports kept in memory; the oldest go first.
const maxInline = 64

// Repo reads and writes job PAR2 state.
type Repo struct {
	st *store.Store

	mu     sync.Mutex
	inline map[string]*par2.InlineReport
	order  []string
}

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st, inline: map[string]*par2.InlineReport{}} }

func (r *Repo) keepInline(jobID string, rep *par2.InlineReport) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.inline[jobID]; !ok {
		r.order = append(r.order, jobID)
		for len(r.order) > maxInline {
			delete(r.inline, r.order[0])
			r.order = r.order[1:]
		}
	}
	r.inline[jobID] = rep
}

// TakeInline returns the inline report of the job and forgets it: the repair
// uses it once, and a retry verifies from scratch.
func (r *Repo) TakeInline(jobID string) *par2.InlineReport {
	r.mu.Lock()
	defer r.mu.Unlock()
	rep := r.inline[jobID]
	delete(r.inline, jobID)
	return rep
}

// Save upserts the job's state.
func (r *Repo) Save(ctx context.Context, jobID string, s State) error {
	if s.Inline != nil {
		r.keepInline(jobID, s.Inline)
	} else {
		r.TakeInline(jobID) // a newer state without a report replaces an older one with it
	}
	// A healthy state is the hint that lets the verify stage skip the full
	// verify, and the engine saves it between the last article and the final
	// flush: it commits lazily (store.TxLazy) so that step does not wait for a
	// log fsync. A lost row reads as no state, which means a full verify. Any
	// other state stays an ordinary commit: a lost one could leave an older
	// healthy row of an earlier attempt in force.
	write := r.st.Tx
	if s.Healthy() {
		write = r.st.TxLazy
	}
	return write(ctx, func(tx *sql.Tx) error {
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
	r.mu.Lock()
	s.Inline = r.inline[jobID]
	r.mu.Unlock()
	return s, nil
}
