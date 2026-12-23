package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestProtocolLimitsMigration fails if the migration of GONZBD-251 loses a limit an installation had:
// the direct group must get the lowest limit that was set among web files, remote files and debrid
// (an unset or zero one is unlimited and does not count), the torrent limit must stay and also become
// the upload limit, the old keys must be gone, the global limit must not move, and a schedule rule
// must read as global.
func TestProtocolLimitsMigration(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 540 {
			before = append(before, m)
		}
	}
	run := func(t *testing.T, seed map[string]string) map[string]string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "t.db")
		s, err := open(ctx, path, before, "NORMAL")
		if err != nil {
			t.Fatal(err)
		}
		err = s.Tx(ctx, func(tx *sql.Tx) error {
			for k, v := range seed {
				if _, err := tx.Exec(`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, 'u')`, k, v); err != nil {
					return err
				}
			}
			_, err := tx.Exec(`INSERT INTO schedules(id, position, days, time, action, value) VALUES ('r1', 0, 'mon', '08:00', 'bandwidth', 1000)`)
			return err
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
		var target string
		if err := s.Read().QueryRow(`SELECT target FROM schedules WHERE id = 'r1'`).Scan(&target); err != nil || target != "" {
			t.Errorf("schedule target = %q (%v), want the global one", target, err)
		}
		rows, err := s.Read().Query(`SELECT key, value FROM settings WHERE key LIKE 'bandwidth_limit%'`)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		out := map[string]string{}
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				t.Fatal(err)
			}
			out[k] = v
		}
		return out
	}

	t.Run("limits set", func(t *testing.T) {
		got := run(t, map[string]string{
			"bandwidth_limit": "9000", "bandwidth_limit.http": "5000", "bandwidth_limit.remote": "3000",
			"bandwidth_limit.debrid": "0", "bandwidth_limit.torrent": "2000",
		})
		want := map[string]string{
			"bandwidth_limit": "9000", "bandwidth_limit.direct": "3000", "bandwidth_limit.torrent": "2000", "bandwidth_limit.torrent_up": "2000",
		}
		if len(got) != len(want) {
			t.Fatalf("limits = %v, want %v", got, want)
		}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s = %q, want %q (all: %v)", k, got[k], v, got)
			}
		}
	})
	t.Run("only one set", func(t *testing.T) {
		got := run(t, map[string]string{"bandwidth_limit.debrid": "700"})
		if got["bandwidth_limit.direct"] != "700" || len(got) != 1 {
			t.Errorf("limits = %v, want only direct = 700", got)
		}
	})
	t.Run("none set", func(t *testing.T) {
		if got := run(t, map[string]string{"bandwidth_limit": "100"}); len(got) != 1 || got["bandwidth_limit"] != "100" {
			t.Errorf("limits = %v, want the global limit alone", got)
		}
	})
}
