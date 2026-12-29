package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Holds: why a paused job waits for the user (GONZBD-176). Pausing by hand is
// not a hold.
const (
	// HoldUnwanted is a file the unwanted extension list refuses. Resuming the
	// job accepts the file: the check does not pause it again.
	HoldUnwanted = "unwanted"
	// HoldEncrypted is an archive no password opens. Resuming retries it, with
	// whatever passwords are known by then.
	HoldEncrypted = "encrypted"
	// HoldHealth is a job the health check on intake found short of articles, where the
	// setting says to pause it. Resuming downloads it anyway.
	HoldHealth = "health"
	// HoldQuota is a job a user's download quota holds back (GONZBD-242). Whoever holds a job for a
	// quota calls Repo.Hold with this kind: the held-job notification (GONZBD-256) is then sent
	// without more code, and it offers Open only, never Resume, because resuming would download
	// past the allowance. The quota lifts the hold itself when the period renews.
	HoldQuota = "quota"
	// HoldProtocolDisabled is a job of a protocol the user switched off (GONZBD-308). Only that
	// switch sets it, and switching the protocol back on resumes exactly the jobs that carry it:
	// a job the user paused by hand stays paused. It is not announced, the user just did it.
	HoldProtocolDisabled = "protocol_disabled"
	// HoldProtocolPaused is a downloading job of a protocol the user paused (GONZBD-311). Only the
	// pause of the protocol sets it, and resuming the protocol resumes exactly the jobs that carry
	// it: a job the user paused by hand stays paused. It is not announced, the user just did it.
	HoldProtocolPaused = "protocol_paused"
)

// holdable are the states a hold can pause a job from: the ones before the
// job is published.
func holdable(s State) bool {
	switch s {
	case Queued, Downloading, Verifying, Repairing, Extracting, Finalizing:
		return true
	}
	return false
}

// Hold pauses a job on behalf of the system and records why, so the user sees
// the reason and resumes it. Unlike Pause it works from the post-processing
// states too: the pipeline that holds the job stops on its own. The reason
// becomes the job's explanation and is required.
func (r *Repo) Hold(ctx context.Context, id, kind, reason string) error {
	return r.hold(ctx, id, kind, reason, Reason{}, holdable)
}

// hold is Hold with a reason code recorded on the paused job and the states it may pause from.
func (r *Repo) hold(ctx context.Context, id, kind, reason string, code Reason, from func(State) bool) error {
	if strings.TrimSpace(reason) == "" {
		return fmt.Errorf("%w: a hold", ErrExplanationRequired)
	}
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		if err := visibleIn(ctx, tx, id); err != nil {
			return err
		}
		var cur string
		if err := tx.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id = ?`, id).Scan(&cur); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		prev := State(cur)
		if !from(prev) {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, prev, Paused)
		}
		now := ts(r.now())
		if _, err := tx.ExecContext(ctx,
			`UPDATE jobs SET state = ?, explanation = ?, updated_at = ?, failure_code = '', reason_code = ?, reason_params = ?, hold = ? WHERE id = ?`,
			string(Paused), reason, now, string(code.Code), code.marshalParams(), kind, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, ?, ?)`,
			id, string(prev), string(Paused), reason, now)
		return err
	})
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}

// releaseHoldTx runs when a job leaves paused: a job resumed past an unwanted
// hold remembers it, and the hold is cleared whatever it was.
func releaseHoldTx(ctx context.Context, tx *sql.Tx, id string, from State) error {
	if from != Paused {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`UPDATE jobs SET hold_released = CASE WHEN hold = ? AND instr(hold_released, ?) = 0 THEN hold_released || ? ELSE hold_released END,
		   hold = '' WHERE id = ? AND hold != ''`,
		HoldUnwanted, HoldUnwanted+",", HoldUnwanted+",", id)
	return err
}

// HoldReleased reports whether the user resumed the job past a hold of kind.
func (r *Repo) HoldReleased(ctx context.Context, id, kind string) (bool, error) {
	var v string
	if err := r.visible(ctx, id); err != nil {
		return false, err
	}
	err := r.s.Read().QueryRowContext(ctx, `SELECT hold_released FROM jobs WHERE id = ?`, id).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	return strings.Contains(v, kind+","), err
}

// HoldOf returns the hold a paused job waits on ("" for none).
func (r *Repo) HoldOf(ctx context.Context, id string) (string, error) {
	var v string
	if err := r.visible(ctx, id); err != nil {
		return "", err
	}
	err := r.s.Read().QueryRowContext(ctx, `SELECT hold FROM jobs WHERE id = ?`, id).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return v, err
}
