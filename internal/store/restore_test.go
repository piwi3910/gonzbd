package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

// TestRestoreFromOlderSchema: GONZBD-137. A database file from an older
// release replaces the live content through the open handle, newer
// migrations are applied to it, the journal mode is the live one again, the
// login sessions stay, and the handle keeps reading and writing.
// Fails if the restore leaves the old content, skips the migrations the file
// lacks, drops the sessions, or leaves the writer unusable or out of WAL mode.
func TestRestoreFromOlderSchema(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	var old []migration
	for _, m := range builtinMigrations {
		if m.version <= 133 {
			old = append(old, m)
		}
	}
	oldPath := filepath.Join(dir, "old.db")
	o, err := open(ctx, oldPath, old, "FULL")
	if err != nil {
		t.Fatal(err)
	}
	if err := o.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO categories(name, dir, priority, post_process, position, created_at, updated_at) VALUES ('tv','tv',1,3,1,'t','t')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := o.Close(); err != nil {
		t.Fatal(err)
	}

	live, err := Open(ctx, filepath.Join(dir, "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = live.Close() })
	if err := live.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES ('only-live', '1', 't')`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO auth_sessions(token_hash, csrf_token, created_at, last_seen, expires_at) VALUES ('h','c','a','b','c')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	if err := live.RestoreFrom(ctx, oldPath); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := live.Read().QueryRow(`SELECT COUNT(*) FROM settings WHERE key = 'only-live'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the live content survived: %d %v", n, err)
	}
	var speed int64
	var prio int
	if err := live.Read().QueryRow(`SELECT priority, speed_cap FROM categories WHERE name = 'tv'`).Scan(&prio, &speed); err != nil || prio != 1 || speed != 0 {
		t.Fatalf("restored row: %d %d %v (the migrations after the file's version must have run)", prio, speed, err)
	}
	if v, err := live.SchemaVersion(ctx); err != nil || v != LatestSchemaVersion() {
		t.Fatalf("schema version %d %v, want %d", v, err, LatestSchemaVersion())
	}
	if err := live.Read().QueryRow(`SELECT COUNT(*) FROM auth_sessions WHERE token_hash = 'h'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("session: %d %v", n, err)
	}
	var mode string
	if err := live.Read().QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal mode %q %v", mode, err)
	}
	if err := live.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES ('after', '1', 't')`)
		return err
	}); err != nil {
		t.Fatalf("write after restore: %v", err)
	}

	// A file that is not a database, or newer than this binary, is refused
	// before the live content is touched.
	bad := filepath.Join(dir, "bad.db")
	if err := os.WriteFile(bad, []byte("not a database"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := live.RestoreFrom(ctx, bad); err == nil {
		t.Fatal("restored from a file that is not a database")
	}
	if err := live.Read().QueryRow(`SELECT COUNT(*) FROM settings WHERE key = 'after'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("a refused restore changed the content: %d %v", n, err)
	}
}
