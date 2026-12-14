package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/schedule"
)

// StartHolder is the optional part of the Controller that says whether
// starting jobs is held for lack of free space (GONZBD-145).
type StartHolder interface {
	StartHold() (reason string, held bool)
}

// propagationHolder is the optional part of the Controller that says until
// when a queued job is held back because its post is very new (GONZBD-178).
type propagationHolder interface {
	PropagationHold(j job.Job) (until time.Time, held bool)
}

// forcedJobs is the optional part of the Controller that knows which queued
// jobs were forced to start.
type forcedJobs interface {
	IsForced(jobID string) bool
}

func (a *API) scheduleOverrideRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/schedule/overrides", a.getOverrides)
	h("PUT /api/v1/schedule/overrides", a.putOverrides)
}

// overridesBody adds the live state of the free-space hold to what is stored.
func (a *API) overridesBody(o schedule.Overrides) schedule.Overrides {
	if sh, ok := a.control.(StartHolder); ok {
		o.LowDisk.Reason, o.LowDisk.Held = sh.StartHold()
	}
	return o
}

// getOverrides serves GET /api/v1/schedule/overrides: vacation mode, the
// free-space threshold below which no new job starts, and the worker-priority
// window, each with whether it is in force now.
func (a *API) getOverrides(w http.ResponseWriter, r *http.Request) {
	if a.schedule == nil {
		writeErr(w, http.StatusNotImplemented, "schedules are not available", "")
		return
	}
	o, err := a.schedule.Overrides(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.overridesBody(o))
}

// putOverrides serves PUT /api/v1/schedule/overrides: it replaces all three
// overrides. Only administrators may write (the auth middleware refuses a
// viewer's PUT). The read-only fields of a GET body (active, ends_at, held,
// reason) are accepted and ignored, so a client can send back what it read.
func (a *API) putOverrides(w http.ResponseWriter, r *http.Request) {
	if a.schedule == nil {
		writeErr(w, http.StatusNotImplemented, "schedules are not available", "")
		return
	}
	prev, err := a.schedule.Overrides(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	body := schedule.DefaultOverrides()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	o, err := a.schedule.SetOverrides(r.Context(), body)
	var ve *schedule.ValidationError
	if errors.As(err, &ve) {
		writeFieldErr(w, "invalid overrides", ve.Detail, ve.Field)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	if o.Vacation.Enabled != prev.Vacation.Enabled || o.Vacation.Until != prev.Vacation.Until {
		if o.Vacation.Enabled {
			a.note(r, "schedule.vacation", "scheduler", "info", "Vacation mode on", "full speed until the end of "+o.Vacation.Until)
		} else {
			a.note(r, "schedule.vacation", "scheduler", "info", "Vacation mode off", "")
		}
	}
	if o.LowDisk.MinFreeBytes != prev.LowDisk.MinFreeBytes || o.WorkerPriority != prev.WorkerPriority {
		a.note(r, "schedule.overrides", "scheduler", "info", "Scheduler overrides changed", "")
	}
	writeJSON(w, http.StatusOK, a.overridesBody(o))
}

// heldBy says what keeps a queued or downloading job from downloading: a
// schedule rule scoped to its category, or too little free space.
type heldBy struct {
	// Kind is "schedule_rule", "low_disk" or "propagation".
	Kind string `json:"kind"`
	// Until is when a propagation hold ends (GONZBD-178); null otherwise.
	Until      *time.Time `json:"until,omitempty"`
	RuleID     string     `json:"rule_id,omitempty"`
	RuleName   string     `json:"rule_name,omitempty"`
	Categories []string   `json:"categories,omitempty"`
	Message    string     `json:"message"`
}

// heldByFor returns what holds j back, nil when nothing does.
func (a *API) heldByFor(j job.Job) *heldBy {
	if j.State != job.Queued && j.State != job.Downloading {
		return nil
	}
	if j.State == job.Queued {
		if ph, ok := a.control.(propagationHolder); ok {
			if until, held := ph.PropagationHold(j); held {
				return &heldBy{
					Kind: "propagation", Until: &until,
					Message: "Waiting for propagation until " + until.Local().Format("15:04"),
				}
			}
		}
		if sh, ok := a.control.(StartHolder); ok {
			if why, held := sh.StartHold(); held {
				return &heldBy{Kind: "low_disk", Message: why}
			}
		}
	}
	if a.schedule == nil {
		return nil
	}
	h, ok := a.schedule.HoldFor(j.Category)
	if !ok {
		return nil
	}
	if h.IgnoreForce {
		if f, ok := a.control.(forcedJobs); ok && f.IsForced(j.ID) {
			return nil
		}
	}
	return &heldBy{
		Kind: "schedule_rule", RuleID: h.RuleID, RuleName: h.RuleName, Categories: h.Categories,
		Message: "Held by the rule " + h.RuleName + " for " + strings.Join(h.Categories, ", "),
	}
}
