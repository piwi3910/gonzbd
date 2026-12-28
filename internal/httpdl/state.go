package httpdl

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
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
	// Used are the hosts that delivered a part of the file and Retries the requests that were tried again,
	// over every run of the job: what the job's history says about where the file came from.
	Used    []string
	Retries int
}

// mirrorFacts is what the mirror_state column holds: the dropped mirrors (a JSON list, which is all that older
// versions wrote) and, as an object, also the hosts that served the file and how often a request had to be
// tried again.
type mirrorFacts struct {
	Dropped json.RawMessage `json:"dropped,omitempty"`
	Used    []string        `json:"used,omitempty"`
	Retries int             `json:"retries,omitempty"`
}

func decodeFacts(raw string, s *state) {
	switch {
	case strings.HasPrefix(raw, "{"):
		var f mirrorFacts
		if json.Unmarshal([]byte(raw), &f) == nil {
			s.Dropped, s.Used, s.Retries = string(f.Dropped), f.Used, f.Retries
		}
	default:
		s.Dropped = raw
	}
}

func encodeFacts(s state) string {
	if len(s.Used) == 0 && s.Retries == 0 {
		return s.Dropped
	}
	f := mirrorFacts{Used: s.Used, Retries: s.Retries}
	if s.Dropped != "" {
		f.Dropped = json.RawMessage(s.Dropped)
	}
	b, err := json.Marshal(f)
	if err != nil {
		return s.Dropped
	}
	return string(b)
}

func loadState(ctx context.Context, st *store.Store, id string) (state, error) {
	var s state
	var ranges int
	var facts string
	err := st.Read().QueryRowContext(ctx,
		`SELECT filename, size, etag, last_modified, ranges, chunk_size, done, mirror_state FROM job_http WHERE job_id = ?`, id).
		Scan(&s.Filename, &s.Size, &s.ETag, &s.LastModified, &ranges, &s.ChunkSize, &s.Done, &facts)
	if err != nil {
		return state{}, fmt.Errorf("httpdl: read state of %s: %w", id, err)
	}
	s.Ranges = ranges != 0
	decodeFacts(facts, &s)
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
			s.Filename, s.Size, s.ETag, s.LastModified, r, s.ChunkSize, s.Done, encodeFacts(s), time.Now().UTC().Format(time.RFC3339Nano), id)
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
