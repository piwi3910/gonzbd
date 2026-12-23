package httpdl

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// state is what a restart needs to continue a download: the file and the remote file it was cut
// from (size and validators), and which chunks of it are finished.
type state struct {
	Filename     string
	Size         int64
	ETag         string
	LastModified string
	Ranges       bool
	ChunkSize    int64
	Done         []byte // bit i set: chunk i is on disk (and was fsynced before this was committed)
	// Dropped says which mirrors of a Metalink were dropped for good (they served the wrong bytes or a
	// different file), as JSON; they are not asked again after a restart.
	Dropped string
}

func loadState(ctx context.Context, st *store.Store, id string) (state, error) {
	var s state
	var ranges int
	err := st.Read().QueryRowContext(ctx,
		`SELECT filename, size, etag, last_modified, ranges, chunk_size, done, mirror_state FROM job_http WHERE job_id = ?`, id).
		Scan(&s.Filename, &s.Size, &s.ETag, &s.LastModified, &ranges, &s.ChunkSize, &s.Done, &s.Dropped)
	if err != nil {
		return state{}, fmt.Errorf("httpdl: read state of %s: %w", id, err)
	}
	s.Ranges = ranges != 0
	return s, nil
}

// saveState records s. lazy commits without waiting for the log: the chunk bitmap is only a hint
// (the file is already durable when it is written), and the next ordinary commit, the hand-off to
// post-processing, syncs the log behind it.
func saveState(ctx context.Context, st *store.Store, id string, s state, lazy bool) error {
	if s.Done == nil {
		s.Done = []byte{} // a nil slice is stored as NULL
	}
	fn := func(tx *sql.Tx) error {
		r := 0
		if s.Ranges {
			r = 1
		}
		_, err := tx.ExecContext(ctx,
			`UPDATE job_http SET filename = ?, size = ?, etag = ?, last_modified = ?, ranges = ?, chunk_size = ?, done = ?, mirror_state = ?, updated_at = ?
			 WHERE job_id = ?`,
			s.Filename, s.Size, s.ETag, s.LastModified, r, s.ChunkSize, s.Done, s.Dropped, time.Now().UTC().Format(time.RFC3339Nano), id)
		return err
	}
	if lazy {
		return st.TxLazy(ctx, fn)
	}
	return st.Tx(ctx, fn)
}

// ClearProgress forgets what a job downloaded (a cancelled job, or a download that failed its
// checksum): the next run starts from zero.
func ClearProgress(ctx context.Context, st *store.Store, id string) error {
	return st.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`UPDATE job_http SET filename = '', size = 0, etag = '', last_modified = '', ranges = 0, chunk_size = 0, done = x'' WHERE job_id = ?`, id)
		return err
	})
}

func bitSet(b []byte, i int) bool { return b[i>>3]&(1<<(i&7)) != 0 }
func setBit(b []byte, i int)      { b[i>>3] |= 1 << (i & 7) }
