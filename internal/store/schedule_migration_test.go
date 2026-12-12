package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestScheduleMigration fails if the migration that turns schedule rules into
// windows loses a rule saved before it, or changes what such a rule means:
// they must keep their order, days, time, action and value, stay enabled,
// stay open-ended (no until) and keep letting Force-priority jobs through.
func TestScheduleMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	var before, all []migration
	for _, m := range builtinMigrations {
		all = append(all, m)
		if m.version < 136 {
			before = append(before, m)
		}
	}
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		for _, r := range [][]any{
			{"r1", 0, "mon,tue,wed,thu,fri", "07:30", "bandwidth", 5_000_000},
			{"r2", 1, "sat,sun", "23:00", "pause", nil},
			{"r3", 2, "sun", "01:00", "pause_postprocessing", nil},
		} {
			if _, err := tx.Exec(`INSERT INTO schedules (id, position, days, time, action, value) VALUES (?,?,?,?,?,?)`, r...); err != nil {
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
	rows, err := s.Read().Query(`SELECT id, position, days, time, action, COALESCE(value, -1), name, until_time, categories, ignore_force, enabled
		FROM schedules ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	type row struct {
		id          string
		pos         int
		days, from  string
		action      string
		value       int64
		name, until string
		cats        string
		ignore, on  bool
	}
	want := []row{
		{"r1", 0, "mon,tue,wed,thu,fri", "07:30", "bandwidth", 5_000_000, "", "", "[]", true, true},
		{"r2", 1, "sat,sun", "23:00", "pause", -1, "", "", "[]", true, true},
		{"r3", 2, "sun", "01:00", "pause_postprocessing", -1, "", "", "[]", true, true},
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.pos, &r.days, &r.from, &r.action, &r.value, &r.name, &r.until, &r.cats, &r.ignore, &r.on); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != len(want) {
		t.Fatalf("%d rules after the migration, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("rule %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
