package servers

import (
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/metrics"
	"github.com/piwi3910/gonzbd/internal/nntp"
)

// poolFetcher reports a fixed latency distribution like an nntp.Pool does.
type poolFetcher struct{ fakeFetcher }

func (poolFetcher) Stats() nntp.PoolStats {
	h := metrics.NewHist(metrics.LatencyBounds)
	for range 95 {
		h.Observe(20 * time.Millisecond)
	}
	for range 5 {
		h.Observe(400 * time.Millisecond)
	}
	return nntp.PoolStats{Latency: h.Snapshot()}
}

func newPoolManager(t *testing.T, path string, clk *clock) *Manager {
	t.Helper()
	return NewManager(NewRepo(openStore(t, path)), ManagerOptions{
		NewFetcher:    func(Server) (dl.Fetcher, int, io.Closer) { return poolFetcher{}, 4, nil },
		FlushInterval: time.Hour,
		Now:           clk.Now,
	})
}

// Fails if the stats stop carrying the p95 latency, the day's bytes, the
// missing rate or the recovered count, if bytes_today does not restart at
// local midnight, or if bytes_today and recovered do not survive a restart.
func TestServerStatsExtended(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	clk := &clock{t: time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)}
	m := newPoolManager(t, path, clk)
	j, err := m.repo.Create(context.Background(), Server{Host: "h", Port: 119, MaxConns: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- m.Start(ctx) }()
	for len(m.Eligible()) == 0 {
		time.Sleep(time.Millisecond)
	}
	for range 3 {
		m.Record(j.ID, 1000, dl.OK)
	}
	m.Record(j.ID, 0, dl.Missing)
	m.Record(j.ID, 0, dl.Failed) // transient: not part of the rate
	m.Recovered(j.ID)
	m.Recovered(j.ID)
	m.Recovered("unknown") // ignored

	st, _ := m.Stats(j.ID)
	if st.BytesToday != 3000 || st.RecoveredArticles != 2 || st.MissingRate != 0.25 {
		t.Fatalf("stats %+v", st)
	}
	if st.LatencyP95Ms < 20 || st.LatencyP95Ms > 50 {
		t.Fatalf("p95 = %v ms, want the bucket holding 20 ms", st.LatencyP95Ms)
	}
	b, _ := json.Marshal(st)
	var raw map[string]any
	_ = json.Unmarshal(b, &raw)
	for _, k := range []string{"latency_p95_ms", "bytes_today", "missing_rate", "recovered_articles"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("JSON lacks %q: %s", k, b)
		}
	}

	// A restart on the same day keeps both counters.
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	m2 := newPoolManager(t, path, clk)
	if err := m2.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if st, _ = m2.Stats(j.ID); st.BytesToday != 3000 || st.RecoveredArticles != 2 || st.Bytes != 3000 {
		t.Fatalf("after restart %+v", st)
	}

	// Local midnight starts a new day; lifetime totals stay.
	clk.set(time.Date(2026, 3, 11, 0, 0, 1, 0, time.Local))
	m2.Record(j.ID, 70, dl.OK)
	if st, _ = m2.Stats(j.ID); st.BytesToday != 70 || st.Bytes != 3070 {
		t.Fatalf("next day %+v", st)
	}
}
