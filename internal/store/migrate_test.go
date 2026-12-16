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

// Fails if the Sprint 32 migrations (0390 and 0391 quotas, 0395 and 0396 provider hours, 0400 job
// speed limit, 0405 queue owner order, 0410 held-job event) do not apply on a database that stood
// at the migrations before them, or if the result differs from a fresh database.
func TestMigrationsUpgradeSprint32(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 390 {
			before = append(before, m)
		}
	}
	path := filepath.Join(t.TempDir(), "up.db")
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s, err = open(ctx, path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatalf("upgrading over the Sprint 32 migrations: %v", err)
	}
	defer func() { _ = s.Close() }()
	fresh, err := open(ctx, filepath.Join(t.TempDir(), "fresh.db"), builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fresh.Close() }()
	objects := func(s *Store) string {
		rows, err := s.Read().Query(`SELECT name FROM sqlite_master WHERE sql IS NOT NULL ORDER BY name`)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var b strings.Builder
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				t.Fatal(err)
			}
			b.WriteString(n + "\n")
		}
		return b.String()
	}
	if a, b := objects(s), objects(fresh); a != b {
		t.Errorf("upgraded and fresh schemas differ:\n%s\n---\n%s", a, b)
	}
	if v, _ := s.SchemaVersion(ctx); v < 410 {
		t.Errorf("version = %d, want at least 410", v)
	}
	for _, col := range [][2]string{{"jobs", "speed_limit"}, {"notification_events", "hold"}} {
		var n int
		if err := s.Read().QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, col[0], col[1]).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s.%s missing after the upgrade (%v)", col[0], col[1], err)
		}
	}
	for _, tb := range []string{"user_quotas", "user_usage_day"} {
		if !tableExists(t, s, tb) {
			t.Errorf("table %s missing after the upgrade", tb)
		}
	}
}
