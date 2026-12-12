package api

import (
	"net/http"
	"time"

	"github.com/piwi3910/gonzbd/internal/schedule"
)

// getEffectiveSchedule serves GET /api/v1/schedules/effective: the rules
// resolved into a 7 x 24 week grid, the rule in force now and the next
// change. week is any date (YYYY-MM-DD) in the week wanted, read in the
// schedule's time zone; it defaults to the current week.
func (a *API) getEffectiveSchedule(w http.ResponseWriter, r *http.Request) {
	if a.schedule == nil {
		writeErr(w, http.StatusNotImplemented, "schedules are not available", "")
		return
	}
	ctx := r.Context()
	anchor := time.Now()
	if v := r.URL.Query().Get("week"); v != "" && v != "current" {
		st, err := a.schedule.State(ctx)
		if err != nil {
			a.fail(w, err)
			return
		}
		loc, err := schedule.LoadLocation(st.Timezone)
		if err != nil {
			loc = time.UTC
		}
		d, err := time.ParseInLocation("2006-01-02", v, loc)
		if err != nil {
			writeFieldErr(w, "invalid week", "use a date such as 2026-12-07, or current", "week")
			return
		}
		anchor = d
	}
	eff, err := a.schedule.Effective(ctx, anchor)
	if err != nil {
		a.fail(w, err)
		return
	}
	if a.settings != nil {
		if paused, err := a.settings.DownloadsPaused(ctx); err == nil && paused {
			if t, ok, err := a.settings.PausedUntil(ctx); err == nil && ok {
				eff.Timed.PauseUntil = &t
			}
		}
		if t, ok, err := a.settings.LimitUntil(ctx); err == nil && ok {
			eff.Timed.LimitUntil = &t
		}
	}
	writeJSON(w, http.StatusOK, eff)
}
