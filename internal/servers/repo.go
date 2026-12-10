package servers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Repo persists server definitions.
type Repo struct {
	st  *store.Store
	now func() time.Time
}

// NewRepo returns a repository on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st, now: time.Now} }

const cols = `id, name, host, port, tls, username, password, max_conns, pipeline_depth, priority,
	role, enabled, retention_days, account, account_max_conns, quota_bytes, quota_period,
	quota_reset_day, created_at, updated_at`

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Create validates and stores s, assigning its ID.
func (r *Repo) Create(ctx context.Context, s Server) (Server, error) {
	if err := s.normalize(); err != nil {
		return Server{}, err
	}
	s.ID = newID()
	s.CreatedAt = r.now().UTC()
	s.UpdatedAt = s.CreatedAt
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO servers (`+cols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			s.ID, s.Name, s.Host, s.Port, s.TLS, s.Username, s.Password, s.MaxConns, s.PipelineDepth, s.Priority,
			s.Role, s.Enabled, s.RetentionDays, s.Account, s.AccountMaxConns, s.QuotaBytes, s.QuotaPeriod,
			s.QuotaResetDay, s.CreatedAt.Format(time.RFC3339Nano), s.UpdatedAt.Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		return Server{}, fmt.Errorf("servers: create: %w", err)
	}
	return s, nil
}

type scanner interface{ Scan(dest ...any) error }

func scan(sc scanner) (Server, error) {
	var s Server
	var created, updated string
	err := sc.Scan(&s.ID, &s.Name, &s.Host, &s.Port, &s.TLS, &s.Username, &s.Password, &s.MaxConns,
		&s.PipelineDepth, &s.Priority, &s.Role, &s.Enabled, &s.RetentionDays, &s.Account,
		&s.AccountMaxConns, &s.QuotaBytes, &s.QuotaPeriod, &s.QuotaResetDay, &created, &updated)
	if err != nil {
		return Server{}, err
	}
	s.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return s, nil
}

// Get returns one server or ErrNotFound.
func (r *Repo) Get(ctx context.Context, id string) (Server, error) {
	s, err := scan(r.st.Read().QueryRowContext(ctx, `SELECT `+cols+` FROM servers WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Server{}, ErrNotFound
	}
	if err != nil {
		return Server{}, fmt.Errorf("servers: get: %w", err)
	}
	return s, nil
}

// List returns all servers ordered by priority, then creation.
func (r *Repo) List(ctx context.Context) ([]Server, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+cols+` FROM servers ORDER BY priority, created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("servers: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Server
	for rows.Next() {
		s, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("servers: list: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Update replaces the server with s.ID. An empty s.Password keeps the stored
// one.
func (r *Repo) Update(ctx context.Context, s Server) (Server, error) {
	if err := s.normalize(); err != nil {
		return Server{}, err
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		cur, err := scan(tx.QueryRowContext(ctx, `SELECT `+cols+` FROM servers WHERE id = ?`, s.ID))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if s.Password == "" {
			s.Password = cur.Password
		}
		s.CreatedAt = cur.CreatedAt
		s.UpdatedAt = r.now().UTC()
		_, err = tx.ExecContext(ctx, `UPDATE servers SET name=?, host=?, port=?, tls=?, username=?, password=?,
			max_conns=?, pipeline_depth=?, priority=?, role=?, enabled=?, retention_days=?, account=?,
			account_max_conns=?, quota_bytes=?, quota_period=?, quota_reset_day=?, updated_at=? WHERE id=?`,
			s.Name, s.Host, s.Port, s.TLS, s.Username, s.Password, s.MaxConns, s.PipelineDepth, s.Priority,
			s.Role, s.Enabled, s.RetentionDays, s.Account, s.AccountMaxConns, s.QuotaBytes, s.QuotaPeriod,
			s.QuotaResetDay, s.UpdatedAt.Format(time.RFC3339Nano), s.ID)
		return err
	})
	if errors.Is(err, ErrNotFound) {
		return Server{}, err
	}
	if err != nil {
		return Server{}, fmt.Errorf("servers: update: %w", err)
	}
	return s, nil
}

// Delete removes a server and its statistics and usage.
func (r *Repo) Delete(ctx context.Context, id string) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM servers WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
	if errors.Is(err, ErrNotFound) {
		return err
	}
	if err != nil {
		return fmt.Errorf("servers: delete: %w", err)
	}
	return nil
}
