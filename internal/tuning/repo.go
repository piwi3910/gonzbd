package tuning

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Repo persists tuning state in SQLite. Only the main process writes.
type Repo struct {
	st      *store.Store
	History int // decisions kept per server (default 50)
}

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st, History: 50} }

var _ Store = (*Repo)(nil)

// Load returns the saved override, tuned value and decisions of every server.
func (r *Repo) Load(ctx context.Context) (map[string]Persisted, error) {
	out := map[string]Persisted{}
	db := r.st.Read()
	rows, err := db.QueryContext(ctx, `SELECT server_id, override, tuned FROM server_tuning`)
	if err != nil {
		return nil, fmt.Errorf("tuning: load state: %w", err)
	}
	for rows.Next() {
		var id string
		var p Persisted
		if err := rows.Scan(&id, &p.Override, &p.Tuned); err != nil {
			_ = rows.Close()
			return nil, err
		}
		out[id] = p
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	drows, err := db.QueryContext(ctx, `SELECT server_id, at, from_conns, to_conns, kind, reason, goodput, error_rate
		FROM tuning_decisions ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("tuning: load decisions: %w", err)
	}
	defer func() { _ = drows.Close() }()
	for drows.Next() {
		var d Decision
		var at string
		if err := drows.Scan(&d.ServerID, &at, &d.From, &d.To, &d.Kind, &d.Reason, &d.Goodput, &d.ErrorRate); err != nil {
			return nil, err
		}
		d.At, _ = time.Parse(time.RFC3339Nano, at)
		p := out[d.ServerID]
		p.Decisions = append(p.Decisions, d)
		out[d.ServerID] = p
	}
	if err := drows.Err(); err != nil {
		return nil, err
	}
	// Decisions can be saved slightly out of order (a start recorded when a
	// server was built is persisted by the next sample).
	for id, p := range out {
		sort.SliceStable(p.Decisions, func(i, j int) bool { return p.Decisions[i].At.Before(p.Decisions[j].At) })
		out[id] = p
	}
	return out, nil
}

// SaveState stores the override and tuned value of a server that exists.
func (r *Repo) SaveState(ctx context.Context, id string, override, tuned int) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO server_tuning (server_id, override, tuned)
			SELECT ?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)
			ON CONFLICT(server_id) DO UPDATE SET override=excluded.override, tuned=excluded.tuned`,
			id, override, tuned, id)
		return err
	})
}

// SaveDecision appends a decision and keeps only the newest History per server.
func (r *Repo) SaveDecision(ctx context.Context, d Decision) error {
	keep := max(r.History, 1)
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO tuning_decisions (server_id, at, from_conns, to_conns, kind, reason, goodput, error_rate)
			SELECT ?,?,?,?,?,?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)`,
			d.ServerID, d.At.UTC().Format(time.RFC3339Nano), d.From, d.To, d.Kind, d.Reason, d.Goodput, d.ErrorRate, d.ServerID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM tuning_decisions WHERE server_id = ? AND id NOT IN
			(SELECT id FROM tuning_decisions WHERE server_id = ? ORDER BY id DESC LIMIT ?)`, d.ServerID, d.ServerID, keep)
		return err
	})
}
