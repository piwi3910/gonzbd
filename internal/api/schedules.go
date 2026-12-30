package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzo/internal/schedule"
)

func (a *API) scheduleRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/schedules", a.getSchedules)
	h("PUT /api/v1/schedules", a.putSchedules)
	h("GET /api/v1/schedules/effective", a.getEffectiveSchedule)
	h("GET /api/v1/storage", a.getStorage)
	a.storageRoutes(h)
	a.downloadSettingsRoutes(h)
	a.speedLimitRoutes(h)
	a.httpSitesRoutes(h)
	a.debridRoutes(h)
	a.torrentNetworkRoutes(h)
	a.trackerCheckRoutes(h)
	a.dnsLeakRoutes(h)
	a.remoteSourceRoutes(h)
}

func writeFieldErr(w http.ResponseWriter, msg, detail, field string) {
	writeJSON(w, http.StatusBadRequest, errorBody{Error: msg, Detail: detail, Field: field})
}

func (a *API) getSchedules(w http.ResponseWriter, r *http.Request) {
	if a.schedule == nil {
		writeErr(w, http.StatusNotImplemented, "schedules are not available", "")
		return
	}
	st, err := a.schedule.State(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// putSchedules replaces the whole schedule: time zone and rules. The
// scheduler applies the state the new rules imply for the current time.
func (a *API) putSchedules(w http.ResponseWriter, r *http.Request) {
	if a.schedule == nil {
		writeErr(w, http.StatusNotImplemented, "schedules are not available", "")
		return
	}
	var body schedule.Config
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<18))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	st, err := a.schedule.Set(r.Context(), body)
	var ve *schedule.ValidationError
	if errors.As(err, &ve) {
		writeFieldErr(w, "invalid schedule", ve.Detail, ve.Field)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "schedule.changed", "scheduler", "info", "Schedule changed", strconv.Itoa(len(body.Rules))+" rules")
	writeJSON(w, http.StatusOK, st)
}

// StorageDir is a configured directory shown in Settings.
type StorageDir struct {
	Role    string `json:"role"` // state, temp, incomplete or complete
	Path    string `json:"path"`
	MinFree int64  `json:"min_free_bytes"` // 0 when no floor applies
}
