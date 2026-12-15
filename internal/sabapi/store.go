package sabapi

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/store"
)

// StoreHistory implements History on the store. Only the main process writes
// to the store, which is where the SABnzbd API runs.
type StoreHistory struct{ St *store.Store }

// OutputPath implements History.
func (h StoreHistory) OutputPath(ctx context.Context, id string) (string, error) {
	var p string
	cond, cargs := owner.Cond(ctx)
	err := h.St.Read().QueryRowContext(ctx, `SELECT output_path FROM jobs WHERE id = ?`+cond, append([]any{id}, cargs...)...).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return "", job.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("sabapi: output path of %s: %w", id, err)
	}
	return p, nil
}

// OutputFiles lists the files a sorted job placed below its output path (GONZBD-191); nil for
// a job whose output folder is its own.
func (h StoreHistory) OutputFiles(ctx context.Context, id string) ([]string, error) {
	var f string
	cond, cargs := owner.Cond(ctx)
	err := h.St.Read().QueryRowContext(ctx, `SELECT output_files FROM jobs WHERE id = ?`+cond, append([]any{id}, cargs...)...).Scan(&f)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, job.ErrNotFound
	}
	return job.OutputFilesOf(f), err
}

// Version fingerprints the job set: every transition (and so every new job)
// appends a job_history row, and deleting a job lowers the job count, so the
// pair changes whenever a history listing could.
func (h StoreHistory) Version(ctx context.Context) (string, error) {
	var seq, n, silent, silentSum, arch int64
	// The jobs kept out of the listing by their notify flag (GONZBD-158) are
	// part of the fingerprint: switching the flag changes what a page holds.
	err := h.St.Read().QueryRowContext(ctx,
		`SELECT COALESCE((SELECT MAX(seq) FROM job_history), 0), (SELECT COUNT(*) FROM jobs),
		        (SELECT COUNT(*) FROM jobs WHERE notify_on_completion = 0), (SELECT COALESCE(SUM(rowid), 0) FROM jobs WHERE notify_on_completion = 0),
		        (SELECT COALESCE(SUM(rowid), 0) FROM jobs WHERE archived_at != '')`).Scan(&seq, &n, &silent, &silentSum, &arch)
	if err != nil {
		return "", fmt.Errorf("sabapi: history version: %w", err)
	}
	v := fmt.Sprintf("%d/%d/%d/%d/%d", seq, n, silent, silentSum, arch)
	if id, scoped := owner.Scope(ctx); scoped {
		// The fingerprint must not tell another owner's counts, and a cache keyed by it must not
		// hand one owner another's page (GONZBD-241).
		sum := sha256.Sum256([]byte(v))
		return fmt.Sprintf("%x/o%d", sum[:6], id), nil
	}
	return v, nil
}

// OutputPaths returns the published output of each listed job ("" before
// there is one), keyed by job id, in one query per batch of ids.
func (h StoreHistory) OutputPaths(ctx context.Context, ids []string) (map[string]string, error) {
	const batch = 500
	out := make(map[string]string, len(ids))
	for start := 0; start < len(ids); start += batch {
		chunk := ids[start:min(start+batch, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		cond, cargs := owner.Cond(ctx)
		rows, err := h.St.Read().QueryContext(ctx,
			`SELECT id, output_path FROM jobs WHERE id IN (?`+strings.Repeat(",?", len(chunk)-1)+`)`+cond, append(args, cargs...)...)
		if err != nil {
			return nil, fmt.Errorf("sabapi: output paths: %w", err)
		}
		for rows.Next() {
			var id, p string
			if err := rows.Scan(&id, &p); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("sabapi: output paths: %w", err)
			}
			out[id] = p
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, fmt.Errorf("sabapi: output paths: %w", err)
		}
	}
	return out, nil
}

// Delete implements History: it removes the job and, by cascade, its
// history, checkpoints and PAR2 state. Jobs in any state other than
// completed, failed or cancelled are left alone.
func (h StoreHistory) Delete(ctx context.Context, id string) error {
	return h.St.Tx(ctx, func(tx *sql.Tx) error {
		cond, cargs := owner.Cond(ctx)
		//nolint:gosec // cond is a fixed fragment with a ? placeholder; the values are bound
		_, err := tx.ExecContext(ctx,
			`DELETE FROM jobs WHERE id = ? AND state IN (?, ?, ?)`+cond,
			append([]any{id, string(job.Completed), string(job.Failed), string(job.Cancelled)}, cargs...)...)
		return err
	})
}
