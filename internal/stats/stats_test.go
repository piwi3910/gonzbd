package stats

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/store"
)

var testNow = time.Date(2026, 12, 12, 15, 30, 0, 0, time.UTC)

type env struct {
	t   *testing.T
	st  *store.Store
	svc *Service
	now time.Time
	srv []ServerInfo
	bps float64
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{t: t, st: st, now: testNow}
	e.svc = New(Options{
		Store: st, Now: func() time.Time { return e.now },
		Servers: func() []ServerInfo { return e.srv },
		Speed:   func() float64 { return e.bps },
	})
	return e
}

func (e *env) count(table string) int {
	e.t.Helper()
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *env) flush() {
	e.t.Helper()
	if err := e.svc.Flush(context.Background()); err != nil {
		e.t.Fatal(err)
	}
}

func finished(id string, state job.State, cat string, bytes int64, took time.Duration, at time.Time, why string) job.Job {
	return job.Job{ID: id, State: state, Category: cat, Bytes: bytes, Explanation: why, CreatedAt: at.Add(-took), UpdatedAt: at}
}

// A rollup row older than 13 months is deleted in every table, and the
// oldest kept day survives.
func TestDailyRollupRetention(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	cutoff := e.now.AddDate(0, -RetentionMonths, 0) // 2025-11-12
	old, edge := cutoff.AddDate(0, 0, -1), cutoff

	for i, at := range []time.Time{old, edge, e.now} {
		e.now = at
		e.bps = 5e6
		e.srv = []ServerInfo{{ID: "s1", Name: "Alpha", Bytes: int64(i) * 100, OK: int64(i) * 10}}
		e.svc.Observe(finished("ok"+at.Format("0102"), job.Completed, "tv", 1000, 3*time.Minute, at, ""))
		e.svc.Observe(finished("bad"+at.Format("0102"), job.Failed, "tv", 1000, time.Minute, at, "missing articles"))
		e.svc.Sample()
		e.srv[0].Bytes += 50
		e.svc.Sample()
	}
	e.now = testNow
	e.flush()
	for _, tbl := range rollupTables {
		if e.count(tbl) < 3 {
			t.Fatalf("%s has %d rows before pruning, want one per day", tbl, e.count(tbl))
		}
	}

	if err := e.svc.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range rollupTables {
		var oldest string
		if err := e.st.Read().QueryRow(`SELECT MIN(day) FROM ` + tbl).Scan(&oldest); err != nil {
			t.Fatal(err)
		}
		if oldest != edge.Format(DayFmt) {
			t.Errorf("%s: oldest day after prune is %s, want %s (13 months back, kept)", tbl, oldest, edge.Format(DayFmt))
		}
	}
}

// Jobs, durations, failures, speed and server counters land in the right
// rollups, and nothing is counted twice.
func TestRecorderCounts(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	at := e.now
	e.svc.Observe(finished("a", job.Completed, "movies", 4000, 90*time.Second, at, ""))
	e.svc.Observe(finished("a", job.Completed, "movies", 4000, 90*time.Second, at, "")) // same state again (a priority change)
	e.svc.Observe(finished("b", job.Completed, "movies", 6000, 30*time.Minute, at, ""))
	e.svc.Observe(finished("c", job.Failed, "tv", 0, time.Minute, at, "5 of 100 articles missing on all servers"))
	e.svc.Observe(finished("d", job.Cancelled, "tv", 0, time.Minute, at, ""))
	e.svc.Observe(finished("e", job.Downloading, "tv", 0, time.Minute, at, ""))

	e.srv = []ServerInfo{{ID: "p", Name: "Alpha", Bytes: 1000, OK: 100, Missing: 1}, {ID: "f", Name: "Block", Fallback: true, Bytes: 10, OK: 1}}
	e.svc.Sample() // baseline
	e.bps = 10e6
	e.srv = []ServerInfo{{ID: "p", Name: "Alpha", Bytes: 3000, OK: 300, Missing: 11}, {ID: "f", Name: "Block", Fallback: true, Bytes: 10, OK: 1}}
	e.svc.Sample()
	e.bps = 20e6
	e.svc.Sample()
	e.bps = 0
	e.svc.Sample()     // idle: no speed sample
	e.srv[1].Bytes = 5 // a counter that restarted
	e.srv = append(e.srv, ServerInfo{ID: "n", Name: "New", Bytes: 7, OK: 2})
	e.svc.Sample()
	e.flush()

	day := Range{From: "2026-12-12", To: "2026-12-12"}
	cats, err := e.svc.Categories(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats.Categories) != 2 {
		t.Fatalf("%+v", cats)
	}
	m, tv := cats.Categories[0], cats.Categories[1]
	if m.Category != "movies" || m.Bytes != 10000 || m.Jobs != 2 || m.Succeeded != 2 || *m.Success != 1 || m.Share != 1 {
		t.Errorf("movies: %+v", m)
	}
	if tv.Category != "tv" || tv.Jobs != 2 || tv.Failed != 2 || *tv.Success != 0 {
		t.Errorf("tv: %+v", tv)
	}

	d, err := e.svc.Durations(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if d.Total != 2 || d.Buckets[0].Jobs != 1 || d.Buckets[4].Jobs != 1 || len(d.Buckets) != 9 || d.Buckets[8].MaxMinutes != nil {
		t.Errorf("durations: %+v", d)
	}

	f, err := e.svc.Failures(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if f.Total != 2 || len(f.Reasons) != 2 {
		t.Errorf("failures: %+v", f)
	}
	got := map[string]int64{}
	for _, r := range f.Reasons {
		got[r.Reason] = r.Jobs
	}
	if got[ReasonMissingArticles] != 1 || got[ReasonCancelled] != 1 {
		t.Errorf("failures: %+v", f)
	}

	// 2026-12-12 is a Saturday; the sampler ran in hour 15 with 10 and 20 MB/s.
	h, err := e.svc.Heatmap(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if c := h.Cells[5][15]; c == nil || *c != 15 || h.Samples != 2 || h.Cells[5][14] != nil {
		t.Errorf("heatmap: %+v", h.Cells[5])
	}

	v, err := e.svc.Volume(ctx, day, BucketDay, ByServer)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Buckets) != 1 || len(v.Series) != 3 {
		t.Fatalf("volume: %+v", v)
	}
	by := map[string]Series{}
	for _, s := range v.Series {
		by[s.Key] = s
	}
	// Alpha: 2000 bytes since the baseline; the idle sample added nothing.
	if by["p"].Values[0] != 2000 || by["f"].Values[0] != 5 || by["n"].Values[0] != 7 {
		t.Errorf("volume bytes: %+v", v.Series)
	}
	if mr := by["p"].MissingRate[0]; mr == nil || *mr < 0.0476 || *mr > 0.0477 { // 10 / (200 + 10)
		t.Errorf("missing rate: %v", mr)
	}
	if !by["f"].Fallback || v.Series[len(v.Series)-1].Key != "f" {
		t.Errorf("fallback server should be last: %+v", v.Series)
	}

	s, err := e.svc.Summary(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if s.Bytes != 2012 || s.Jobs != 4 || s.Succeeded != 2 || *s.AvgMBps != 15 || s.FallbackBytes != 5 {
		t.Errorf("summary: %+v", s)
	}

	// Flushing again with nothing new changes nothing; the same job state
	// twice, even across flushes, is counted once.
	e.svc.Observe(finished("a", job.Completed, "movies", 4000, 90*time.Second, at, ""))
	e.flush()
	cats, _ = e.svc.Categories(ctx, day)
	if cats.Categories[0].Jobs != 2 {
		t.Errorf("a duplicate notification was counted: %+v", cats.Categories[0])
	}
}

// Volume buckets by week and month, zero-filled, and by category.
func TestVolumeBuckets(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for _, d := range []string{"2026-11-30", "2026-12-01", "2026-12-06", "2026-12-07"} {
		at, _ := time.Parse(DayFmt, d)
		e.svc.Observe(finished("j"+d, job.Completed, "tv", 100, time.Minute, at.Add(time.Hour), ""))
	}
	e.flush()
	r := Range{From: "2026-11-30", To: "2026-12-12"}
	w, err := e.svc.Volume(ctx, r, BucketWeek, ByCategory)
	if err != nil {
		t.Fatal(err)
	}
	// Weeks start on Monday: 11-30, 12-07.
	if len(w.Buckets) != 2 || w.Buckets[0] != "2026-11-30" || w.Series[0].Values[0] != 300 || w.Series[0].Values[1] != 100 {
		t.Errorf("weeks: %+v", w)
	}
	m, err := e.svc.Volume(ctx, r, BucketMonth, ByCategory)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Buckets) != 2 || m.Series[0].Values[0] != 100 || m.Series[0].Values[1] != 300 {
		t.Errorf("months: %+v", m)
	}
	if _, err := e.svc.Volume(ctx, Range{From: "2026-12-12", To: "2026-12-01"}, BucketDay, ByServer); err == nil {
		t.Error("an inverted range must be refused")
	}
	if _, err := e.svc.Volume(ctx, r, "hour", ByServer); err == nil {
		t.Error("an unknown bucket must be refused")
	}
}

// The first start backfills from jobs and server_daily once.
func TestBackfillFromHistory(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	jobs := job.NewRepo(e.st)
	mk := func(cat string, path ...job.State) string {
		j, err := jobs.Create(ctx, job.NewJob{Name: "x", Category: cat, Bytes: 500, NZB: []byte("<nzb/>")})
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range path {
			why := ""
			if job.RequiresExplanation(s) {
				why = "par2 repair failed: too much damage"
			}
			if err := jobs.Transition(ctx, j.ID, s, why); err != nil {
				t.Fatal(err)
			}
		}
		return j.ID
	}
	mk("tv", job.Queued, job.Downloading, job.Verifying, job.Repairing, job.Extracting, job.Finalizing, job.Completed)
	mk("tv", job.Queued, job.Downloading, job.Finalizing, job.Completed)
	mk("", job.Queued, job.Downloading, job.Failed)
	mk("tv", job.Queued, job.Cancelled)
	mk("tv", job.Queued) // still queued: not counted
	srv, err := servers.NewRepo(e.st).Create(ctx, servers.Server{Name: "Block", Host: "news.example.net", Port: 563, MaxConns: 4, Role: servers.RoleFallback})
	if err != nil {
		t.Fatal(err)
	}
	err = e.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO server_daily (server_id, day, bytes) VALUES (?, '2026-11-01', 7000), (?, '2026-11-02', 0)`, srv.ID, srv.ID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ { // the second run must change nothing
		if err := e.svc.Backfill(ctx); err != nil {
			t.Fatal(err)
		}
	}
	rg := Range{From: "2026-01-01", To: "2099-01-01"}
	cats, err := e.svc.Categories(ctx, rg)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]CategoryRow{}
	for _, c := range cats.Categories {
		by[c.Category] = c
	}
	if tv := by["tv"]; tv.Jobs != 3 || tv.Succeeded != 2 || tv.Failed != 1 || tv.Bytes != 1000 {
		t.Errorf("tv: %+v", tv)
	}
	if u := by[""]; u.Jobs != 1 || u.Label != "uncategorized" {
		t.Errorf("uncategorized: %+v", u)
	}
	sum, err := e.svc.Summary(ctx, rg)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Repaired != 1 || sum.Bytes != 7000 || sum.FallbackBytes != 7000 {
		t.Errorf("summary: %+v", sum)
	}
	f, _ := e.svc.Failures(ctx, rg)
	got := map[string]int64{}
	for _, r := range f.Reasons {
		got[r.Reason] = r.Jobs
	}
	if got[ReasonRepairFailed] != 1 || got[ReasonCancelled] != 1 {
		t.Errorf("failures: %+v", f)
	}
	if n := e.count("stats_day_server"); n != 1 {
		t.Errorf("%d server rows, want only the day with bytes", n)
	}
}

func TestClassify(t *testing.T) {
	for _, c := range []struct {
		state job.State
		why   string
		want  string
	}{
		{job.Failed, "12 of 400 articles missing on all servers", ReasonMissingArticles},
		{job.Failed, "40 blocks are damaged or missing but only 3 recovery blocks exist in this NZB; stopping early", ReasonMissingArticles},
		{job.Failed, "extract failed: wrong password; see the stage log", ReasonPassword},
		{job.Failed, "fetching NZB: HTTP 404", ReasonNZBFetch},
		{job.Failed, "no space left on /incomplete (a write failed)", ReasonNoSpace},
		{job.Failed, "extract failed after 2 attempts: bad archive; see the stage log", ReasonExtractFailed},
		{job.Failed, "par2 failed: cannot repair", ReasonRepairFailed},
		{job.Failed, "interrupted while fetching the NZB and no NZB was stored", ReasonInterrupted},
		{job.Failed, "something new", ReasonOther},
		{job.Cancelled, "", ReasonCancelled},
	} {
		if got := Classify(c.state, c.why); got != c.want {
			t.Errorf("Classify(%q) = %s, want %s", c.why, got, c.want)
		}
	}
}

// Without a price on any server cost is null and says why; with one it is
// bytes times price, and the quota forecast uses the last week's rate.
func TestCost(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.srv = []ServerInfo{
		{ID: "p", Name: "Alpha"},
		{ID: "f", Name: "Block", Fallback: true, QuotaBytes: 500e9, QuotaUsed: 400e9},
	}
	e.svc.Sample()
	e.srv[0].Bytes, e.srv[1].Bytes = 1e12, 14e9
	e.svc.Sample()
	e.flush()
	rg := Range{From: "2026-12-01", To: "2026-12-12"}
	c, err := e.svc.Cost(ctx, rg)
	if err != nil {
		t.Fatal(err)
	}
	if c.Available || c.Total != nil || c.Note == "" || len(c.Servers) != 2 || c.Servers[1].Cost != nil || c.Months[0].Cost != nil {
		t.Errorf("without prices: %+v", c)
	}
	q := c.Quota[0]
	if q.ServerID != "f" || q.DailyRateBytes != 2e9 || q.DaysLeft == nil || *q.DaysLeft != 50 || *q.RunsOut != "2027-01-31" {
		t.Errorf("quota: %+v", q)
	}

	e.srv[1].Cost = &Cost{Amount: 10, Currency: "USD", Per: "block"} // 10 USD per 500 GB block
	c, err = e.svc.Cost(ctx, rg)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Available || c.Currency == nil || *c.Currency != "USD" || c.Servers[1].Cost == nil || *c.Servers[1].Cost < 0.279 || *c.Servers[1].Cost > 0.281 {
		t.Errorf("with a price: %+v", c)
	}
	if c.Total == nil || c.Months[0].Cost == nil || *c.Months[0].Cost != *c.Total {
		t.Errorf("totals: %+v", c)
	}
	e.srv[0].Cost = &Cost{Amount: 31, Currency: "EUR", Per: "month"}
	if c, _ = e.svc.Cost(ctx, rg); c.Total != nil || c.Currency != nil {
		t.Errorf("mixed currencies must not be summed: %+v", c)
	}
}
