package servers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/store"
)

// Repo persists server definitions and the shared accounts they belong to.
type Repo struct {
	st  *store.Store
	now func() time.Time
}

// NewRepo returns a repository on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st, now: time.Now} }

// The legacy servers.account and servers.account_max_conns columns are no
// longer used: the account name and allowance come from the accounts table.
const (
	cols = `id, name, host, port, tls, username, password, max_conns, pipeline_depth, priority,
	role, enabled, retention_days, skip_past_retention, required, optional, provider_group, ip_version, proxy, account_id, quota_bytes, quota_period,
	quota_reset_day, cost_amount, cost_currency, cost_per, created_at, updated_at, endpoint_mode, endpoint_tuning, endpoint_distinct_spools`
	selectCols = `s.id, s.name, s.host, s.port, s.tls, s.username, s.password, s.max_conns, s.pipeline_depth,
	s.priority, s.role, s.enabled, s.retention_days, s.skip_past_retention, s.required, s.optional, s.provider_group, s.ip_version, s.proxy, s.account_id, COALESCE(a.name, ''), COALESCE(a.max_conns, 0),
	s.quota_bytes, s.quota_period, s.quota_reset_day, s.cost_amount, s.cost_currency, s.cost_per,
	s.created_at, s.updated_at, s.endpoint_mode, s.endpoint_tuning, s.endpoint_distinct_spools`
	fromServers = ` FROM servers s LEFT JOIN accounts a ON a.id = s.account_id`
)

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// resolveAccount makes s.AccountID, s.Account and s.AccountMaxConns agree with
// the accounts table. An AccountID must exist. Without one, a named Account is
// found or created (its allowance becomes AccountMaxConns). Otherwise the
// server has no account.
func resolveAccount(ctx context.Context, tx *sql.Tx, s *Server) error {
	switch {
	case s.AccountID != "":
		var name string
		var maxConns int
		err := tx.QueryRowContext(ctx, `SELECT name, max_conns FROM accounts WHERE id = ?`, s.AccountID).Scan(&name, &maxConns)
		if errors.Is(err, sql.ErrNoRows) {
			return bad("account_id", "this provider account does not exist")
		}
		if err != nil {
			return err
		}
		s.Account, s.AccountMaxConns = name, maxConns
	case s.Account != "":
		var id string
		var maxConns int
		err := tx.QueryRowContext(ctx, `SELECT id, max_conns FROM accounts WHERE name = ?`, s.Account).Scan(&id, &maxConns)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			id = newID()
			if _, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, name, max_conns) VALUES (?,?,?)`, id, s.Account, s.AccountMaxConns); err != nil {
				return err
			}
		case err != nil:
			return err
		case s.AccountMaxConns != maxConns:
			if _, err := tx.ExecContext(ctx, `UPDATE accounts SET max_conns = ? WHERE id = ?`, s.AccountMaxConns, id); err != nil {
				return err
			}
		}
		s.AccountID = id
	default:
		s.Account, s.AccountMaxConns = "", 0
	}
	return nil
}

func costArgs(c *Cost) (amount float64, currency, per string) {
	if c == nil {
		return 0, "", ""
	}
	return c.Amount, c.Currency, c.Per
}

// Create validates and stores s, assigning its ID.
func (r *Repo) Create(ctx context.Context, s Server) (Server, error) {
	if err := s.normalize(); err != nil {
		return Server{}, err
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) (err error) {
		s, err = r.CreateTx(ctx, tx, s)
		return err
	})
	var ve *ValidationError
	if errors.As(err, &ve) {
		return Server{}, err
	}
	if err != nil {
		return Server{}, fmt.Errorf("servers: create: %w", err)
	}
	return s, nil
}

// CreateTx validates and stores s inside tx, assigning its ID, so a caller
// can write several things (the client import) in one transaction.
func (r *Repo) CreateTx(ctx context.Context, tx *sql.Tx, s Server) (Server, error) {
	if err := s.normalize(); err != nil {
		return Server{}, err
	}
	s.ID = newID()
	s.CreatedAt = r.now().UTC()
	s.UpdatedAt = s.CreatedAt
	resolveEndpoints(&s, nil)
	s.EndpointMode = s.Mode()
	on, distinct := s.TuneEndpoints(), s.DistinctSpools()
	s.EndpointTuning, s.EndpointDistinctSpools = &on, &distinct
	if err := resolveAccount(ctx, tx, &s); err != nil {
		return Server{}, err
	}
	amt, cur, per := costArgs(s.Cost)
	_, err := tx.ExecContext(ctx, `INSERT INTO servers (`+cols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		s.ID, s.Name, s.Host, s.Port, s.TLS, s.Username, s.Password, s.MaxConns, s.PipelineDepth, s.Priority,
		s.Role, s.Enabled, s.RetentionDays, s.SkipPastRetention, s.Required, s.Optional, s.ProviderGroup, s.IPVersion, s.Proxy, s.AccountID, s.QuotaBytes, s.QuotaPeriod,
		s.QuotaResetDay, amt, cur, per, s.CreatedAt.Format(time.RFC3339Nano), s.UpdatedAt.Format(time.RFC3339Nano),
		s.EndpointMode, on, distinct)
	if err != nil {
		return Server{}, err
	}
	if err := storeEndpoints(ctx, tx, s.ID, s.Endpoints); err != nil {
		return Server{}, err
	}
	return s, nil
}

type scanner interface{ Scan(dest ...any) error }

func scan(sc scanner) (Server, error) {
	var s Server
	var created, updated string
	var amt float64
	var cur, per string
	var tuning, distinct bool
	err := sc.Scan(&s.ID, &s.Name, &s.Host, &s.Port, &s.TLS, &s.Username, &s.Password, &s.MaxConns,
		&s.PipelineDepth, &s.Priority, &s.Role, &s.Enabled, &s.RetentionDays, &s.SkipPastRetention, &s.Required, &s.Optional, &s.ProviderGroup, &s.IPVersion, &s.Proxy, &s.AccountID, &s.Account,
		&s.AccountMaxConns, &s.QuotaBytes, &s.QuotaPeriod, &s.QuotaResetDay, &amt, &cur, &per, &created, &updated, &s.EndpointMode, &tuning, &distinct)
	if err != nil {
		return Server{}, err
	}
	s.EndpointTuning, s.EndpointDistinctSpools = &tuning, &distinct
	if per != "" {
		s.Cost = &Cost{Amount: amt, Currency: cur, Per: per}
	}
	s.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return s, nil
}

// Get returns one server or ErrNotFound.
func (r *Repo) Get(ctx context.Context, id string) (Server, error) {
	s, err := scan(r.st.Read().QueryRowContext(ctx, `SELECT `+selectCols+fromServers+` WHERE s.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Server{}, ErrNotFound
	}
	if err != nil {
		return Server{}, fmt.Errorf("servers: get: %w", err)
	}
	one := []Server{s}
	if err := attachEndpoints(ctx, r.st.Read(), one); err != nil {
		return Server{}, err
	}
	return one[0], nil
}

// GetTx is Get inside tx.
func (r *Repo) GetTx(ctx context.Context, tx *sql.Tx, id string) (Server, error) {
	s, err := scan(tx.QueryRowContext(ctx, `SELECT `+selectCols+fromServers+` WHERE s.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Server{}, ErrNotFound
	}
	if err != nil {
		return Server{}, fmt.Errorf("servers: get: %w", err)
	}
	if err := attachEndpointsTx(ctx, tx, &s); err != nil {
		return Server{}, err
	}
	return s, nil
}

// List returns all servers ordered by priority, then creation.
func (r *Repo) List(ctx context.Context) ([]Server, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+selectCols+fromServers+` ORDER BY s.priority, s.created_at, s.id`)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := attachEndpoints(ctx, r.st.Read(), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update replaces the server with s.ID. An empty s.Password keeps the stored
// one.
func (r *Repo) Update(ctx context.Context, s Server) (Server, error) {
	if err := s.normalize(); err != nil {
		return Server{}, err
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) (err error) {
		s, err = r.UpdateTx(ctx, tx, s)
		return err
	})
	var ve *ValidationError
	if errors.Is(err, ErrNotFound) || errors.As(err, &ve) {
		return Server{}, err
	}
	if err != nil {
		return Server{}, fmt.Errorf("servers: update: %w", err)
	}
	return s, nil
}

// UpdateTx is Update inside tx.
func (r *Repo) UpdateTx(ctx context.Context, tx *sql.Tx, s Server) (Server, error) {
	if err := s.normalize(); err != nil {
		return Server{}, err
	}
	cur, err := scan(tx.QueryRowContext(ctx, `SELECT `+selectCols+fromServers+` WHERE s.id = ?`, s.ID))
	if errors.Is(err, sql.ErrNoRows) {
		return Server{}, ErrNotFound
	}
	if err != nil {
		return Server{}, err
	}
	if err := attachEndpointsTx(ctx, tx, &cur); err != nil {
		return Server{}, err
	}
	resolveEndpoints(&s, cur.Endpoints)
	s.Host, s.Port, s.TLS = s.Endpoints[0].Host, s.Endpoints[0].Port, s.Endpoints[0].TLS
	if s.EndpointMode == "" {
		s.EndpointMode = cur.Mode()
	}
	if s.EndpointTuning == nil {
		s.EndpointTuning = cur.EndpointTuning
	}
	if s.EndpointDistinctSpools == nil {
		s.EndpointDistinctSpools = cur.EndpointDistinctSpools
	}
	if err := resolveAccount(ctx, tx, &s); err != nil {
		return Server{}, err
	}
	if s.Password == "" {
		s.Password = cur.Password
	}
	s.Proxy = outbound.KeepPassword(s.Proxy, cur.Proxy)
	s.CreatedAt = cur.CreatedAt
	s.UpdatedAt = r.now().UTC()
	amt, cost, per := costArgs(s.Cost)
	_, err = tx.ExecContext(ctx, `UPDATE servers SET name=?, host=?, port=?, tls=?, username=?, password=?,
		max_conns=?, pipeline_depth=?, priority=?, role=?, enabled=?, retention_days=?, skip_past_retention=?, required=?, optional=?, provider_group=?, ip_version=?, proxy=?, account_id=?,
		quota_bytes=?, quota_period=?, quota_reset_day=?, cost_amount=?, cost_currency=?, cost_per=?,
		updated_at=?, endpoint_mode=?, endpoint_tuning=?, endpoint_distinct_spools=? WHERE id=?`,
		s.Name, s.Host, s.Port, s.TLS, s.Username, s.Password, s.MaxConns, s.PipelineDepth, s.Priority,
		s.Role, s.Enabled, s.RetentionDays, s.SkipPastRetention, s.Required, s.Optional, s.ProviderGroup, s.IPVersion, s.Proxy, s.AccountID, s.QuotaBytes, s.QuotaPeriod,
		s.QuotaResetDay, amt, cost, per, s.UpdatedAt.Format(time.RFC3339Nano), s.EndpointMode, s.TuneEndpoints(), s.DistinctSpools(), s.ID)
	if err != nil {
		return Server{}, err
	}
	if err := storeEndpoints(ctx, tx, s.ID, s.Endpoints); err != nil {
		return Server{}, err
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

// attachEndpointsTx fills the endpoints of s from inside a transaction.
func attachEndpointsTx(ctx context.Context, tx *sql.Tx, s *Server) error {
	one := []Server{*s}
	if err := attachEndpoints(ctx, tx, one); err != nil {
		return err
	}
	*s = one[0]
	return nil
}
