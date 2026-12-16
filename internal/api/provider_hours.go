package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// The provider hours of a server (GONZBD-243): when the server is slower or
// fails more, what the tuner does about it, and a way to turn a learned hour
// into a scheduler rule. They are server routes, so they are the admin's like
// the other server routes (GONZBD-ADR-20).
func (a *API) hoursRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/servers/{id}/hours", a.getServerHours)
	h("PUT /api/v1/servers/{id}/hours", a.putServerHours)
	h("POST /api/v1/servers/{id}/hours/undo", a.undoServerHours)
	h("POST /api/v1/servers/{id}/hours/schedule-rule", a.hoursScheduleRule)
}

func (a *API) hoursErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, tuning.ErrUnknownHourServer):
		writeErr(w, http.StatusNotFound, "server not found", "")
	case errors.Is(err, tuning.ErrBadHourMode):
		writeFieldErr(w, "invalid mode", "mode must be off, suggest or apply", "mode")
	case errors.Is(err, tuning.ErrNothingToUndoHours):
		writeErr(w, http.StatusConflict, "nothing to undo", "no priority change or hold of this server is in force")
	default:
		a.fail(w, err)
	}
}

func (a *API) getServerHours(w http.ResponseWriter, r *http.Request) {
	if a.hours == nil {
		writeErr(w, http.StatusNotImplemented, "provider hours are not available", "")
		return
	}
	st, err := a.hours.Status(r.Context(), r.PathValue("id"))
	if err != nil {
		a.hoursErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// hoursBody is the body of PUT /api/v1/servers/{id}/hours.
type hoursBody struct {
	Mode      string `json:"mode"`
	AllowHold bool   `json:"allow_hold"`
}

func (a *API) putServerHours(w http.ResponseWriter, r *http.Request) {
	if a.hours == nil {
		writeErr(w, http.StatusNotImplemented, "provider hours are not available", "")
		return
	}
	var b hoursBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	id := r.PathValue("id")
	st, err := a.hours.Set(r.Context(), id, tuning.HourSetting{Mode: b.Mode, AllowHold: b.AllowHold})
	if err != nil {
		a.hoursErr(w, err)
		return
	}
	hold := "holds not allowed"
	if st.AllowHold {
		hold = "holds allowed"
	}
	a.note(r, "tuning.hours_mode", "server", "info", "Provider hours changed", "server "+id+": "+st.Mode+", "+hold)
	writeJSON(w, http.StatusOK, st)
}

func (a *API) undoServerHours(w http.ResponseWriter, r *http.Request) {
	if a.hours == nil {
		writeErr(w, http.StatusNotImplemented, "provider hours are not available", "")
		return
	}
	st, err := a.hours.Undo(r.Context(), r.PathValue("id"))
	if err != nil {
		a.hoursErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// hoursRuleBody names the learned hour to turn into a rule: the weekday
// (0 Monday .. 6 Sunday), the hour it starts at, and how many hours it lasts.
type hoursRuleBody struct {
	Weekday int `json:"weekday"`
	Hour    int `json:"hour"`
	Hours   int `json:"hours"`
}

var ruleDays = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// hoursScheduleRule adds a disable_server rule for the hour to the schedule, the
// way PUT /api/v1/schedules would: the rule is read in the schedule's zone, which
// is the zone the hours are in.
func (a *API) hoursScheduleRule(w http.ResponseWriter, r *http.Request) {
	if a.hours == nil || a.schedule == nil {
		writeErr(w, http.StatusNotImplemented, "provider hours or schedules are not available", "")
		return
	}
	var b hoursRuleBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if b.Hours == 0 {
		b.Hours = 1
	}
	switch {
	case b.Weekday < 0 || b.Weekday > 6:
		writeFieldErr(w, "invalid weekday", "weekday is 0 (Monday) to 6 (Sunday)", "weekday")
		return
	case b.Hour < 0 || b.Hour > 23:
		writeFieldErr(w, "invalid hour", "hour is 0 to 23", "hour")
		return
	case b.Hours < 1 || b.Hours > 12:
		writeFieldErr(w, "invalid length", "hours is 1 to 12", "hours")
		return
	}
	id := r.PathValue("id")
	st, err := a.hours.Status(r.Context(), id)
	if err != nil {
		a.hoursErr(w, err)
		return
	}
	name := a.hours.ServerName(id)
	cur, err := a.schedule.State(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	rule := schedule.Rule{
		Name: fmt.Sprintf("Hold %s: %ss %02d:00-%02d:00", name, tuning.WeekdayName(b.Weekday), b.Hour, (b.Hour+b.Hours)%24),
		Days: []string{ruleDays[b.Weekday]}, Time: fmt.Sprintf("%02d:00", b.Hour), Until: fmt.Sprintf("%02d:00", (b.Hour+b.Hours)%24),
		Action: schedule.ActionDisableServer, Servers: []string{id},
	}
	cfg := schedule.Config{Timezone: cur.Timezone, Paused: cur.Paused, Rules: append(cur.Rules, rule)}
	next, err := a.schedule.Set(r.Context(), cfg)
	var ve *schedule.ValidationError
	if errors.As(err, &ve) {
		writeFieldErr(w, "invalid schedule", ve.Detail, ve.Field)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	created := next.Rules[len(next.Rules)-1]
	a.note(r, "schedule.changed", "scheduler", "info", "Schedule changed", "rule "+created.Name+" added from the provider hours of "+name+" ("+st.Zone+")")
	writeJSON(w, http.StatusCreated, created)
}
