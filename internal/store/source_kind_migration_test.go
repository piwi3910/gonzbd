package store

import (
	"context"
	"path/filepath"
	"testing"
)

// TestMigrateExistingJobsAsNZB fails if the migration that adds the source kind (0460) leaves a job
// recorded before it without the kind nzb, lets a stray kind in, loses the byte and job counts of the
// statistics that were recorded before they had a protocol, or invents them for a day without data.
func TestMigrateExistingJobsAsNZB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kind.db")
	old := openAt(t, path, func(v int) bool { return v < 460 })
	for _, q := range []string{
		`INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES ('a', 'queued one', 'queued', 1, 'c', 'u')`,
		`INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES ('b', 'done one', 'completed', 2, 'c', 'u')`,
		`INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES ('c', 'failed one', 'failed', 3, 'c', 'u')`,
		`INSERT INTO stats_day_server(day, server_id, name, bytes) VALUES ('2026-01-01', 's1', 'one', 100)`,
		`INSERT INTO stats_day_server(day, server_id, name, bytes) VALUES ('2026-01-01', 's2', 'two', 50)`,
		`INSERT INTO stats_day_server(day, server_id, name, bytes) VALUES ('2026-01-02', 's1', 'one', 7)`,
		`INSERT INTO stats_day_category(day, category, bytes, jobs_ok, jobs_failed, jobs_cancelled) VALUES ('2026-01-01', 'tv', 10, 2, 1, 0)`,
		`INSERT INTO stats_day_category(day, category, bytes, jobs_ok, jobs_failed, jobs_cancelled) VALUES ('2026-01-01', 'movies', 20, 3, 0, 4)`,
		`INSERT INTO stats_day_category(day, category, bytes, jobs_ok, jobs_failed, jobs_cancelled) VALUES ('2026-01-03', 'tv', 5, 1, 0, 0)`,
	} {
		if _, err := old.write.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	_ = old.Close()

	s, err := open(context.Background(), path, builtinMigrations, "NORMAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()

	var n int
	if err := s.Read().QueryRow(`SELECT COUNT(*) FROM jobs WHERE kind = 'nzb'`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("%d of 3 existing jobs are nzb (%v)", n, err)
	}
	// A job inserted without a kind is nzb as well.
	if _, err := s.write.Exec(`INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES ('d', 'new', 'queued', 4, 'c', 'u')`); err != nil {
		t.Fatal(err)
	}
	var kind string
	if err := s.Read().QueryRow(`SELECT kind FROM jobs WHERE id = 'd'`).Scan(&kind); err != nil || kind != "nzb" {
		t.Errorf("a job inserted without a kind has kind %q (%v)", kind, err)
	}
	if _, err := s.write.Exec(`INSERT INTO jobs(id, name, state, position, kind, created_at, updated_at) VALUES ('e', 'x', 'queued', 5, 'ftp', 'c', 'u')`); err == nil {
		t.Error("a job with the kind ftp was accepted")
	}
	if _, err := s.write.Exec(`INSERT INTO jobs(id, name, state, position, kind, created_at, updated_at) VALUES ('f', 'x', 'queued', 5, 'torrent', 'c', 'u')`); err != nil {
		t.Errorf("a torrent job was refused: %v", err)
	}

	type row struct{ bytes, ok, failed, cancelled int64 }
	got := map[string]row{}
	rows, err := s.Read().Query(`SELECT day, protocol, bytes, jobs_ok, jobs_failed, jobs_cancelled FROM stats_day_protocol`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var day, proto string
		var r row
		if err := rows.Scan(&day, &proto, &r.bytes, &r.ok, &r.failed, &r.cancelled); err != nil {
			t.Fatal(err)
		}
		if proto != "nzb" {
			t.Errorf("recorded statistics got the protocol %q, want nzb", proto)
		}
		got[day] = r
	}
	want := map[string]row{
		"2026-01-01": {150, 5, 1, 4},
		"2026-01-02": {7, 0, 0, 0},
		"2026-01-03": {0, 1, 0, 0},
	}
	if len(got) != len(want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
	for day, w := range want {
		if got[day] != w {
			t.Errorf("%s = %+v, want %+v", day, got[day], w)
		}
	}
}
