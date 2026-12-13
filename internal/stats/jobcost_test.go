package stats

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

// seedJob inserts a job and the per-server totals the engine saved for it.
func (e *env) seedJob(id, name string, at time.Time, rows ...jobServerRow) {
	e.t.Helper()
	ts := at.UTC().Format(time.RFC3339Nano)
	err := e.st.Tx(context.Background(), func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES (?, ?, 'completed', 0, ?, ?)`, id, name, ts, ts); err != nil {
			return err
		}
		for _, r := range rows {
			if _, err := tx.Exec(`INSERT INTO job_servers(job_id, server_id, bytes, articles, missing, pushed_failed, pushed_missing, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, r.server, r.bytes, r.articles, r.missing, r.pushedFailed, r.pushedMissing, ts); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		e.t.Fatal(err)
	}
}

type jobServerRow struct {
	server                      string
	bytes, articles, missing    int64
	pushedFailed, pushedMissing int64
}

func priced(e *env, primaryConns int) {
	e.srv = []ServerInfo{
		{ID: "bravo", Name: "Bravo US", MaxConns: primaryConns, AccountMaxConns: 100},
		{ID: "charlie", Name: "Charlie block", Fallback: true, QuotaBytes: 500e9,
			Cost: &Cost{Amount: 15.5, Currency: "USD", Per: "block"}},
	}
}

// TestBlockUseAdvice: the Statistics quota card names the most expensive job
// of the range and advises how to lower block use from the measured fallback
// lookups.
// Fails if: the most expensive job is picked by bytes instead of cost or from
// outside the range, the advice blames a primary for articles it answered
// missing (which no setting changes), it appears with too few lookups to mean
// anything, it suggests more connections than the account allows, or the
// message does not carry the measured share.
func TestBlockUseAdvice(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	rg := Range{From: "2026-12-01", To: "2026-12-12"}
	priced(e, 40)
	inRange := testNow.AddDate(0, 0, -3)

	// Job A: 40 GB, mostly from the block. Job B: 100 GB, all primary.
	// Job C: a block-heavy job before the range.
	e.seedJob("a", "Sprite.Fright.2160p", inRange,
		jobServerRow{server: "bravo", bytes: 10e9, articles: 20, pushedFailed: 61},
		jobServerRow{server: "charlie", bytes: 30e9, articles: 100, missing: 0})
	e.seedJob("b", "Big.Season.1080p", inRange, jobServerRow{server: "bravo", bytes: 100e9, articles: 5000})
	e.seedJob("c", "Old.Block.Hog", testNow.AddDate(0, -2, 0),
		jobServerRow{server: "charlie", bytes: 200e9, articles: 5000})

	c, err := e.svc.Cost(ctx, rg)
	if err != nil {
		t.Fatal(err)
	}
	if c.TopJob == nil || c.TopJob.ID != "a" || c.TopJob.Name != "Sprite.Fright.2160p" || c.TopJob.Currency != "USD" ||
		c.TopJob.Cost < 0.929 || c.TopJob.Cost > 0.931 {
		t.Fatalf("top job = %+v, want job a at 30 GB of a 500 GB, 15.50 block = 0.93", c.TopJob)
	}
	a := c.BlockAdvice
	if a == nil || a.Kind != AdviceRaiseConnections || a.ServerID != "bravo" || a.Lookups != 100 || a.Pushed != 61 ||
		a.Share < 0.609 || a.Share > 0.611 || a.Connections != 40 || a.SuggestedConnections != 60 {
		t.Fatalf("advice = %+v, want raise Bravo from 40 to 60 for 61 of 100 lookups", a)
	}
	if want := "Raise Bravo US to 60 connections: 61% of block lookups were for articles Bravo US had but timed out on."; a.Message != want {
		t.Errorf("message %q, want %q", a.Message, want)
	}

	// Missing answers are not the primary's fault: no advice from them.
	e2 := newEnv(t)
	priced(e2, 40)
	e2.seedJob("m", "Mostly.Missing", inRange,
		jobServerRow{server: "bravo", bytes: 10e9, articles: 20, missing: 500, pushedMissing: 90},
		jobServerRow{server: "charlie", bytes: 30e9, articles: 100})
	if c, err = e2.svc.Cost(ctx, rg); err != nil || c.BlockAdvice != nil {
		t.Fatalf("advice from articles the primary answered missing: %+v (err %v)", c.BlockAdvice, err)
	}

	// Too few lookups to say anything.
	e3 := newEnv(t)
	priced(e3, 40)
	e3.seedJob("s", "Small", inRange,
		jobServerRow{server: "bravo", articles: 5, pushedFailed: 5},
		jobServerRow{server: "charlie", bytes: 1e6, articles: 5})
	if c, err = e3.svc.Cost(ctx, rg); err != nil || c.BlockAdvice != nil {
		t.Fatalf("advice from 5 lookups: %+v (err %v)", c.BlockAdvice, err)
	}

	// At the account's allowance there is nothing to raise: check the server.
	e4 := newEnv(t)
	priced(e4, 100)
	e4.seedJob("a", "Sprite", inRange,
		jobServerRow{server: "bravo", articles: 20, pushedFailed: 61},
		jobServerRow{server: "charlie", bytes: 30e9, articles: 100})
	if c, err = e4.svc.Cost(ctx, rg); err != nil || c.BlockAdvice == nil || c.BlockAdvice.Kind != AdviceCheckServer ||
		c.BlockAdvice.SuggestedConnections != 100 || !strings.HasPrefix(c.BlockAdvice.Message, "Check Bravo US") {
		t.Fatalf("advice at the allowance = %+v (err %v)", c.BlockAdvice, err)
	}
}

// TestJobCostsPerBlock: a job's cost is its bytes on each block-priced
// server over the quota the block buys, a monthly price is not attributed to a
// job, and servers in different currencies are never added.
// Fails if: a monthly price leaks into a job, the block share is computed
// from the wrong denominator, or mixed currencies are summed.
func TestJobCostsPerBlock(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	at := testNow.AddDate(0, 0, -1)
	e.srv = []ServerInfo{
		{ID: "p", Name: "Alpha", Cost: &Cost{Amount: 9, Currency: "USD", Per: "month"}},
		{ID: "b1", Name: "Block 1", Fallback: true, QuotaBytes: 100e9, Cost: &Cost{Amount: 10, Currency: "USD", Per: "block"}},
		{ID: "b2", Name: "Block 2", Fallback: true, QuotaBytes: 200e9, Cost: &Cost{Amount: 10, Currency: "EUR", Per: "block"}},
	}
	e.seedJob("free", "Free", at, jobServerRow{server: "p", bytes: 50e9})
	e.seedJob("one", "One", at, jobServerRow{server: "p", bytes: 50e9}, jobServerRow{server: "b1", bytes: 10e9})
	e.seedJob("mixed", "Mixed", at, jobServerRow{server: "b1", bytes: 10e9}, jobServerRow{server: "b2", bytes: 10e9})
	got, err := e.svc.JobCosts(ctx, []string{"free", "one", "mixed", "unknown"})
	if err != nil {
		t.Fatal(err)
	}
	if c := got["free"]; c.Cost != nil {
		t.Errorf("a job on a monthly server has cost %v, want null", *c.Cost)
	}
	if c := got["one"]; c.Cost == nil || *c.Cost < 0.999 || *c.Cost > 1.001 || c.Currency != "USD" {
		t.Errorf("one = %+v, want 1.00 USD (10 GB of a 100 GB, 10 USD block)", c)
	}
	if c := got["mixed"]; c.Cost != nil {
		t.Errorf("mixed currencies summed to %v", *c.Cost)
	}
	if _, ok := got["unknown"]; !ok {
		t.Error("a job without rows is missing from the result")
	}
}
