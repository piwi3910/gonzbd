package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/forecast"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/stats"
)

func forecastEnv(t *testing.T) (*detailEnv, *stats.Providers, *forecast.Service) {
	t.Helper()
	d := newDetailEnv(t)
	prov := stats.NewProviders(stats.ProvidersOptions{Store: d.st, MinSamples: 50})
	fc := forecast.New(d.st, nil, nil)
	d.api.providers, d.api.forecasts = prov, fc
	d.srv.elig = []dl.Server{{ID: "s0", Name: "Srv0", Fetcher: &fakeProber{has: func(string) bool { return true }}}}
	d.srv.snaps = []servers.Snapshot{{ID: "s0", Name: "Srv0"}}
	return d, prov, fc
}

// TestForecastAPI: GONZBD-203, GONZBD-204. The check before adding carries a
// forecast with reasons, the forecast of a job is recorded in the background of
// the intake and read back with its outcome, the statistics answer, and the
// ranking is a setting that is off until it is switched on.
// Fails if: the pre-add check answers no forecast, the measured rates of the
// NZB's age are not in its reasons, adding a job waits for its forecast, a job
// has none a moment later, an unknown job is not a 404, the ranking is on by
// default or does not stick, or a request without the field is accepted.
func TestForecastAPI(t *testing.T) {
	d, prov, fc := forecastEnv(t)
	ctx := context.Background()
	nzb := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})

	t.Run("before adding", func(t *testing.T) {
		body, ct := form(t, nil, nil, [2]string{"Good.nzb", nzb})
		rec := d.do(http.MethodPost, "/api/v1/jobs/check-health", body, ct)
		if rec.Code != http.StatusOK {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		var resp healthResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		f := resp.Items[0].Forecast
		if f == nil || f.Class != forecast.Likely || f.Sampled == 0 {
			t.Fatalf("forecast %+v, want likely from a clean sample", f)
		}
		if f.AgeDays == nil || *f.AgeDays < 365 {
			t.Errorf("age %v, want the NZB's date to give an age", f.AgeDays)
		}

		// The servers measured 61 % at that age: the forecast says so and doubts the clean sample.
		for range 61 {
			prov.Article("s0", 1700000000, dl.OK, false)
		}
		for range 39 {
			prov.Article("s0", 1700000000, dl.Missing, false)
		}
		if err := prov.Flush(ctx); err != nil {
			t.Fatal(err)
		}
		body, ct = form(t, nil, nil, [2]string{"Good.nzb", nzb})
		rec = d.do(http.MethodPost, "/api/v1/jobs/check-health", body, ct)
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		f = resp.Items[0].Forecast
		if f == nil || f.Class != forecast.Doubtful {
			t.Fatalf("forecast %+v, want doubtful: the servers measured 61 %% at that age", f)
		}
		var found bool
		for _, r := range f.Reasons {
			if r.Code == forecast.ReasonAgeRate && r.Params["rate_pct"] == 61.0 {
				found = true
			}
		}
		if !found {
			t.Errorf("reasons %+v lack the measured 61 %%", f.Reasons)
		}
	})

	t.Run("recorded with the job", func(t *testing.T) {
		j := d.create(t, "recorded", nzb)
		var none struct {
			Forecast *forecast.Record `json:"forecast"`
		}
		d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/forecast", "", 200, &none)
		if none.Forecast != nil {
			t.Fatalf("a forecast before one was made: %+v", none.Forecast)
		}
		start := time.Now()
		d.api.CheckOnIntake(j)
		if time.Since(start) > time.Second {
			t.Fatalf("CheckOnIntake took %v: it must return at once", time.Since(start))
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/forecast", "", 200, &none)
			if none.Forecast != nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("no forecast was recorded for the job")
			}
			time.Sleep(20 * time.Millisecond)
		}
		if none.Forecast.Class == "" || len(none.Forecast.Reasons) == 0 || none.Forecast.JobID != j.ID {
			t.Fatalf("recorded %+v", none.Forecast)
		}
		d.json(t, "GET", "/api/v1/jobs/nope/forecast", "", 404, nil)
	})

	t.Run("statistics", func(t *testing.T) {
		var acc forecast.Accuracy
		d.json(t, "GET", "/api/v1/stats/forecast-accuracy", "", 200, &acc)
		if len(acc.Confusion) != 4 {
			t.Errorf("confusion %+v, want a row per class", acc.Confusion)
		}
		d.json(t, "GET", "/api/v1/stats/forecast-accuracy?from=2026-12-12&to=2026-12-01", "", 400, nil)
		d.json(t, "GET", "/api/v1/stats/forecast-accuracy?from=garbage", "", 400, nil)
		var pr stats.ProvidersResult
		d.json(t, "GET", "/api/v1/stats/providers", "", 200, &pr)
		if len(pr.Bands) != 6 || pr.Thresholds.MinFillLookups == 0 {
			t.Errorf("providers %+v", pr)
		}
		d.json(t, "GET", "/api/v1/stats/providers?from=2026-12-12&to=2026-12-01", "", 400, nil)
		_ = fc
	})

	t.Run("ranking setting", func(t *testing.T) {
		var r rankingDTO
		d.json(t, "GET", "/api/v1/servers/ranking", "", 200, &r)
		if r.Enabled || len(r.Bands) != 6 {
			t.Fatalf("ranking %+v: it must be off by default", r)
		}
		if len(r.Servers) != 1 || r.Servers[0].Bands[5].SuccessRate == nil || *r.Servers[0].Bands[5].SuccessRate != 0.61 || !r.Servers[0].Bands[5].Enough {
			t.Errorf("measured rates %+v, want 61 %% in the oldest band", r.Servers)
		}
		d.json(t, "PUT", "/api/v1/servers/ranking", `{"enabled":true}`, 200, &r)
		if !r.Enabled || !prov.Enabled() {
			t.Fatalf("after switching it on: %+v, providers %v", r, prov.Enabled())
		}
		if on, _ := d.set.ServerRanking(ctx); !on {
			t.Error("the setting was not stored")
		}
		d.json(t, "PUT", "/api/v1/servers/ranking", `{}`, 400, nil)
		d.json(t, "PUT", "/api/v1/servers/ranking", `{"enabled":false,"other":1}`, 400, nil)
		d.json(t, "PUT", "/api/v1/servers/ranking", `{"enabled":false}`, 200, &r)
		if r.Enabled || prov.Enabled() {
			t.Fatal("it did not switch off")
		}
	})
}

// TestHealthSampleUnionsServers: GONZBD-203. Two servers hold 70 % and 30 % of
// the articles, between them all. An article is missing only when no server has
// it, so the sample finds none missing and the forecast is likely.
// Fails if: the sample averages the servers or thresholds each one.
func TestHealthSampleUnionsServers(t *testing.T) {
	d, _, _ := forecastEnv(t)
	a := &fakeProber{has: func(id string) bool { return hash(id)%10 < 7 }}
	b := &fakeProber{has: func(id string) bool { return hash(id)%10 >= 7 }}
	d.srv.elig = []dl.Server{{ID: "s0", Name: "A", Fetcher: a}, {ID: "s1", Name: "B", Fetcher: b}}
	d.srv.snaps = []servers.Snapshot{{ID: "s0", Name: "A"}, {ID: "s1", Name: "B"}}
	nzb := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	body, ct := form(t, nil, nil, [2]string{"Good.nzb", nzb})
	rec := d.do(http.MethodPost, "/api/v1/jobs/check-health", body, ct)
	var resp healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	f := resp.Items[0].Forecast
	if f == nil || f.Class != forecast.Likely || f.MissingShare == nil || *f.MissingShare != 0 {
		t.Fatalf("forecast %+v, want likely with nothing missing", f)
	}
}

func hash(s string) int {
	h := 0
	for _, c := range s {
		h = h*31 + int(c)
	}
	if h < 0 {
		h = -h
	}
	return h
}
