package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// Fails if a migration numbered below the database's newest, added after the
// database was created, is skipped.
func TestMigrationsApplyGaps(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "gap.db")
	base := []migration{
		{1, "a", `CREATE TABLE a (x INTEGER)`},
		{10, "c", `CREATE TABLE c (x INTEGER)`},
	}
	s, err := open(ctx, path, base, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	withGap := []migration{base[0], {5, "b", `CREATE TABLE b (x INTEGER)`}, base[1]}
	s, err = open(ctx, path, withGap, "NORMAL")
	if err != nil {
		t.Fatalf("open with a lower-numbered new migration: %v", err)
	}
	if !tableExists(t, s, "b") {
		t.Fatal("migration 5 was skipped although the database is at version 10")
	}
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("schema_migrations rows = %d, %v", n, err)
	}
	if v, _ := s.SchemaVersion(ctx); v != 10 {
		t.Fatalf("version = %d, want 10", v)
	}
	_ = s.Close()

	// Fails if a database holding a migration the binary lacks is accepted.
	if _, err := open(ctx, path, base, "NORMAL"); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("want downgrade refusal, got %v", err)
	}
}

// Fails if a database created by the earlier runner (one schema_migrations row
// per applied migration, nothing else) has any migration run again on upgrade.
func TestMigrationsBackfill(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, name TEXT NOT NULL, applied_at TEXT NOT NULL)`,
		`CREATE TABLE a (x INTEGER)`, `CREATE TABLE b (x INTEGER)`,
		`INSERT INTO schema_migrations VALUES (1, 'a', 'x'), (3, 'b', 'x')`,
	} {
		if _, err := old.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	_ = old.Close()

	// CREATE TABLE without IF NOT EXISTS fails if 1 or 3 is run again.
	migs := []migration{
		{1, "a", `CREATE TABLE a (x INTEGER)`},
		{3, "b", `CREATE TABLE b (x INTEGER)`},
		{4, "c", `CREATE TABLE c (x INTEGER)`},
	}
	s, err := open(ctx, path, migs, "NORMAL")
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	defer func() { _ = s.Close() }()
	if !tableExists(t, s, "c") {
		t.Fatal("new migration not applied")
	}
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("schema_migrations rows = %d, %v", n, err)
	}
}
