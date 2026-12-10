package sabapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

// StoreHistory implements History on the store. Only the main process writes
// to the store, which is where the SABnzbd API runs.
type StoreHistory struct{ St *store.Store }

// OutputPath implements History.
func (h StoreHistory) OutputPath(ctx context.Context, id string) (string, error) {
	var p string
	err := h.St.Read().QueryRowContext(ctx, `SELECT output_path FROM jobs WHERE id = ?`, id).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return "", job.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("sabapi: output path of %s: %w", id, err)
	}
	return p, nil
}

// Delete implements History: it removes the job and, by cascade, its
// history, checkpoints and PAR2 state. Jobs in any state other than
// completed, failed or cancelled are left alone.
func (h StoreHistory) Delete(ctx context.Context, id string) error {
	return h.St.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`DELETE FROM jobs WHERE id = ? AND state IN (?, ?, ?)`,
			id, string(job.Completed), string(job.Failed), string(job.Cancelled))
		return err
	})
}
