package api

import (
	"net/http"

	"github.com/piwi3910/gonzbd/internal/activity"
)

// quotaAlertRoutes registers the quota alert thresholds (GONZBD-184).
func (a *API) quotaAlertRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/notifications/quota-alerts", a.getQuotaAlerts)
	h("PUT /api/v1/notifications/quota-alerts", a.putQuotaAlerts)
}

func (a *API) getQuotaAlerts(w http.ResponseWriter, r *http.Request) {
	if a.quotaAlerts == nil {
		writeErr(w, http.StatusNotImplemented, "quota alerts are not available", "")
		return
	}
	writeJSON(w, http.StatusOK, a.quotaAlerts.Settings(r.Context()))
}

func (a *API) putQuotaAlerts(w http.ResponseWriter, r *http.Request) {
	if a.quotaAlerts == nil {
		writeErr(w, http.StatusNotImplemented, "quota alerts are not available", "")
		return
	}
	var in activity.QuotaAlertSettings
	if !decodeBody(w, r, &in) {
		return
	}
	out, err := a.quotaAlerts.SetSettings(r.Context(), in)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid quota alerts", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
