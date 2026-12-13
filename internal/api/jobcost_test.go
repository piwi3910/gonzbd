package api

import (
	"strconv"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/stats"
)

// TestJobAndHistoryShowCost: the job's servers view and the history list
// carry the cost computed from the bytes each server delivered and its block
// price; a job that used no priced server has a null cost.
// Fails if: either endpoint leaves the cost out, a monthly server's price is
// attributed to a job, the history list costs the wrong job, or the history
// list cost needs a query per row.
func TestJobAndHistoryShowCost(t *testing.T) {
	d := newDetailEnv(t)
	cost := &servers.Cost{Amount: 15.5, Currency: "USD", Per: "block"}
	d.srv.snaps = []servers.Snapshot{
		{ID: "alpha", Name: "Alpha EU", Cost: &servers.Cost{Amount: 9, Currency: "USD", Per: "month"}},
		{ID: "block", Name: "Charlie block", Fallback: true, QuotaBytes: 500e9, Cost: cost},
	}
	d.api.stats = stats.New(stats.Options{Store: d.st, Servers: func() []stats.ServerInfo {
		return []stats.ServerInfo{
			{ID: "alpha", Name: "Alpha EU", Cost: &stats.Cost{Amount: 9, Currency: "USD", Per: "month"}},
			{ID: "block", Name: "Charlie block", Fallback: true, QuotaBytes: 500e9, Cost: &stats.Cost{Amount: cost.Amount, Currency: "USD", Per: "block"}},
		}
	}})
	at := time.Now().UTC()
	d.seed(t,
		seedJob{id: "a", name: "Sprite", state: "completed", bytes: 40e9, updated: at, trans: done(at.Add(-time.Hour), 60, 20, false)},
		seedJob{id: "b", name: "Plain", state: "completed", bytes: 10e9, updated: at.Add(-time.Minute), trans: done(at.Add(-time.Hour), 60, 20, false)},
	)
	for _, r := range []struct {
		job, server string
		bytes       int64
	}{{"a", "alpha", 10e9}, {"a", "block", 30e9}, {"b", "alpha", 10e9}} {
		d.exec(t, "INSERT INTO job_servers(job_id, server_id, bytes, articles, missing, updated_at) VALUES ('"+r.job+"','"+r.server+"',"+
			strconv.FormatInt(r.bytes, 10)+",1,0,'"+at.Format(time.RFC3339Nano)+"')")
	}

	var sv struct {
		Cost     *float64
		Currency string
		Servers  []struct {
			ID   string
			Cost *float64
		}
	}
	d.json(t, "GET", "/api/v1/jobs/a/servers", "", 200, &sv)
	if sv.Cost == nil || *sv.Cost < 0.929 || *sv.Cost > 0.931 || sv.Currency != "USD" {
		t.Fatalf("job cost %+v, want 0.93 USD (30 GB of a 500 GB, 15.50 block)", sv)
	}
	for _, s := range sv.Servers {
		if (s.ID == "alpha") != (s.Cost == nil) {
			t.Fatalf("server %s cost %v: only the block-priced server has a per-job cost", s.ID, s.Cost)
		}
	}
	d.json(t, "GET", "/api/v1/jobs/b/servers", "", 200, &sv)
	if sv.Cost != nil {
		t.Fatalf("a job on a monthly server has cost %v, want null", *sv.Cost)
	}

	p := struct {
		Jobs []struct {
			ID       string
			Cost     *float64
			Currency string
		}
	}{}
	d.json(t, "GET", "/api/v1/history", "", 200, &p)
	got := map[string]*float64{}
	for _, j := range p.Jobs {
		got[j.ID] = j.Cost
	}
	if len(got) != 2 || got["a"] == nil || *got["a"] < 0.929 || *got["a"] > 0.931 || got["b"] != nil {
		t.Fatalf("history costs %v, want a = 0.93 and b null", got)
	}
}
