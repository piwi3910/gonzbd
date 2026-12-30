package stats

import (
	"context"
	"testing"
	"time"
)

func (e *env) cacheChecks(states ...string) {
	e.t.Helper()
	for _, s := range states {
		if err := e.svc.RecordDebridCache(context.Background(), "acct1", s); err != nil {
			e.t.Fatal(err)
		}
	}
}

func dayRange(from, to string) Range { return Range{From: from, To: to} }

// TestStatsDebridCacheRate (GONZBD-325): the rate is the cached share of the checks that got an
// answer, unknown ones are counted apart and left out of it, and only the days of the range count.
// Fails if unknown checks sit in the denominator, the range is ignored, or the counts are not returned
// by /stats/protocols' query.
func TestStatsDebridCacheRate(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.cacheChecks("cached", "cached", "cached", "not_cached", "unknown", "unknown")
	e.now = e.now.AddDate(0, 0, -5) // an older day, outside the range asked below
	e.cacheChecks("not_cached", "not_cached", "not_cached")
	e.now = testNow

	today := testNow.Format(DayFmt)
	res, err := e.svc.Protocols(ctx, dayRange(today, today))
	if err != nil {
		t.Fatal(err)
	}
	if res.Hits != 3 || res.Checks != 4 || res.Unknown != 2 {
		t.Fatalf("counts = %+v, want 3 hits of 4 checks and 2 unknown", res.DebridCache)
	}
	if res.Rate == nil || *res.Rate != 0.75 {
		t.Errorf("rate = %v, want 0.75 (unknown excluded)", res.Rate)
	}
	wide, err := e.svc.DebridCache(ctx, dayRange(testNow.AddDate(0, 0, -10).Format(DayFmt), today))
	if err != nil || wide.Checks != 7 || wide.Hits != 3 {
		t.Errorf("wide range = %+v, %v", wide, err)
	}
}

// TestStatsDebridCacheRateEmptyRange: a range with no answered check has no rate (null), not 0 percent,
// also when it only holds unknown checks.
// Fails if the rate is 0 for a range without checks.
func TestStatsDebridCacheRateEmptyRange(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	today := testNow.Format(DayFmt)
	res, err := e.svc.Protocols(ctx, dayRange(today, today))
	if err != nil {
		t.Fatal(err)
	}
	if res.Rate != nil || res.Checks != 0 || res.Hits != 0 {
		t.Errorf("empty range = %+v", res.DebridCache)
	}
	e.cacheChecks("unknown")
	if res, _ = e.svc.Protocols(ctx, dayRange(today, today)); res.Rate != nil || res.Unknown != 1 {
		t.Errorf("only unknown = %+v, want no rate", res.DebridCache)
	}
}

// TestDebridCacheStatsPersist: the counts are in the database at once, so a new service on the same
// store (a restart) reads them; the retention removes old ones; a statistics reset clears them.
// Fails if counts are held only in memory, the retention skips them, or Reset leaves them.
func TestDebridCacheStatsPersist(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.cacheChecks("cached", "not_cached")
	e.now = testNow.AddDate(-2, 0, 0) // older than the retention
	e.cacheChecks("cached")
	e.now = testNow

	again := New(Options{Store: e.st, Now: func() time.Time { return e.now }}) // a restart
	r := dayRange(testNow.AddDate(-3, 0, 0).Format(DayFmt), testNow.Format(DayFmt))
	if got, err := again.DebridCache(ctx, r); err != nil || got.Checks != 3 {
		t.Fatalf("after restart: %+v, %v", got, err)
	}
	if err := again.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := again.DebridCache(ctx, r); got.Checks != 2 {
		t.Errorf("after prune: %+v, want the old check gone", got)
	}
	if err := again.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := again.DebridCache(ctx, r); got.Checks != 0 || got.Rate != nil || e.count("stats_debrid_cache") != 0 {
		t.Errorf("after reset: %+v", got)
	}
}
