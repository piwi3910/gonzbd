package api

import (
	"encoding/json"
	"net/http"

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
}

func (a *API) getDownloadSettings(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeJSON(w, http.StatusOK, downloadSettingsDTO{CancelPolicy: settings.CancelRetain})
		return
	}
	p, err := a.settings.CancelPolicy(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, downloadSettingsDTO{CancelPolicy: p})
}

func (a *API) putDownloadSettings(w http.ResponseWriter, r *http.Request) {
	var body downloadSettingsDTO
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.CancelPolicy != settings.CancelRetain && body.CancelPolicy != settings.CancelDelete {
		writeFieldErr(w, "invalid cancel policy", `use "retain" to keep the downloaded files or "delete" to remove them`, "cancel_policy")
		return
	}
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	if err := a.settings.SetCancelPolicy(r.Context(), body.CancelPolicy); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.downloads", "settings", "info", "Download settings changed", "Cancelling a job: "+body.CancelPolicy+" its files")
	writeJSON(w, http.StatusOK, body)
}
