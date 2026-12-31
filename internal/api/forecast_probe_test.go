package api

import (
	"context"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/forecast"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/servers"
)

// TestForecastProbesOnlyWithTheIntakeCheck: GONZBD-203. With "health check on
// intake" off the forecast of a new job asks no server (no STAT) and says it
// was not sampled, resting on the NZB's age, its PAR2 blocks and the measured
// rates. With it on, the forecast takes the check's own sample and no second
// one.
// Fails if: a job added with the setting off sends STAT probes, its forecast
// claims a sample or lacks the not-sampled reason or the age and rates, or the
// setting on probes more than the check's sample (a second probe for the
// forecast).
func TestForecastProbesOnlyWithTheIntakeCheck(t *testing.T) {
	ctx := context.Background()
	d, prov, _ := forecastEnv(t)
	prober := &countingProber{}
	prober.set(func(string) bool { return true })
	d.srv.elig = []dl.Server{{ID: "s0", Name: "Srv0", Fetcher: prober}}
	d.srv.snaps = []servers.Snapshot{{ID: "s0", Name: "Srv0"}}
	for range 90 {
		prov.Article("s0", 1700000000, dl.OK, false)
	}
	for range 10 {
		prov.Article("s0", 1700000000, dl.Missing, false)
	}
	if err := prov.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	nzb := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	forecastOf := func(name string) *forecast.Record {
		t.Helper()
		j := d.create(t, name, nzb)
		d.api.CheckOnIntake(j)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			var out struct {
				Forecast *forecast.Record `json:"forecast"`
			}
			d.json(t, "GET", "/api/v1/jobs/"+j.ID+"/forecast", "", 200, &out)
			if out.Forecast != nil {
				return out.Forecast
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("no forecast was recorded for %s", name)
		return nil
	}
	has := func(f *forecast.Record, code string) bool {
		for _, r := range f.Reasons {
			if r.Code == code {
				return true
			}
		}
		return false
	}

	f := forecastOf("off")
	if n := prober.asked.Load(); n != 0 {
		t.Fatalf("with the intake check off the forecast sent %d STAT probes", n)
	}
	if f.Sampled != 0 || f.MissingShare != nil || !has(f, forecast.ReasonNotSampled) || has(f, forecast.ReasonSampleUnavailable) {
		t.Errorf("forecast %+v: want no sample and the not-sampled reason", f)
	}
	if f.AgeDays == nil || f.AgeRate == nil || !has(f, forecast.ReasonAgeRate) || f.Par2Coverage <= 0 {
		t.Errorf("forecast %+v: want the NZB's age, the measured rate and the PAR2 coverage", f)
	}

	// The queue list carries the class and the first reason of each job's forecast.
	var q struct {
		Jobs []struct {
			ID       string `json:"id"`
			Forecast *struct {
				Class  string `json:"class"`
				Reason *struct {
					Code string `json:"code"`
				} `json:"reason"`
			} `json:"forecast"`
		} `json:"jobs"`
	}
	d.json(t, "GET", "/api/v1/queue", "", 200, &q)
	var listed bool
	for _, j := range q.Jobs {
		if j.ID == f.JobID {
			listed = true
			if j.Forecast == nil || j.Forecast.Class != f.Class || j.Forecast.Reason == nil || j.Forecast.Reason.Code != f.Reasons[0].Code {
				t.Errorf("queue forecast %+v, want class %s and the first reason %s", j.Forecast, f.Class, f.Reasons[0].Code)
			}
		}
	}
	if !listed {
		t.Errorf("job %s is not in the queue list", f.JobID)
	}

	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"health_check_on_intake":true,"incomplete_action":"download","sample_rate":0.5,"sample_min":10}`, 200, nil)
	f = forecastOf("on")
	if n := prober.asked.Load(); n != 100 {
		t.Fatalf("with the intake check on %d articles were probed, want its sample of 100 once", n)
	}
	if f.Sampled != 100 || has(f, forecast.ReasonNotSampled) || !has(f, forecast.ReasonSampleComplete) {
		t.Errorf("forecast %+v: want the check's sample of 100 in the forecast", f)
	}
}

// TestSettledForecast: a queue row does not show a guess that contradicts the
// evidence next to it.
// Fails if: a downloading job whose missing articles are covered by PAR2 (the
// row says "par2 covers them") keeps its doubtful badge, or a job not yet
// downloading, with nothing missing, or with more missing than recovery blocks
// loses its forecast.
func TestSettledForecast(t *testing.T) {
	f := &queueForecastDTO{Class: forecast.Doubtful}
	for _, tc := range []struct {
		name  string
		state job.State
		h     health
		keep  bool
	}{
		{"downloading, missing and covered", job.Downloading, health{OK: 900, Missing: 4, Recoverable: 4}, false},
		{"downloading, covered with room to spare", job.Downloading, health{OK: 900, Missing: 4, Recoverable: 40}, false},
		{"downloading, missing beyond par2", job.Downloading, health{OK: 900, Missing: 50, Recoverable: 4}, true},
		{"downloading, nothing missing", job.Downloading, health{OK: 900}, true},
		{"queued", job.Queued, health{Missing: 4, Recoverable: 4}, true},
	} {
		got := settledForecast(f, tc.state, tc.h)
		if (got != nil) != tc.keep {
			t.Errorf("%s: forecast kept = %v, want %v", tc.name, got != nil, tc.keep)
		}
	}
	if settledForecast(nil, job.Downloading, health{Missing: 1, Recoverable: 1}) != nil {
		t.Error("no forecast stays none")
	}
}
