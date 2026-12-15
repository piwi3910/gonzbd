package store

import (
	"context"
	"path/filepath"
	"testing"
)

// openAt opens a database with the migrations that pass keep.
func openAt(t *testing.T, path string, keep func(v int) bool) *Store {
	t.Helper()
	s, err := open(context.Background(), path, migrationsWhere(keep), "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestUserRoleMigration fails if the rebuild of users that adds the user role (0375) loses an
// account, a passkey or a token (the tables that reference users are deleted with it when the
// table is dropped), drops the rule that keeps a kiosk account a viewer, or does not accept
// every role (a later rebuild of the table must carry the whole list).
func TestUserRoleMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "role.db")
	old := openAt(t, path, func(v int) bool { return v < 375 })
	for _, q := range []string{
		`INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (1, 'root', 'h', 'admin', 'c', 'u')`,
		`INSERT INTO users(id, username, password_hash, role, created_at, updated_at, token_only) VALUES (2, 'tv', '', 'viewer', 'c', 'u', 1)`,
		`INSERT INTO passkeys(user_id, credential_id, public_key, alg, name, created_at) VALUES (1, x'01', x'02', -7, 'laptop', 'c')`,
		`INSERT INTO api_tokens(id, user_id, name, prefix, token_hash, scope, created_at) VALUES ('t1', 1, 'ci', 'gzt_ab', 'hash', 'write', 'c')`,
	} {
		if _, err := old.write.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	_ = old.Close()

	s, err := open(context.Background(), path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	count := func(q string) int {
		var n int
		if err := s.Read().QueryRow(q).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM users`); n != 2 {
		t.Fatalf("%d users after the migration, want 2", n)
	}
	if n := count(`SELECT COUNT(*) FROM passkeys WHERE user_id = 1 AND name = 'laptop'`); n != 1 {
		t.Errorf("the passkey did not survive the rebuild of users: %d", n)
	}
	if n := count(`SELECT COUNT(*) FROM api_tokens WHERE id = 't1' AND user_id = 1`); n != 1 {
		t.Errorf("the token did not survive the rebuild of users: %d", n)
	}
	if n := count(`SELECT COUNT(*) FROM users WHERE id = 2 AND token_only = 1 AND role = 'viewer'`); n != 1 {
		t.Errorf("the kiosk account changed: %d", n)
	}
	for i, role := range []string{"admin", "user", "viewer"} {
		if _, err := s.write.Exec(`INSERT INTO users(username, password_hash, role, created_at, updated_at) VALUES (?, 'h', ?, 'c', 'u')`, "new-"+role, role); err != nil {
			t.Errorf("role %d (%s) refused: %v", i, role, err)
		}
	}
	if _, err := s.write.Exec(`INSERT INTO users(username, password_hash, role, created_at, updated_at) VALUES ('boss', 'h', 'owner', 'c', 'u')`); err == nil {
		t.Error("a role that does not exist was accepted")
	}
	// A kiosk account stays a viewer, by insert and by update (GONZBD-ADR-13).
	if _, err := s.write.Exec(`INSERT INTO users(username, password_hash, role, created_at, updated_at, token_only) VALUES ('k2', '', 'user', 'c', 'u', 1)`); err == nil {
		t.Error("a token-only user was accepted")
	}
	if _, err := s.write.Exec(`UPDATE users SET role = 'user' WHERE id = 2`); err == nil {
		t.Error("a kiosk account was made a user")
	}
	// The user name stays unique without regard to case, and a deleted user takes its tokens along.
	if _, err := s.write.Exec(`INSERT INTO users(username, password_hash, role, created_at, updated_at) VALUES ('ROOT', 'h', 'user', 'c', 'u')`); err == nil {
		t.Error("a user name that differs by case was accepted")
	}
	if _, err := s.write.Exec(`DELETE FROM users WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT COUNT(*) FROM api_tokens`); n != 0 {
		t.Errorf("the tokens of a deleted user stayed: %d", n)
	}
}

// TestJobOwnerMigration fails if the owner of the jobs that exist when 0376 runs is wrong: a job a
// person added in the interface goes to the admin when there is only one, a job another tool
// added through a key stays with the system, and with several admins nobody can say.
func TestJobOwnerMigration(t *testing.T) {
	seed := func(t *testing.T, path string, admins int) {
		old := openAt(t, path, func(v int) bool { return v < 376 })
		defer func() { _ = old.Close() }()
		for i := range admins {
			if _, err := old.write.Exec(`INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (?, ?, 'h', 'admin', 'c', 'u')`, i+1, "admin"+string(rune('a'+i))); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := old.write.Exec(`INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (9, 'eve', 'h', 'viewer', 'c', 'u')`); err != nil {
			t.Fatal(err)
		}
		for _, j := range []struct {
			id  string
			api int
		}{{"gui", 0}, {"tool", 1}, {"keyed", 0}} {
			if _, err := old.write.Exec(`INSERT INTO jobs(id, name, state, position, created_at, updated_at, via_api) VALUES (?, ?, 'completed', 1, 'c', 'u', ?)`, j.id, j.id, j.api); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := old.write.Exec(`INSERT INTO job_key(job_id, key_id) VALUES ('keyed', 'k1')`); err != nil {
			t.Fatal(err)
		}
	}
	owners := func(t *testing.T, path string) map[string]int64 {
		s, err := open(context.Background(), path, builtinMigrations, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = s.Close() }()
		rows, err := s.Read().Query(`SELECT id, owner_id FROM jobs`)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		out := map[string]int64{}
		for rows.Next() {
			var id string
			var o int64
			if err := rows.Scan(&id, &o); err != nil {
				t.Fatal(err)
			}
			out[id] = o
		}
		return out
	}
	t.Run("one admin", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "one.db")
		seed(t, path, 1)
		got := owners(t, path)
		if got["gui"] != 1 || got["tool"] != 0 || got["keyed"] != 0 {
			t.Fatalf("owners = %v, want gui 1 (the admin), tool 0, keyed 0 (the system)", got)
		}
	})
	t.Run("several admins", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "two.db")
		seed(t, path, 2)
		got := owners(t, path)
		if got["gui"] != 0 || got["tool"] != 0 || got["keyed"] != 0 {
			t.Fatalf("owners = %v, want every job with the system: the adder is not known", got)
		}
	})
	t.Run("a new database", func(t *testing.T) {
		s, err := open(context.Background(), filepath.Join(t.TempDir(), "new.db"), builtinMigrations, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = s.Close() }()
		if _, err := s.write.Exec(`INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES ('j', 'j', 'queued', 1, 'c', 'u')`); err != nil {
			t.Fatal(err)
		}
		var o int64
		if err := s.Read().QueryRow(`SELECT owner_id FROM jobs WHERE id = 'j'`).Scan(&o); err != nil || o != 0 {
			t.Fatalf("a job without an owner = %d, %v, want the system", o, err)
		}
	})
}

// TestClientKeyOwnerSurvivesScopes fails if a key a user owns loses its scope when the scope
// migrations run after the owner column exists, or if the owner column is lost by one of them: the
// rebuild of client_keys that adds a scope must carry owner_id (0377) with the scope list.
func TestClientKeyOwnerSurvivesScopes(t *testing.T) {
	s, err := open(context.Background(), filepath.Join(t.TempDir(), "owner.db"), builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if _, err := s.write.Exec(`INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (5, 'u', 'h', 'user', 'c', 'u')`); err != nil {
		t.Fatal(err)
	}
	for _, sc := range allKeyScopes {
		if _, err := s.write.Exec(`INSERT INTO client_keys(id, name, scope, key_hash, prefix, created_at, owner_id) VALUES (?, ?, ?, ?, 'p', 'now', 5)`,
			"o-"+sc, "o-"+sc, sc, "h-"+sc); err != nil {
			t.Fatalf("an owned key with scope %q: %v", sc, err)
		}
	}
	if _, err := s.write.Exec(`DELETE FROM users WHERE id = 5`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM client_keys WHERE owner_id = 5`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the keys of a deleted user stayed: %d, %v", n, err)
	}
}
