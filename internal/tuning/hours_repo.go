package tuning

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

var _ HourStore = (*Repo)(nil)

// HourSettings returns every server's provider-hours switch that was saved.
func (r *Repo) HourSettings(ctx context.Context) (map[string]HourSetting, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT server_id, mode, allow_hold FROM server_hours`)
	if err != nil {
		return nil, fmt.Errorf("tuning: load provider-hours settings: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]HourSetting{}
	for rows.Next() {
		var id string
		var s HourSetting
		if err := rows.Scan(&id, &s.Mode, &s.AllowHold); err != nil {
			return nil, err
		}
		out[id] = s
	}
	return out, rows.Err()
}

// SaveHourSetting stores a server's switch.
func (r *Repo) SaveHourSetting(ctx context.Context, serverID string, s HourSetting) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO server_hours (server_id, mode, allow_hold)
			SELECT ?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)
			ON CONFLICT(server_id) DO UPDATE SET mode = excluded.mode, allow_hold = excluded.allow_hold`,
			serverID, s.Mode, s.AllowHold, serverID)
		return err
	})
}

// SaveHourDecision appends a decision and keeps only the newest History per
// server. It returns the decision's id.
func (r *Repo) SaveHourDecision(ctx context.Context, d HourDecision) (int64, error) {
	figs, _ := json.Marshal(d.Figures)
	keep := max(r.History, 1)
	var id int64
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO hour_decisions (server_id, at, kind, weekday, hour, reason, figures, undone)
			SELECT ?,?,?,?,?,?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)`,
			d.ServerID, d.At.UTC().Format(time.RFC3339Nano), d.Kind, d.Weekday, d.Hour, d.Reason, string(figs), d.Undone, d.ServerID)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		_, err = tx.ExecContext(ctx, `DELETE FROM hour_decisions WHERE server_id = ? AND id NOT IN
			(SELECT id FROM hour_decisions WHERE server_id = ? ORDER BY id DESC LIMIT ?)`, d.ServerID, d.ServerID, keep)
		return err
	})
	return id, err
}

// HourDecisions returns every server's saved decisions, oldest first.
func (r *Repo) HourDecisions(ctx context.Context) (map[string][]HourDecision, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT id, server_id, at, kind, weekday, hour, reason, figures, undone
		FROM hour_decisions ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("tuning: load provider-hours decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]HourDecision{}
	for rows.Next() {
		var d HourDecision
		var at, figs string
		if err := rows.Scan(&d.ID, &d.ServerID, &at, &d.Kind, &d.Weekday, &d.Hour, &d.Reason, &figs, &d.Undone); err != nil {
			return nil, err
		}
		d.At, _ = time.Parse(time.RFC3339Nano, at)
		_ = json.Unmarshal([]byte(figs), &d.Figures)
		out[d.ServerID] = append(out[d.ServerID], d)
	}
	for id := range out {
		ds := out[id]
		sort.SliceStable(ds, func(i, j int) bool { return ds[i].ID < ds[j].ID })
	}
	return out, rows.Err()
}

// MarkHourDecisionUndone records that a decision was taken back.
func (r *Repo) MarkHourDecisionUndone(ctx context.Context, id int64) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE hour_decisions SET undone = 1 WHERE id = ?`, id)
		return err
	})
}

// ResetHourDecisions deletes every provider-hours decision.
func (r *Repo) ResetHourDecisions(ctx context.Context) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM hour_decisions`)
		return err
	})
}
