package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// parseBound reads a from/to query value: an RFC 3339 time, or a date
// (YYYY-MM-DD, UTC). A "from" date starts that day. A "to" date ends it, and a
// "to" time includes its own second, so the returned bound is exclusive.
func parseBound(v string, upper bool) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		if upper {
			t = t.Add(time.Second)
		}
		return t, true
	}
	if t, err := time.Parse(time.DateOnly, v); err == nil {
		if upper {
			t = t.AddDate(0, 0, 1)
		}
		return t, true
	}
	return time.Time{}, false
}

type stageLogDTO struct {
	Stage      string     `json:"stage"`
	Attempt    int        `json:"attempt"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	OK         bool       `json:"ok"`
	ExitCode   int        `json:"exit_code"`
	Outcome    string     `json:"outcome,omitempty"`
	Error      string     `json:"error,omitempty"`
	Log        string     `json:"log"`
}

// maxLogTail bounds ?tail on the job logs.
const maxLogTail = 10000

type jobLogsResponse struct {
	JobID      string        `json:"job_id"`
	OutputPath string        `json:"output_path"`
	Stages     []stageLogDTO `json:"stages"`
}

// jobLogs returns where the job's output was published and every recorded
// post-processing attempt with its captured log.
func (a *API) jobLogs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	out, err := a.jobs.OutputPath(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	tail := 0
	if v := r.URL.Query().Get("tail"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxLogTail {
			writeErr(w, http.StatusBadRequest, "invalid tail", "tail must be 1.."+strconv.Itoa(maxLogTail))
			return
		}
		tail = n
	}
	resp := jobLogsResponse{JobID: id, OutputPath: out, Stages: []stageLogDTO{}}
	if a.stageLogs != nil {
		attempts, err := a.stageLogs(r.Context(), id)
		if err != nil {
			a.fail(w, err)
			return
		}
		for _, at := range attempts {
			d := stageLogDTO{
				Stage: at.Stage, Attempt: at.Number, StartedAt: at.StartedAt, OK: at.OK,
				ExitCode: at.ExitCode, Outcome: at.Outcome, Error: at.Error,
				Log: tailLines(strings.ToValidUTF8(string(at.Log), "�"), tail),
			}
			if at.Finished {
				fin := at.FinishedAt
				d.FinishedAt = &fin
			}
			resp.Stages = append(resp.Stages, d)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type retentionDTO struct {
	Days  int `json:"history_retention_days"`
	Count int `json:"history_retention_count"`
	// KeepFailed keeps failed jobs until they are retried or removed, however
	// old they are or however many newer jobs there are (GONZBD-158). On PUT
	// an absent value leaves the switch as it is.
	KeepFailed *bool `json:"history_keep_failed,omitempty"`
	// ArchiveDays moves finished jobs older than this many days to the
	// history archive; 0 never does (GONZBD-189). On PUT an absent value
	// leaves it as it is.
	ArchiveDays *int `json:"history_archive_days,omitempty"`
	// KeepDeleted makes a delete through the SABnzbd API move finished jobs to
	// the archive instead of removing them (default true, as in SABnzbd).
	// False is SABnzbd's disable_archive: deletes are permanent. On PUT an
	// absent value leaves it as it is.
	KeepDeleted *bool `json:"history_keep_deleted,omitempty"`
}

func (a *API) getRetention(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeJSON(w, http.StatusOK, retentionDTO{})
		return
	}
	days, count, err := a.settings.HistoryRetention(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	keep, err := a.settings.HistoryKeepFailed(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	ad, err := a.settings.HistoryArchiveDays(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	kd, err := a.settings.HistoryKeepDeleted(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, retentionDTO{Days: days, Count: count, KeepFailed: &keep, ArchiveDays: &ad, KeepDeleted: &kd})
}

// putRetention sets the history retention limits (0 disables a limit). Only
// history rows are ever pruned, never published output.
func (a *API) putRetention(w http.ResponseWriter, r *http.Request) {
	var body retentionDTO
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.Days < 0 || body.Count < 0 || (body.ArchiveDays != nil && *body.ArchiveDays < 0) {
		writeErr(w, http.StatusBadRequest, "invalid retention", "limits must be 0 (keep everything) or more")
		return
	}
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	if err := a.settings.SetHistoryRetention(r.Context(), body.Days, body.Count); err != nil {
		a.fail(w, err)
		return
	}
	if body.KeepFailed != nil {
		if err := a.settings.SetHistoryKeepFailed(r.Context(), *body.KeepFailed); err != nil {
			a.fail(w, err)
			return
		}
	} else {
		keep, err := a.settings.HistoryKeepFailed(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		body.KeepFailed = &keep
	}
	if body.ArchiveDays != nil {
		if err := a.settings.SetHistoryArchiveDays(r.Context(), *body.ArchiveDays); err != nil {
			a.fail(w, err)
			return
		}
	} else {
		ad, err := a.settings.HistoryArchiveDays(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		body.ArchiveDays = &ad
	}
	if body.KeepDeleted != nil {
		if err := a.settings.SetHistoryKeepDeleted(r.Context(), *body.KeepDeleted); err != nil {
			a.fail(w, err)
			return
		}
	} else {
		kd, err := a.settings.HistoryKeepDeleted(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		body.KeepDeleted = &kd
	}
	a.note(r, "settings.retention", "settings", "info", "History retention changed",
		strconv.Itoa(body.Days)+" days, "+strconv.Itoa(body.Count)+" jobs (0 keeps everything); archive after "+strconv.Itoa(*body.ArchiveDays)+" days (0 is off); deleted jobs kept in the archive: "+strconv.FormatBool(*body.KeepDeleted))
	writeJSON(w, http.StatusOK, body)
}
