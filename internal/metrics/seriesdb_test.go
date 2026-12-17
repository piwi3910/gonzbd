package metrics

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

func openSeriesDB(t *testing.T, path string) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func addServers(t *testing.T, st *store.Store, ids ...string) {
	t.Helper()
	for _, id := range ids {
		err := st.Tx(context.Background(), func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO servers (id, name, host, port, max_conns, created_at, updated_at) VALUES (?, ?, 'h', 563, 5, 'x', 'x')`, id, id)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func feed(s *Series, from time.Time, seconds int, net float64) {
	for i := 0; i < seconds; i += 2 {
		s.Observe(seriesSummary(from.Add(time.Duration(i)*time.Second), net))
	}
}

func countRows(t *testing.T, st *store.Store, where string) int {
	t.Helper()
	var n int
	if err := st.Read().QueryRow(`SELECT count(*) FROM series_slots ` + where).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSeriesSurvivesRestartWithGap(t *testing.T) {
	// Fails without persistence: a new Series on the same database would be empty.
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "s.db")
	st := openSeriesDB(t, path)
	addServers(t, st, "a", "b")
	p := &SeriesStore{St: st}
	t0 := time.Unix(1_700_000_000, 0)
	s := NewSeries()
	feed(s, t0, 600, 1000) // ten minutes
	if err := p.Flush(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()

	// Restart ten minutes later.
	st2 := openSeriesDB(t, path)
	p2 := &SeriesStore{St: st2}
	s2 := NewSeries()
	restart := t0.Add(20 * time.Minute)
	if err := p2.Load(ctx, s2, restart); err != nil {
		t.Fatal(err)
	}
	feed(s2, restart, 120, 3000)
	res, err := s2.Query(30*time.Minute, time.Minute, "")
	if err != nil {
		t.Fatal(err)
	}
	var old, gap, fresh int
	for _, v := range res.NetworkBytesPerSec {
		switch {
		case v != v:
			gap++
		case v == 1000:
			old++
		case v == 3000:
			fresh++
		default:
			t.Fatalf("unexpected value %v (no interpolation across the downtime): %v", v, res.NetworkBytesPerSec)
		}
	}
	if old < 8 || gap < 8 || fresh < 1 {
		t.Fatalf("old %d, gap %d, fresh %d: %v", old, gap, fresh, res.NetworkBytesPerSec)
	}
	if v := res.NetworkBytesPerSec[len(res.NetworkBytesPerSec)-1]; v != 3000 {
		t.Fatalf("newest bucket %v", v)
	}
	sv, err := s2.Query(30*time.Minute, time.Minute, "a")
	if err != nil {
		t.Fatalf("per-server series not restored: %v", err)
	}
	if v := sv.NetworkBytesPerSec[len(sv.NetworkBytesPerSec)-1]; v != 1500 {
		t.Fatalf("server a newest bucket %v", v)
	}
}

func TestSeriesFlushWritesOnlyFinishedSlots(t *testing.T) {
	ctx := context.Background()
	st := openSeriesDB(t, filepath.Join(t.TempDir(), "s.db"))
	addServers(t, st, "a", "b")
	p := &SeriesStore{St: st}
	t0 := time.Unix(1_700_000_000, 0).Truncate(10 * time.Second)
	s := NewSeries()
	feed(s, t0, 35, 1000) // slots 0..3, the fourth is not finished
	if err := p.Flush(ctx, s, false); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, st, `WHERE scope = 'global'`); n != 3 {
		t.Fatalf("global rows after a periodic flush: %d, want 3", n)
	}
	if n := countRows(t, st, `WHERE scope = 's:a'`); n != 3 {
		t.Fatalf("server rows: %d", n)
	}
	if err := p.Flush(ctx, s, false); err != nil || countRows(t, st, `WHERE scope = 'global'`) != 3 {
		t.Fatalf("a second flush must not write again: %v", err)
	}
	if err := p.Flush(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, st, `WHERE scope = 'global'`); n != 4 {
		t.Fatalf("final flush must write the slot being filled: %d", n)
	}
}

func TestSeriesRetentionPruned(t *testing.T) {
	// Fails if rows older than the ring are kept: the table would grow forever.
	ctx := context.Background()
	st := openSeriesDB(t, filepath.Join(t.TempDir(), "s.db"))
	addServers(t, st, "a", "b")
	p := &SeriesStore{St: st}
	t0 := time.Unix(1_700_000_000, 0)
	s := NewSeries()
	for day := 0; day < 3; day++ {
		feed(s, t0.Add(time.Duration(day)*24*time.Hour), 24*3600, 1000)
		if err := p.Flush(ctx, s, false); err != nil {
			t.Fatal(err)
		}
	}
	if n := countRows(t, st, `WHERE scope = 'global'`); n > SeriesSlots {
		t.Fatalf("global rows %d exceed the %d slots of a day", n, SeriesSlots)
	}
	var oldest int64
	if err := st.Read().QueryRow(`SELECT min(slot) FROM series_slots`).Scan(&oldest); err != nil {
		t.Fatal(err)
	}
	if newest := s.global.r[0].slot; oldest <= newest-SeriesSlots {
		t.Fatalf("oldest stored slot %d is older than 24h before %d", oldest, newest)
	}
}

func TestSeriesDroppedWithServer(t *testing.T) {
	// Fails if a deleted server's history stays in the database or in memory.
	ctx := context.Background()
	st := openSeriesDB(t, filepath.Join(t.TempDir(), "s.db"))
	addServers(t, st, "a", "b")
	p := &SeriesStore{St: st}
	s := NewSeries()
	feed(s, time.Unix(1_700_000_000, 0), 300, 1000)
	if err := p.Flush(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	if countRows(t, st, `WHERE scope = 's:b'`) == 0 {
		t.Fatal("nothing stored for b")
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error { _, err := tx.Exec(`DELETE FROM servers WHERE id = 'b'`); return err }); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, st, `WHERE scope = 's:b'`); n != 0 {
		t.Fatalf("%d rows of the deleted server remain", n)
	}
	if err := p.Flush(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Query(time.Hour, time.Minute, "b"); err == nil {
		t.Fatal("the in-memory series of a deleted server must be dropped")
	}
	if countRows(t, st, `WHERE scope = 's:b'`) != 0 || countRows(t, st, `WHERE scope = 's:a'`) == 0 {
		t.Fatal("only b's rows may go")
	}
}

func TestSeriesRunFlushesAtShutdown(t *testing.T) {
	// Fails if Run returns without writing: a graceful stop would lose up to a minute.
	st := openSeriesDB(t, filepath.Join(t.TempDir(), "s.db"))
	addServers(t, st, "a", "b")
	p := &SeriesStore{St: st}
	s := NewSeries()
	feed(s, time.Unix(1_700_000_000, 0), 25, 1000)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { p.Run(ctx, s); close(done) }()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
	}
	if n := countRows(t, st, `WHERE scope = 'global'`); n != 3 {
		t.Fatalf("rows after shutdown: %d, want 3", n)
	}
}

func TestSeriesObserveStillAllocationFree(t *testing.T) {
	s := NewSeries()
	t0 := time.Unix(1_700_000_000, 0)
	sum := seriesSummary(t0, 1000)
	s.Observe(sum)
	i := 0
	if a := testing.AllocsPerRun(200, func() { i += 2; sum.Time = t0.Add(time.Duration(i) * time.Second); s.Observe(sum) }); a != 0 {
		t.Fatalf("Observe allocates %v", a)
	}
}
