// Package apikeys stores the SABnzbd-style API keys: the main key, which may
// use every API mode, and the NZB key, which may only add NZBs (GONZBD-60).
// Keys are generated on first use and can be replaced (config import) or
// regenerated. They are secrets: never log them.
package apikeys

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Scope is what a key may do.
type Scope string

// Scopes.
const (
	ScopeNone Scope = ""
	ScopeMain Scope = "main" // every mode
	ScopeNZB  Scope = "nzb"  // adding NZBs only
)

// Repo reads and writes the keys.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

// Generate returns a new random key in SABnzbd's format (32 hex chars).
func Generate() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Get returns the key of scope, generating and storing one if none exists.
func (r *Repo) Get(ctx context.Context, scope Scope) (string, error) {
	if scope != ScopeMain && scope != ScopeNZB {
		return "", fmt.Errorf("apikeys: unknown scope %q", scope)
	}
	var key string
	err := r.st.Read().QueryRowContext(ctx, `SELECT key FROM api_keys WHERE scope = ?`, string(scope)).Scan(&key)
	if err == nil {
		return key, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	key = Generate()
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO api_keys(scope, key, updated_at) VALUES (?, ?, ?) ON CONFLICT(scope) DO NOTHING`,
			string(scope), key, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		return "", err
	}
	// Another caller may have won the insert: return what is stored.
	err = r.st.Read().QueryRowContext(ctx, `SELECT key FROM api_keys WHERE scope = ?`, string(scope)).Scan(&key)
	return key, err
}

// UpdatedAt returns when the key of scope was last set.
func (r *Repo) UpdatedAt(ctx context.Context, scope Scope) (time.Time, error) {
	var s string
	if err := r.st.Read().QueryRowContext(ctx, `SELECT updated_at FROM api_keys WHERE scope = ?`, string(scope)).Scan(&s); err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339Nano, s)
}

// Set replaces the key of scope (config import, regenerate). An empty or
// non-printable key is refused.
func (r *Repo) Set(ctx context.Context, scope Scope, key string) error {
	if scope != ScopeMain && scope != ScopeNZB {
		return fmt.Errorf("apikeys: unknown scope %q", scope)
	}
	if len(key) < 8 || len(key) > 128 {
		return errors.New("apikeys: key must be 8 to 128 characters")
	}
	for _, c := range key {
		if c <= ' ' || c > '~' {
			return errors.New("apikeys: key must be printable ASCII without spaces")
		}
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO api_keys(scope, key, updated_at) VALUES (?, ?, ?)
ON CONFLICT(scope) DO UPDATE SET key = excluded.key, updated_at = excluded.updated_at`,
			string(scope), key, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}

// Check returns the scope key grants, ScopeNone when it matches neither.
// The comparison is constant-time.
func (r *Repo) Check(ctx context.Context, key string) (Scope, error) {
	if key == "" {
		return ScopeNone, nil
	}
	for _, s := range []Scope{ScopeMain, ScopeNZB} {
		k, err := r.Get(ctx, s)
		if err != nil {
			return ScopeNone, err
		}
		if subtle.ConstantTimeCompare([]byte(k), []byte(key)) == 1 {
			return s, nil
		}
	}
	return ScopeNone, nil
}
