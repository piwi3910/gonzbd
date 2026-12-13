package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestFailureCodeBackfill fails if the migration that adds failure_code does
// not give jobs that failed before it the code their message gave them, or
// touches jobs that did not fail.
func TestFailureCodeBackfill(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.db")
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 146 {
			before = append(before, m)
		}
	}
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	type row struct{ id, state, from, why, want string }
	rows := []row{
		{"a", "failed", "downloading", "12 of 100 articles missing on all servers", "articles_missing"},
		{"b", "failed", "extracting", "extract failed: the archive needs a password (x.rar); see the stage log", "password_required"},
		{"c", "failed", "repairing", "repair failed: nothing", "repair_insufficient"},
		{"d", "failed", "verifying", "verify failed: 12 blocks are damaged or missing but only 3 recovery blocks are available", "failed"},
		{"e", "failed", "queued", "fetching NZB: 404", "fetch_failed"},
		{"f", "failed", "finalizing", "finalize failed: No Space left on device", "no_space"},
		{"g", "failed", "downloading", "interrupted during extracting and its downloaded data is gone", "interrupted"},
		{"h", "failed", "extracting", "extract failed: boom", "extract_failed"},
		{"i", "failed", "finalizing", "finalize failed: rename", "publish_failed"},
		{"j", "failed", "downloading", "download stopped: weird", "failed"},
		{"k", "completed", "verifying", "", ""},
	}
	err = s.Tx(ctx, func(tx *sql.Tx) error {
		for i, r := range rows {
			if _, err := tx.Exec(`INSERT INTO jobs(id, name, state, explanation, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 'c', 'u')`,
				r.id, r.id, r.state, r.why, i); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, ?, 'x')`,
				r.id, r.from, r.state, r.why); err != nil {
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
	for _, r := range rows {
		var got string
		if err := s.Read().QueryRow(`SELECT failure_code FROM jobs WHERE id = ?`, r.id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != r.want {
			t.Errorf("job %s: failure_code = %q, want %q", r.id, got, r.want)
		}
	}
}
