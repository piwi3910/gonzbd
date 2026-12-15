package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// maxBulkIDs bounds one bulk request.
const maxBulkIDs = 1000

// Discarder is the optional part of the Controller that cleans up after jobs
// a bulk cancel already moved to cancelled: it stops their work and removes
// their checkpoints, and their data when asked.
type Discarder interface {
	Discard(ctx context.Context, jobID string, deleteData bool) error
}

// Forcer is the optional part of the Controller behind POST
// /api/v1/jobs/{id}/force. It returns an *engine.ForceRefusal when the job
// cannot be forced.
type Forcer interface {
	Force(ctx context.Context, jobID string) error
}

type bulkRequest struct {
	IDs    []string        `json:"ids"`
	Action string          `json:"action"`
	Value  json.RawMessage `json:"value"`
	// DeleteData overrides the cancel policy for action "cancel".
	DeleteData *bool `json:"delete_data"`
}

type bulkItem struct {
	ID    string `json:"id"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	// Reason is "not_found" or "invalid_state" when ok is false.
	Reason string `json:"reason,omitempty"`
}

type bulkResponse struct {
	Action  string     `json:"action"`
	OK      int        `json:"ok"`
	Failed  int        `json:"failed"`
	Results []bulkItem `json:"results"`
}

// bulkJobs serves POST /api/v1/jobs/bulk: one action on many jobs in one
// SQLite transaction, with a result per id.
func (a *API) bulkJobs(w http.ResponseWriter, r *http.Request) {
	var body bulkRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if !slices.Contains(job.BulkActions, body.Action) {
		writeErr(w, http.StatusBadRequest, "invalid action", "use one of "+strings.Join(job.BulkActions, ", "))
		return
	}
	if len(body.IDs) == 0 || len(body.IDs) > maxBulkIDs {
		writeErr(w, http.StatusBadRequest, "invalid ids", "send between 1 and 1000 ids")
		return
	}
	ids := make([]string, 0, len(body.IDs))
	for _, id := range body.IDs {
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	ctx := r.Context()
	op := job.BulkOp{Action: body.Action}
	switch body.Action {
	case job.BulkPriority:
		if err := json.Unmarshal(body.Value, &op.Priority); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid value", "priority needs an integer value")
			return
		}
	case job.BulkCategory:
		var name string
		if err := json.Unmarshal(body.Value, &name); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid value", "category needs a category name as the value")
			return
		}
		var ok bool
		if op.Category, op.OutputDir, ok = a.resolveCategory(w, ctx, name); !ok {
			return
		}
	}
	deleteData := false
	if body.Action == job.BulkCancel {
		var err error
		if deleteData, err = a.deleteDataFor(ctx, body.DeleteData); err != nil {
			a.fail(w, err)
			return
		}
	}
	res, err := a.jobs.Bulk(ctx, ids, op)
	if err != nil {
		a.fail(w, err)
		return
	}
	resp := bulkResponse{Action: body.Action, Results: make([]bulkItem, len(res))}
	for i, x := range res {
		resp.Results[i] = bulkItem{ID: x.ID, OK: x.OK, Error: x.Detail, Reason: x.Reason}
		if x.OK {
			resp.OK++
		} else {
			resp.Failed++
		}
	}
	if body.Action == job.BulkCancel {
		if d, ok := a.control.(Discarder); ok {
			for _, x := range res {
				if !x.OK {
					continue
				}
				if err := d.Discard(ctx, x.ID, deleteData); err != nil {
					a.log.Error("api: cleaning up a cancelled job", "job", x.ID, "err", err)
				}
			}
		}
	}
	if body.Action == job.BulkMarkCompleted {
		var done []string
		for _, x := range res {
			if x.OK {
				done = append(done, x.ID)
			}
		}
		a.auditMarkedCompleted(r, done)
	}
	a.qs.Invalidate()
	writeJSON(w, http.StatusOK, resp)
}

// deleteDataFor resolves whether a cancel deletes the job's data: the
// request's choice, else the cancel policy.
func (a *API) deleteDataFor(ctx context.Context, explicit *bool) (bool, error) {
	if explicit != nil {
		return *explicit, nil
	}
	if a.settings == nil {
		return false, nil
	}
	p, err := a.settings.CancelPolicy(ctx)
	return p == settings.CancelDelete, err
}

// resolveCategory maps a category name to the label and destination stored
// on a job, writing a 400 for an unknown or unusable category.
func (a *API) resolveCategory(w http.ResponseWriter, ctx context.Context, name string) (label, outputDir string, ok bool) {
	cats := a.intake.Categories()
	if cats == nil {
		writeErr(w, http.StatusBadRequest, "unknown category", "this server has no categories")
		return "", "", false
	}
	c, err := cats.Get(ctx, strings.TrimSpace(name))
	if errors.Is(err, categories.ErrNotFound) {
		writeErr(w, http.StatusBadRequest, "unknown category", name+" is not a category")
		return "", "", false
	}
	if err != nil {
		a.fail(w, err)
		return "", "", false
	}
	dir, err := a.intake.CategoryDir(c.Dir)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "category has an unusable destination", err.Error())
		return "", "", false
	}
	label = c.Name
	if label == categories.Default {
		label = ""
	}
	if err := a.intake.CheckCategory(ctx, label); err != nil {
		var in *intake.InputError
		if errors.As(err, &in) {
			writeErr(w, http.StatusForbidden, in.Title, in.Detail)
		} else {
			a.fail(w, err)
		}
		return "", "", false
	}
	return label, dir, true
}

// forceJob serves POST /api/v1/jobs/{id}/force: start the job now despite
// waiting for space, a pause or its place in the queue. It answers 409 with a
// machine-readable reason when it cannot.
func (a *API) forceJob(w http.ResponseWriter, r *http.Request) {
	f, ok := a.control.(Forcer)
	if !ok {
		writeErr(w, http.StatusNotImplemented, "forcing is not available", "")
		return
	}
	id := r.PathValue("id")
	if a.schedule != nil {
		jb, err := a.jobs.Get(r.Context(), id)
		if err != nil {
			a.fail(w, err)
			return
		}
		if rule, blocked := a.schedule.ForceBlocked(r.Context(), jb.Category); blocked {
			detail := "the schedule rule " + strconv.Quote(rule.Name) + " pauses downloads and does not let forced jobs ignore it"
			if len(rule.Categories) > 0 {
				detail = "the schedule rule " + strconv.Quote(rule.Name) + " pauses the categories " + strings.Join(rule.Categories, ", ") + " and does not let forced jobs ignore it"
			}
			writeJSON(w, http.StatusConflict, errorBody{Error: "cannot force this job", Reason: "schedule_rule", Detail: detail})
			return
		}
	}
	if err := f.Force(r.Context(), id); err != nil {
		var ref *engine.ForceRefusal
		if errors.As(err, &ref) {
			writeJSON(w, http.StatusConflict, errorBody{Error: "cannot force this job", Detail: ref.Message, Reason: ref.Reason})
			return
		}
		a.fail(w, err)
		return
	}
	a.qs.Invalidate()
	j, err := a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.publish(r.Context(), id)
	writeJSON(w, http.StatusOK, a.withDuplicate(r.Context(), a.toQueueDTO(j, a.positionOf(r.Context(), id))))
}

// positionOf returns the zero-based queue position of id, 0 when it is not
// in the queue.
func (a *API) positionOf(ctx context.Context, id string) int {
	ids, err := a.jobs.QueueOrder(ctx)
	if err != nil {
		return 0
	}
	if i := slices.Index(ids, id); i >= 0 {
		return i
	}
	return 0
}
