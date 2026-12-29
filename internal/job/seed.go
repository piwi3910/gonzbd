package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Seeding states of a finished torrent job (GONZBD-229).
const (
	// SeedSeeding is a torrent that is still being uploaded from the job's own files.
	SeedSeeding = "seeding"
	// SeedDone is a torrent that stopped seeding: a limit was reached, or the user stopped it.
	SeedDone = "done"
)

// Why seeding ended.
const (
	SeedReasonRatio   = "ratio"   // the ratio limit was reached
	SeedReasonTime    = "time"    // the seed time limit was reached
	SeedReasonUser    = "user"    // the user stopped it
	SeedReasonRemoved = "removed" // the job was deleted from the history
	SeedReasonMissing = "missing" // the job's files are gone
)

// Seed is the seeding record of a torrent job.
type Seed struct {
	JobID string
	State string // SeedSeeding or SeedDone
	// Dir is the job's own folder, where the seeding files are.
	Dir string
	// Size is the bytes of the selected files, the base of the ratio.
	Size int64
	// Uploaded is the payload bytes uploaded in total, as of the last record.
	Uploaded int64
	// PausedSeconds is the time seeding was paused since the publish (GONZBD-312), as of the last
	// record; it does not count toward the seed time.
	PausedSeconds int64
	StartedAt     time.Time
	EndedAt       time.Time // zero while seeding
	Reason        string    // why it ended; "" while seeding
	// SeedSeconds is the time it actually seeded, as of the last record: the time it was held (the
	// network path was down), paused by the user or Gonzo was stopped is not part of it (GONZBD-324).
	SeedSeconds int64
}

// ErrNoSeed means the job has no seeding record.
var ErrNoSeed = errors.New("job: no seeding record")

const seedCols = `job_id, state, dir, size, uploaded, started_at, ended_at, reason, paused_seconds, seed_seconds`

type rowScanner interface{ Scan(...any) error }

func scanSeed(sc rowScanner) (Seed, error) {
	var s Seed
	var started, ended string
	if err := sc.Scan(&s.JobID, &s.State, &s.Dir, &s.Size, &s.Uploaded, &started, &ended, &s.Reason, &s.PausedSeconds, &s.SeedSeconds); err != nil {
		return Seed{}, err
	}
	s.StartedAt, _ = time.Parse(timeFmt, started)
	if ended != "" {
		s.EndedAt, _ = time.Parse(timeFmt, ended)
	}
	return s, nil
}

// StartSeed records that job id seeds from dir. It is durable before the call returns. A job that
// is recorded already keeps its record (a second call is a no-op), so a publish that is run again
// does not restart the seed time.
func (r *Repo) StartSeed(ctx context.Context, id, dir string, size int64) error {
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO job_seed(job_id, state, dir, size, uploaded, started_at) VALUES (?, 'seeding', ?, ?, 0, ?)
ON CONFLICT(job_id) DO NOTHING`, id, dir, size, ts(r.now()))
		return err
	})
	if err != nil {
		return fmt.Errorf("job: start seeding %s: %w", id, err)
	}
	r.changed(ctx, id)
	return nil
}

// Seed returns the seeding record of job id.
func (r *Repo) Seed(ctx context.Context, id string) (Seed, error) {
	if err := r.visible(ctx, id); err != nil {
		return Seed{}, err
	}
	s, err := scanSeed(r.s.Read().QueryRowContext(ctx, `SELECT `+seedCols+` FROM job_seed WHERE job_id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Seed{}, ErrNoSeed
	}
	return s, err
}

// Seeds returns the seeding records in state (SeedSeeding or SeedDone), oldest first, for the jobs the
// caller may see.
func (r *Repo) Seeds(ctx context.Context, state string) ([]Seed, error) {
	rows, err := r.s.Read().QueryContext(ctx, `SELECT `+seedCols+` FROM job_seed WHERE state = ? ORDER BY started_at, job_id`, state)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Seed
	for rows.Next() {
		s, err := scanSeed(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []Seed
	for _, s := range all {
		if r.visible(ctx, s.JobID) == nil {
			out = append(out, s)
		}
	}
	return out, nil
}

// SetSeedUploaded records the total uploaded so far. It never lowers the number.
func (r *Repo) SetSeedUploaded(ctx context.Context, id string, uploaded int64) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_seed SET uploaded = MAX(uploaded, ?) WHERE job_id = ? AND state = 'seeding'`, uploaded, id)
		return err
	})
}

// SetSeedPaused records the seconds seeding was paused so far (GONZBD-312). It never lowers the number.
func (r *Repo) SetSeedPaused(ctx context.Context, id string, seconds int64) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_seed SET paused_seconds = MAX(paused_seconds, ?) WHERE job_id = ? AND state = 'seeding'`, seconds, id)
		return err
	})
}

// AddSeedSeconds adds seconds of seeding time to a job that still seeds. The caller counts only the
// time the torrent was really seeding (GONZBD-324).
func (r *Repo) AddSeedSeconds(ctx context.Context, id string, seconds int64) error {
	if seconds <= 0 {
		return nil
	}
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_seed SET seed_seconds = seed_seconds + ? WHERE job_id = ? AND state = 'seeding'`, seconds, id)
		return err
	})
}

// SeedEnd is what a seed that just ended leaves in the history (GONZBD-323).
type SeedEnd struct {
	JobID string
	// Uploaded is the payload bytes uploaded in total.
	Uploaded int64
	// Ratio is Uploaded / the bytes of the selected files; nil when the size is not known.
	Ratio *float64
	At    time.Time
	// Reason is why the seed ended (the SeedReason codes); Seconds is the time it actually seeded.
	Reason  string
	Seconds int64
}

// OnSeedEnd registers f to run after a seed ended and its record is durable. f must be cheap and
// must not call back into the Repo synchronously.
func (r *Repo) OnSeedEnd(f func(SeedEnd)) {
	r.obsMu.Lock()
	defer r.obsMu.Unlock()
	r.seedObs = append(r.seedObs, f)
}

// EndSeed records that job id stopped seeding, with the total uploaded and why, and keeps the total
// and the ratio on the job's own row for the history. It changes nothing for a job that is not
// seeding.
func (r *Repo) EndSeed(ctx context.Context, id string, uploaded int64, reason string) error {
	var end *SeedEnd
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		at := r.now()
		res, err := tx.ExecContext(ctx, `UPDATE job_seed SET state = 'done', uploaded = MAX(uploaded, ?), ended_at = ?, reason = ? WHERE job_id = ? AND state = 'seeding'`,
			uploaded, ts(at), reason, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		var up, size, secs int64
		if err := tx.QueryRowContext(ctx, `SELECT uploaded, size, seed_seconds FROM job_seed WHERE job_id = ?`, id).Scan(&up, &size, &secs); err != nil {
			return err
		}
		e := SeedEnd{JobID: id, Uploaded: up, At: at, Reason: reason, Seconds: secs}
		var ratio any
		if size > 0 {
			v := float64(up) / float64(size)
			e.Ratio, ratio = &v, v
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET uploaded_bytes = ?, ratio = ? WHERE id = ?`, up, ratio, id); err != nil {
			return err
		}
		end = &e
		return nil
	})
	if err != nil {
		return fmt.Errorf("job: end seeding %s: %w", id, err)
	}
	if end != nil {
		r.obsMu.RLock()
		obs := r.seedObs
		r.obsMu.RUnlock()
		for _, f := range obs {
			f(*end)
		}
	}
	r.changed(ctx, id)
	return nil
}

// IsSeeding reports whether job id still seeds; false when it has no record.
func (r *Repo) IsSeeding(ctx context.Context, id string) bool {
	var n int
	err := r.s.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM job_seed WHERE job_id = ? AND state = 'seeding'`, id).Scan(&n)
	return err == nil && n > 0
}
