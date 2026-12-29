package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/piwi3910/gonzo/internal/audit"
	"github.com/piwi3910/gonzo/internal/plugins"
)

// pluginRoutes registers the minimal plugin API (GONZBD-197): list, enable and
// disable, the plugin's log and the credentials of a remote plugin. The manager
// screens (GONZBD-199) are built on it. Every call except the reads needs an
// admin: enabling a plugin lets it run code or receive job data.
func (a *API) pluginRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/plugins", a.pluginList)
	h("POST /api/v1/plugins/rescan", a.pluginRescan)
	h("GET /api/v1/plugins/{id}", a.pluginGet)
	h("POST /api/v1/plugins/{id}/enable", a.pluginEnable)
	h("POST /api/v1/plugins/{id}/disable", a.pluginDisable)
	h("PUT /api/v1/plugins/{id}/network", a.pluginNetwork)
	h("GET /api/v1/plugins/{id}/log", a.pluginLog)
	h("POST /api/v1/plugins/{id}/key", a.pluginKeyRotate)
	h("DELETE /api/v1/plugins/{id}/key", a.pluginKeyRevoke)
}

func (a *API) pluginMgr(w http.ResponseWriter) *plugins.Manager {
	if a.plugins == nil {
		writeErr(w, http.StatusNotImplemented, "plugins are not available", "")
	}
	return a.plugins
}

func (a *API) pluginFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, plugins.ErrNotFound):
		writeErr(w, http.StatusNotFound, "no such plugin", "")
	case errors.Is(err, plugins.ErrApprovalRequired):
		pluginErr(w, http.StatusConflict, err.Error(), "approval_required")
	case errors.Is(err, plugins.ErrNoNetwork):
		writeJSON(w, http.StatusConflict, errorBody{Error: "the plugin asks for no network access", Reason: "plugin_no_network"})
	case errors.Is(err, plugins.ErrUnusable):
		writeErr(w, http.StatusUnprocessableEntity, "the plugin cannot be used", err.Error())
	default:
		a.fail(w, err)
	}
}

func (a *API) auditPlugin(r *http.Request, action, id string) {
	if a.audit == nil {
		return
	}
	who, detail := actor(r)
	if err := a.audit.Append(r.Context(), audit.Entry{Actor: who, Action: action, TargetType: "plugin", TargetID: id, Detail: detail}); err != nil {
		a.log.Warn("api: audit entry not written", "action", action, "err", err)
	}
}

func (a *API) pluginList(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, struct {
		Plugins []plugins.Info `json:"plugins"`
	}{m.List(r.Context())})
}

func (a *API) pluginRescan(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	if err := m.Scan(r.Context()); err != nil {
		a.fail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.rescan", "")
	writeJSON(w, http.StatusOK, struct {
		Plugins []plugins.Info `json:"plugins"`
	}{m.List(r.Context())})
}

func (a *API) pluginGet(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	i, err := m.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, i)
}

// pluginEnableReply is the answer to enabling a plugin. Credentials are set
// only when the call made a remote plugin's credentials, and are shown once.
type pluginEnableReply struct {
	plugins.Info
	Credentials *plugins.Credentials `json:"credentials,omitempty"`
}

func (a *API) pluginEnable(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	// The body is optional: {"approve": {capabilities, hosts, hooks, ui}} approves what the plugin
	// asks for. A plugin installed through the manager that asks for more than was approved is
	// refused (409) until it is.
	var body struct {
		Approve plugins.Requested `json:"approve"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			writeErr(w, http.StatusBadRequest, "invalid body", "")
			return
		}
	}
	i, creds, err := m.EnableApproved(r.Context(), r.PathValue("id"), body.Approve)
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.enable", i.ID)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, pluginEnableReply{i, creds})
}

func (a *API) pluginDisable(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	i, err := m.Disable(r.Context(), r.PathValue("id"))
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.disable", i.ID)
	writeJSON(w, http.StatusOK, i)
}

// pluginNetwork grants or revokes a plugin's http capability (GONZBD-342). A call that changes nothing
// is answered with the plugin and writes no audit entry.
func (a *API) pluginNetwork(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	var body struct {
		Granted *bool `json:"granted"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Granted == nil {
		writeFieldErr(w, "granted is required", "send {\"granted\": true} or {\"granted\": false}", "granted")
		return
	}
	i, changed, err := m.SetNetwork(r.Context(), r.PathValue("id"), *body.Granted)
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	if changed {
		a.auditParams(r, "plugin.network", "plugin", i.ID, map[string]any{"granted": *body.Granted, "plugin": i.ID, "name": i.Name})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, i)
}

// auditParams writes an audit entry whose change is also kept as params in the Activity entry.
func (a *API) auditParams(r *http.Request, action, targetType, id string, params map[string]any) {
	if a.audit == nil {
		return
	}
	who, _ := actor(r)
	detail, _ := json.Marshal(params)
	if err := a.audit.Append(r.Context(), audit.Entry{
		Actor: who, Action: action, TargetType: targetType, TargetID: id, Detail: string(detail), Params: params,
	}); err != nil {
		a.log.Warn("api: audit entry not written", "action", action, "err", err)
	}
}

func (a *API) pluginLog(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	entries, err := m.Logs(r.PathValue("id"))
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, struct {
		Entries []plugins.LogEntry `json:"entries"`
	}{entries})
}

func (a *API) pluginKeyRotate(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	c, err := m.RotateKey(r.Context(), r.PathValue("id"))
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.key.rotate", r.PathValue("id"))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) pluginKeyRevoke(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	if err := m.RevokeKey(r.Context(), r.PathValue("id")); err != nil {
		a.pluginFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.key.revoke", r.PathValue("id"))
	w.WriteHeader(http.StatusNoContent)
}
