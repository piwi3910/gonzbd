package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// HistoryFilter selects terminal jobs for Repo.ListHistory. The embedded
// ListFilter supplies States (default: all terminal states), Search,
// Category, Limit and Offset; ordering is Sort (newest first by default). From is an
// inclusive and To an exclusive bound on the job's last update, which is when
// it reached its terminal state. Zero times mean unbounded.
type HistoryFilter struct {
	ListFilter
	From, To time.Time
	// Repaired keeps only completed jobs that went through PAR2 repair.
	Repaired bool
	// Code keeps only failed jobs recorded with this failure code.
	Code FailureCode
	// Unimported keeps only completed jobs marked "Not imported": their output
	// folder is still in place after the configured time (GONZBD-261).
	Unimported bool
	// Sort orders the page: "-finished" (default, newest first), "finished",
	// "name", "-name", "size", "-size", "outcome" or "-outcome". A leading
	// "-" is descending. Ties break on id.
	Sort string
}

// HistorySorts lists the accepted HistoryFilter.Sort values.
var HistorySorts = []string{"finished", "-finished", "name", "-name", "size", "-size", "outcome", "-outcome"}

func (f HistoryFilter) orderBy() string {
	col := map[string]string{"finished": "updated_at", "name": "name COLLATE NOCASE", "size": "bytes", "outcome": "state"}
	field, dir := strings.TrimPrefix(f.Sort, "-"), " DESC"
	if f.Sort == "" {
		field = "finished"
	} else if field == f.Sort {
		dir = " ASC"
	}
	c, ok := col[field]
	if !ok {
		c, dir = col["finished"], " DESC"
	}
	return ` ORDER BY ` + c + dir + `, id`
}

// boundFmt is fixed-width, so stored timestamps (RFC 3339 with a variable
// fraction) compare correctly as text against it.
const boundFmt = "2006-01-02T15:04:05.000000000Z"

func (f HistoryFilter) where() (string, []any) {
	lf := f.ListFilter
	if len(lf.States) == 0 {
		lf.States = HistoryStates
	}
	where, args := lf.where()
	var conds []string
	if !f.From.IsZero() {
		conds = append(conds, `updated_at >= ?`)
		args = append(args, f.From.UTC().Format(boundFmt))
	}
	if !f.To.IsZero() {
		conds = append(conds, `updated_at < ?`)
		args = append(args, f.To.UTC().Format(boundFmt))
	}
	if f.Repaired {
		conds = append(conds, `state = 'completed' AND id IN (SELECT job_id FROM job_history WHERE to_state = 'repairing')`)
	}
	if f.Unimported {
		conds = append(conds, `state = 'completed' AND id IN (SELECT job_id FROM job_unimported WHERE state = 'unimported')`)
	}
	if f.Code != "" {
		conds = append(conds, `state = 'failed' AND failure_code = ?`)
		args = append(args, string(f.Code))
	}
	if len(conds) > 0 {
		where += " AND " + strings.Join(conds, " AND ")
	}
	return where, args
}

// ListHistory returns one page of terminal jobs, newest first, and how many
// jobs match the filter in total.
func (r *Repo) ListHistory(ctx context.Context, f HistoryFilter) ([]Job, int, error) {
	f.ListFilter = scopeFilter(ctx, f.ListFilter)
	where, args := f.where()
	var total int
	if err := r.s.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("job: history count: %w", err)
	}
	q := `SELECT ` + jobCols + ` FROM jobs` + where + f.orderBy()
	if f.Limit > 0 {
		q += ` LIMIT ? OFFSET ?`
		args = append(args, f.Limit, max(f.Offset, 0))
	} else if f.Offset > 0 {
		q += ` LIMIT -1 OFFSET ?`
		args = append(args, f.Offset)
	}
	rows, err := r.s.Read().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("job: history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("job: history: %w", err)
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("job: history: %w", err)
	}
	return out, total, nil
}

// OutputPath returns where the job's output was published, or "" when it was
// not (yet). It returns ErrNotFound for an unknown job.
func (r *Repo) OutputPath(ctx context.Context, id string) (string, error) {
	var p string
	cond, cargs := ownerCond(ctx)
	err := r.s.Read().QueryRowContext(ctx, `SELECT output_path FROM jobs WHERE id = ?`+cond, append([]any{id}, cargs...)...).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("job: output path %s: %w", id, err)
	}
	return p, nil
}

// OutputFiles returns the files a sorted job placed below its output path (see
// HistoryTarget.OutputFiles), or nil when its output folder is its own.
func (r *Repo) OutputFiles(ctx context.Context, id string) ([]string, error) {
	var f string
	cond, cargs := ownerCond(ctx)
	err := r.s.Read().QueryRowContext(ctx, `SELECT output_files FROM jobs WHERE id = ?`+cond, append([]any{id}, cargs...)...).Scan(&f)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("job: output files %s: %w", id, err)
	}
	return OutputFilesOf(f), nil
}

// OutputFilesOf reads the "to" paths of the output_files column.
func OutputFilesOf(col string) []string {
	if col == "" {
		return nil
	}
	var moves []struct {
		To string `json:"to"`
	}
	if json.Unmarshal([]byte(col), &moves) != nil {
		return nil
	}
	out := make([]string, 0, len(moves))
	for _, m := range moves {
		out = append(out, m.To)
	}
	return out
}

// PruneOptions say which terminal jobs Prune removes. A job goes when it
// matches either rule; zero values disable a rule.
type PruneOptions struct {
	Before     time.Time // terminal jobs last updated before this
	KeepNewest int       // terminal jobs beyond this many, newest kept
	// KeepFailed exempts failed jobs from both limits: they stay until the
	// user retries them (the job leaves the failed state) or removes them.
	KeepFailed bool
}

// Prune deletes terminal job rows (completed, failed, cancelled) selected by
// o, with their transitions, checkpoints, PAR2 state and stage attempts
// (ON DELETE CASCADE). It touches the database only: published output and
// any files on disk stay where they are. It returns how many jobs it removed.
func (r *Repo) Prune(ctx context.Context, o PruneOptions) (int, error) {
	if o.Before.IsZero() && o.KeepNewest <= 0 {
		return 0, nil
	}
	in := `state IN (?` + strings.Repeat(`,?`, len(HistoryStates)-1) + `)`
	var states []any
	for _, s := range HistoryStates {
		states = append(states, string(s))
	}
	var rules []string
	args := append([]any(nil), states...)
	if !o.Before.IsZero() {
		rules = append(rules, `updated_at < ?`)
		args = append(args, o.Before.UTC().Format(boundFmt))
	}
	if o.KeepNewest > 0 {
		rules = append(rules, `id NOT IN (SELECT id FROM jobs WHERE `+in+` ORDER BY updated_at DESC, id LIMIT ?)`)
		args = append(args, states...)
		args = append(args, o.KeepNewest)
	}
	var n int
	keep := ""
	if o.KeepFailed {
		keep = ` AND state != 'failed'`
	}
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		//nolint:gosec // only fixed fragments with ? placeholders are concatenated; values are bound
		res, err := tx.ExecContext(ctx, `DELETE FROM jobs WHERE `+in+keep+` AND (`+strings.Join(rules, " OR ")+`)`, args...)
		if err != nil {
			return err
		}
		c, err := res.RowsAffected()
		n = int(c)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("job: prune: %w", err)
	}
	return n, nil
}
