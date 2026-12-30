package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/piwi3910/gonzo/internal/forecast"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/jobview"
	"github.com/piwi3910/gonzo/internal/stats"
)

func (a *API) forecastRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/jobs/{id}/forecast", a.getJobForecast)
	h("GET /api/v1/stats/forecast-accuracy", a.getForecastAccuracy)
	h("GET /api/v1/stats/providers", a.getProviderStats)
	h("GET /api/v1/servers/ranking", a.getRanking)
	h("PUT /api/v1/servers/ranking", a.putRanking)
}

// makeForecast builds the completion forecast of an NZB from its health check
// and the rates the servers measured for the age of the NZB (GONZBD-203). It
// only reads memory. notSampled says the check did not ask any server about
// articles, so the forecast says so instead of reporting a failed sample.
func (a *API) makeForecast(hc jobview.Healthcheck, notSampled bool) forecast.Forecast {
	now := time.Now()
	in := forecast.Input{
		Sampled: hc.Sampled, Complete: hc.PredictedCompleteness,
		DataArticles: hc.DataArticles, Par2Blocks: hc.Par2Blocks, Par2Unknown: hc.Par2Unknown, NotSampled: notSampled, Now: now,
	}
	if hc.Posted != nil {
		in.Posted = *hc.Posted
		if band := stats.BandOf(in.Posted.Unix(), now); band >= 0 && a.providers != nil && a.srvSource != nil {
			var ids []string
			for _, sv := range a.srvSource.Eligible() {
				r, ok := a.providers.Rate(sv.ID, band)
				in.Rates = append(in.Rates, forecast.ServerRate{ServerID: sv.ID, Rate: r.Rate, OK: ok})
				ids = append(ids, sv.ID)
			}
			// Per article, not per server: what one server lacks another may have.
			if v, _, ok := a.providers.Availability(band, ids); ok {
				in.Availability = &v
			}
		}
	}
	return forecast.Compute(in)
}

// queueForecastDTO is the forecast of a job in the queue list: its class and
// the first (worst) reason, with the parameters a client words it from.
type queueForecastDTO struct {
	Class  string           `json:"class"`
	Reason *forecast.Reason `json:"reason"`
}

// forecastBriefs reads the brief forecasts of the jobs of one queue page in a
// single query; a failure only leaves them out.
func (a *API) forecastBriefs(ctx context.Context, ids []string) map[string]*queueForecastDTO {
	if a.forecasts == nil || len(ids) == 0 {
		return nil
	}
	bs, err := a.forecasts.Briefs(ctx, ids)
	if err != nil {
		a.log.Warn("api: reading forecasts for the queue", "err", err)
		return nil
	}
	out := make(map[string]*queueForecastDTO, len(bs))
	for id, b := range bs {
		out[id] = &queueForecastDTO{Class: b.Class, Reason: b.Reason}
	}
	return out
}

// settledForecast is the forecast a queue row shows. A forecast is a guess made
// before a download; once a job is downloading and the articles it has fetched
// show missing ones that the PAR2 blocks cover, the row already says so
// ("4 articles missing, par2 covers them") and a "doubtful" or "unlikely" badge
// beside it would contradict it, so the guess steps aside for the evidence. A
// job whose missing articles exceed its recovery blocks keeps its forecast.
func settledForecast(f *queueForecastDTO, state job.State, h health) *queueForecastDTO {
	if f != nil && state == job.Downloading && h.Missing > 0 && h.Recoverable >= h.Missing {
		return nil
	}
	return f
}

// recordForecast stores the forecast of a job from its health check, in the
// background of the intake check.
func (a *API) recordForecast(ctx context.Context, jobID string, hc jobview.Healthcheck, notSampled bool) {
	if a.forecasts == nil {
		return
	}
	if err := a.forecasts.Save(ctx, jobID, a.makeForecast(hc, notSampled)); err != nil {
		a.log.Warn("api: recording the forecast of a job", "job", jobID, "err", err)
	}
}

// getJobForecast serves GET /api/v1/jobs/{id}/forecast: the forecast recorded
// with the job, and how the job ended once it has. The forecast is made in the
// background after the job is added, so it is null for a moment.
func (a *API) getJobForecast(w http.ResponseWriter, r *http.Request) {
	if a.forecasts == nil || a.jobs == nil {
		writeErr(w, http.StatusNotImplemented, "forecasts are not available", "")
		return
	}
	id := r.PathValue("id")
	if _, err := a.jobs.Get(r.Context(), id); err != nil {
		a.fail(w, err)
		return
	}
	rec, err := a.forecasts.Get(r.Context(), id)
	if errors.Is(err, forecast.ErrNone) {
		writeJSON(w, http.StatusOK, map[string]any{"forecast": nil})
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"forecast": rec})
}

// statsRange reads from and to like the other statistics (the last 30 days by
// default); ok is false after an answer was written.
func (a *API) statsRange(w http.ResponseWriter, r *http.Request) (from, to string, ok bool) {
	now := time.Now()
	from, to = now.AddDate(0, 0, -29).Format(time.DateOnly), now.Format(time.DateOnly)
	if a.stats != nil {
		rg := a.stats.DefaultRange(30)
		from, to = rg.From, rg.To
	}
	for _, p := range []struct {
		name string
		dst  *string
	}{{"from", &from}, {"to", &to}} {
		if v := r.URL.Query().Get(p.name); v != "" {
			d, good := statsDay(v)
			if !good {
				writeErr(w, http.StatusBadRequest, "invalid "+p.name, p.name+" must be a YYYY-MM-DD date or an RFC 3339 time")
				return "", "", false
			}
			*p.dst = d
		}
	}
	return from, to, true
}

func (a *API) getForecastAccuracy(w http.ResponseWriter, r *http.Request) {
	if a.forecasts == nil {
		writeErr(w, http.StatusNotImplemented, "forecasts are not available", "")
		return
	}
	from, to, ok := a.statsRange(w, r)
	if !ok {
		return
	}
	res, err := a.forecasts.Accuracy(r.Context(), forecast.Range{From: from, To: to})
	if errors.Is(err, forecast.ErrBadRange) {
		writeErr(w, http.StatusBadRequest, "invalid range", err.Error())
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) getProviderStats(w http.ResponseWriter, r *http.Request) {
	if a.providers == nil {
		writeErr(w, http.StatusNotImplemented, "provider statistics are not available", "")
		return
	}
	from, to, ok := a.statsRange(w, r)
	if !ok {
		return
	}
	res, err := a.providers.Contribution(r.Context(), stats.Range{From: from, To: to})
	if errors.Is(err, stats.ErrBadRange) {
		writeErr(w, http.StatusBadRequest, "invalid range", err.Error())
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type rankingBand struct {
	Band string `json:"band"`
	// SuccessRate is the measured share of first lookups the server answered
	// with the article, null while none was measured.
	SuccessRate *float64 `json:"success_rate"`
	// Samples is the decayed number of lookups behind it, and Enough says it
	// reaches the minimum the ranking asks for.
	Samples float64 `json:"samples"`
	Enough  bool    `json:"enough"`
}

type rankingServer struct {
	ServerID string        `json:"server_id"`
	Name     string        `json:"name"`
	Bands    []rankingBand `json:"bands"`
}

type rankingDTO struct {
	Enabled      bool            `json:"enabled"`
	MinSamples   int             `json:"min_samples"`
	HalfLifeDays int             `json:"half_life_days"`
	Bands        []string        `json:"bands"`
	Servers      []rankingServer `json:"servers"`
}

func (a *API) rankingState() rankingDTO {
	d := rankingDTO{
		Enabled: a.providers.Enabled(), MinSamples: int(a.providers.MinSamples()), HalfLifeDays: stats.DefaultHalfLifeDays,
		Bands: stats.BandKeys[:], Servers: []rankingServer{},
	}
	if a.srvSource == nil {
		return d
	}
	rates := a.providers.Rates()
	for _, sn := range a.srvSource.Snapshots() {
		rs := rankingServer{ServerID: sn.ID, Name: sn.Name, Bands: make([]rankingBand, stats.Bands)}
		for b := range rs.Bands {
			rs.Bands[b].Band = stats.BandKeys[b]
		}
		if r, ok := rates[sn.ID]; ok {
			for b := range rs.Bands {
				if r[b].Samples > 0 {
					v := r[b].Rate
					rs.Bands[b].SuccessRate, rs.Bands[b].Samples, rs.Bands[b].Enough = &v, r[b].Samples, r[b].OK
				}
			}
		}
		d.Servers = append(d.Servers, rs)
	}
	return d
}

func (a *API) getRanking(w http.ResponseWriter, _ *http.Request) {
	if a.providers == nil {
		writeErr(w, http.StatusNotImplemented, "server ranking is not available", "")
		return
	}
	writeJSON(w, http.StatusOK, a.rankingState())
}

func (a *API) putRanking(w http.ResponseWriter, r *http.Request) {
	if a.providers == nil || a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "server ranking is not available", "")
		return
	}
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.Enabled == nil {
		writeFieldErr(w, "enabled is required", `send {"enabled": true} or {"enabled": false}`, "enabled")
		return
	}
	if err := a.settings.SetServerRanking(r.Context(), *body.Enabled); err != nil {
		a.fail(w, err)
		return
	}
	a.providers.SetEnabled(*body.Enabled)
	writeJSON(w, http.StatusOK, a.rankingState())
}
