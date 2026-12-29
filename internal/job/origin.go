package job

import (
	"context"
	"database/sql"
	"errors"
)

// The compatibility APIs a job can be added through (GONZBD-318). A job added any other way has no
// origin.
const (
	OriginSABnzbd     = "sabnzbd"
	OriginQBittorrent = "qbittorrent"
)

// Origin returns the compatibility API that added job id ("" for any other way in).
func (r *Repo) Origin(ctx context.Context, id string) (string, error) {
	if err := r.visible(ctx, id); err != nil {
		return "", err
	}
	var o string
	err := r.s.Read().QueryRowContext(ctx, `SELECT origin FROM job_origin WHERE job_id = ?`, id).Scan(&o)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return o, err
}

// LeftFailed reports whether job id was ever taken out of the failed state: retried, post-processed
// again or resumed. Anything but the job failing again by itself does that, so it is how a job
// someone retried is told from one that has only failed once.
func (r *Repo) LeftFailed(ctx context.Context, id string) (bool, error) {
	if err := r.visible(ctx, id); err != nil {
		return false, err
	}
	var n int
	err := r.s.Read().QueryRowContext(ctx,
		`SELECT COUNT(*) FROM job_history WHERE job_id = ? AND from_state = ?`, id, string(Failed)).Scan(&n)
	return n > 0, err
}
