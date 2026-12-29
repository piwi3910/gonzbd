package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	sqlite3 "github.com/mattn/go-sqlite3"
)

// sessionRow is one login session, kept across a restore.
type sessionRow struct{ token, csrf, created, seen, expires string }

// RestoreFrom replaces the content of the open database with the database
// file at path while the application keeps its handle: SQLite's online backup
// API copies the file's pages over the live database inside one write
// transaction of the writer connection (every other write waits), then the
// journal mode is set again and migrations newer than the file's are applied.
//
// path must pass VerifyFile (integrity, schema not newer than this binary).
// Login sessions are the only thing carried over from the replaced content,
// so the browser that restores stays signed in. The caller makes sure
// nothing else writes meanwhile (the engine is quiesced).
func (s *Store) RestoreFrom(ctx context.Context, path string) error {
	if _, err := VerifyFile(ctx, path); err != nil {
		return err
	}
	sessions, err := s.readSessions(ctx)
	if err != nil {
		return err
	}
	src, err := sql.Open(DriverName, dsn(path, url.Values{"mode": {"ro"}, "_busy_timeout": {"5000"}}))
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	defer func() { _ = src.Close() }()
	src.SetMaxOpenConns(1)
	if err := s.copyOver(ctx, src); err != nil {
		return err
	}
	if _, err := s.write.ExecContext(ctx, `PRAGMA journal_mode=WAL`); err != nil {
		return fmt.Errorf("store: restore: journal mode: %w", err)
	}
	if err := migrate(ctx, s.write, builtinMigrations); err != nil {
		return fmt.Errorf("store: restore: migrate: %w", err)
	}
	return s.writeSessions(ctx, sessions)
}

// copyOver runs the backup from src onto the writer connection.
func (s *Store) copyOver(ctx context.Context, src *sql.DB) error {
	dc, err := s.write.Conn(ctx)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	defer func() { _ = dc.Close() }()
	sc, err := src.Conn(ctx)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	defer func() { _ = sc.Close() }()
	err = dc.Raw(func(d any) error {
		return sc.Raw(func(sv any) error {
			dconn, ok1 := d.(*sqlite3.SQLiteConn)
			sconn, ok2 := sv.(*sqlite3.SQLiteConn)
			if !ok1 || !ok2 {
				return errors.New("not a sqlite3 connection")
			}
			b, err := dconn.Backup("main", sconn, "main")
			if err != nil {
				return err
			}
			if _, err := b.Step(-1); err != nil {
				_ = b.Finish()
				return err
			}
			return b.Finish()
		})
	})
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	return nil
}

func (s *Store) readSessions(ctx context.Context) ([]sessionRow, error) {
	rows, err := s.read.QueryContext(ctx, `SELECT token_hash, csrf_token, created_at, last_seen, expires_at FROM auth_sessions`)
	if err != nil {
		return nil, fmt.Errorf("store: restore: read sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []sessionRow
	for rows.Next() {
		var r sessionRow
		if err := rows.Scan(&r.token, &r.csrf, &r.created, &r.seen, &r.expires); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) writeSessions(ctx context.Context, rows []sessionRow) error {
	return s.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions`); err != nil {
			return err
		}
		for _, r := range rows {
			if _, err := tx.ExecContext(ctx, `INSERT INTO auth_sessions(token_hash, csrf_token, created_at, last_seen, expires_at) VALUES (?,?,?,?,?)`,
				r.token, r.csrf, r.created, r.seen, r.expires); err != nil {
				return err
			}
		}
		return nil
	})
}
