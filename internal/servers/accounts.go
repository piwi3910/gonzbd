package servers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Account is a provider account whose connection allowance its member
// servers share (a provider may serve one account on several hostnames or
// ports, each a separate server entry).
type Account struct {
	ID       string
	Name     string
	MaxConns int
	Members  []string // server ids
}

// ErrAccountNotFound is returned when an account id does not exist.
var ErrAccountNotFound = errors.New("servers: account not found")

func (a *Account) normalize() error {
	a.Name = strings.TrimSpace(a.Name)
	if a.Name == "" {
		return bad("name", "the account name is required")
	}
	if a.MaxConns < 1 {
		return bad("max_conns", "an account needs a shared connection limit of at least 1")
	}
	return nil
}

// Accounts returns every account with its members, ordered by name.
func (r *Repo) Accounts(ctx context.Context) ([]Account, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT id, name, max_conns FROM accounts ORDER BY name, id`)
	if err != nil {
		return nil, fmt.Errorf("servers: list accounts: %w", err)
	}
	var out []Account
	idx := map[string]int{}
	for rows.Next() {
		a := Account{Members: []string{}}
		if err := rows.Scan(&a.ID, &a.Name, &a.MaxConns); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("servers: list accounts: %w", err)
		}
		idx[a.ID] = len(out)
		out = append(out, a)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	mrows, err := r.st.Read().QueryContext(ctx, `SELECT account_id, id FROM servers WHERE account_id <> '' ORDER BY priority, created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("servers: list account members: %w", err)
	}
	defer func() { _ = mrows.Close() }()
	for mrows.Next() {
		var acc, id string
		if err := mrows.Scan(&acc, &id); err != nil {
			return nil, err
		}
		if i, ok := idx[acc]; ok {
			out[i].Members = append(out[i].Members, id)
		}
	}
	return out, mrows.Err()
}

// Account returns one account or ErrAccountNotFound.
func (r *Repo) Account(ctx context.Context, id string) (Account, error) {
	list, err := r.Accounts(ctx)
	if err != nil {
		return Account{}, err
	}
	for _, a := range list {
		if a.ID == id {
			return a, nil
		}
	}
	return Account{}, ErrAccountNotFound
}

// setMembers makes members exactly the servers of account id: listed servers
// join it (leaving any other account), the rest leave.
func setMembers(ctx context.Context, tx *sql.Tx, id string, members []string) error {
	seen := map[string]bool{}
	for _, m := range members {
		if seen[m] {
			continue
		}
		seen[m] = true
		res, err := tx.ExecContext(ctx, `UPDATE servers SET account_id = ? WHERE id = ?`, id, m)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return bad("members", "server %q does not exist", m)
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM servers WHERE account_id = ?`, id)
	if err != nil {
		return err
	}
	var leaving []string
	for rows.Next() {
		var sid string
		if err := rows.Scan(&sid); err != nil {
			_ = rows.Close()
			return err
		}
		if !seen[sid] {
			leaving = append(leaving, sid)
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, sid := range leaving {
		if _, err := tx.ExecContext(ctx, `UPDATE servers SET account_id = '' WHERE id = ?`, sid); err != nil {
			return err
		}
	}
	return nil
}

func nameTaken(ctx context.Context, tx *sql.Tx, name, except string) (bool, error) {
	var n int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM accounts WHERE name = ? AND id <> ?`, name, except).Scan(&n)
	return n > 0, err
}

func accountErr(err error) error {
	var ve *ValidationError
	if errors.Is(err, ErrAccountNotFound) || errors.As(err, &ve) {
		return err
	}
	return fmt.Errorf("servers: account: %w", err)
}

// CreateAccount stores a new account and attaches its members.
func (r *Repo) CreateAccount(ctx context.Context, a Account) (Account, error) {
	if err := a.normalize(); err != nil {
		return Account{}, err
	}
	a.ID = newID()
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if taken, err := nameTaken(ctx, tx, a.Name, ""); err != nil {
			return err
		} else if taken {
			return bad("name", "an account with this name already exists")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, name, max_conns) VALUES (?,?,?)`, a.ID, a.Name, a.MaxConns); err != nil {
			return err
		}
		return setMembers(ctx, tx, a.ID, a.Members)
	})
	if err != nil {
		return Account{}, accountErr(err)
	}
	return r.Account(ctx, a.ID)
}

// UpdateAccount replaces an account's name, allowance and members.
func (r *Repo) UpdateAccount(ctx context.Context, a Account) (Account, error) {
	if err := a.normalize(); err != nil {
		return Account{}, err
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if taken, err := nameTaken(ctx, tx, a.Name, a.ID); err != nil {
			return err
		} else if taken {
			return bad("name", "an account with this name already exists")
		}
		res, err := tx.ExecContext(ctx, `UPDATE accounts SET name = ?, max_conns = ? WHERE id = ?`, a.Name, a.MaxConns, a.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrAccountNotFound
		}
		return setMembers(ctx, tx, a.ID, a.Members)
	})
	if err != nil {
		return Account{}, accountErr(err)
	}
	return r.Account(ctx, a.ID)
}

// DeleteAccount removes an account; its members keep working on their own.
func (r *Repo) DeleteAccount(ctx context.Context, id string) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE servers SET account_id = '' WHERE account_id = ?`, id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM accounts WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrAccountNotFound
		}
		return nil
	})
	if err != nil {
		return accountErr(err)
	}
	return nil
}

type accountJSON struct {
	ID       string   `json:"id,omitempty"`
	Name     string   `json:"name"`
	MaxConns int      `json:"max_conns"`
	Members  []string `json:"members"`
	// InUse is the connections the members hold open right now.
	InUse int `json:"in_use"`
}

func (m *Manager) accountToJSON(a Account) accountJSON {
	members := a.Members
	if members == nil {
		members = []string{}
	}
	m.mu.RLock()
	inUse := 0
	for _, id := range members {
		if e := m.entries[id]; e != nil {
			if ac, ok := e.fetcher.(activeConner); ok {
				inUse += ac.ActiveConns()
			}
		}
	}
	m.mu.RUnlock()
	return accountJSON{ID: a.ID, Name: a.Name, MaxConns: a.MaxConns, Members: members, InUse: inUse}
}

func writeAccountErr(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrAccountNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "account not found"})
		return
	}
	writeErr(w, err)
}

func decodeAccount(r *http.Request) (Account, error) {
	var j accountJSON
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&j); err != nil {
		return Account{}, &ValidationError{Field: "body", Msg: "the request body is not valid JSON"}
	}
	return Account{ID: j.ID, Name: j.Name, MaxConns: j.MaxConns, Members: j.Members}, nil
}

func (m *Manager) handleAccounts(w http.ResponseWriter, r *http.Request) {
	list, err := m.repo.Accounts(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]accountJSON, 0, len(list))
	for _, a := range list {
		out = append(out, m.accountToJSON(a))
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) handleAccountCreate(w http.ResponseWriter, r *http.Request) {
	a, err := decodeAccount(r)
	if err == nil {
		a, err = m.repo.CreateAccount(r.Context(), a)
	}
	if err == nil {
		err = m.Reload(r.Context())
	}
	if err != nil {
		writeAccountErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m.accountToJSON(a))
}

func (m *Manager) handleAccountGet(w http.ResponseWriter, r *http.Request) {
	a, err := m.repo.Account(r.Context(), r.PathValue("id"))
	if err != nil {
		writeAccountErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m.accountToJSON(a))
}

func (m *Manager) handleAccountUpdate(w http.ResponseWriter, r *http.Request) {
	a, err := decodeAccount(r)
	if err == nil {
		a.ID = r.PathValue("id")
		a, err = m.repo.UpdateAccount(r.Context(), a)
	}
	if err == nil {
		err = m.Reload(r.Context())
	}
	if err != nil {
		writeAccountErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m.accountToJSON(a))
}

func (m *Manager) handleAccountDelete(w http.ResponseWriter, r *http.Request) {
	err := m.repo.DeleteAccount(r.Context(), r.PathValue("id"))
	if err == nil {
		err = m.Reload(r.Context())
	}
	if err != nil {
		writeAccountErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
