package postproc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrNoLog is returned by Log when the job never ran the stage.
var ErrNoLog = errors.New("postproc: no recorded attempt for this stage")

// Attempt is one recorded run of a stage, without its log.
type Attempt struct {
	JobID      string
	Stage      string
	Number     int
	StartedAt  time.Time
	FinishedAt time.Time // zero while running or when interrupted
	Finished   bool
	OK         bool
	ExitCode   int
	Outcome    string
	Error      string
}

const tsFmt = time.RFC3339Nano

func now() string { return time.Now().UTC().Format(tsFmt) }

// beginAttempt records a new attempt of stage and returns its row id. Attempt
// numbers count up per (job, stage) across restarts.
//
// The record is a lazy commit (see store.TxLazy) for every stage. A lost one is
// harmless: after a power failure the database is a consistent prefix of its
// log, the stage's attempt is then simply not counted (one attempt fewer
// against MaxAttempts), and the stage runs again from the job's files, which
// are kept until the output is published. A crash of the process does not lose
// it: the log frames are written, only the sync to the disk is skipped. The
// destination record before the publication is an ordinary commit and makes it
// durable.
func (p *Pipeline) beginAttempt(ctx context.Context, jobID, stage string) (int64, int, error) {
	var id int64
	var n int
	tx := p.o.Store.TxLazy
	err := tx(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(MAX(attempt), 0) + 1 FROM stage_attempts WHERE job_id = ? AND stage = ?`,
			jobID, stage).Scan(&n); err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx,
			`INSERT INTO stage_attempts(job_id, stage, attempt, started_at) VALUES (?, ?, ?, ?)`,
			jobID, stage, n, now())
		if err != nil {
			return err
		}
		id, err = r.LastInsertId()
		return err
	})
	if err != nil {
		return 0, 0, fmt.Errorf("postproc: recording attempt: %w", err)
	}
	return id, n, nil
}

// finishAttempt stores the result of an attempt: exit status, parsed outcome,
// error and the capped log.
//
// The record of a successful attempt is lazy, like its start (see
// beginAttempt): the next ordinary commit syncs the log behind it, and a lost
// one makes the restart run the stage once more. A failed attempt is recorded
// with an ordinary commit: its log and error are what the user is shown, and it
// counts against MaxAttempts.
func (p *Pipeline) finishAttempt(ctx context.Context, id int64, stage string, res StageResult, runErr error) error {
	msg := ""
	if runErr != nil {
		msg = runErr.Error()
	}
	ok := 0
	if runErr == nil {
		ok = 1
	}
	tx := p.o.Store.Tx
	if runErr == nil {
		tx = p.o.Store.TxLazy
	}
	err := tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`UPDATE stage_attempts SET finished_at = ?, ok = ?, exit_code = ?, outcome = ?, error = ?, log = ? WHERE id = ?`,
			now(), ok, res.ExitCode, string(res.Outcome), msg, res.Log, id)
		return err
	})
	if err != nil {
		return fmt.Errorf("postproc: finishing attempt: %w", err)
	}
	return nil
}

// closeInterrupted marks attempts of (job, stage) that never finished, which a
// restart or cancellation left behind, and returns how many there were. They
// count against MaxAttempts so a stage that kills the process cannot loop
// forever.
//
// It only writes when there is something to close, which is the case after a
// restart and almost never otherwise: the check is a read, while every write
// is a commit that waits for the disk.
func (p *Pipeline) closeInterrupted(ctx context.Context, jobID, stage string) (int, error) {
	var open int
	if err := p.o.Store.Read().QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM stage_attempts WHERE job_id = ? AND stage = ? AND finished_at IS NULL)`,
		jobID, stage).Scan(&open); err != nil {
		return 0, fmt.Errorf("postproc: closing interrupted attempts: %w", err)
	}
	if open == 0 {
		return 0, nil
	}
	var n int
	err := p.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx,
			`UPDATE stage_attempts SET finished_at = ?, ok = 0, error = 'interrupted: the process stopped before the attempt finished'
			 WHERE job_id = ? AND stage = ? AND finished_at IS NULL`, now(), jobID, stage)
		if err != nil {
			return err
		}
		c, err := r.RowsAffected()
		n = int(c)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("postproc: closing interrupted attempts: %w", err)
	}
	return n, nil
}

// Log returns the captured log of the latest attempt of stage for the job.
func (p *Pipeline) Log(ctx context.Context, jobID, stage string) ([]byte, error) {
	var b []byte
	err := p.o.Store.Read().QueryRowContext(ctx,
		`SELECT COALESCE(log, x'') FROM stage_attempts WHERE job_id = ? AND stage = ? ORDER BY id DESC LIMIT 1`,
		jobID, stage).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoLog
	}
	if err != nil {
		return nil, fmt.Errorf("postproc: reading log: %w", err)
	}
	return b, nil
}

// Attempts lists the job's recorded attempts, oldest first.
func (p *Pipeline) Attempts(ctx context.Context, jobID string) ([]Attempt, error) {
	rows, err := p.o.Store.Read().QueryContext(ctx,
		`SELECT stage, attempt, started_at, finished_at, ok, exit_code, outcome, error
		 FROM stage_attempts WHERE job_id = ? ORDER BY id`, jobID)
	if err != nil {
		return nil, fmt.Errorf("postproc: listing attempts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Attempt
	for rows.Next() {
		a := Attempt{JobID: jobID}
		var started string
		var fin sql.NullString
		var ok int
		if err := rows.Scan(&a.Stage, &a.Number, &started, &fin, &ok, &a.ExitCode, &a.Outcome, &a.Error); err != nil {
			return nil, fmt.Errorf("postproc: listing attempts: %w", err)
		}
		a.StartedAt, _ = time.Parse(tsFmt, started)
		if fin.Valid {
			a.Finished = true
			a.FinishedAt, _ = time.Parse(tsFmt, fin.String)
		}
		a.OK = ok == 1
		out = append(out, a)
	}
	return out, rows.Err()
}
