package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/storage"
)

func (a *API) scheduleRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/schedules", a.getSchedules)
	h("PUT /api/v1/schedules", a.putSchedules)
	h("GET /api/v1/storage", a.getStorage)
	a.downloadSettingsRoutes(h)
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
	writeJSON(w, http.StatusOK, st)
}

// StorageDir is a configured directory shown in Settings.
type StorageDir struct {
	Role    string `json:"role"` // state, temp, incomplete or complete
	Path    string `json:"path"`
	MinFree int64  `json:"min_free_bytes"` // 0 when no floor applies
}

type storageDirDTO struct {
	StorageDir
	FreeBytes *uint64 `json:"free_bytes,omitempty"`
	Error     string  `json:"error,omitempty"`
}

func (a *API) getStorage(w http.ResponseWriter, _ *http.Request) {
	dirs := make([]storageDirDTO, 0, len(a.storageDirs))
	for _, d := range a.storageDirs {
		dto := storageDirDTO{StorageDir: d}
		if free, err := storage.FreeSpace(d.Path); err != nil {
			dto.Error = "free space is unknown: the directory cannot be read"
		} else {
			dto.FreeBytes = &free
		}
		dirs = append(dirs, dto)
	}
	writeJSON(w, http.StatusOK, struct {
		Dirs []storageDirDTO `json:"dirs"`
	}{dirs})
}
