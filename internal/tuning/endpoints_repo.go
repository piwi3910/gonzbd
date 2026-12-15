package tuning

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

var _ EndpointStore = (*Repo)(nil)

// SaveEndpointDecision appends a decision and keeps only the newest History
// per server. It returns the decision's id.
func (r *Repo) SaveEndpointDecision(ctx context.Context, d EndpointDecision) (int64, error) {
	before, _ := json.Marshal(d.Before)
	after, _ := json.Marshal(d.After)
	figs, _ := json.Marshal(d.Figures)
	keep := max(r.History, 1)
	var id int64
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO endpoint_decisions (server_id, at, kind, reason, order_before, order_after, figures)
			SELECT ?,?,?,?,?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)`,
			d.ServerID, d.At.UTC().Format(time.RFC3339Nano), d.Kind, d.Reason, string(before), string(after), string(figs), d.ServerID)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		_, err = tx.ExecContext(ctx, `DELETE FROM endpoint_decisions WHERE server_id = ? AND id NOT IN
			(SELECT id FROM endpoint_decisions WHERE server_id = ? ORDER BY id DESC LIMIT ?)`, d.ServerID, d.ServerID, keep)
		return err
	})
	return id, err
}

// EndpointDecisions returns every server's saved decisions, oldest first.
func (r *Repo) EndpointDecisions(ctx context.Context) (map[string][]EndpointDecision, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT id, server_id, at, kind, reason, order_before, order_after, figures, undone
		FROM endpoint_decisions ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("tuning: load endpoint decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]EndpointDecision{}
	for rows.Next() {
		var d EndpointDecision
		var at, before, after, figs string
		if err := rows.Scan(&d.ID, &d.ServerID, &at, &d.Kind, &d.Reason, &before, &after, &figs, &d.Undone); err != nil {
			return nil, err
		}
		d.At, _ = time.Parse(time.RFC3339Nano, at)
		_ = json.Unmarshal([]byte(before), &d.Before)
		_ = json.Unmarshal([]byte(after), &d.After)
		_ = json.Unmarshal([]byte(figs), &d.Figures)
		out[d.ServerID] = append(out[d.ServerID], d)
	}
	for id := range out {
		ds := out[id]
		sort.SliceStable(ds, func(i, j int) bool { return ds[i].ID < ds[j].ID })
	}
	return out, rows.Err()
}

// MarkEndpointDecisionUndone records that a decision was taken back.
func (r *Repo) MarkEndpointDecisionUndone(ctx context.Context, id int64) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE endpoint_decisions SET undone = 1 WHERE id = ?`, id)
		return err
	})
}

// ResetEndpointDecisions deletes every endpoint decision.
func (r *Repo) ResetEndpointDecisions(ctx context.Context) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM endpoint_decisions`)
		return err
	})
}
