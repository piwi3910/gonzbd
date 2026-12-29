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
