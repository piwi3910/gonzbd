package store

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
)

// TestJobNZBsMigration fails if the move of the stored NZB out of the jobs row (0378) loses a
// document, leaves a copy in jobs.nzb (the point of the move is that the row is small), makes a
// job without an NZB look like it has one, or does not delete the document with its job.
func TestJobNZBsMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nzbs.db")
	old := openAt(t, path, func(v int) bool { return v < 378 })
	blob := bytes.Repeat([]byte{0x1f, 0x8b, 7}, 5000)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO jobs(id, name, state, position, nzb, created_at, updated_at) VALUES ('with', 'a', 'queued', 1, ?, 'c', 'u')`, []any{blob}},
		{`INSERT INTO jobs(id, name, state, position, nzb, created_at, updated_at) VALUES ('without', 'b', 'fetching_nzb', 2, NULL, 'c', 'u')`, nil},
	} {
		if _, err := old.write.Exec(q.sql, q.args...); err != nil {
			t.Fatalf("%s: %v", q.sql, err)
		}
	}
	_ = old.Close()

	s, err := open(context.Background(), path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	var got []byte
	if err := s.Read().QueryRow(`SELECT nzb FROM job_nzbs WHERE job_id = 'with'`).Scan(&got); err != nil || !bytes.Equal(got, blob) {
		t.Fatalf("the document of the job did not move intact: %v (%d bytes, want %d)", err, len(got), len(blob))
	}
	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM job_nzbs WHERE job_id = 'without'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("a job without an NZB has %d rows in job_nzbs (%v)", n, err)
	}
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM jobs WHERE nzb IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d jobs still keep the document in their row (%v)", n, err)
	}
	if _, err := s.write.Exec(`DELETE FROM jobs WHERE id = 'with'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM job_nzbs`).Scan(&n); err != nil || n != 0 {
		t.Errorf("the document outlived its job: %d rows (%v)", n, err)
	}
}
