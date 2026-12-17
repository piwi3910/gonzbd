package stats

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/store"
)

type provEnv struct {
	t   *testing.T
	st  *store.Store
	now time.Time
	p   *Providers
	svs []ProviderServer
}

func newProvEnv(t *testing.T) *provEnv {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &provEnv{t: t, st: st, now: testNow, svs: []ProviderServer{
		{ID: "a", Name: "A", Enabled: true}, {ID: "b", Name: "B", Enabled: true},
	}}
	e.p = e.open()
	return e
}

// open returns a Providers on the same database, as after a restart.
func (e *provEnv) open() *Providers {
	p := NewProviders(ProvidersOptions{
		Store: e.st, Now: func() time.Time { return e.now }, MinSamples: 50,
		Servers: func() []ProviderServer { return e.svs },
	})
	if err := p.Load(context.Background()); err != nil {
		e.t.Fatal(err)
	}
	return p
}

func (e *provEnv) flush() {
	e.t.Helper()
	if err := e.p.Flush(context.Background()); err != nil {
		e.t.Fatal(err)
	}
}

func (e *provEnv) posted(daysAgo int) int64 { return e.now.AddDate(0, 0, -daysAgo).Unix() }

// feed records n articles of a server at the age, found (ok) or missing.
func (e *provEnv) feed(id string, daysAgo, ok, missing int) {
	for range ok {
		e.p.Article(id, e.posted(daysAgo), dl.OK, false)
	}
	for range missing {
		e.p.Article(id, e.posted(daysAgo), dl.Missing, false)
	}
}

func (e *provEnv) rows() int {
	e.t.Helper()
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM server_age_daily`).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// TestProviderRanking: GONZBD-204. Success is measured per server and age band
// from article outcomes, kept in memory, written at flush intervals only, faded
// with age, and read back after a restart.
// Fails if: an article is written to the database before a flush, a transient
// error counts as a missing article, a band is mixed up with another, a server
// is scored on too little evidence, evidence does not fade, the measurements
// are lost over a restart, or a reset keeps them.
func TestProviderRanking(t *testing.T) {
	ctx := context.Background()

	t.Run("bands", func(t *testing.T) {
		now := testNow
		day := int64(86400)
		for _, c := range []struct {
			ago  int64
			want int
		}{{0, 0}, {day - 1, 0}, {day, 1}, {6 * day, 1}, {7 * day, 2}, {29 * day, 2}, {30 * day, 3}, {364 * day, 3}, {365 * day, 4}, {1094 * day, 4}, {1095 * day, 5}, {3000 * day, 5}} {
			if got := BandOf(now.Unix()-c.ago, now); got != c.want {
				t.Errorf("an article %d s old is in band %d, want %d", c.ago, got, c.want)
			}
		}
		if BandOf(0, now) != -1 {
			t.Error("an article without a date has a band")
		}
		if BandOf(now.Unix()+3600, now) != 0 {
			t.Error("an article from the future is not in the youngest band")
		}
	})

	t.Run("counted per band and written only at a flush", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 90, 10)  // under a day
		e.feed("a", 400, 10, 5) // 1-3 years
		for range 7 {
			e.p.Article("a", e.posted(0), dl.Failed, false) // a transient error
		}
		if e.rows() != 0 {
			t.Fatal("articles were written before a flush")
		}
		e.flush()
		if e.rows() != 2 {
			t.Fatalf("%d rows after the flush, want one per server and band", e.rows())
		}
		res, err := e.p.Contribution(ctx, Range{From: e.now.Format(DayFmt), To: e.now.Format(DayFmt)})
		if err != nil {
			t.Fatal(err)
		}
		var a ProviderStat
		for _, s := range res.Servers {
			if s.ServerID == "a" {
				a = s
			}
		}
		young, old := a.Bands[0], a.Bands[4]
		if young.Found != 90 || young.Missing != 10 || young.Errors != 7 {
			t.Errorf("under a day: %+v, want 90 found, 10 missing, 7 errors apart", young)
		}
		if young.SuccessRate == nil || *young.SuccessRate != 0.9 {
			t.Errorf("success %v, want 0.9: an error is not an absence", young.SuccessRate)
		}
		if old.Found != 10 || old.Missing != 5 || a.Bands[1].Found != 0 {
			t.Errorf("1-3 years: %+v", old)
		}
	})

	t.Run("evidence needed", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 30, 10) // 40 lookups, 50 needed
		e.flush()
		if _, ok := e.p.Score("a", e.posted(0)); ok {
			t.Fatal("scored on 40 lookups, the minimum is 50")
		}
		e.feed("a", 0, 10, 0)
		e.flush()
		r, ok := e.p.Score("a", e.posted(0))
		if !ok || r != 0.8 {
			t.Fatalf("score %v %v, want 0.8 with 50 lookups", r, ok)
		}
		if _, ok := e.p.Score("a", e.posted(40)); ok {
			t.Error("a band without lookups was scored")
		}
		if _, ok := e.p.Score("a", 0); ok {
			t.Error("an article without a date was scored")
		}
	})

	t.Run("evidence fades", func(t *testing.T) {
		e := newProvEnv(t)
		e.p.o.HalfLifeDays = 14
		// Four weeks ago the server was bad, now it is good, in equal numbers:
		// the recent days must weigh more, so the rate is above the plain mean.
		e.now = testNow.AddDate(0, 0, -28)
		e.feed("a", 0, 40, 60)
		e.flush()
		e.now = testNow
		e.feed("a", 0, 90, 10)
		e.flush()
		r, ok := e.p.Rate("a", 0)
		if !ok {
			t.Fatal("no rate")
		}
		if plain := (40.0 + 90) / 200; r.Rate <= plain {
			t.Errorf("rate %.3f is not above the unweighted %.3f: old evidence does not fade", r.Rate, plain)
		}
		if r.Samples >= 200 {
			t.Errorf("%.1f weighted samples out of 200: nothing faded", r.Samples)
		}
		// Beyond the window it is gone.
		e.now = testNow.AddDate(0, 0, 90)
		e.flush()
		if _, ok := e.p.Rate("a", 0); ok {
			t.Error("evidence three months old is still used")
		}
	})

	t.Run("survives a restart", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 95, 5)
		e.feed("b", 0, 60, 40)
		e.flush()
		ra, _ := e.p.Score("a", e.posted(0))
		rb, _ := e.p.Score("b", e.posted(0))
		if ra != 0.95 || rb != 0.6 {
			t.Fatalf("rates %v %v", ra, rb)
		}
		// Counts not yet flushed are the bounded loss of a crash; a clean stop
		// flushes them.
		e.feed("a", 0, 5, 0)
		e.flush()
		again := e.open()
		if got, ok := again.Score("a", e.posted(0)); !ok || got != 100.0/105 {
			t.Errorf("after a restart a scores %v %v, want %v", got, ok, 100.0/105)
		}
		if got, ok := again.Score("b", e.posted(0)); !ok || got != 0.6 {
			t.Errorf("after a restart b scores %v %v, want 0.6", got, ok)
		}
	})

	t.Run("a failed write keeps the counts", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 80, 20)
		cctx, cancel := context.WithCancel(ctx)
		cancel()
		if err := e.p.Flush(cctx); err == nil {
			t.Fatal("a flush with a cancelled context succeeded")
		}
		e.flush()
		if r, ok := e.p.Score("a", e.posted(0)); !ok || r != 0.8 {
			t.Fatalf("score %v %v, want 0.8: the counts of the failed flush were lost", r, ok)
		}
	})

	t.Run("reset forgets", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 80, 20)
		e.flush()
		if err := e.p.Reset(ctx); err != nil {
			t.Fatal(err)
		}
		if _, ok := e.p.Score("a", e.posted(0)); ok || e.rows() != 0 {
			t.Fatal("a reset kept what was measured")
		}
	})

	t.Run("off by default", func(t *testing.T) {
		e := newProvEnv(t)
		if e.p.Enabled() {
			t.Fatal("automatic ranking is on by default")
		}
		e.p.SetEnabled(true)
		if !e.p.Enabled() {
			t.Fatal("SetEnabled had no effect")
		}
	})
}

// TestProviderContribution: GONZBD-204. A server's unique contribution counts
// the articles it supplied after another server failed to, per age band and
// over a period, and the drop suggestion only names a server with evidence that
// it was tried as a backup and added a tiny share.
// Fails if: a first lookup counts as unique, a period is ignored, a server that
// was never asked as a backup is suggested for dropping, a server that adds a
// real share is, or a single configured server is.
func TestProviderContribution(t *testing.T) {
	ctx := context.Background()
	fill := func(e *provEnv, id string, daysAgo, found, missing int) {
		for range found {
			e.p.Article(id, e.posted(daysAgo), dl.OK, true)
		}
		for range missing {
			e.p.Article(id, e.posted(daysAgo), dl.Missing, true)
		}
	}
	today := func(e *provEnv) Range {
		return Range{From: e.now.AddDate(0, 0, -29).Format(DayFmt), To: e.now.Format(DayFmt)}
	}
	find := func(res ProvidersResult, id string) ProviderStat {
		for _, s := range res.Servers {
			if s.ServerID == id {
				return s
			}
		}
		t.Fatalf("server %s is not in the answer", id)
		return ProviderStat{}
	}

	t.Run("little added is suggested for dropping", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 12000, 600)
		fill(e, "b", 0, 3, 597) // asked 600 times as a backup, supplied 3
		e.flush()
		res, err := e.p.Contribution(ctx, today(e))
		if err != nil {
			t.Fatal(err)
		}
		b := find(res, "b")
		if b.Total.Unique != 3 || b.Total.FillLookups != 600 || b.Bands[0].Unique != 3 {
			t.Fatalf("b: %+v", b.Total)
		}
		if !b.SuggestDrop {
			t.Errorf("b supplied 3 of %d articles and is not flagged", res.Articles)
		}
		if find(res, "a").SuggestDrop {
			t.Error("a was never asked as a backup and is flagged")
		}
	})

	t.Run("a real contribution is not", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 12000, 600)
		fill(e, "b", 0, 300, 300)
		e.flush()
		res, _ := e.p.Contribution(ctx, today(e))
		if b := find(res, "b"); b.SuggestDrop || b.UniqueShare < 0.02 {
			t.Errorf("b supplied 300 articles: %+v share %v", b.Total, b.UniqueShare)
		}
	})

	t.Run("too little evidence is not", func(t *testing.T) {
		e := newProvEnv(t)
		e.feed("a", 0, 12000, 100)
		fill(e, "b", 0, 0, 150) // asked 150 times, the threshold is 200
		e.flush()
		res, _ := e.p.Contribution(ctx, today(e))
		if find(res, "b").SuggestDrop {
			t.Error("flagged on 150 backup lookups")
		}
		e2 := newProvEnv(t)
		e2.feed("a", 0, 900, 100) // 1000 articles delivered, the threshold is 10000
		fill(e2, "b", 0, 0, 300)
		e2.flush()
		res, _ = e2.p.Contribution(ctx, today(e2))
		if find(res, "b").SuggestDrop {
			t.Error("flagged on 900 delivered articles")
		}
	})

	t.Run("a single server is not", func(t *testing.T) {
		e := newProvEnv(t)
		e.svs = e.svs[:1]
		e.feed("a", 0, 12000, 600)
		fill(e, "a", 0, 0, 300)
		e.flush()
		res, _ := e.p.Contribution(ctx, today(e))
		if find(res, "a").SuggestDrop {
			t.Error("the only server is flagged")
		}
	})

	t.Run("only the period counts", func(t *testing.T) {
		e := newProvEnv(t)
		e.now = testNow.AddDate(0, 0, -60)
		fill(e, "b", 0, 500, 0)
		e.flush()
		e.now = testNow
		fill(e, "b", 0, 7, 0)
		e.flush()
		res, _ := e.p.Contribution(ctx, today(e))
		if got := find(res, "b").Total.Unique; got != 7 {
			t.Errorf("unique %d in the last 30 days, want 7", got)
		}
		if _, err := e.p.Contribution(ctx, Range{From: "2026-12-12", To: "2026-12-01"}); err == nil {
			t.Error("a backwards range was accepted")
		}
	})
}

// TestAvailabilityPerArticle: server a is asked first for 1000 articles and has
// 70 %; server b has the rest and supplies them as the backup. Together they
// have everything, which a per-server rate cannot show.
// Fails if: the availability is an average or product of the per-server rates
// instead of what the servers supplied between them.
func TestAvailabilityPerArticle(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, t.TempDir()+"/a.db")
	if err != nil {
		t.Fatal(err)
	}
	p := NewProviders(ProvidersOptions{Store: st})
	post := time.Now().AddDate(0, 0, -19).Unix()
	for range 700 {
		p.Article("a", post, dl.OK, false)
	}
	for range 300 {
		p.Article("a", post, dl.Missing, false)
		p.Article("b", post, dl.OK, true)
	}
	if err := p.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	band := BandOf(post, time.Now())
	got, _, ok := p.Availability(band, []string{"a", "b"})
	if !ok || got != 1 {
		t.Fatalf("availability %v ok %v, want 1", got, ok)
	}
	if got, _, _ := p.Availability(band, []string{"a"}); got < 0.69 || got > 0.71 {
		t.Fatalf("server a alone %v, want 0.7", got)
	}
}
