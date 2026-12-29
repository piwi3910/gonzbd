package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/piwi3910/gonzo/internal/plugins"
)

// pluginInstallRoutes registers the plugin manager's calls (GONZBD-199): install
// from a file, a catalogue or the address of a remote plugin's manifest in two
// steps (stage, then confirm), update, remove, and the keys signatures are checked
// against. They change what code runs on the server, so they need an admin: the
// router refuses every state-changing call to a viewer and to a write-scope token.
//
// The paths avoid /plugins/{id}/... for the install steps and the keys, because a
// plugin may be called "keys" or "install".
func (a *API) pluginInstallRoutes(h func(string, http.HandlerFunc)) {
	h("POST /api/v1/plugin-installs", a.pluginStage)
	h("POST /api/v1/plugin-installs/{token}/confirm", a.pluginConfirm)
	h("DELETE /api/v1/plugin-installs/{token}", a.pluginDiscard)
	h("POST /api/v1/plugin-catalogue", a.pluginCatalogue)
	h("POST /api/v1/plugins/{id}/update", a.pluginUpdate)
	h("DELETE /api/v1/plugins/{id}", a.pluginRemove)
	h("GET /api/v1/plugin-trust-keys", a.pluginKeys)
	h("POST /api/v1/plugin-trust-keys", a.pluginKeyAdd)
	h("DELETE /api/v1/plugin-trust-keys/{id}", a.pluginKeyRemove)
}

// pluginInstallFail maps an installer error to a status. The messages are safe to
// show: they never contain an address or a secret.
func (a *API) pluginInstallFail(w http.ResponseWriter, err error) {
	var pe *plugins.ErrPackage
	switch {
	case errors.As(err, &pe):
		pluginErr(w, http.StatusUnprocessableEntity, pe.Msg, "invalid_package")
	case errors.Is(err, plugins.ErrBadSignature):
		pluginErr(w, http.StatusUnprocessableEntity, err.Error(), "bad_signature")
	case errors.Is(err, plugins.ErrChecksum):
		pluginErr(w, http.StatusUnprocessableEntity, err.Error(), "checksum_mismatch")
	case errors.Is(err, plugins.ErrUnsignedNotAllowed):
		pluginErr(w, http.StatusForbidden, err.Error(), "unsigned_plugins_not_allowed")
	case errors.Is(err, plugins.ErrUnsignedConfirm):
		pluginErr(w, http.StatusConflict, err.Error(), "unsigned_confirm_required")
	case errors.Is(err, plugins.ErrApprovalRequired):
		pluginErr(w, http.StatusConflict, err.Error(), "approval_required")
	case errors.Is(err, plugins.ErrStagedGone):
		pluginErr(w, http.StatusNotFound, err.Error(), "")
	case errors.Is(err, plugins.ErrTooManyStaged):
		pluginErr(w, http.StatusTooManyRequests, err.Error(), "")
	case errors.Is(err, plugins.ErrNotInstalled):
		pluginErr(w, http.StatusUnprocessableEntity, err.Error(), "no_source")
	case errors.Is(err, plugins.ErrUpdateFailed):
		pluginErr(w, http.StatusUnprocessableEntity, err.Error(), "update_failed")
	default:
		a.pluginFail(w, err)
	}
}

type pluginStageRequest struct {
	// Source is "catalogue" or "url"; an upload is multipart and has no body of this shape.
	Source string `json:"source"`
	// URL is the catalogue's or the manifest's address.
	URL string `json:"url"`
	// ID and Version select a plugin of the catalogue; Version "" is the latest.
	ID      string `json:"id"`
	Version string `json:"version"`
}

// maxPluginForm bounds the multipart form of an upload: a package, a signature and slack.
const maxPluginForm = plugins.MaxPackageBytes + 1<<20

func (a *API) pluginStage(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	var st plugins.Staged
	var err error
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt == "multipart/form-data" {
		st, err = a.stageUpload(w, r, m)
	} else {
		var req pluginStageRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
		dec.DisallowUnknownFields()
		if derr := dec.Decode(&req); derr != nil {
			pluginErr(w, http.StatusBadRequest, "send a multipart upload (file, signature) or JSON {source, url, id, version}", "")
			return
		}
		switch req.Source {
		case plugins.SourceCatalogue:
			st, err = m.StageCatalogue(r.Context(), req.URL, req.ID, req.Version)
		case plugins.SourceURL:
			st, err = m.StageURL(r.Context(), req.URL)
		default:
			pluginErr(w, http.StatusBadRequest, `source must be "catalogue" or "url"; upload a package as multipart/form-data`, "")
			return
		}
	}
	if err != nil {
		a.pluginInstallFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.install.stage", st.ID)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, st)
}

func (a *API) stageUpload(w http.ResponseWriter, r *http.Request, m *plugins.Manager) (plugins.Staged, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPluginForm)
	mr, err := r.MultipartReader()
	if err != nil {
		return plugins.Staged{}, &plugins.ErrPackage{Msg: "the upload is not a multipart form"}
	}
	// The parts arrive in the order the client sent them and the signature may follow the
	// file, so the package (capped) is held until both are in.
	var pkg, sig []byte
	for {
		part, perr := mr.NextPart()
		if errors.Is(perr, io.EOF) {
			break
		}
		if perr != nil {
			return plugins.Staged{}, &plugins.ErrPackage{Msg: "the upload is incomplete or too large"}
		}
		switch part.FormName() {
		case "file":
			if pkg, err = io.ReadAll(io.LimitReader(part, plugins.MaxPackageBytes+1)); err != nil {
				return plugins.Staged{}, &plugins.ErrPackage{Msg: "the upload is incomplete or too large"}
			}
		case "signature":
			sig, _ = io.ReadAll(io.LimitReader(part, 8<<10))
		}
	}
	if len(pkg) == 0 {
		return plugins.Staged{}, &plugins.ErrPackage{Msg: `the upload has no "file" part`}
	}
	return m.StageFile(r.Context(), bytes.NewReader(pkg), sig)
}

func (a *API) pluginConfirm(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	var c plugins.Confirmation
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		pluginErr(w, http.StatusBadRequest, "invalid confirmation", "")
		return
	}
	in, err := m.Confirm(r.Context(), r.PathValue("token"), c)
	if err != nil {
		a.pluginInstallFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.install", in.Info.ID)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, in)
}

func (a *API) pluginDiscard(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	m.Discard(r.PathValue("token"))
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) pluginCatalogue(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil || req.URL == "" {
		pluginErr(w, http.StatusBadRequest, "send {url} of the catalogue", "")
		return
	}
	v, err := m.ReadCatalogue(r.Context(), req.URL)
	if err != nil {
		a.pluginInstallFail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

func (a *API) pluginUpdate(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	st, err := m.Update(r.Context(), r.PathValue("id"))
	if err != nil {
		a.pluginInstallFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.update.stage", st.ID)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, st)
}

// pluginRemove deletes a plugin and its data. The caller confirms with ?confirm=true:
// there is no way back.
func (a *API) pluginRemove(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	if r.URL.Query().Get("confirm") != "true" {
		pluginErr(w, http.StatusBadRequest, "removing a plugin deletes its files and its data for good: confirm with ?confirm=true", "confirm_required")
		return
	}
	id := r.PathValue("id")
	if err := m.Remove(r.Context(), id); err != nil {
		a.pluginFail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.remove", id)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) pluginKeys(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	keys, err := m.TrustedKeys(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Keys []plugins.TrustedKey `json:"keys"`
	}{keys})
}

func (a *API) pluginKeyAdd(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	var req struct {
		PublicKey string `json:"public_key"`
		Label     string `json:"label"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		pluginErr(w, http.StatusBadRequest, "send {public_key, label}", "")
		return
	}
	k, err := m.AddTrustedKey(r.Context(), req.PublicKey, req.Label)
	switch {
	case errors.Is(err, plugins.ErrKeyExists):
		pluginErr(w, http.StatusConflict, err.Error(), "")
		return
	case errors.Is(err, plugins.ErrTooManyKeys):
		pluginErr(w, http.StatusUnprocessableEntity, err.Error(), "")
		return
	case err != nil:
		pluginErr(w, http.StatusUnprocessableEntity, err.Error(), "")
		return
	}
	a.auditPlugin(r, "plugin.key.trust", k.ID)
	writeJSON(w, http.StatusCreated, k)
}

func (a *API) pluginKeyRemove(w http.ResponseWriter, r *http.Request) {
	m := a.pluginMgr(w)
	if m == nil {
		return
	}
	err := m.RemoveTrustedKey(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, plugins.ErrKeyNotFound):
		pluginErr(w, http.StatusNotFound, err.Error(), "")
		return
	case errors.Is(err, plugins.ErrBuiltInKey):
		pluginErr(w, http.StatusUnprocessableEntity, err.Error(), "")
		return
	case err != nil:
		a.fail(w, err)
		return
	}
	a.auditPlugin(r, "plugin.key.untrust", r.PathValue("id"))
	w.WriteHeader(http.StatusNoContent)
}

// pluginErr answers with an error and a stable machine code in "reason", which the
// plugin manager screens act on (approval_required, unsigned_confirm_required, ...).
func pluginErr(w http.ResponseWriter, code int, msg, reason string) {
	writeJSON(w, code, errorBody{Error: msg, Reason: reason})
}
