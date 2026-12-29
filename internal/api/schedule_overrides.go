package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/quota"
	"github.com/piwi3910/gonzo/internal/schedule"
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
	// Kind is "schedule_rule", "low_disk", "propagation", "protocol_disabled" (the job's protocol is
	// switched off, GONZBD-308), "protocol_paused" (the job's protocol is paused, GONZBD-311),
	// "protocol_full" (the job's protocol has its cap of jobs downloading, GONZBD-307), "quota" (the user's download
	// allowance is used up or would be exceeded, GONZBD-242) or "user_limit" (the user already
	// has its limit of jobs downloading).
	Kind string `json:"kind"`
	// Code and Params say the hold as a code and its facts for the interface to word in the reader's
	// language, for the kinds "protocol_disabled" (GONZBD-308) and "protocol_paused" (GONZBD-311): param
	// protocol, and "protocol_full" (GONZBD-307): params protocol and limit. Absent for the other kinds.
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
	// Until is when a propagation hold ends (GONZBD-178) or the download allowance renews
	// (GONZBD-242); null otherwise.
	Until      *time.Time `json:"until,omitempty"`
	RuleID     string     `json:"rule_id,omitempty"`
	RuleName   string     `json:"rule_name,omitempty"`
	Categories []string   `json:"categories,omitempty"`
	Message    string     `json:"message"`
	// Quota says what the allowance is and how much is used, for the kinds "quota" and
	// "user_limit".
	Quota *quotaHold `json:"quota,omitempty"`
}

// quotaHold is the allowance behind a hold, so the interface can say it in the reader's language.
type quotaHold struct {
	Period  string `json:"period"`
	Bytes   int64  `json:"bytes"`
	Used    int64  `json:"used"`
	MaxJobs int    `json:"max_jobs"`
}

// heldByFor returns what holds j back, nil when nothing does.
func (a *API) heldByFor(j job.Job) *heldBy {
	if j.State != job.Queued && j.State != job.Downloading {
		return nil
	}
	// A torrent job whose VPN or proxy is down waits, queued or running (GONZBD-230).
	if j.Kind == job.KindTorrent {
		if tn := a.torrentNet(); tn != nil {
			if why, down := tn.PathDown(); down {
				return &heldBy{Kind: "network", Message: why}
			}
		}
	}
	if j.State == job.Queued {
		if ah, ok := a.control.(admissionHolder); ok {
			if h, held := ah.HeldBy(j); held {
				hb := &heldBy{Kind: h.Kind, Message: h.Reason}
				if h.Kind == job.HoldProtocolDisabled || h.Kind == job.HoldProtocolPaused {
					hb.Code, hb.Params = h.Kind, map[string]any{"protocol": string(j.Kind.OrNZB())}
					return hb
				}
				if h.Kind == "protocol_full" {
					hb.Code, hb.Params = h.Kind, h.Params
				}
				if a.quota != nil && h.Kind != "protocol_full" {
					s := a.quota.Status(j.OwnerID)
					hb.Quota = &quotaHold{Period: string(s.Period), Bytes: s.Bytes, Used: s.Used, MaxJobs: s.MaxJobs}
					if h.Kind == quota.KindQuota {
						until := s.ResetsAt
						hb.Until = &until
					}
				}
				return hb
			}
		}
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
