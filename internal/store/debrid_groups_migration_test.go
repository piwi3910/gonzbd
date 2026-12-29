package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestDebridGroupsMigration fails if the migration of GONZBD-295 loses the debrid route a category
// had: a category that named one account becomes a group of that account, "none" and "follow the
// default" stay what they were, and the account of a debrid job stays on it with no group.
func TestDebridGroupsMigration(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 570 {
			before = append(before, m)
		}
	}
	path := filepath.Join(t.TempDir(), "t.db")
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			`INSERT INTO debrid_accounts(id, name, service, token) VALUES ('deb_a', 'main', 'realdebrid', 't')`,
			`INSERT INTO categories(name, position, debrid_account, created_at, updated_at) VALUES ('tv', 1, 'deb_a', 'x', 'x'), ('movies', 2, '', 'x', 'x'), ('misc', 3, 'none', 'x', 'x')`,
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
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = open(ctx, path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	want := map[string][2]string{"tv": {"deb_a", `["deb_a"]`}, "movies": {"", `[]`}, "misc": {"none", `[]`}}
	for name, w := range want {
		var single, group string
		if err := s.Read().QueryRow(`SELECT debrid_account, debrid_accounts FROM categories WHERE name = ?`, name).Scan(&single, &group); err != nil {
			t.Fatal(err)
		}
		if single != w[0] || group != w[1] {
			t.Errorf("%s: debrid_account %q debrid_accounts %q, want %q and %q", name, single, group, w[0], w[1])
		}
	}
	var slots int
	if err := s.Read().QueryRow(`SELECT slots FROM debrid_accounts WHERE id = 'deb_a'`).Scan(&slots); err != nil || slots != 0 {
		t.Errorf("slots = %d (%v), want 0: no limit of Gonzo's", slots, err)
	}
}
