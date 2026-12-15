package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestSpeedBitsDefaultKeepsExistingInstalls fails if the migration that makes
// bits the default speed unit changes what an existing installation shows:
// stored preferences without speed_units must get "bytes", and an
// installation with users but no global preference row must get one with
// "bytes". A brand-new database must get no row, so the code default applies.
func TestSpeedBitsDefaultKeepsExistingInstalls(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 360 {
			before = append(before, m)
		}
	}

	t.Run("existing install", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "t.db")
		s, err := open(ctx, path, before, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		err = s.Tx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.Exec(`INSERT INTO users(username, password_hash, role, created_at, updated_at) VALUES ('admin', 'x', 'admin', 'c', 'u')`); err != nil {
				return err
			}
			for key, body := range map[string]string{
				"1": `{"theme":"dark"}`,
				"2": `{"speed_units":"bits"}`,
			} {
				if _, err := tx.Exec(`INSERT INTO user_prefs(user_key, body, updated_at) VALUES (?, ?, 'u')`, key, body); err != nil {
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
		for key, want := range map[string]string{"": "bytes", "1": "bytes", "2": "bits"} {
			var got sql.NullString
			if err := s.Read().QueryRow(`SELECT json_extract(body, '$.speed_units') FROM user_prefs WHERE user_key = ?`, key).Scan(&got); err != nil {
				t.Fatalf("row %q: %v", key, err)
			}
			if got.String != want {
				t.Errorf("row %q: speed_units = %q, want %q", key, got.String, want)
			}
		}
		var theme string
		if err := s.Read().QueryRow(`SELECT json_extract(body, '$.theme') FROM user_prefs WHERE user_key = '1'`).Scan(&theme); err != nil || theme != "dark" {
			t.Errorf("row 1 theme = %q (%v), want dark kept", theme, err)
		}
	})

	t.Run("new install", func(t *testing.T) {
		s, err := open(ctx, filepath.Join(t.TempDir(), "t.db"), builtinMigrations, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		var n int
		if err := s.Read().QueryRow(`SELECT count(*) FROM user_prefs`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("new install has %d preference rows, want 0 so the bits default applies", n)
		}
	})
}
