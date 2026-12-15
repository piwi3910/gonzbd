package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/settings"
)

func (a *API) downloadSettingsRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/downloads", a.getDownloadSettings)
	h("PUT /api/v1/settings/downloads", a.putDownloadSettings)
}

type downloadSettingsDTO struct {
	// CancelPolicy is what cancelling a job does to its downloaded data when
	// the request does not say: "retain" keeps it, "delete" removes it.
	CancelPolicy string `json:"cancel_policy"`
	// PropagationDelayMinutes holds a queued job whose newest article was
	// posted less than this many minutes ago, so every server has it before
	// the download starts (GONZBD-178). 0 holds nothing.
	PropagationDelayMinutes int `json:"propagation_delay_minutes"`
	// FailHopelessJobs stops a job early, with download.cannot_complete, when
	// the articles missing on every server exceed what its recovery data can
	// repair (SABnzbd's fail_hopeless_jobs). On by default.
	FailHopelessJobs bool `json:"fail_hopeless_jobs"`
	// MaxActiveJobs is how many jobs download at once (1 to 8, default 1).
	// Whatever the number, a job behind a slow or stalled one still starts
	// when server connections sit idle.
	MaxActiveJobs int `json:"max_active_jobs"`
}

func (a *API) getDownloadSettings(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeJSON(w, http.StatusOK, downloadSettingsDTO{CancelPolicy: settings.CancelRetain, FailHopelessJobs: true, MaxActiveJobs: settings.DefaultActiveJobs})
		return
	}
	p, err := a.settings.CancelPolicy(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	n, err := a.settings.PropagationDelay(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	fh, err := a.settings.FailHopelessJobs(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	aj, err := a.settings.ActiveJobs(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, downloadSettingsDTO{CancelPolicy: p, PropagationDelayMinutes: n, FailHopelessJobs: fh, MaxActiveJobs: aj})
}

// putDownloadSettings changes the fields the body names; the others keep
// their stored value.
func (a *API) putDownloadSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CancelPolicy            *string `json:"cancel_policy"`
		PropagationDelayMinutes *int    `json:"propagation_delay_minutes"`
		FailHopelessJobs        *bool   `json:"fail_hopeless_jobs"`
		MaxActiveJobs           *int    `json:"max_active_jobs"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.CancelPolicy == nil && body.PropagationDelayMinutes == nil && body.FailHopelessJobs == nil && body.MaxActiveJobs == nil {
		writeFieldErr(w, "invalid cancel policy", `use "retain" to keep the downloaded files or "delete" to remove them`, "cancel_policy")
		return
	}
	if body.CancelPolicy != nil && *body.CancelPolicy != settings.CancelRetain && *body.CancelPolicy != settings.CancelDelete {
		writeFieldErr(w, "invalid cancel policy", `use "retain" to keep the downloaded files or "delete" to remove them`, "cancel_policy")
		return
	}
	if n := body.PropagationDelayMinutes; n != nil && (*n < 0 || *n > settings.MaxPropagationDelay) {
		writeFieldErr(w, "invalid propagation delay", "use 0 to "+strconv.Itoa(settings.MaxPropagationDelay)+" minutes; 0 holds nothing", "propagation_delay_minutes")
		return
	}
	if n := body.MaxActiveJobs; n != nil && (*n < settings.MinActiveJobs || *n > settings.MaxActiveJobs) {
		writeFieldErr(w, "invalid number of jobs", "use "+strconv.Itoa(settings.MinActiveJobs)+" to "+strconv.Itoa(settings.MaxActiveJobs)+" jobs at once", "max_active_jobs")
		return
	}
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	detail := ""
	if body.CancelPolicy != nil {
		if err := a.settings.SetCancelPolicy(r.Context(), *body.CancelPolicy); err != nil {
			a.fail(w, err)
			return
		}
		detail = "Cancelling a job: " + *body.CancelPolicy + " its files"
	}
	if body.PropagationDelayMinutes != nil {
		if err := a.settings.SetPropagationDelay(r.Context(), *body.PropagationDelayMinutes); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Propagation delay: " + strconv.Itoa(*body.PropagationDelayMinutes) + " minutes"
		a.qs.Invalidate()
	}
	if body.FailHopelessJobs != nil {
		if err := a.settings.SetFailHopelessJobs(r.Context(), *body.FailHopelessJobs); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Fail jobs that cannot complete: " + strconv.FormatBool(*body.FailHopelessJobs)
	}
	if body.MaxActiveJobs != nil {
		if err := a.settings.SetActiveJobs(r.Context(), *body.MaxActiveJobs); err != nil {
			a.fail(w, err)
			return
		}
		if detail != "" {
			detail += "; "
		}
		detail += "Jobs downloaded at once: " + strconv.Itoa(*body.MaxActiveJobs)
	}
	a.note(r, "settings.downloads", "settings", "info", "Download settings changed", detail)
	a.getDownloadSettings(w, r)
}
