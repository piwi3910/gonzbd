package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	nzbdoc "github.com/piwi3910/gonzo/internal/nzb"
	"github.com/piwi3910/gonzo/internal/owner"
)

// CreateFetching durably records a job whose NZB is still to be fetched. It
// is created in the fetching_nzb state with no NZB; CompleteFetch or
// Transition(Failed) ends that state.
func (r *Repo) CreateFetching(ctx context.Context, n NewJob) (Job, error) {
	if err := r.admitKinds(ctx, n.Kind); err != nil {
		return Job{}, err
	}
	id, err := newID()
	if err != nil {
		return Job{}, err
	}
	now := r.now().UTC()
	j := Job{
		ID: id, Name: n.Name, Category: n.Category, Priority: n.Priority,
		State: FetchingNZB, Password: n.Password, CreatedAt: now, UpdatedAt: now, OwnerID: owner.From(ctx).ID,
	}
	j.applyIntake(n)
	mode := r.placementMode(ctx)
	err = r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
		pos, err := placeTx(ctx, tx, mode, j.Priority, 0, "")
		if err != nil {
			return err
		}
		if err := insertJob(ctx, tx, j, pos, nil, n.Client, n.Origin); err != nil {
			return err
		}
		for _, h := range [][2]string{{"", string(Submitted)}, {string(Submitted), string(FetchingNZB)}} {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, '', ?)`,
				j.ID, h[0], h[1], ts(now)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Job{}, fmt.Errorf("job: create fetching: %w", err)
	}
	r.changed(ctx, id)
	return j, nil
}

// CompleteFetch stores the fetched NZB on a fetching_nzb job and queues it,
// in one transaction. A non-empty name replaces the job's name.
func (r *Repo) CompleteFetch(ctx context.Context, id, name string, nzb []byte, bytes int64, hash string) error {
	return r.CompleteFetchTo(ctx, id, name, nzb, bytes, hash, false)
}

// CompleteFetchTo is CompleteFetch with the choice of recording the job as
// paused instead of queued (startPaused), so it does not start by itself.
func (r *Repo) CompleteFetchTo(ctx context.Context, id, name string, nzb []byte, bytes int64, hash string, startPaused bool) error {
	return r.CompleteFetchWith(ctx, id, name, nzb, bytes, hash, startPaused, nil)
}

// CompleteFetchWith is CompleteFetchTo for a fetched NZB that duplicates
// another job: dup, when not nil, is recorded and its action applied in the
// same transaction (GONZBD-181).
func (r *Repo) CompleteFetchWith(ctx context.Context, id, name string, nzb []byte, bytes int64, hash string, startPaused bool, dup *Dup) error {
	blob, err := compress(nzb)
	if err != nil {
		return fmt.Errorf("job: compress nzb: %w", err)
	}
	mode := r.placementMode(ctx)
	err = r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
		var cur string
		var prio int
		err := tx.QueryRowContext(ctx, `SELECT state, priority FROM jobs WHERE id = ?`, id).Scan(&cur, &prio)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if State(cur) != FetchingNZB {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, cur, Queued)
		}
		now := ts(r.now())
		to := Queued
		if startPaused {
			to = Paused
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE jobs SET bytes = ?, nzb_hash = ?, post_date = ?, name = CASE WHEN ? != '' THEN ? ELSE name END,
			                 state = ?, explanation = '', reason_code = ?, updated_at = ? WHERE id = ?`,
			bytes, hash, nzbdoc.NewestDate(nzb), name, name, string(to), startPausedCode(startPaused), now, id); err != nil {
			return err
		}
		if err := storeNZB(ctx, tx, id, blob); err != nil {
			return err
		}
		if mode == PlaceSize {
			// The size was unknown when the job was recorded: place it by size now.
			pos, err := placeTx(ctx, tx, mode, prio, bytes, id)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE jobs SET position = ? WHERE id = ?`, pos, id); err != nil {
				return err
			}
		}
		steps := [][2]string{{cur, string(Queued)}}
		if startPaused {
			steps = append(steps, [2]string{string(Queued), string(Paused)})
		}
		for _, h := range steps {
			if _, err = tx.ExecContext(ctx,
				`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, '', ?)`,
				id, h[0], h[1], now); err != nil {
				return err
			}
		}
		if dup != nil {
			return r.applyDupTx(ctx, tx, id, *dup)
		}
		return nil
	})
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}

// FindDuplicate returns the oldest job that counts as the same download as
// one with the given NZB hash, or with the given name and size: any job that
// is not failed or cancelled (so every queued, active and completed job still
// in the database). A zero size and an empty hash never match. skipID, when
// set, is left out of the search.
func (r *Repo) FindDuplicate(ctx context.Context, hash, name string, bytes int64, skipID string) (Job, bool, error) {
	cond, cargs := ownerCond(ctx)
	j, err := scanJob(r.s.Read().QueryRowContext(ctx,
		`SELECT `+jobCols+` FROM jobs
		 WHERE state NOT IN ('failed', 'cancelled') AND id != ?
		   AND ((? != '' AND nzb_hash = ?) OR (? > 0 AND bytes = ? AND name = ? COLLATE NOCASE))`+cond+`
		 ORDER BY created_at, id LIMIT 1`,
		append([]any{skipID, hash, hash, bytes, bytes, name}, cargs...)...))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("job: find duplicate: %w", err)
	}
	return j, true, nil
}

// reassignSQL is fixed at init: its placeholders depend only on QueueStates.
var reassignSQL = strings.Join([]string{
	`UPDATE jobs SET category = ?, output_dir = ?, post_process = ? WHERE category = ? COLLATE NOCASE AND state IN (`,
	strings.TrimSuffix(strings.Repeat(`?,`, len(QueueStates)), `,`),
	`)`,
}, "")

// ReassignCategory moves every queued or active job of category from to
// category to, recording the new category's destination and post-processing
// level on them. It returns how many jobs it moved.
func (r *Repo) ReassignCategory(ctx context.Context, from, to, outputDir string, postProcess int) (int, error) {
	n := 0
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		args := []any{to, outputDir, postProcess, from}
		for _, s := range QueueStates {
			args = append(args, string(s))
		}
		res, err := tx.ExecContext(ctx, reassignSQL, args...)
		if err != nil {
			return err
		}
		c, _ := res.RowsAffected()
		n = int(c)
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("job: reassign category: %w", err)
	}
	return n, nil
}

// Candidate is the part of a job that duplicate detection compares.
type Candidate struct {
	ID, Name, Category, Hash string
	State                    State
	Bytes                    int64
	UpdatedAt                time.Time
}

// DuplicateCandidates returns every job that counts for duplicate detection
// (not failed or cancelled), newest first. It reads only the columns
// detection needs, never the NZB blobs.
func (r *Repo) DuplicateCandidates(ctx context.Context) ([]Candidate, error) {
	cond, cargs := ownerCond(ctx)
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT id, name, category, state, bytes, nzb_hash, updated_at FROM jobs
		 WHERE state NOT IN ('failed', 'cancelled')`+cond+` ORDER BY updated_at DESC, id`, cargs...)
	if err != nil {
		return nil, fmt.Errorf("job: duplicate candidates: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Candidate
	for rows.Next() {
		var c Candidate
		var state, updated string
		if err := rows.Scan(&c.ID, &c.Name, &c.Category, &state, &c.Bytes, &c.Hash, &updated); err != nil {
			return nil, err
		}
		c.State = State(state)
		if c.UpdatedAt, err = time.Parse(timeFmt, updated); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
