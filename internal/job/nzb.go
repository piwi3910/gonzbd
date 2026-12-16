package job

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
)

// maxNZBBytes bounds the decompressed NZB a read will return.
const maxNZBBytes = 512 << 20

// NZBReader streams the job's stored NZB, decompressed, for a reader that needs only
// its beginning. It returns nil when the job has no NZB yet and ErrNotFound for an
// unknown job. The caller closes it.
func (r *Repo) NZBReader(ctx context.Context, id string) (io.ReadCloser, error) {
	var blob []byte
	if err := r.visible(ctx, id); err != nil {
		return nil, err
	}
	err := r.s.Read().QueryRowContext(ctx, `SELECT n.nzb FROM jobs j LEFT JOIN job_nzbs n ON n.job_id = j.id WHERE j.id = ?`, id).Scan(&blob)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("job: read nzb %s: %w", id, err)
	}
	if len(blob) == 0 {
		return nil, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		return nil, fmt.Errorf("job: decompress nzb %s: %w", id, err)
	}
	return zr, nil
}

// NZB returns the job's stored NZB, decompressed. It returns nil bytes when
// the job has no NZB yet (for example while it is still being fetched) and
// ErrNotFound for an unknown job.
func (r *Repo) NZB(ctx context.Context, id string) ([]byte, error) {
	var blob []byte
	if err := r.visible(ctx, id); err != nil {
		return nil, err
	}
	err := r.s.Read().QueryRowContext(ctx, `SELECT n.nzb FROM jobs j LEFT JOIN job_nzbs n ON n.job_id = j.id WHERE j.id = ?`, id).Scan(&blob)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("job: read nzb %s: %w", id, err)
	}
	if len(blob) == 0 {
		return nil, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		return nil, fmt.Errorf("job: decompress nzb %s: %w", id, err)
	}
	defer func() { _ = zr.Close() }()
	out, err := io.ReadAll(io.LimitReader(zr, maxNZBBytes))
	if err != nil {
		return nil, fmt.Errorf("job: decompress nzb %s: %w", id, err)
	}
	return out, nil
}
