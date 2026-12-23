package remotedl

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// fileRow is one file of a job and how far it is: pos is the number of bytes of it that are on disk in
// this run, done the number that were fsynced before they were committed (what a restart continues
// from), complete says the file was fetched whole.
type fileRow struct {
	idx      int
	rel      string
	size     int64
	mtime    time.Time
	done     int64
	pos      int64
	complete bool
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

// jobPlan is what job_remote knows about a job besides its source.
type jobPlan struct {
	planned bool
	isDir   bool
}

func loadPlan(ctx context.Context, st *store.Store, id string) (jobPlan, error) {
	var p, d int
	err := st.Read().QueryRowContext(ctx, `SELECT planned, is_dir FROM job_remote WHERE job_id = ?`, id).Scan(&p, &d)
	if err != nil {
		return jobPlan{}, fmt.Errorf("remotedl: read plan of %s: %w", id, err)
	}
	return jobPlan{planned: p != 0, isDir: d != 0}, nil
}

func loadFiles(ctx context.Context, st *store.Store, id string) ([]*fileRow, error) {
	rows, err := st.Read().QueryContext(ctx, `SELECT idx, rel, size, mtime, done, complete FROM job_remote_files WHERE job_id = ? ORDER BY idx`, id)
	if err != nil {
		return nil, fmt.Errorf("remotedl: read files of %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	var out []*fileRow
	for rows.Next() {
		var r fileRow
		var mt string
		var c int
		if err := rows.Scan(&r.idx, &r.rel, &r.size, &mt, &r.done, &c); err != nil {
			return nil, err
		}
		r.mtime, _ = time.Parse(time.RFC3339Nano, mt)
		r.complete = c != 0
		r.pos = r.done
		out = append(out, &r)
	}
	return out, rows.Err()
}

// savePlan records the files of the job and that it was planned, in one transaction.
func savePlan(ctx context.Context, st *store.Store, id string, isDir bool, files []File) error {
	return st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM job_remote_files WHERE job_id = ?`, id); err != nil {
			return err
		}
		for i, f := range files {
			if _, err := tx.ExecContext(ctx, `INSERT INTO job_remote_files(job_id, idx, rel, size, mtime) VALUES (?, ?, ?, ?, ?)`,
				id, i, f.Rel, f.Size, fmtTime(f.ModTime)); err != nil {
				return err
			}
		}
		d := 0
		if isDir {
			d = 1
		}
		_, err := tx.ExecContext(ctx, `UPDATE job_remote SET planned = 1, is_dir = ? WHERE job_id = ?`, d, id)
		return err
	})
}

// saveProgress commits how far a file is. It is lazy: the bytes are already durable (the file was
// fsynced first) and the next ordinary commit, the hand-off to post-processing, syncs the log behind it.
func saveProgress(ctx context.Context, st *store.Store, id string, r *fileRow, done int64, complete bool) error {
	c := 0
	if complete {
		c = 1
	}
	return st.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_remote_files SET size = ?, mtime = ?, done = ?, complete = ? WHERE job_id = ? AND idx = ?`,
			r.size, fmtTime(r.mtime), done, c, id, r.idx)
		return err
	})
}
