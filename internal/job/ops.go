package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// QueueStates are the non-terminal states: jobs in them are in the queue.
// Completed, failed and cancelled jobs are history.
var QueueStates = []State{
	Submitted, FetchingNZB, Queued, Downloading, Verifying, Repairing,
	Extracting, Finalizing, Paused, WaitingForSpace,
}

// HistoryStates are the terminal states shown in history.
var HistoryStates = []State{Completed, Failed, Cancelled}

// queueOrderSQL lists the queue in order; the placeholders are fixed at init.
var queueOrderSQL = strings.Join([]string{
	`SELECT id, position FROM jobs WHERE state IN (`,
	strings.TrimSuffix(strings.Repeat(`?,`, len(QueueStates)), `,`),
	`) ORDER BY position, created_at, id`,
}, "")

// where renders the filter's WHERE clause (with a leading space) and args.
func (f ListFilter) where() (string, []any) {
	var conds []string
	var args []any
	if len(f.States) > 0 {
		conds = append(conds, `state IN (?`+strings.Repeat(`,?`, len(f.States)-1)+`)`)
		for _, s := range f.States {
			args = append(args, string(s))
		}
	}
	if f.Search != "" {
		esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Search)
		conds = append(conds, `name LIKE ? ESCAPE '\'`)
		args = append(args, "%"+esc+"%")
	}
	if f.Category != "" {
		conds = append(conds, `category = ?`)
		args = append(args, f.Category)
	}
	if f.HideSilent {
		conds = append(conds, `NOT (state = 'completed' AND notify_on_completion = 0)`)
	}
	switch f.Archived {
	case ArchiveHide:
		conds = append(conds, `archived_at = ''`)
	case ArchiveOnly:
		conds = append(conds, `archived_at != ''`)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// Count returns how many jobs match f, ignoring Limit and Offset.
func (r *Repo) Count(ctx context.Context, f ListFilter) (int, error) {
	where, args := f.where()
	var n int
	if err := r.s.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs`+where, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("job: count: %w", err)
	}
	return n, nil
}

// SubmitBatch durably records jobs in the queued state in one transaction:
// either every job is stored or none is. Each job gets a creation history row
// (submitted) followed by submitted -> queued, so history matches Create plus
// Transition. The commit happens before it returns.
func (r *Repo) SubmitBatch(ctx context.Context, jobs []NewJob) ([]Job, error) {
	out := make([]Job, 0, len(jobs))
	mode := r.placementMode(ctx)
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		out = out[:0]
		for _, n := range jobs {
			id, err := newID()
			if err != nil {
				return err
			}
			blob, err := compress(n.NZB)
			if err != nil {
				return fmt.Errorf("compress nzb: %w", err)
			}
			now := r.now().UTC()
			j := Job{
				ID: id, Name: n.Name, Category: n.Category, Priority: n.Priority,
				State: Queued, Password: n.Password, Bytes: n.Bytes,
				CreatedAt: now, UpdatedAt: now,
			}
			j.applyIntake(n)
			hist := [][2]string{{"", string(Submitted)}, {string(Submitted), string(Queued)}}
			if n.StartPaused {
				j.State = Paused
				hist = append(hist, [2]string{string(Queued), string(Paused)})
			}
			pos, err := placeTx(ctx, tx, mode, n.Priority, n.Bytes, "")
			if err != nil {
				return err
			}
			if err := insertJob(ctx, tx, j, pos, blob); err != nil {
				return err
			}
			for _, h := range hist {
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, '', ?)`,
					j.ID, h[0], h[1], ts(now)); err != nil {
					return err
				}
			}
			if err := recordRefusalsTx(ctx, tx, n.ArchiveRefusals, now); err != nil {
				return err
			}
			if n.ArchiveKey != "" {
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO nzb_archive_entries(entry_key, job_id) VALUES (?, ?)`, n.ArchiveKey, j.ID); err != nil {
					return err
				}
			}
			if n.Dup != nil {
				if err := r.applyDupTx(ctx, tx, j.ID, *n.Dup); err != nil {
					return err
				}
				var st, expl string
				if err := tx.QueryRowContext(ctx, `SELECT state, explanation FROM jobs WHERE id = ?`, j.ID).Scan(&st, &expl); err != nil {
					return err
				}
				j.State, j.Explanation = State(st), expl
			}
			out = append(out, j)
		}
		if r.beforeCommit != nil {
			return r.beforeCommit()
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("job: submit: %w", err)
	}
	return out, nil
}

// Move places the job at the zero-based position within the queue (jobs in
// QueueStates, in queue order), clamping to the ends. Queue positions are
// renumbered 1..n so they stay dense. It returns ErrNotFound for an unknown
// job and ErrInvalidTransition for a job that is not in the queue.
func (r *Repo) Move(ctx context.Context, id string, position int) (err error) {
	defer r.notifyOK(ctx, id, &err)
	err = r.s.Tx(ctx, func(tx *sql.Tx) error {
		args := make([]any, len(QueueStates))
		for i, s := range QueueStates {
			args[i] = string(s)
		}
		rows, err := tx.QueryContext(ctx, queueOrderSQL, args...)
		if err != nil {
			return err
		}
		type entry struct {
			id  string
			pos int64
		}
		var q []entry
		for rows.Next() {
			var e entry
			if err := rows.Scan(&e.id, &e.pos); err != nil {
				_ = rows.Close()
				return err
			}
			q = append(q, e)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		from := -1
		for i, e := range q {
			if e.id == id {
				from = i
			}
		}
		if from < 0 {
			var st string
			err := tx.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id = ?`, id).Scan(&st)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return err
			}
			return fmt.Errorf("%w: %s is not in the queue", ErrInvalidTransition, st)
		}
		to := min(max(position, 0), len(q)-1)
		e := q[from]
		q = append(q[:from], q[from+1:]...)
		q = append(q[:to], append([]entry{e}, q[to:]...)...)
		for i, e := range q {
			want := int64(i + 1)
			if e.pos == want {
				continue
			}
			if _, err := tx.ExecContext(ctx, `UPDATE jobs SET position = ? WHERE id = ?`, want, e.id); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

// SetPriority sets the job's priority. It returns ErrNotFound for an unknown job.
func (r *Repo) SetPriority(ctx context.Context, id string, p int) (err error) {
	defer r.notifyOK(ctx, id, &err)
	err = r.s.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE jobs SET priority = ?, updated_at = ? WHERE id = ?`, p, ts(r.now()), id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return ErrNotFound
		}
		return nil
	})
	return err
}

// Pause moves a job to paused if its state allows it.
func (r *Repo) Pause(ctx context.Context, id string) error {
	return r.Transition(ctx, id, Paused, "")
}

// Resume moves a paused job back to queued.
func (r *Repo) Resume(ctx context.Context, id string) error {
	j, err := r.Get(ctx, id)
	if err != nil {
		return err
	}
	if j.State != Paused {
		return fmt.Errorf("%w: %s -> %s (only paused jobs resume)", ErrInvalidTransition, j.State, Queued)
	}
	return r.Transition(ctx, id, Queued, "")
}

// Cancel moves a job to cancelled if its state allows it.
func (r *Repo) Cancel(ctx context.Context, id string) error {
	return r.Transition(ctx, id, Cancelled, "")
}

// notifyOK tells observers about id when *err is nil (for deferred use).
func (r *Repo) notifyOK(ctx context.Context, id string, err *error) {
	if *err == nil {
		r.changed(ctx, id)
	}
}
