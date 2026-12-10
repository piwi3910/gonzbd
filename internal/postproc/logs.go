package postproc

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// AttemptLog is one recorded stage attempt together with its captured log.
type AttemptLog struct {
	Attempt
	Log []byte
}

// AttemptLogs returns every recorded attempt of the job with its log, oldest
// first. A job that never reached post-processing has none.
func (p *Pipeline) AttemptLogs(ctx context.Context, jobID string) ([]AttemptLog, error) {
	rows, err := p.o.Store.Read().QueryContext(ctx,
		`SELECT stage, attempt, started_at, finished_at, ok, exit_code, outcome, error, COALESCE(log, x'')
		 FROM stage_attempts WHERE job_id = ? ORDER BY id`, jobID)
	if err != nil {
		return nil, fmt.Errorf("postproc: listing attempt logs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []AttemptLog
	for rows.Next() {
		a := AttemptLog{Attempt: Attempt{JobID: jobID}}
		var started string
		var fin sql.NullString
		var ok int
		if err := rows.Scan(&a.Stage, &a.Number, &started, &fin, &ok, &a.ExitCode, &a.Outcome, &a.Error, &a.Log); err != nil {
			return nil, fmt.Errorf("postproc: listing attempt logs: %w", err)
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
