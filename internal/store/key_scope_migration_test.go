package store

import (
	"context"
	"path/filepath"
	"testing"
)

// allKeyScopes is every scope a client key can have once the stream (0331), widget (0333) and
// mcp (0336) migrations have run, whatever the order they ran in.
var allKeyScopes = []string{"full", "add_only", "read_only", "own_jobs_only", "metrics", "stream", "widget", "mcp"}

func migrationsWhere(keep func(v int) bool) []migration {
	var out []migration
	for _, m := range builtinMigrations {
		if keep(m.version) {
			out = append(out, m)
		}
	}
	return out
}

func insertEveryScope(t *testing.T, s *Store) {
	t.Helper()
	for i, sc := range allKeyScopes {
		_, err := s.write.Exec(`INSERT INTO client_keys (id, name, scope, key_hash, prefix, created_at) VALUES (?, ?, ?, ?, 'p', 'now')`,
			sc, sc, sc, sc+"-hash")
		if err != nil {
			t.Fatalf("client key %d with scope %q refused: %v", i, sc, err)
		}
	}
}

// Fails if a migration that rebuilds client_keys drops a scope an earlier or later one added:
// the rebuilds of 0331, 0333 and 0336 each carry the whole list, so the CHECK allows every
// scope on a fresh database, on one at v0.6.0 (migrations up to 0315) that is upgraded, and on
// one that already ran a later rebuild before an earlier-numbered one is applied (the runner
// applies a lower-numbered new migration on a database that is further along).
func TestClientKeyScopeMigrations(t *testing.T) {
	ctx := context.Background()
	t.Run("fresh database", func(t *testing.T) {
		s, err := open(ctx, filepath.Join(t.TempDir(), "fresh.db"), builtinMigrations, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = s.Close() }()
		insertEveryScope(t, s)
	})
	t.Run("database at v0.6.0", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "v060.db")
		old, err := open(ctx, path, migrationsWhere(func(v int) bool { return v <= 315 }), "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := old.write.Exec(`INSERT INTO client_keys (id, name, scope, key_hash, prefix, created_at) VALUES ('keep', 'keep', 'full', 'kh', 'p', 'now')`); err != nil {
			t.Fatal(err)
		}
		_ = old.Close()
		s, err := open(ctx, path, builtinMigrations, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = s.Close() }()
		var n int
		if err := s.Read().QueryRow(`SELECT COUNT(*) FROM client_keys WHERE id = 'keep'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("the existing key did not survive the upgrade: %d, %v", n, err)
		}
		insertEveryScope(t, s)
	})
	t.Run("a lower rebuild applied after a higher one", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "gap.db")
		first, err := open(ctx, path, migrationsWhere(func(v int) bool { return v <= 315 || v == 336 }), "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		_ = first.Close()
		s, err := open(ctx, path, builtinMigrations, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = s.Close() }()
		insertEveryScope(t, s)
	})
}
