package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"

	sqlite3 "github.com/mattn/go-sqlite3"
)

// LatestSchemaVersion is the newest migration this binary knows.
func LatestSchemaVersion() int {
	v := 0
	for _, m := range builtinMigrations {
		v = max(v, m.version)
	}
	return v
}

// Snapshot writes a consistent copy of the database to destPath using
// SQLite's online backup API, while the application keeps reading and
// writing. It is not a file copy: the backup reads through one read
// transaction, so the result is the committed state at one instant, WAL
// content included, even in the middle of download checkpoints.
//
// The copy is self-contained (rollback journal mode, no -wal file) and has
// its login sessions removed: a restored backup must not resurrect signed-in
// browsers. destPath must not exist.
func (s *Store) Snapshot(ctx context.Context, destPath string) error {
	if _, err := os.Stat(destPath); err == nil {
		return fmt.Errorf("store: snapshot %q: already exists", destPath)
	}
	dst, err := sql.Open("sqlite3", dsn(destPath, url.Values{"_journal_mode": {"DELETE"}, "_busy_timeout": {"5000"}}))
	if err != nil {
		return fmt.Errorf("store: snapshot: %w", err)
	}
	defer func() { _ = dst.Close() }()
	dst.SetMaxOpenConns(1)
	dc, err := dst.Conn(ctx)
	if err != nil {
		return fmt.Errorf("store: snapshot: %w", err)
	}
	defer func() { _ = dc.Close() }()
	sc, err := s.read.Conn(ctx)
	if err != nil {
		return fmt.Errorf("store: snapshot: %w", err)
	}
	defer func() { _ = sc.Close() }()

	err = dc.Raw(func(d any) error {
		return sc.Raw(func(sv any) error {
			dconn, ok1 := d.(*sqlite3.SQLiteConn)
			sconn, ok2 := sv.(*sqlite3.SQLiteConn)
			if !ok1 || !ok2 {
				return errors.New("store: snapshot: not a sqlite3 connection")
			}
			b, err := dconn.Backup("main", sconn, "main")
			if err != nil {
				return err
			}
			// One step copies every page under a single read transaction.
			if _, err := b.Step(-1); err != nil {
				_ = b.Finish()
				return err
			}
			return b.Finish()
		})
	})
	if err != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("store: snapshot: %w", err)
	}
	if _, err := dc.ExecContext(ctx, `DELETE FROM auth_sessions`); err != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("store: snapshot: remove sessions: %w", err)
	}
	if _, err := dc.ExecContext(ctx, `PRAGMA journal_mode=DELETE`); err != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("store: snapshot: %w", err)
	}
	return nil
}

// VerifyFile checks that path is an intact gonzbd database this binary can
// use and returns its schema version. It refuses a file that fails
// SQLite's integrity check or whose schema is newer than the binary's. The
// file is opened read-only and not modified.
func VerifyFile(ctx context.Context, path string) (int, error) {
	db, err := sql.Open("sqlite3", dsn(path, url.Values{"mode": {"ro"}, "_busy_timeout": {"5000"}}))
	if err != nil {
		return 0, fmt.Errorf("store: verify: %w", err)
	}
	defer func() { _ = db.Close() }()
	var res string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&res); err != nil {
		return 0, fmt.Errorf("store: verify: %w", err)
	}
	if res != "ok" {
		return 0, fmt.Errorf("store: verify: integrity check failed: %s", res)
	}
	v, err := schemaVersion(ctx, db)
	if err != nil {
		return 0, err
	}
	if v == 0 {
		return 0, errors.New("store: verify: not a gonzbd database (no migrations recorded)")
	}
	if latest := LatestSchemaVersion(); v > latest {
		return v, fmt.Errorf("store: verify: schema version %d is newer than this binary supports (%d); upgrade gonzbd", v, latest)
	}
	return v, nil
}
