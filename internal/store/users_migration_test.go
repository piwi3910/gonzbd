package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestUsersMigration fails if the migration to several users loses the
// existing admin, changes what the account can sign in with, drops a live
// session or leaves the old single-user table behind.
func TestUsersMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	var before, all []migration
	for _, m := range builtinMigrations {
		all = append(all, m)
		if m.version < 138 {
			before = append(before, m)
		}
	}
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			`INSERT INTO auth_users(id, username, password_hash, created_at, updated_at) VALUES (1, 'pascal', '$argon2id$stored', 'c', 'u')`,
			`INSERT INTO auth_sessions(token_hash, csrf_token, created_at, last_seen, expires_at) VALUES ('th', 'csrf', 'c', 'l', 'e')`,
			`INSERT INTO sab_clients(name, scope, first_seen, last_seen) VALUES ('Sonarr', 'main', 'a', 'b')`,
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	if s, err = open(ctx, path, all, "NORMAL"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	var id int
	var name, hash, role, totp, created string
	if err := s.Read().QueryRow(`SELECT id, username, password_hash, role, totp_secret, created_at FROM users`).
		Scan(&id, &name, &hash, &role, &totp, &created); err != nil {
		t.Fatal(err)
	}
	if id != 1 || name != "pascal" || hash != "$argon2id$stored" || role != "admin" || totp != "" || created != "c" {
		t.Fatalf("user = %d %q %q %q %q %q", id, name, hash, role, totp, created)
	}
	var sid string
	var owner int
	if err := s.Read().QueryRow(`SELECT session_id, user_id FROM auth_sessions WHERE token_hash = 'th'`).Scan(&sid, &owner); err != nil {
		t.Fatal(err)
	}
	if sid == "" || owner != 1 {
		t.Fatalf("session = %q owned by %d", sid, owner)
	}
	if _, err := s.Read().Exec(`SELECT 1 FROM auth_users`); err == nil {
		t.Fatal("auth_users still exists")
	}
	var calls int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM sab_clients WHERE name = 'Sonarr'`).Scan(&calls); err != nil || calls != 1 {
		t.Fatalf("sab_clients lost its rows: %d %v", calls, err)
	}
}
