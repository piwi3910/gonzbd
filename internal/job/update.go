package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/owner"
)

// Update is a set of job fields to change together; nil fields stay as they
// are. The caller validates the values (names, destinations, categories).
type Update struct {
	Name        *string
	Category    *string
	OutputDir   *string
	PostProcess *int
	Password    *string
	// DirectUnpack and NotifyOnCompletion are the per-job flags. Clearing
	// DirectUnpack back to "follow the category" is ClearDirectUnpack.
	DirectUnpack       *bool
	ClearDirectUnpack  bool
	NotifyOnCompletion *bool
	// SpeedLimit is the job's speed limit in bytes per second; 0 clears it.
	SpeedLimit *int64
}

// Empty reports whether u changes nothing.
func (u Update) Empty() bool {
	return u.Name == nil && u.Category == nil && u.OutputDir == nil && u.PostProcess == nil && u.Password == nil &&
		u.DirectUnpack == nil && !u.ClearDirectUnpack && u.NotifyOnCompletion == nil &&
		u.SpeedLimit == nil
}

// Update applies u to the job in one transaction and notifies observers.
// It returns ErrNotFound for an unknown job.
func (r *Repo) Update(ctx context.Context, id string, u Update) (err error) {
	defer r.notifyOK(ctx, id, &err)
	return r.s.Tx(ctx, func(tx *sql.Tx) error {
		// The flags alone leave updated_at alone: for a finished job it is
		// the finish time that history shows and sorts by.
		var sets string
		var args []any
		add := func(col string, v any) {
			if sets != "" {
				sets += ", "
			}
			sets += col + " = ?"
			args = append(args, v)
		}
		if u.Name != nil || u.Category != nil || u.OutputDir != nil || u.PostProcess != nil || u.Password != nil {
			add("updated_at", ts(r.now()))
		}
		if u.Name != nil {
			add("name", *u.Name)
		}
		if u.Category != nil {
			add("category", *u.Category)
		}
		if u.OutputDir != nil {
			add("output_dir", *u.OutputDir)
		}
		if u.PostProcess != nil {
			add("post_process", *u.PostProcess)
		}
		if u.Password != nil {
			add("password", *u.Password)
		}
		switch {
		case u.DirectUnpack != nil:
			add("direct_unpack", boolInt(*u.DirectUnpack))
		case u.ClearDirectUnpack:
			add("direct_unpack", -1)
		}
		if u.NotifyOnCompletion != nil {
			add("notify_on_completion", boolInt(*u.NotifyOnCompletion))
		}
		if u.SpeedLimit != nil {
			add("speed_limit", max(*u.SpeedLimit, 0))
		}
		if sets == "" {
			add("updated_at", ts(r.now()))
		}
		cond, cargs := ownerCond(ctx)
		//nolint:gosec // sets is built from fixed column names with ? placeholders; values are bound
		res, err := tx.ExecContext(ctx, `UPDATE jobs SET `+sets+` WHERE id = ?`+cond, append(append(args, id), cargs...)...)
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
}

// PausedUntil returns when the paused job resumes by itself; ok is false
// when no timer is set. It returns ErrNotFound for an unknown job.
func (r *Repo) PausedUntil(ctx context.Context, id string) (t time.Time, ok bool, err error) {
	var v string
	cond, cargs := ownerCond(ctx)
	err = r.s.Read().QueryRowContext(ctx, `SELECT paused_until FROM jobs WHERE id = ?`+cond, append([]any{id}, cargs...)...).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, ErrNotFound
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("job: paused until %s: %w", id, err)
	}
	if v == "" {
		return time.Time{}, false, nil
	}
	t, err = time.Parse(timeFmt, v)
	return t, err == nil, err
}

// SetPausedUntil moves the job to paused (when it is not already) and sets
// the time it resumes by itself; a zero t clears the timer and leaves the
// job paused. The job must be in a state that can pause.
func (r *Repo) SetPausedUntil(ctx context.Context, id string, t time.Time) (err error) {
	defer r.notifyOK(ctx, id, &err)
	return r.s.Tx(ctx, func(tx *sql.Tx) error {
		if err := visibleIn(ctx, tx, id); err != nil {
			return err
		}
		var cur string
		if err := tx.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id = ?`, id).Scan(&cur); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if State(cur) != Paused {
			if err := r.transitionTx(ctx, tx, id, Paused, "", "", Reason{}, nil); err != nil {
				return err
			}
		}
		v := ""
		if !t.IsZero() {
			v = ts(t)
		}
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET paused_until = ? WHERE id = ?`, v, id)
		return err
	})
}

// ResumeDue moves every paused job whose timer ran out back to the queue and
// returns their ids.
func (r *Repo) ResumeDue(ctx context.Context, now time.Time) ([]string, error) {
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT id FROM jobs WHERE state = ? AND paused_until != '' AND paused_until <= ?`, string(Paused), ts(now))
	if err != nil {
		return nil, fmt.Errorf("job: due resumes: %w", err)
	}
	// The timer is the system's: it resumes every job whose time came, whoever owns it.
	ctx = owner.Unscoped(ctx)
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	var done []string
	for _, id := range ids {
		if err := r.Transition(ctx, id, Queued, ""); err != nil {
			if errors.Is(err, ErrInvalidTransition) || errors.Is(err, ErrNotFound) {
				continue
			}
			return done, err
		}
		done = append(done, id)
	}
	return done, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
