package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
