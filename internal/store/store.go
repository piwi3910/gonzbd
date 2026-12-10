// Package store owns the SQLite database. It is the only package allowed to
// import the SQLite driver (GONZBD-ADR-9). The main process is the only
// writer: writes go through one connection (Tx), reads through a separate
// read-only pool (Read).
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	_ "github.com/mattn/go-sqlite3" // the one allowed driver
)

// Store is a handle on the gonzbd database.
type Store struct {
	write *sql.DB
	read  *sql.DB
}

// Open opens (creating if needed) the database at path and applies pending
// migrations before returning.
//
// Writer DSN: foreign keys on, 5s busy timeout, WAL journal, synchronous
// NORMAL, immediate write transactions. In WAL mode NORMAL can lose the last
// commits on power loss (never corrupts); the durability spike may tighten it.
// The writer pool is capped at one connection, which serialises all writes
// inside the process. The reader pool opens the same file with mode=ro.
func Open(ctx context.Context, path string) (*Store, error) {
	return open(ctx, path, builtinMigrations)
}

func open(ctx context.Context, path string, migs []migration) (*Store, error) {
	wq := url.Values{}
	wq.Set("_foreign_keys", "on")
	wq.Set("_busy_timeout", "5000")
	wq.Set("_journal_mode", "WAL")
	wq.Set("_synchronous", "NORMAL")
	wq.Set("_txlock", "immediate")
	w, err := sql.Open("sqlite3", dsn(path, wq))
	if err != nil {
		return nil, fmt.Errorf("store: open %q: %w", path, err)
	}
	w.SetMaxOpenConns(1)
	if err := w.PingContext(ctx); err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("store: open %q: %w", path, err)
	}
	if err := migrate(ctx, w, migs); err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("store: migrate %q: %w", path, err)
	}
	rq := url.Values{}
	rq.Set("mode", "ro")
	rq.Set("_foreign_keys", "on")
	rq.Set("_busy_timeout", "5000")
	r, err := sql.Open("sqlite3", dsn(path, rq))
	if err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("store: open %q read-only: %w", path, err)
	}
	if err := r.PingContext(ctx); err != nil {
		_ = r.Close()
		_ = w.Close()
		return nil, fmt.Errorf("store: open %q read-only: %w", path, err)
	}
	return &Store{write: w, read: r}, nil
}

func dsn(path string, q url.Values) string {
	u := url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}
	return u.String()
}

// Tx runs fn in a write transaction, committing if fn returns nil and rolling
// back on error or panic.
func (s *Store) Tx(ctx context.Context, fn func(*sql.Tx) error) (err error) {
	tx, err := s.write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("store: rollback: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit: %w", err)
	}
	return nil
}

// Read returns the read-only pool.
func (s *Store) Read() *sql.DB { return s.read }

// Close closes both pools.
func (s *Store) Close() error {
	return errors.Join(s.read.Close(), s.write.Close())
}

// SchemaVersion returns the highest applied migration version.
func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	return schemaVersion(ctx, s.read)
}
