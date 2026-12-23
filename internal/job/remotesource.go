package job

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// RemoteSource is where a remote job (GONZBD-226) downloads from: a saved remote source and a path
// inside it (a file or a folder). The job holds no address and no credential, only the id of the
// source, whose credentials are sealed with the other secrets.
type RemoteSource struct {
	SourceID string
	// Path is relative to the root of the source ("" is the whole source).
	Path string
	// DeleteRemote says the remote copy is deleted once the output is published.
	DeleteRemote bool
	// Item is the watched item this job was added for ("" when it was added by hand). It is recorded
	// with the job, in one transaction, so a restart never adds an item twice.
	Item string
}

// RemoteHash identifies the download of a path of a source, for duplicate detection.
func RemoteHash(sourceID, path string) string {
	sum := sha256.Sum256([]byte(sourceID + "\x00" + path))
	return "remote:" + hex.EncodeToString(sum[:])
}

func insertRemoteTx(ctx context.Context, tx *sql.Tx, id string, src RemoteSource, at time.Time) error {
	del := 0
	if src.DeleteRemote {
		del = 1
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO job_remote(job_id, source_id, path, delete_remote) VALUES (?, ?, ?, ?)`,
		id, src.SourceID, src.Path, del); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE jobs SET nzb_hash = ? WHERE id = ? AND nzb_hash = ''`, RemoteHash(src.SourceID, src.Path), id); err != nil {
		return err
	}
	if src.Item == "" {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO remote_seen(source_id, item, job_id, added_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(source_id, item) DO UPDATE SET job_id = excluded.job_id, added_at = excluded.added_at`,
		src.SourceID, src.Item, id, at.UTC().Format(time.RFC3339Nano))
	return err
}

// ErrNoRemoteSource means the job has no remote source (it is not a remote job).
var ErrNoRemoteSource = errors.New("job: no remote source")

// RemoteSource returns where the remote job id downloads from.
func (r *Repo) RemoteSource(ctx context.Context, id string) (RemoteSource, error) {
	var s RemoteSource
	var del int
	if err := r.visible(ctx, id); err != nil {
		return RemoteSource{}, err
	}
	err := r.s.Read().QueryRowContext(ctx, `SELECT source_id, path, delete_remote FROM job_remote WHERE job_id = ?`, id).Scan(&s.SourceID, &s.Path, &del)
	if errors.Is(err, sql.ErrNoRows) {
		return RemoteSource{}, ErrNoRemoteSource
	}
	if err != nil {
		return RemoteSource{}, fmt.Errorf("job: read remote source %s: %w", id, err)
	}
	s.DeleteRemote = del != 0
	return s, nil
}
