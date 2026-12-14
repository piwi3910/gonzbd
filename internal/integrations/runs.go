package integrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/redact"
)

// Run is one attempt of an action, as the history shows it.
type Run struct {
	ID              int64     `json:"id"`
	IntegrationID   string    `json:"integration_id"`
	IntegrationName string    `json:"integration_name"`
	Kind            string    `json:"kind"`
	Trigger         string    `json:"trigger"`
	Action          string    `json:"action"`
	At              time.Time `json:"at"`
	Attempt         int       `json:"attempt"`
	Status          string    `json:"status"` // ok, retrying, failed or skipped
	Reason          string    `json:"reason,omitempty"`
	DurationMS      int64     `json:"duration_ms"`
	HTTPMethod      string    `json:"http_method,omitempty"`
	Target          string    `json:"target,omitempty"` // host and path, without secrets
	Signed          bool      `json:"signed,omitempty"`
	Request         string    `json:"request,omitempty"` // body preview, scrubbed
	ResponseCode    int       `json:"response_code,omitempty"`
	ResponseBody    string    `json:"response_body,omitempty"`
	Error           string    `json:"error,omitempty"`
	JobID           string    `json:"job_id,omitempty"`
	JobName         string    `json:"job_name,omitempty"`
}

// Bounds of the stored text.
const (
	maxPreview = 2048
	maxBody    = 1024
	maxError   = 300
)

func clipText(s string, n int) string {
	s = strings.ToValidUTF8(s, "�")
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// AddRun stores one attempt and returns its id. Text fields are scrubbed and
// bounded here, whatever the caller passed. The history keeps the newest
// RunsPerIntegration runs of each integration.
func (r *Repo) AddRun(ctx context.Context, d Run) (int64, error) {
	if d.At.IsZero() {
		d.At = time.Now()
	}
	signed := 0
	if d.Signed {
		signed = 1
	}
	var id int64
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO integration_runs(integration_id, integration_name, kind, trigger, action, at, attempt, status, reason, duration_ms,
			   http_method, target, signed, request, response_code, response_body, error, job_id, job_name)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			d.IntegrationID, d.IntegrationName, d.Kind, d.Trigger, d.Action, d.At.UTC().Format(time.RFC3339Nano), max(d.Attempt, 1), d.Status, d.Reason,
			d.DurationMS, d.HTTPMethod, d.Target, signed, clipText(redact.String(d.Request), maxPreview), d.ResponseCode,
			clipText(redact.String(d.ResponseBody), maxBody), clipText(redact.String(d.Error), maxError), d.JobID, clipText(d.JobName, 200))
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM integration_runs WHERE integration_id = ? AND id <=
			(SELECT id FROM integration_runs WHERE integration_id = ? ORDER BY id DESC LIMIT 1 OFFSET ?)`, d.IntegrationID, d.IntegrationID, RunsPerIntegration)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("integrations: record run: %w", err)
	}
	return id, nil
}

const runCols = `id, integration_id, integration_name, kind, trigger, action, at, attempt, status, reason, duration_ms,
	http_method, target, signed, request, response_code, response_body, error, job_id, job_name`

func scanRun(r scanner) (Run, error) {
	var d Run
	var at string
	var signed int
	if err := r.Scan(&d.ID, &d.IntegrationID, &d.IntegrationName, &d.Kind, &d.Trigger, &d.Action, &at, &d.Attempt, &d.Status, &d.Reason, &d.DurationMS,
		&d.HTTPMethod, &d.Target, &signed, &d.Request, &d.ResponseCode, &d.ResponseBody, &d.Error, &d.JobID, &d.JobName); err != nil {
		return d, err
	}
	d.Signed = signed != 0
	d.At, _ = time.Parse(time.RFC3339Nano, at)
	return d, nil
}

// RunFilter selects runs; the zero value is everything.
type RunFilter struct {
	Integration string
	Result      string
	Trigger     string
	Before      int64 // only runs older than this id, for paging
	Limit       int
}

// Runs returns the newest runs first; next is the id to page on, 0 at the end.
func (r *Repo) Runs(ctx context.Context, f RunFilter) (out []Run, next int64, err error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	conds, args := []string{"1 = 1"}, []any{}
	for _, c := range []struct {
		col string
		v   string
	}{{"integration_id", f.Integration}, {"status", f.Result}, {"trigger", f.Trigger}} {
		if c.v != "" {
			conds, args = append(conds, c.col+" = ?"), append(args, c.v)
		}
	}
	if f.Before > 0 {
		conds, args = append(conds, "id < ?"), append(args, f.Before)
	}
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+runCols+` FROM integration_runs WHERE `+strings.Join(conds, " AND ")+` ORDER BY id DESC LIMIT ?`, //nolint:gosec // only fixed column names are joined
		append(args, f.Limit+1)...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	out = []Run{}
	for rows.Next() {
		d, err := scanRun(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(out) > f.Limit {
		out = out[:f.Limit]
		next = out[len(out)-1].ID
	}
	return out, next, nil
}

// Run returns one stored run.
func (r *Repo) Run(ctx context.Context, id int64) (Run, bool, error) {
	d, err := scanRun(r.st.Read().QueryRowContext(ctx, `SELECT `+runCols+` FROM integration_runs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, false, nil
	}
	if err != nil {
		return Run{}, false, err
	}
	return d, true, nil
}
