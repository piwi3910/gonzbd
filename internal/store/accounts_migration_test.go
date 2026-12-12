package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestAccountsMigration fails if the migration that introduces shared accounts
// loses the account name and allowance older databases kept on each server
// row: entries with the same name must end up on one account with the largest
// stated allowance, and entries without a name must stay accountless.
func TestAccountsMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	var before, all []migration
	for _, m := range builtinMigrations {
		all = append(all, m)
		if m.version < 132 {
			before = append(before, m)
		}
	}
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range [][]any{
		{"s1", "alpha", "x", 563, 10, "acct", 8},
		{"s2", "alpha ssl-alt", "x", 443, 10, "acct", 12},
		{"s3", "bravo", "y", 563, 10, "", 0},
		{"s4", "charlie", "z", 563, 10, "other", 3},
	} {
		err := s.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO servers (id, name, host, port, max_conns, account, account_max_conns, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, r[0], r[1], r[2], r[3], r[4], r[5], r[6])
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Close()

	if s, err = open(ctx, path, all, "NORMAL"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	got := map[string]string{}
	rows, err := s.Read().Query(`SELECT s.id, COALESCE(a.name,'') || ':' || COALESCE(a.max_conns, 0) FROM servers s LEFT JOIN accounts a ON a.id = s.account_id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id, v string
		if err := rows.Scan(&id, &v); err != nil {
			t.Fatal(err)
		}
		got[id] = v
	}
	_ = rows.Close()
	want := map[string]string{"s1": "acct:12", "s2": "acct:12", "s3": ":0", "s4": "other:3"}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s = %q, want %q", id, got[id], w)
		}
	}
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM accounts`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("accounts = %d, %v; want 2", n, err)
	}
}
