package api

import (
	"net/http"

	"github.com/piwi3910/gonzbd/internal/audit"
)

// revealPasswordList serves GET /api/v1/settings/postprocess/passwords: the
// password list, in order. Everywhere else only the count is shown. Like the
// reveal of a job's password it is written to the audit log first (the record
// holds the client address, never a password) and refused when that fails.
func (a *API) revealPasswordList(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	list, err := a.settings.Passwords(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	who, detail := actor(r)
	if a.audit != nil {
		if err := a.audit.Append(r.Context(), audit.Entry{
			Actor: who, Action: "settings.passwords.reveal", TargetType: "settings", TargetID: "postprocess", Detail: detail,
		}); err != nil {
			a.fail(w, err)
			return
		}
	}
	a.log.Info("password list revealed", "actor", who, "detail", detail, "passwords", len(list))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, struct {
		Passwords []string `json:"passwords"`
	}{list})
}
