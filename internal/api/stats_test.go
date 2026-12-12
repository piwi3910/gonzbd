package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/stats"
)

func TestStatsEndpoints(t *testing.T) {
	e := newEnv(t, 0)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.Local)
	var counters = []stats.ServerInfo{{ID: "a", Name: "Alpha EU"}, {ID: "c", Name: "Charlie block", Fallback: true, QuotaBytes: 500e9, QuotaUsed: 412e9}}
	speed := 0.0
	svc := stats.New(stats.Options{
		Store: e.st, Now: func() time.Time { return now },
		Servers: func() []stats.ServerInfo { return counters },
		Speed:   func() float64 { return speed },
	})
	e.api.stats = svc
	svc.Sample()
	speed = 80e6
	counters = []stats.ServerInfo{{ID: "a", Name: "Alpha EU", Bytes: 9e9, OK: 900, Missing: 1}, {ID: "c", Name: "Charlie block", Fallback: true, Bytes: 1e9, OK: 7, Missing: 3, QuotaBytes: 500e9, QuotaUsed: 412e9}}
	svc.Sample()
	svc.Observe(job.Job{ID: "1", State: job.Completed, Category: "movies", Bytes: 8e9, CreatedAt: now.Add(-12 * time.Minute), UpdatedAt: now})
	svc.Observe(job.Job{ID: "2", State: job.Failed, Category: "tv", Explanation: "fetching NZB: HTTP 404", CreatedAt: now.Add(-time.Minute), UpdatedAt: now})
	if err := svc.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}

	get := func(target string, want int, v any) {
		t.Helper()
		rec := e.do(http.MethodGet, target, nil, "")
		if rec.Code != want {
			t.Fatalf("GET %s: %d %s", target, rec.Code, rec.Body)
		}
		if v != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
				t.Fatalf("GET %s: %v: %s", target, err, rec.Body)
			}
		}
	}

	var vol stats.VolumeResult
	get("/api/v1/stats/volume?from=2026-12-10&to=2026-12-12&bucket=day&by=server", 200, &vol)
	if len(vol.Buckets) != 3 || len(vol.Series) != 2 || vol.Series[0].Values[2] != 9e9 || vol.Series[1].Fallback != true || vol.Totals[2] != 10e9 {
		t.Errorf("volume: %+v", vol)
	}
	get("/api/v1/stats/volume?by=category", 200, &vol) // defaults: last 30 days, by category
	if len(vol.Buckets) != 30 || len(vol.Series) != 1 || vol.Series[0].Key != "movies" {
		t.Errorf("volume by category: %+v", vol)
	}
	get("/api/v1/stats/volume?from=2026-11-01T00:00:00Z&to=2026-12-12&bucket=month", 200, &vol)
	if len(vol.Buckets) != 2 {
		t.Errorf("months: %+v", vol.Buckets)
	}

	var heat stats.HeatmapResult
	get("/api/v1/stats/heatmap", 200, &heat)
	if heat.Samples != 1 || heat.Mean == nil || *heat.Mean != 80 || heat.Cells[5][10] == nil { // Saturday, 10:00
		t.Errorf("heatmap: %+v", heat)
	}
	var dur stats.DurationsResult
	get("/api/v1/stats/durations", 200, &dur)
	if dur.Total != 1 || dur.Buckets[3].Jobs != 1 { // 12 minutes: 10-20
		t.Errorf("durations: %+v", dur)
	}
	var fail stats.FailuresResult
	get("/api/v1/stats/failures", 200, &fail)
	if fail.Total != 1 || fail.Reasons[0].Reason != stats.ReasonNZBFetch {
		t.Errorf("failures: %+v", fail)
	}
	var cat stats.CategoriesResult
	get("/api/v1/stats/categories", 200, &cat)
	if len(cat.Categories) != 2 || cat.Categories[0].Category != "movies" || cat.Categories[0].Share != 1 {
		t.Errorf("categories: %+v", cat)
	}
	var sum stats.SummaryResult
	get("/api/v1/stats/summary", 200, &sum)
	if sum.Bytes != 10e9 || sum.Jobs != 2 || sum.FallbackShare == nil {
		t.Errorf("summary: %+v", sum)
	}

	// Cost is null until servers have prices (GONZBD-132); the quota panel works.
	raw := e.do(http.MethodGet, "/api/v1/stats/cost", nil, "").Body.Bytes()
	var cost map[string]any
	if err := json.Unmarshal(raw, &cost); err != nil {
		t.Fatal(err)
	}
	if cost["available"] != false || cost["total_cost"] != nil || cost["note"] == "" || len(cost["quota"].([]any)) != 1 {
		t.Errorf("cost: %s", raw)
	}

	get("/api/v1/stats/volume?bucket=hour", 400, nil)
	get("/api/v1/stats/volume?by=colour", 400, nil)
	get("/api/v1/stats/volume?from=yesterday", 400, nil)
	get("/api/v1/stats/heatmap?from=2026-12-12&to=2026-12-01", 400, nil)

	e.api.stats = nil
	get("/api/v1/stats/volume", http.StatusNotImplemented, nil)
}
