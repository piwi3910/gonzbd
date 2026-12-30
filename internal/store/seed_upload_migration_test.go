package store

import (
	"context"
	"database/sql"
	"math"
	"path/filepath"
	"testing"
)

// TestMigrationHistoryUploadColumns fails if migration 0590 does not apply over a database that stood
// at 0585: the jobs rows must gain uploaded_bytes and ratio (NULL for a job that never seeded or
// still seeds, the values of the seeding record for a seed that ended, no ratio for an unknown
// size), and the protocol rollup must count the old seeds on the day they ended.
func (s *Store) exec(ctx context.Context, q string, args ...any) (sql.Result, error) {
	var res sql.Result
	err := s.Tx(ctx, func(tx *sql.Tx) (err error) { res, err = tx.ExecContext(ctx, q, args...); return })
	return res, err
}

func TestMigrationHistoryUploadColumns(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 590 {
			before = append(before, m)
		}
	}
	path := filepath.Join(t.TempDir(), "old.db")
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"done", "nosize", "live", "plain"} {
		if _, err := s.exec(ctx, `INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES (?, ?, 'completed', 1, 'c', 'u')`, id, id); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{
		`INSERT INTO job_seed(job_id, state, size, uploaded, started_at, ended_at, reason) VALUES ('done', 'done', 1000, 2500, '2026-12-01T10:00:00Z', '2026-12-05T10:00:00Z', 'ratio')`,
		`INSERT INTO job_seed(job_id, state, size, uploaded, started_at, ended_at, reason) VALUES ('nosize', 'done', 0, 700, '2026-12-01T10:00:00Z', '2026-12-05T11:00:00Z', 'user')`,
		`INSERT INTO job_seed(job_id, state, size, uploaded, started_at) VALUES ('live', 'seeding', 1000, 300, '2026-12-01T10:00:00Z')`,
	} {
		if _, err := s.exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Close()

	s, err = open(ctx, path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatalf("upgrading over 0585: %v", err)
	}
	defer func() { _ = s.Close() }()
	type row struct {
		up    sql.NullInt64
		ratio sql.NullFloat64
	}
	get := func(id string) row {
		var r row
		if err := s.Read().QueryRow(`SELECT uploaded_bytes, ratio FROM jobs WHERE id = ?`, id).Scan(&r.up, &r.ratio); err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := get("done"); !r.up.Valid || r.up.Int64 != 2500 || !r.ratio.Valid || math.Abs(r.ratio.Float64-2.5) > 1e-9 {
		t.Errorf("done seed = %+v, want 2500 bytes and ratio 2.5", r)
	}
	if r := get("nosize"); !r.up.Valid || r.up.Int64 != 700 || r.ratio.Valid {
		t.Errorf("seed without a size = %+v, want 700 bytes and no ratio", r)
	}
	for _, id := range []string{"live", "plain"} {
		if r := get(id); r.up.Valid || r.ratio.Valid {
			t.Errorf("%s = %+v, want NULL (not recorded)", id, r)
		}
	}
	var up, n int64
	var sum float64
	if err := s.Read().QueryRow(`SELECT uploaded_bytes, ratio_sum, ratio_n FROM stats_day_protocol WHERE day = '2026-12-05' AND protocol = 'torrent'`).Scan(&up, &sum, &n); err != nil {
		t.Fatal(err)
	}
	if up != 3200 || n != 1 || math.Abs(sum-2.5) > 1e-9 {
		t.Errorf("rollup = %d bytes, ratio sum %v over %d; want 3200, 2.5, 1 (the seed without a size has no ratio)", up, sum, n)
	}
}

// TestMigrationRepairSaves fails if migration 0600 does not count the jobs that finished after a
// repair before it, once each and on the day they finished, and leaves out the jobs that did not.
func TestMigrationRepairSaves(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 600 {
			before = append(before, m)
		}
	}
	path := filepath.Join(t.TempDir(), "old.db")
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO jobs(id, name, state, position, bytes, created_at, updated_at) VALUES ('saved', 's', 'completed', 1, 900, 'c', '2026-12-05T10:00:00Z')`,
		`INSERT INTO jobs(id, name, state, position, bytes, created_at, updated_at) VALUES ('plain', 'p', 'completed', 2, 500, 'c', '2026-12-05T10:00:00Z')`,
		`INSERT INTO jobs(id, name, state, position, bytes, created_at, updated_at) VALUES ('failed', 'f', 'failed', 3, 500, 'c', '2026-12-05T10:00:00Z')`,
		`INSERT INTO jobs(id, name, state, position, bytes, created_at, updated_at, manual_completed_at) VALUES ('manual', 'm', 'completed', 4, 500, 'c', '2026-12-05T10:00:00Z', '2026-12-06T10:00:00Z')`,
	} {
		if _, err := s.exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"saved", "saved", "failed", "manual"} {
		if _, err := s.exec(ctx, `INSERT INTO job_history(job_id, from_state, to_state, at) VALUES (?, 'verifying', 'repairing', 'u')`, id); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Close()
	s, err = open(ctx, path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatalf("upgrading over 0590: %v", err)
	}
	defer func() { _ = s.Close() }()
	var n, bytes int64
	var day string
	if err := s.Read().QueryRow(`SELECT COUNT(*), COALESCE(SUM(bytes), 0), COALESCE(MIN(day), '') FROM stats_repair_save`).Scan(&n, &bytes, &day); err != nil {
		t.Fatal(err)
	}
	if n != 1 || bytes != 900 || day != "2026-12-05" {
		t.Errorf("repair saves = %d rows, %d bytes, day %q; want 1, 900, 2026-12-05", n, bytes, day)
	}
}

// TestMigrationSeedTimeColumns fails if migration 0625 does not apply over a database that stood at
// 0620: a seed that ended gets its whole start-to-end span as seed seconds, a seed still running
// gets 0, and the protocol rollup counts the old seeds on the day they ended, the goals met being the
// ratio and time endings.
func TestMigrationSeedTimeColumns(t *testing.T) {
	ctx := context.Background()
	var before []migration
	for _, m := range builtinMigrations {
		if m.version < 625 {
			before = append(before, m)
		}
	}
	path := filepath.Join(t.TempDir(), "old.db")
	s, err := open(ctx, path, before, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b", "c", "live"} {
		if _, err := s.exec(ctx, `INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES (?, ?, 'completed', 1, 'c', 'u')`, id, id); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{
		`INSERT INTO job_seed(job_id, state, size, uploaded, started_at, ended_at, reason) VALUES ('a', 'done', 1000, 2500, '2026-12-01T10:00:00Z', '2026-12-01T11:00:00Z', 'ratio')`,
		`INSERT INTO job_seed(job_id, state, size, uploaded, started_at, ended_at, reason) VALUES ('b', 'done', 1000, 100, '2026-12-01T10:00:00Z', '2026-12-01T10:30:00.5Z', 'user')`,
		`INSERT INTO job_seed(job_id, state, size, uploaded, started_at, ended_at, reason) VALUES ('c', 'done', 1000, 100, '2026-12-01T10:00:00Z', '2026-12-02T10:00:00Z', 'time')`,
		`INSERT INTO job_seed(job_id, state, size, uploaded, started_at) VALUES ('live', 'seeding', 1000, 300, '2026-12-01T10:00:00Z')`,
	} {
		if _, err := s.exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Close()
	s, err = open(ctx, path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatalf("upgrading over 0620: %v", err)
	}
	defer func() { _ = s.Close() }()
	want := map[string]int64{"a": 3600, "b": 1800, "c": 86400, "live": 0}
	for id, w := range want {
		var got int64
		if err := s.Read().QueryRow(`SELECT seed_seconds FROM job_seed WHERE job_id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != w {
			t.Errorf("%s: seed seconds = %d, want %d", id, got, w)
		}
	}
	var goals, sum, n int64
	if err := s.Read().QueryRow(`SELECT seed_goal_met, seed_seconds_sum, seed_n FROM stats_day_protocol WHERE day = '2026-12-01' AND protocol = 'torrent'`).Scan(&goals, &sum, &n); err != nil {
		t.Fatal(err)
	}
	if goals != 1 || sum != 5400 || n != 2 {
		t.Errorf("rollup of 12-01 = %d goals, %d s over %d seeds; want 1, 5400, 2", goals, sum, n)
	}
}
