// Package audit keeps a small append-only record of sensitive actions, such
// as revealing a job's archive password. Entries carry redaction-safe text
// only; nothing here ever stores a secret. The activity log (GONZBD-135)
// builds on the same table.
package audit

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// Entry is one audit record.
type Entry struct {
	ID         int64     `json:"id"`
	At         time.Time `json:"at"`
	Actor      string    `json:"actor"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   string    `json:"target_id"`
	Detail     string    `json:"detail"`
	// Params are the values of the change for a client that words it itself. They are not stored in
	// the audit table (Detail holds what is kept); the activity log mirror keeps them.
	Params map[string]any `json:"-"`
}

// Log appends and reads audit entries.
type Log struct {
	st  *store.Store
	now func() time.Time

	// OnAppend, when set before use, receives every entry after it is
	// committed (the activity log mirrors them). It must not block.
	OnAppend func(Entry)
}

// New returns a Log on st.
func New(st *store.Store) *Log { return &Log{st: st, now: time.Now} }

// Append durably records e (ID and At are set by the log). The entry is
// committed before Append returns, so an action can be refused when this fails.
func (l *Log) Append(ctx context.Context, e Entry) error {
	err := l.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO audit_log(at, actor, action, target_type, target_id, detail) VALUES (?, ?, ?, ?, ?, ?)`,
			l.now().UTC().Format(time.RFC3339Nano), e.Actor, e.Action, e.TargetType, e.TargetID, e.Detail)
		return err
	})
	if err != nil {
		return fmt.Errorf("audit: append %s: %w", e.Action, err)
	}
	if l.OnAppend != nil {
		l.OnAppend(e)
	}
	return nil
}

// Recent returns the newest entries first, at most limit of them.
func (l *Log) Recent(ctx context.Context, limit int) ([]Entry, error) {
	rows, err := l.st.Read().QueryContext(ctx,
		`SELECT id, at, actor, action, target_type, target_id, detail FROM audit_log ORDER BY id DESC LIMIT ?`, max(limit, 1))
	if err != nil {
		return nil, fmt.Errorf("audit: recent: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Entry
	for rows.Next() {
		var e Entry
		var at string
		if err := rows.Scan(&e.ID, &at, &e.Actor, &e.Action, &e.TargetType, &e.TargetID, &e.Detail); err != nil {
			return nil, err
		}
		e.At, _ = time.Parse(time.RFC3339Nano, at)
		out = append(out, e)
	}
	return out, rows.Err()
}
