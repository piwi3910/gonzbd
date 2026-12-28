package search

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

func TestMatchScoreOrder(t *testing.T) {
	cases := []struct {
		text, q string
		want    float64
		ok      bool
	}{
		{"Pause all downloads", "pause all downloads", 0, true},
		{"Pause all downloads", "pa", 1, true},
		{"Blender.Open.Movie", "movie", 2.02, true},
		{"Blender.Open.Movie", "lender", 3.001, true},
		{"Blender.Open.Movie", "blen mov", 4, true},
		{"Blender.Open.Movie", "bom", 5, true},
		{"Blender.Open.Movie", "xyz", 0, false},
	}
	for _, c := range cases {
		got, ok := MatchScore(c.text, c.q)
		if ok != c.ok || (ok && (got < c.want-0.0001 || got > c.want+0.0001)) {
			t.Errorf("MatchScore(%q, %q) = %v, %v; want %v, %v", c.text, c.q, got, ok, c.want, c.ok)
		}
	}
}

func TestPrefixRange(t *testing.T) {
	lo, hi, ok := prefixRange("Ubuntu")
	if !ok || lo != "ubuntu" || hi != "ubuntv" {
		t.Fatalf("%q %q %v", lo, hi, ok)
	}
}

func newBenchService(tb testing.TB, n int) *Service {
	tb.Helper()
	st, err := store.Open(context.Background(), filepath.Join(tb.TempDir(), "s.db"))
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = st.Close() })
	rng := rand.New(rand.NewSource(1)) //nolint:gosec // deterministic benchmark corpus
	words := []string{"Ubuntu", "Debian", "Blender", "Sprite", "Fright", "Podcast", "Archive", "Movie", "Show", "Season", "Complete", "x264", "2160p", "FLAC", "Remastered"}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	err = st.Tx(context.Background(), func(tx *sql.Tx) error {
		stmt, err := tx.Prepare(`INSERT INTO jobs(id, name, category, priority, state, bytes, position, created_at, updated_at) VALUES (?, ?, '', 0, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer func() { _ = stmt.Close() }()
		for i := 0; i < n; i++ {
			name := fmt.Sprintf("%s.%s.%s.%d", words[rng.Intn(len(words))], words[rng.Intn(len(words))], words[rng.Intn(len(words))], i)
			state := "completed"
			if i%1000 == 0 {
				state = "queued"
			}
			ts := base.Add(time.Duration(i) * time.Second).Format(time.RFC3339Nano)
			if _, err := stmt.Exec(fmt.Sprintf("id%07d", i), name, state, int64(i)*1000, i, ts, ts); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		tb.Fatal(err)
	}
	return &Service{DB: st.Read()}
}

// TestPlansUseTheIndex fails if the prefix query stops using the name index,
// which would make every keystroke a table scan.
func TestPlansUseTheIndex(t *testing.T) {
	s := newBenchService(t, 2000)
	rows, err := s.DB.Query(`EXPLAIN QUERY PLAN SELECT id, name, state, bytes, kind FROM jobs WHERE name COLLATE NOCASE >= ?1 AND name COLLATE NOCASE < ?2 LIMIT 32`, "ubuntu", "ubuntv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var plan string
	for rows.Next() {
		var a, b, c int
		var d string
		if err := rows.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		plan += d + ";"
	}
	if !strings.Contains(plan, "jobs_name_nocase") {
		t.Fatalf("plan = %s", plan)
	}
}

// BenchmarkSearch is one palette query over 200,000 jobs, nearly all of them
// history: a prefix that matches many rows, a word inside names, a query
// that matches nothing (the worst case for the contains window) and a short
// one.
func BenchmarkSearch(b *testing.B) {
	s := newBenchService(b, 200_000)
	ctx := context.Background()
	for _, q := range []string{"ubuntu", "sprite", "zzzzzz", "pa", "blender open"} {
		b.Run(q, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := s.Query(ctx, q, 20); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// TestSettingsCatalogNamesNoMediaManager: the settings catalog, its keywords
// included, never names the apps that use the SABnzbd API, so a search for
// them finds nothing and no hidden keyword reintroduces the names.
func TestSettingsCatalogNamesNoMediaManager(t *testing.T) {
	for _, s := range settingsCatalog {
		all := strings.ToLower(s.title + " " + s.paneLabel + " " + s.keywords)
		for _, w := range strings.Fields(all) {
			switch w {
			case "sonarr", "radarr", "lidarr", "readarr", "whisparr", "arr":
				t.Errorf("setting %q carries the keyword %q", s.title, w)
			}
		}
	}
	for _, q := range []string{"sonarr", "radarr"} {
		if got := searchSettings(q); len(got) != 0 {
			t.Errorf("searchSettings(%q) = %d results, want none", q, len(got))
		}
	}
}
