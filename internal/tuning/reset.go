package tuning

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ResetLearning forgets what the tuner learned: each server goes back to its
// cold start (the conservative start value, then the ramp) and its decision
// history is dropped, in memory and in the database. Manual overrides are
// settings, not learning, and are kept.
func (t *Tuner) ResetLearning(ctx context.Context) error {
	t.sampleMu.Lock()
	defer t.sampleMu.Unlock()
	if r, ok := t.store.(Resetter); ok {
		if err := r.ResetLearning(ctx); err != nil {
			return err
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, s := range t.servers {
		t.servers[id] = &srv{info: s.info, present: s.present, override: s.override, dir: 1, slow: true}
	}
	t.rebase, t.rr = true, ""
	t.missTotal, t.missAt, t.windows = 0, time.Time{}, 0
	t.outDecs, t.outState = nil, nil
	return nil
}

// ResetLearning deletes every decision and every tuned value; overrides stay.
func (r *Repo) ResetLearning(ctx context.Context) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM tuning_decisions`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM server_tuning WHERE override = 0`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE server_tuning SET tuned = 0`)
		return err
	})
	if err != nil {
		return fmt.Errorf("tuning: reset: %w", err)
	}
	return nil
}
