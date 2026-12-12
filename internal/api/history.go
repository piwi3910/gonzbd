package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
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

// history lists terminal jobs newest first. Query: q (name substring),
// state (completed, failed or cancelled), category, from and to (the finish
// time, RFC 3339 or YYYY-MM-DD), limit and offset.
func (a *API) history(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := job.HistoryFilter{ListFilter: job.ListFilter{Search: q.Get("q"), Category: q.Get("category")}}
	if v := q.Get("state"); v != "" {
		s := job.State(v)
		if s != job.Completed && s != job.Failed && s != job.Cancelled {
			writeErr(w, http.StatusBadRequest, "invalid state", "state must be completed, failed or cancelled")
			return
		}
		f.States = []job.State{s}
	}
	for _, p := range []struct {
		name  string
		upper bool
		dst   *time.Time
	}{{"from", false, &f.From}, {"to", true, &f.To}} {
		if v := q.Get(p.name); v != "" {
			t, ok := parseBound(v, p.upper)
			if !ok {
				writeErr(w, http.StatusBadRequest, "invalid "+p.name, p.name+" must be an RFC 3339 time or a YYYY-MM-DD date")
				return
			}
			*p.dst = t
		}
	}
	var ok bool
	if f.Limit, f.Offset, ok = paging(w, r); !ok {
		return
	}
	js, total, err := a.jobs.ListHistory(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listResponse{Total: total, Limit: f.Limit, Offset: f.Offset, Jobs: toDTOs(js)})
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
	writeJSON(w, http.StatusOK, retentionDTO{Days: days, Count: count})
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
	if body.Days < 0 || body.Count < 0 {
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
	writeJSON(w, http.StatusOK, body)
}
