package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ByArchiveKey returns the job recorded for an entry of an uploaded NZB
// archive (NewJob.ArchiveKey), if it still exists.
func (r *Repo) ByArchiveKey(ctx context.Context, key string) (Job, bool, error) {
	var id string
	err := r.s.Read().QueryRowContext(ctx, `SELECT job_id FROM nzb_archive_entries WHERE entry_key = ?`, key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("job: archive entry: %w", err)
	}
	j, err := r.Get(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return Job{}, false, nil
	}
	return j, err == nil, err
}

// ArchiveRefusal is an entry of an uploaded NZB archive that was refused as a
// duplicate. It is recorded so that the same archive, seen again after a
// restart, does not retry the entry for archiveRefusalTTL.
type ArchiveRefusal struct {
	Key    string
	Reason string
}

// archiveRefusalTTL is how long a refusal is remembered. It only has to cover
// a crash between recording the jobs and moving the watched file aside; after
// it the entry is judged again, so deleting the original makes a later upload
// of the archive work.
const archiveRefusalTTL = 24 * time.Hour

func recordRefusalsTx(ctx context.Context, tx *sql.Tx, refs []ArchiveRefusal, now time.Time) error {
	for _, r := range refs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO nzb_archive_refusals(entry_key, reason, at) VALUES (?, ?, ?)
			 ON CONFLICT(entry_key) DO UPDATE SET reason = excluded.reason, at = excluded.at`,
			r.Key, r.Reason, ts(now)); err != nil {
			return err
		}
	}
	return nil
}

// RecordArchiveRefusals records refused entries when no job is stored with them.
func (r *Repo) RecordArchiveRefusals(ctx context.Context, refs []ArchiveRefusal) error {
	return r.s.Tx(ctx, func(tx *sql.Tx) error { return recordRefusalsTx(ctx, tx, refs, r.now().UTC()) })
}

// ArchiveRefusal returns the reason an entry was refused in the last day.
func (r *Repo) ArchiveRefusal(ctx context.Context, key string) (string, bool, error) {
	var reason string
	err := r.s.Read().QueryRowContext(ctx,
		`SELECT reason FROM nzb_archive_refusals WHERE entry_key = ? AND at > ?`,
		key, ts(r.now().UTC().Add(-archiveRefusalTTL))).Scan(&reason)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("job: archive refusal: %w", err)
	}
	return reason, true, nil
}
