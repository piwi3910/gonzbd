package stats

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

const backfillKey = "backfill_v1"

// Backfill fills the rollups from what the database already holds, once: on
// the first start after the statistics were introduced.
//
//   - Jobs: every completed, failed or cancelled job row in the jobs table
//     counts on the local day of its last update (when it finished), with its
//     category, outcome, bytes, queue-to-output duration, failure reason and
//     whether it went through repair. History retention may already have
//     removed old rows; whatever is left is counted.
//   - Servers: the per-day byte counters of server_daily (GONZBD-127), for
//     servers that still exist. Article results are not recorded per day, so
//     history before this point has none, and the missing-articles chart has
//     no line there.
//   - Speed: not recoverable, so the heatmap starts empty.
//
// It is recorded in stats_meta and never runs again. Call it before the job
// observer is attached, so a job is not counted twice.
func (s *Service) Backfill(ctx context.Context) error {
	var done string
	err := s.o.Store.Read().QueryRowContext(ctx, `SELECT value FROM stats_meta WHERE key = ?`, backfillKey).Scan(&done)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("stats: backfill: %w", err)
	}
	p := newPending()
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT id, category, state, explanation, bytes, created_at, updated_at,
		EXISTS (SELECT 1 FROM job_history h WHERE h.job_id = jobs.id AND h.to_state = 'repairing')
		FROM jobs WHERE state IN ('completed','failed','cancelled')`)
	if err != nil {
		return fmt.Errorf("stats: backfill jobs: %w", err)
	}
	for rows.Next() {
		var j job.Job
		var state, created, updated string
		var repaired bool
		if err := rows.Scan(&j.ID, &j.Category, &state, &j.Explanation, &j.Bytes, &created, &updated, &repaired); err != nil {
			_ = rows.Close()
			return fmt.Errorf("stats: backfill jobs: %w", err)
		}
		j.State = job.State(state)
		var e1, e2 error
		j.CreatedAt, e1 = time.Parse(time.RFC3339Nano, created)
		j.UpdatedAt, e2 = time.Parse(time.RFC3339Nano, updated)
		if e1 != nil || e2 != nil {
			continue
		}
		day := s.day(j.UpdatedAt)
		switch j.State {
		case job.Completed:
			p.job(day, j, outOK)
			if repaired {
				p.catAcc(day, j.Category).repaired++
			}
		case job.Failed:
			p.job(day, j, outFailed)
		case job.Cancelled:
			p.job(day, j, outCancelled)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("stats: backfill jobs: %w", err)
	}
	_ = rows.Close()
	p.dones = nil // repair is already counted from the query

	srows, err := s.o.Store.Read().QueryContext(ctx, `SELECT d.day, d.server_id, s.name, s.role = 'fallback', d.bytes
		FROM server_daily d JOIN servers s ON s.id = d.server_id WHERE d.bytes > 0`)
	if err != nil {
		return fmt.Errorf("stats: backfill servers: %w", err)
	}
	for srows.Next() {
		var day, id, name string
		var fb bool
		var bytes int64
		if err := srows.Scan(&day, &id, &name, &fb, &bytes); err != nil {
			_ = srows.Close()
			return fmt.Errorf("stats: backfill servers: %w", err)
		}
		p.srv[srvKey{day, id}] = &srvAcc{name: name, fallback: fb, bytes: bytes}
		p.transferred(day, job.KindNZB, bytes) // the servers are Usenet
	}
	if err := srows.Err(); err != nil {
		_ = srows.Close()
		return fmt.Errorf("stats: backfill servers: %w", err)
	}
	_ = srows.Close()

	return s.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		if err := p.write(ctx, tx, nil, nil); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO stats_meta (key, value) VALUES (?, ?)`, backfillKey, s.o.Now().UTC().Format(time.RFC3339))
		return err
	})
}
