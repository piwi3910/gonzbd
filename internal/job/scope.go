package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/piwi3910/gonzo/internal/owner"
)

// The ownership filter (GONZBD-241, GONZBD-ADR-20). A context carries the actor of a request
// (package owner); when the actor is scoped (the user role, a per-app key a user owns), the Repo
// shows and changes only the jobs that actor owns. The filter lives here, in the store layer, so
// no handler can forget it: Get, List, Count and every listing add the owner to their query, and
// every method that acts on a job by id first checks that the job is visible, answering
// ErrNotFound for another owner's job exactly as for one that does not exist.
//
// The engine and the background workers run with a context without an actor, which is not
// scoped, so they see every job.
//
// TestRepoMethodsDeclareScope keeps this honest: every exported method of Repo that takes a
// context is listed there as scoped or as exempt (with the reason), so a new method cannot skip
// the filter silently.

// ownerCond is the SQL condition (with a leading " AND ") that limits a query on jobs to the
// scope of ctx; empty when ctx is not scoped.
func ownerCond(ctx context.Context) (string, []any) { return owner.Cond(ctx) }

// scopeFilter forces the owner of a scoped ctx onto f.
func scopeFilter(ctx context.Context, f ListFilter) ListFilter {
	if id, scoped := owner.Scope(ctx); scoped {
		f.Owner = &id
	}
	return f
}

// visible reports whether the job is visible to ctx: it exists and, for a scoped ctx, is owned
// by the actor. It returns ErrNotFound otherwise.
func (r *Repo) visible(ctx context.Context, id string) error {
	return visibleIn(ctx, r.s.Read(), id)
}

type queryer interface {
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

func visibleIn(ctx context.Context, q queryer, id string) error {
	oid, scoped := owner.Scope(ctx)
	if !scoped {
		return nil
	}
	var n int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM jobs WHERE id = ? AND owner_id = ?`, id, oid).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("job: ownership of %s: %w", id, err)
	}
	return nil
}

// visibleAll keeps, of ids, those visible to ctx (all of them when ctx is not scoped).
func (r *Repo) visibleAll(ctx context.Context, ids []string) ([]string, error) {
	oid, scoped := owner.Scope(ctx)
	if !scoped || len(ids) == 0 {
		return ids, nil
	}
	own := map[string]bool{}
	err := inChunks(ids, func(marks string, args []any) error {
		rows, err := r.s.Read().QueryContext(ctx, `SELECT id FROM jobs WHERE owner_id = ? AND id IN (`+marks+`)`, append([]any{oid}, args...)...)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			own[id] = true
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("job: ownership: %w", err)
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if own[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

// Owners lists the distinct owners of the jobs visible to ctx, the system (0) first: the choices
// of the owner filter an admin sees. A scoped actor has at most itself.
func (r *Repo) Owners(ctx context.Context) ([]int64, error) {
	cond, args := ownerCond(ctx)
	//nolint:gosec // cond is a fixed fragment with a ? placeholder; the value is bound
	rows, err := r.s.Read().QueryContext(ctx, `SELECT DISTINCT owner_id FROM jobs WHERE 1 = 1`+cond+` ORDER BY owner_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("job: owners: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("job: owners: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// Kinds lists the distinct source kinds of the jobs visible to ctx, in the order of AllKinds: the
// protocols the filter of the queue and the history can offer because they have jobs.
func (r *Repo) Kinds(ctx context.Context) ([]Kind, error) {
	cond, args := ownerCond(ctx)
	//nolint:gosec // cond is a fixed fragment with a ? placeholder; the value is bound
	rows, err := r.s.Read().QueryContext(ctx, `SELECT DISTINCT kind FROM jobs WHERE 1 = 1`+cond, args...)
	if err != nil {
		return nil, fmt.Errorf("job: kinds: %w", err)
	}
	defer func() { _ = rows.Close() }()
	have := map[Kind]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, fmt.Errorf("job: kinds: %w", err)
		}
		have[Kind(k)] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []Kind
	for _, k := range AllKinds {
		if have[k] {
			out = append(out, k)
		}
	}
	return out, nil
}

// OwnerOf returns the owner of a job, whatever the scope of ctx: the event stream and the push
// notifications decide who may be told about a job with it. ok is false for an unknown job.
func (r *Repo) OwnerOf(ctx context.Context, id string) (ownerID int64, ok bool) {
	err := r.s.Read().QueryRowContext(ctx, `SELECT owner_id FROM jobs WHERE id = ?`, id).Scan(&ownerID)
	return ownerID, err == nil
}

// Visible reports whether the job exists and is visible to ctx (see the scope above).
func (r *Repo) Visible(ctx context.Context, id string) bool { return r.visible(ctx, id) == nil }

// ReleaseOwner gives the jobs of a user that is deleted to the system.
func (r *Repo) ReleaseOwner(ctx context.Context, userID int64) error {
	return r.s.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET owner_id = 0 WHERE owner_id = ?`, userID)
		return err
	})
}
