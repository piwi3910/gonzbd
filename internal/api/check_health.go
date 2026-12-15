package api

import (
	"context"
	"errors"
	"net/http"
	"path"
	"strconv"
	"time"

	"github.com/piwi3910/gonzbd/internal/forecast"
	"github.com/piwi3910/gonzbd/internal/jobview"
)

// Bounds of POST /jobs/check-health: how many requests probe at once, and
// how long one request may take altogether. NZBs the deadline leaves
// unreached are reported as not checked.
const (
	preChecksAtOnce = 2
	preCheckTotal   = 20 * time.Second
)

type healthItem struct {
	Index    int    `json:"index"`
	Filename string `json:"filename,omitempty"`
	// Checked is false when the NZB was not probed (see Error or Detail).
	Checked bool `json:"checked"`
	// Health is the predicted share of the NZB's articles the servers have,
	// in percent; null when no server could be asked.
	Health *float64 `json:"health"`
	// Error is why the NZB could not be read; the other fields are then empty.
	Error string `json:"error,omitempty"`
	// Forecast says whether the NZB is likely to complete, with the reasons
	// (GONZBD-203); null when it could not be made.
	Forecast *forecast.Forecast `json:"forecast"`
	jobview.Healthcheck
}

type healthResponse struct {
	Items []healthItem `json:"items"`
}

// checkHealth serves POST /api/v1/jobs/check-health: the "nzb" files and "url"s of the
// submit, each sampled like POST /jobs/{id}/healthcheck does but before a job
// exists. A few articles per file are asked about with STAT on every eligible
// server; nothing is stored or downloaded. The request ends when the client
// goes away or after preCheckTotal.
func (a *API) checkHealth(w http.ResponseWriter, r *http.Request) {
	if a.detail == nil {
		writeErr(w, http.StatusNotImplemented, "health checks are not available", "")
		return
	}
	if !a.parseMultipart(w, r) {
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	headers := r.MultipartForm.File["nzb"]
	urls := r.MultipartForm.Value["url"]
	if len(headers)+len(urls) == 0 {
		writeErr(w, http.StatusBadRequest, "nothing to check", `send files in the "nzb" form field, or URLs in "url"`)
		return
	}
	if len(headers)+len(urls) > maxSubmitItems {
		writeErr(w, http.StatusBadRequest, "too many NZBs", "a request takes at most "+strconv.Itoa(maxSubmitItems)+" files and URLs")
		return
	}
	raws, err := readUploads(headers)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), preCheckTotal)
	defer cancel()
	select {
	case a.preSlots <- struct{}{}:
		defer func() { <-a.preSlots }()
	case <-ctx.Done():
		writeErr(w, http.StatusServiceUnavailable, "health checks are busy", "try again in a moment")
		return
	}
	resp := healthResponse{Items: make([]healthItem, 0, len(raws)+len(urls))}
	// Files first, then URLs, as POST /jobs/check-duplicates numbers them.
	for i := 0; i < len(raws)+len(urls); i++ {
		var raw []byte
		var name string
		it := healthItem{Index: i}
		if i < len(raws) {
			raw, name = raws[i], headers[i].Filename
			it.Filename = name
		} else {
			raw, name = nil, ""
		}
		if ctx.Err() != nil {
			if r.Context().Err() != nil {
				return // the client left
			}
			it.Healthcheck = jobview.Healthcheck{Servers: []jobview.ServerProbe{}, Verdict: jobview.VerdictUnknown, Detail: "Not checked: the check stops after " + preCheckTotal.String() + "."}
			resp.Items = append(resp.Items, it)
			continue
		}
		if i >= len(raws) {
			// Fetched here, through the outbound proxy and under the limits of a
			// URL submission; a URL that cannot be fetched is reported on its
			// item and never stops the user from adding it.
			var ferr error
			raw, name, ferr = a.intake.FetchNZB(ctx, urls[i-len(raws)])
			if b := path.Base(name); b != "." && b != "/" {
				it.Filename = b
			}
			if ferr != nil {
				msg := "Could not fetch the NZB: " + ferr.Error()
				it.Filename = ""
				it.Healthcheck = jobview.Healthcheck{Servers: []jobview.ServerProbe{}, Verdict: jobview.VerdictUnknown, Detail: msg}
				it.Error = msg
				resp.Items = append(resp.Items, it)
				continue
			}
		}
		hc, err := a.detail.HealthcheckNZB(ctx, name, raw)
		it.Healthcheck = hc
		switch {
		case errors.Is(err, jobview.ErrNoProbe):
			writeErr(w, http.StatusNotImplemented, "health checks are not available", "")
			return
		case err != nil:
			it.Servers = []jobview.ServerProbe{}
			it.Verdict = jobview.VerdictUnknown
			// Only reading the NZB can fail here; the servers' answers become
			// a verdict (see jobview.HealthcheckNZB).
			it.Error = err.Error()
		default:
			it.Checked = hc.Verdict != jobview.VerdictUnknown
			if hc.PredictedCompleteness != nil {
				p := *hc.PredictedCompleteness * 100
				it.Health = &p
			}
			if a.forecasts != nil {
				f := a.makeForecast(hc, false)
				it.Forecast = &f
			}
		}
		resp.Items = append(resp.Items, it)
	}
	writeJSON(w, http.StatusOK, resp)
}
