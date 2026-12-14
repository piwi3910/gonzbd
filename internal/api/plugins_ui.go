package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/plugins"
)

// pluginUIRoutes registers the calls the interface makes for plugins (GONZBD-198): the settings
// form of a plugin and the bridge that a plugin's sandboxed page or panel reaches gonzbd
// through. Both are for the signed-in interface; a plugin's own key never reaches them.
func (a *API) pluginUIRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/plugins/{id}/settings", a.pluginSettingsGet)
	h("PUT /api/v1/plugins/{id}/settings", a.pluginSettingsPut)
	h("POST /api/v1/plugins/{id}/bridge", a.pluginBridge)
}

func (a *API) pluginSettingsGet(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	v, err := m.Settings(r.Context(), r.PathValue("id"))
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// pluginSettingsBody is the update of a settings form.
type pluginSettingsBody struct {
	Values plugins.SettingsUpdate `json:"values"`
}

func (a *API) pluginSettingsPut(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	var body pluginSettingsBody
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil || body.Values == nil {
		writeErr(w, http.StatusBadRequest, "invalid request body", `expected {"values": {...}}`)
		return
	}
	id := r.PathValue("id")
	v, err := m.SaveSettings(r.Context(), id, body.Values)
	var se *plugins.SettingsError
	if errors.As(err, &se) {
		writeFieldErr(w, "invalid setting", se.Msg, se.Field)
		return
	}
	if err != nil {
		a.pluginFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.settings", id)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// pluginBridgeBody is a call of a plugin page: a host operation and its arguments.
type pluginBridgeBody struct {
	Op   string          `json:"op"`
	Args json.RawMessage `json:"args"`
}

// pluginBridge runs a host operation for a plugin's page or panel. The interface sends it for
// the iframe after it checked the message; the capability of the plugin is checked here again,
// so a page that was changed in the browser still cannot do more than its manifest allows.
func (a *API) pluginBridge(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	var body pluginBridgeBody
	if err := json.NewDecoder(io.LimitReader(r.Body, plugins.MaxArgBytes+4096)).Decode(&body); err != nil || body.Op == "" {
		writeErr(w, http.StatusBadRequest, "invalid request body", `expected {"op": "...", "args": {...}}`)
		return
	}
	// Roles: a page runs as the signed-in account. Reading (a job, the plugin's storage, a log
	// line) is for any account that reads; changing something needs write. A caller whose level
	// is not known (the request did not pass the middleware) gets the reads only.
	if lvl, _ := auth.LevelFromContext(r.Context()); plugins.UIOpWrites(body.Op) && lvl < auth.LevelWrite {
		writeJSON(w, http.StatusForbidden, errorBody{Error: body.Op + " changes something, and this account may only read", Reason: "read_only"})
		return
	}
	out, err := m.UICall(r.Context(), r.PathValue("id"), body.Op, body.Args)
	var he *plugins.HostError
	switch {
	case errors.Is(err, plugins.ErrNoUI):
		writeErr(w, http.StatusNotFound, "the plugin has no interface", "it is switched off, or does not declare the ui capability")
	case errors.As(err, &he):
		status := http.StatusBadGateway
		switch he.Code {
		case plugins.CodeDenied, plugins.CodeHost:
			status = http.StatusForbidden
		case plugins.CodeBadRequest:
			status = http.StatusBadRequest
		case plugins.CodeNotFound:
			status = http.StatusNotFound
		case plugins.CodeLimit:
			status = http.StatusRequestEntityTooLarge
		}
		writeJSON(w, status, errorBody{Error: he.Message, Reason: he.Code})
	case err != nil:
		a.fail(w, err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, struct {
			Result json.RawMessage `json:"result"`
		}{out})
	}
}
