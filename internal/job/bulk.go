package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/piwi3910/gonzo/internal/owner"
)

// Bulk actions (POST /api/v1/jobs/bulk).
const (
	BulkPause      = "pause"
	BulkResume     = "resume"
	BulkCancel     = "cancel"
	BulkPriority   = "priority"
	BulkCategory   = "category"
	BulkMoveTop    = "move_top"
	BulkMoveBottom = "move_bottom"
	BulkRetry      = "retry"
	// BulkMarkCompleted turns failed jobs into completed ones by hand, and
	// BulkArchive and BulkUnarchive move finished jobs into the history
	// archive and back (GONZBD-189).
	BulkMarkCompleted = "mark_completed"
	BulkArchive       = "archive"
	BulkUnarchive     = "unarchive"
)

// BulkActions lists every bulk action.
var BulkActions = []string{BulkPause, BulkResume, BulkCancel, BulkPriority, BulkCategory, BulkMoveTop, BulkMoveBottom, BulkRetry, BulkMarkCompleted, BulkArchive, BulkUnarchive}

// Reasons of a per-job bulk failure.
const (
	BulkNotFound     = "not_found"
	BulkInvalidState = "invalid_state"
)

// BulkOp is one bulk action with its argument.
type BulkOp struct {
	Action   string
	Priority int    // BulkPriority
	Category string // BulkCategory: the stored label
	// OutputDir is the destination of Category (BulkCategory).
	OutputDir string
}

// BulkResult is the outcome for one job of a bulk action.
type BulkResult struct {
	ID     string
	OK     bool
	Reason string // BulkNotFound or BulkInvalidState when !OK
	Detail string
}

// Bulk applies op to every id in one transaction: either every successful
// per-job change is committed together or, when the database fails, none is.
// A job the action does not apply to (unknown, or in a state that does not
// allow it) is reported in its result and does not stop the others. Observers
// are told about the changed jobs after the commit.
func (r *Repo) Bulk(ctx context.Context, ids []string, op BulkOp) ([]BulkResult, error) {
	res := make([]BulkResult, len(ids))
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		for i, id := range ids {
			res[i] = BulkResult{ID: id}
			if err := r.bulkOne(ctx, tx, id, op, &res[i]); err != nil {
				return err
			}
		}
		if op.Action == BulkMoveTop || op.Action == BulkMoveBottom {
			return r.bulkMove(ctx, tx, res, op.Action == BulkMoveTop)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("job: bulk %s: %w", op.Action, err)
	}
	for _, x := range res {
		if x.OK {
			r.changed(ctx, x.ID)
		}
	}
	return res, nil
}

// bulkOne applies op to one job; only database errors are returned.
func (r *Repo) bulkOne(ctx context.Context, tx *sql.Tx, id string, op BulkOp, out *BulkResult) error {
	var cur string
	cond, cargs := ownerCond(ctx)
	err := tx.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id = ?`+cond, append([]any{id}, cargs...)...).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		out.Reason, out.Detail = BulkNotFound, "job not found"
		return nil
	}
	if err != nil {
		return err
	}
	state := State(cur)
	refuse := func(why string) {
		out.Reason, out.Detail = BulkInvalidState, fmt.Sprintf("%s: %s", state, why)
	}
	var to State
	switch op.Action {
	case BulkPause:
		to = Paused
	case BulkResume:
		if state != Paused {
			refuse("only paused jobs resume")
			return nil
		}
		to = Queued
	case BulkCancel:
		to = Cancelled
	case BulkRetry:
		if state != Failed {
			refuse("only failed jobs can be retried")
			return nil
		}
		to = Queued
	case BulkMarkCompleted:
		if state != Failed {
			refuse("only failed jobs can be marked completed")
			return nil
		}
		if err := r.markCompletedTx(ctx, tx, id); err != nil {
			return err
		}
	case BulkArchive, BulkUnarchive:
		if !slices.Contains(HistoryStates, state) {
			refuse("only finished jobs can be archived")
			return nil
		}
		if err := r.setArchivedTx(ctx, tx, id, op.Action == BulkArchive); err != nil {
			return err
		}
	case BulkPriority:
		_, err = tx.ExecContext(ctx, `UPDATE jobs SET priority = ?, updated_at = ? WHERE id = ?`, op.Priority, ts(r.now()), id)
	case BulkCategory:
		_, err = tx.ExecContext(ctx, `UPDATE jobs SET category = ?, output_dir = ?, updated_at = ? WHERE id = ?`,
			op.Category, op.OutputDir, ts(r.now()), id)
	case BulkMoveTop, BulkMoveBottom:
		if !slices.Contains(QueueStates, state) {
			refuse("only jobs in the queue can be moved")
			return nil
		}
	default:
		return fmt.Errorf("unknown action %q", op.Action)
	}
	if err != nil {
		return err
	}
	if to != "" {
		if !CanTransition(state, to) {
			refuse("cannot go to " + string(to))
			return nil
		}
		if err := r.transitionTx(ctx, tx, id, to, "", "", Reason{}, nil); err != nil {
			return err
		}
	}
	out.OK = true
	return nil
}

// bulkMove puts the jobs that succeeded at the top or bottom of the queue,
// keeping their queue order, and renumbers positions 1..n. A scoped actor's jobs go to the
// top or bottom of its own jobs (see permute).
func (r *Repo) bulkMove(ctx context.Context, tx *sql.Tx, res []BulkResult, top bool) error {
	q, err := readQueue(ctx, tx)
	if err != nil {
		return err
	}
	moved := map[string]bool{}
	for _, x := range res {
		if x.OK {
			moved[x.ID] = true
		}
	}
	q = permute(ctx, q, func(q []qentry) []qentry {
		var sel, rest []qentry
		for _, e := range q {
			if moved[e.id] {
				sel = append(sel, e)
			} else {
				rest = append(rest, e)
			}
		}
		if !top {
			return slices.Concat(rest, sel)
		}
		return slices.Concat(sel, rest)
	})
	return renumber(ctx, tx, q)
}

// StateTotal is the number of jobs in a state and the sum of their bytes.
type StateTotal struct {
	Count int
	Bytes int64
}

func queueStateArgs() []any {
	args := make([]any, len(QueueStates))
	for i, s := range QueueStates {
		args[i] = string(s)
	}
	return args
}

// QueueTotals counts the queue's jobs per state with one grouped query.
func (r *Repo) QueueTotals(ctx context.Context) (map[State]StateTotal, error) {
	cond, cargs := ownerCond(ctx)
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT state, COUNT(*), COALESCE(SUM(bytes), 0) FROM jobs WHERE state IN (?`+
			strings.Repeat(",?", len(QueueStates)-1)+`)`+cond+` GROUP BY state`, append(queueStateArgs(), cargs...)...)
	if err != nil {
		return nil, fmt.Errorf("job: queue totals: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[State]StateTotal{}
	for rows.Next() {
		var st string
		var t StateTotal
		if err := rows.Scan(&st, &t.Count, &t.Bytes); err != nil {
			return nil, fmt.Errorf("job: queue totals: %w", err)
		}
		out[State(st)] = t
	}
	return out, rows.Err()
}

// QueueTotalsByKind counts the queue's jobs per source kind and state with one grouped query; a kind
// with no job in the queue is absent (GONZBD-281).
func (r *Repo) QueueTotalsByKind(ctx context.Context) (map[Kind]map[State]StateTotal, error) {
	cond, cargs := ownerCond(ctx)
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT kind, state, COUNT(*), COALESCE(SUM(bytes), 0) FROM jobs WHERE state IN (?`+
			strings.Repeat(",?", len(QueueStates)-1)+`)`+cond+` GROUP BY kind, state`, append(queueStateArgs(), cargs...)...)
	if err != nil {
		return nil, fmt.Errorf("job: queue totals by kind: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[Kind]map[State]StateTotal{}
	for rows.Next() {
		var k, st string
		var t StateTotal
		if err := rows.Scan(&k, &st, &t.Count, &t.Bytes); err != nil {
			return nil, fmt.Errorf("job: queue totals by kind: %w", err)
		}
		if out[Kind(k)] == nil {
			out[Kind(k)] = map[State]StateTotal{}
		}
		out[Kind(k)][State(st)] = t
	}
	return out, rows.Err()
}

// QueueOrder returns the ids of the queue in queue order.
func (r *Repo) QueueOrder(ctx context.Context) ([]string, error) {
	rows, err := r.s.Read().QueryContext(ctx, queueOrderSQL, queueStateArgs()...)
	if err != nil {
		return nil, fmt.Errorf("job: queue order: %w", err)
	}
	defer func() { _ = rows.Close() }()
	oid, scoped := owner.Scope(ctx)
	var out []string
	for rows.Next() {
		var id string
		var pos, own int64
		if err := rows.Scan(&id, &pos, &own); err != nil {
			return nil, fmt.Errorf("job: queue order: %w", err)
		}
		if !scoped || own == oid {
			out = append(out, id)
		}
	}
	return out, rows.Err()
}
