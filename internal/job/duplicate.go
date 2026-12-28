package job

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Duplicate actions (GONZBD-181): what happens to a submission that is the
// same download as an existing job.
const (
	DupAllow  = "allow"  // add it as usual, with a note on the job
	DupPause  = "pause"  // add it paused, until the user decides
	DupFail   = "fail"   // add it as failed, so it shows in the history
	DupBackup = "backup" // add it paused; it returns if the original fails
)

// How a duplicate was recognised.
const (
	DupByHash     = "hash"      // the same NZB content
	DupByName     = "name"      // the same name and size
	DupBySmart    = "smart"     // the same movie, episode or air date
	DupByInfoHash = "info_hash" // the same torrent: the same info hash
	DupByURL      = "url"       // the same web or remote address, once normalised
)

// DupReasonFor says how a stored content hash identifies a download (GONZBD-284): "info_hash" for a
// torrent (or a magnet link sent to debrid, whose key is its info hash), "url" for a web or remote
// address and "hash" for an NZB. A hash that is none of these (a torrent file sent to debrid is keyed
// by a digest of the file, 64 hex digits) is the plain "hash".
func DupReasonFor(hash string) string {
	switch {
	case strings.HasPrefix(hash, "torrent:"):
		return DupByInfoHash
	case strings.HasPrefix(hash, "http:"), strings.HasPrefix(hash, "remote:"):
		return DupByURL
	case strings.HasPrefix(hash, "debrid:"):
		if n := len(hash) - len("debrid:"); n == 40 || n == 32 {
			return DupByInfoHash
		}
	}
	return DupByHash
}

// Holds of a duplicate (see Hold).
const (
	// HoldDuplicate is a job added paused because it duplicates another one.
	HoldDuplicate = "duplicate"
	// HoldBackup is a job kept as a backup of the job it duplicates.
	HoldBackup = "backup"
)

// Dup says that a job duplicates another one and what was done about it.
type Dup struct {
	OriginalID   string
	OriginalName string
	Reason       string // DupBy*
	Detail       string // what matched, for display
	Action       string // Dup*
	// Backup is true while the job waits as a backup of the original.
	Backup bool
}

// Text is the explanation a held duplicate shows.
func (d Dup) Text() string {
	what := "the same download"
	switch d.Reason {
	case DupByHash:
		what = "the same NZB"
	case DupByInfoHash:
		what = "the same torrent"
	case DupByURL:
		what = "the same address"
	case DupBySmart:
		what = "the same release"
		if d.Detail != "" {
			what = d.Detail
		}
	}
	base := "Duplicate of " + d.OriginalName + " (" + what + ")"
	switch d.Action {
	case DupPause:
		return base + "; paused until you decide"
	case DupBackup:
		return base + "; kept as a backup that runs if it fails"
	case DupFail:
		return base + "; not downloaded"
	}
	return base
}

// applyDupTx records that the job duplicates another one and carries out the
// action inside the caller's transaction: the job is stored (queued, or
// paused when the caller asked) and is then held, failed or left as it is.
func (r *Repo) applyDupTx(ctx context.Context, tx *sql.Tx, id string, d Dup) error {
	backup := 0
	if d.Action == DupBackup {
		backup = 1
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO job_duplicates(job_id, original_id, original_name, reason, detail, action, backup) VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(job_id) DO UPDATE SET original_id = excluded.original_id, original_name = excluded.original_name,
		   reason = excluded.reason, detail = excluded.detail, action = excluded.action, backup = excluded.backup`,
		id, d.OriginalID, d.OriginalName, d.Reason, d.Detail, d.Action, backup); err != nil {
		return err
	}
	var cur string
	if err := tx.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id = ?`, id).Scan(&cur); err != nil {
		return err
	}
	text := d.Text()
	switch d.Action {
	case DupPause, DupBackup:
		hold := HoldDuplicate
		if d.Action == DupBackup {
			hold = HoldBackup
		}
		if State(cur) != Paused {
			if err := r.transitionTx(ctx, tx, id, Paused, text, "", Reason{}, nil); err != nil {
				return err
			}
		} else if _, err := tx.ExecContext(ctx, `UPDATE jobs SET explanation = ? WHERE id = ?`, text, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET hold = ? WHERE id = ?`, hold, id)
		return err
	case DupFail:
		if State(cur) == Paused {
			if err := r.transitionTx(ctx, tx, id, Queued, "", "", Reason{}, nil); err != nil {
				return err
			}
		}
		return r.transitionTx(ctx, tx, id, Failed, text, CodeFailed, NewReason(ReasonDuplicate, "original", d.OriginalName), nil)
	default:
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET explanation = ? WHERE id = ? AND explanation = ''`, text, id)
		return err
	}
}

// settleBackupsTx runs when an original ends: when it failed, its backups
// return to the queue; when it completed they are cancelled, as they are not
// needed. It returns the ids it changed.
func (r *Repo) settleBackupsTx(ctx context.Context, tx *sql.Tx, original string, to State) ([]string, error) {
	if to != Failed && to != Completed {
		return nil, nil
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT d.job_id FROM job_duplicates d JOIN jobs j ON j.id = d.job_id
		 WHERE d.original_id = ? AND d.backup = 1 AND j.state = 'paused' AND j.hold = ? ORDER BY j.position, j.id`,
		original, HoldBackup)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	var name string
	_ = tx.QueryRowContext(ctx, `SELECT name FROM jobs WHERE id = ?`, original).Scan(&name)
	for _, id := range ids {
		next, why := Queued, "Backup started: "+name+" failed"
		if to == Completed {
			next, why = Cancelled, "Not needed: "+name+" completed"
		}
		if err := r.transitionTx(ctx, tx, id, next, why, "", Reason{}, nil); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE job_duplicates SET backup = 0 WHERE job_id = ?`, id); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// Duplicates returns, for the given jobs, what they duplicate; jobs that
// duplicate nothing are absent.
func (r *Repo) Duplicates(ctx context.Context, ids []string) (map[string]Dup, error) {
	out := make(map[string]Dup, len(ids))
	ids, err := r.visibleAll(ctx, ids)
	if err != nil {
		return nil, err
	}
	for start := 0; start < len(ids); start += batchSize {
		chunk := ids[start:min(start+batchSize, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		//nolint:gosec // only ? placeholders are joined into the statement
		rows, err := r.s.Read().QueryContext(ctx,
			`SELECT job_id, original_id, original_name, reason, detail, action, backup FROM job_duplicates WHERE job_id IN (?`+
				strings.Repeat(`,?`, len(chunk)-1)+`)`, args...)
		if err != nil {
			return nil, fmt.Errorf("job: duplicates: %w", err)
		}
		for rows.Next() {
			var id string
			var d Dup
			var backup int
			if err := rows.Scan(&id, &d.OriginalID, &d.OriginalName, &d.Reason, &d.Detail, &d.Action, &backup); err != nil {
				_ = rows.Close()
				return nil, err
			}
			d.Backup = backup != 0
			out[id] = d
		}
		if err := rows.Close(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// DuplicateOf returns what one job duplicates.
func (r *Repo) DuplicateOf(ctx context.Context, id string) (Dup, bool, error) {
	m, err := r.Duplicates(ctx, []string{id})
	d, ok := m[id]
	return d, ok, err
}
