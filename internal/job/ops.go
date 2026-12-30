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
	`SELECT id, position, owner_id FROM jobs WHERE state IN (`,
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
	if len(f.Kinds) > 0 {
		conds = append(conds, `kind IN (?`+strings.Repeat(`,?`, len(f.Kinds)-1)+`)`)
		for _, k := range f.Kinds {
			args = append(args, string(k))
		}
	}
	if f.Owner != nil {
		conds = append(conds, `owner_id = ?`)
		args = append(args, *f.Owner)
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
	f = scopeFilter(ctx, f)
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
	kinds := make([]Kind, len(jobs))
	for i, n := range jobs {
		kinds[i] = n.Kind
	}
	if err := r.admitKinds(ctx, kinds...); err != nil {
		return nil, err
	}
	out := make([]Job, 0, len(jobs))
	mode := r.placementMode(ctx)
	err := r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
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
				CreatedAt: now, UpdatedAt: now, OwnerID: owner.From(ctx).ID,
			}
			j.applyIntake(n)
			hist := [][2]string{{"", string(Submitted)}, {string(Submitted), string(Queued)}}
			if n.StartPaused {
				j.State = Paused
				j.Reason = Reason{Code: ReasonStartPaused}
				hist = append(hist, [2]string{string(Queued), string(Paused)})
			}
			pos, err := placeTx(ctx, tx, mode, n.Priority, n.Bytes, "")
			if err != nil {
				return err
			}
			if err := insertJob(ctx, tx, j, pos, blob, n.Client, n.Origin); err != nil {
				return err
			}
			if n.HTTP != nil {
				if j.Kind != KindHTTP {
					return fmt.Errorf("job: an HTTP source on a job of kind %s", j.Kind)
				}
				if err := insertHTTPTx(ctx, tx, j.ID, *n.HTTP); err != nil {
					return err
				}
			}
			if n.Debrid != nil {
				if j.Kind != KindDebrid {
					return fmt.Errorf("job: a debrid source on a job of kind %s", j.Kind)
				}
				if err := insertDebridTx(ctx, tx, j.ID, *n.Debrid, now); err != nil {
					return err
				}
			}
			if n.Remote != nil {
				if j.Kind != KindRemote {
					return fmt.Errorf("job: a remote source on a job of kind %s", j.Kind)
				}
				if err := insertRemoteTx(ctx, tx, j.ID, *n.Remote, now); err != nil {
					return err
				}
			}
			if n.Torrent != nil {
				if j.Kind != KindTorrent {
					return fmt.Errorf("job: a torrent source on a job of kind %s", j.Kind)
				}
				if err := insertTorrentTx(ctx, tx, j.ID, *n.Torrent, now); err != nil {
					return err
				}
			}
			if n.Route != nil {
				if err := insertRouteTx(ctx, tx, j.ID, *n.Route); err != nil {
					return err
				}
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

// qentry is a job in queue order, with its place and owner.
type qentry struct {
	id    string
	pos   int64
	owner int64
}

// readQueue reads the whole queue in order. The order is global; a scoped actor reorders only
// through permute, which leaves everyone else's jobs where they are.
func readQueue(ctx context.Context, tx *sql.Tx) ([]qentry, error) {
	rows, err := tx.QueryContext(ctx, queueOrderSQL, queueStateArgs()...)
	if err != nil {
		return nil, err
	}
	var q []qentry
	for rows.Next() {
		var e qentry
		if err := rows.Scan(&e.id, &e.pos, &e.owner); err != nil {
			_ = rows.Close()
			return nil, err
		}
		q = append(q, e)
	}
	return q, errors.Join(rows.Err(), rows.Close())
}

// permute applies f to the entries of q that ctx may reorder (all of them, or the actor's own
// when ctx is scoped) and puts the result back into the places those entries held. A scoped
// actor therefore reorders its own jobs among themselves and never moves another owner's job,
// nor jumps ahead of one: "within their own jobs" (GONZBD-ADR-20).
func permute(ctx context.Context, q []qentry, f func([]qentry) []qentry) []qentry {
	oid, scoped := owner.Scope(ctx)
	if !scoped {
		return f(q)
	}
	var slots []int
	var own []qentry
	for i, e := range q {
		if e.owner == oid {
			slots = append(slots, i)
			own = append(own, e)
		}
	}
	out := slices.Clone(q)
	for k, e := range f(own) {
		out[slots[k]] = e
	}
	return out
}

// renumber writes positions 1..n for q, touching only the rows that change.
func renumber(ctx context.Context, tx *sql.Tx, q []qentry) error {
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
}

// Move places the job at the zero-based position within the queue (jobs in
// QueueStates, in queue order), clamping to the ends. Queue positions are
// renumbered 1..n so they stay dense. For a scoped actor the position counts among its own
// jobs only. It returns ErrNotFound for an unknown job (or another owner's, for a scoped
// actor) and ErrInvalidTransition for a job that is not in the queue.
func (r *Repo) Move(ctx context.Context, id string, position int) (err error) {
	defer r.notifyOK(ctx, id, &err)
	err = r.s.Tx(ctx, func(tx *sql.Tx) error {
		if err := visibleIn(ctx, tx, id); err != nil {
			return err
		}
		q, err := readQueue(ctx, tx)
		if err != nil {
			return err
		}
		found := false
		for _, e := range q {
			found = found || e.id == id
		}
		if !found {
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
		q = permute(ctx, q, func(q []qentry) []qentry {
			from := slices.IndexFunc(q, func(e qentry) bool { return e.id == id })
			to := min(max(position, 0), len(q)-1)
			e := q[from]
			q = append(q[:from], q[from+1:]...)
			return append(q[:to], append([]qentry{e}, q[to:]...)...)
		})
		return renumber(ctx, tx, q)
	})
	return err
}

// SetPriority sets the job's priority. It returns ErrNotFound for an unknown job.
func (r *Repo) SetPriority(ctx context.Context, id string, p int) (err error) {
	defer r.notifyOK(ctx, id, &err)
	err = r.s.Tx(ctx, func(tx *sql.Tx) error {
		cond, cargs := ownerCond(ctx)
		//nolint:gosec // cond is a fixed fragment with a ? placeholder; the values are bound
		res, err := tx.ExecContext(ctx,
			`UPDATE jobs SET priority = ?, updated_at = ? WHERE id = ?`+cond, append([]any{p, ts(r.now()), id}, cargs...)...)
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
