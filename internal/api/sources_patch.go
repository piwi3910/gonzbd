package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzo/internal/audit"
	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/servers"
)

// Changing a source (GONZBD-305): PATCH /api/v1/sources/{id} switches a source on or off and renames it
// with one call, whatever its kind. The id is the one GET /api/v1/sources lists. A field the kind has no
// such thing for (the torrent network has no name, a debrid account no switch) is refused with 400 and a
// reason code, never ignored, so a client knows the change did not happen.

// Reason codes of a refused change; the params name the field and the kind.
const (
	reasonFieldUnsupported = "source_field_unsupported"
	reasonNoChange         = "source_no_change"
	reasonNameInvalid      = "source_name_invalid"
)

// Activity and audit types of a change, with the parameters each carries.
const (
	auditSourceEnabled = "source.enabled" // params: enabled
	auditSourceRenamed = "source.renamed" // params: from, to
)

// sourceServerEditor is what changes a Usenet server's switch and name: the servers manager.
type sourceServerEditor interface {
	Patch(ctx context.Context, id string, enabled *bool, name *string) (servers.Server, error)
}

type sourcePatchBody struct {
	Enabled *bool   `json:"enabled"`
	Name    *string `json:"name"`
}

// sourceTarget is one source as the patch sees it: what it is now and what can change. A nil setter means
// the kind does not have that field.
type sourceTarget struct {
	kind       string
	name       string
	enabled    bool
	setEnabled func(bool) error
	setName    func(string) error
}

func sourceRefused(w http.ResponseWriter, msg, reason, field string, params map[string]string) {
	writeJSON(w, http.StatusBadRequest, errorBody{Error: msg, Field: field, Reason: reason, Params: params})
}

func (a *API) patchSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	typ, key, ok := SplitSourceID(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "source not found", "")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", "the body is a JSON object with enabled and/or name")
		return
	}
	var body sourcePatchBody
	dec := json.NewDecoder(bytes.NewReader(raw))
	for f := range fields {
		if f != "enabled" && f != "name" {
			sourceRefused(w, "this field is not one a source has", reasonFieldUnsupported, f, map[string]string{"field": f, "kind": typ})
			return
		}
	}
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	t, err := a.sourceTarget(r.Context(), typ, key)
	if err != nil {
		a.sourcePatchFail(w, err)
		return
	}
	if body.Enabled == nil && body.Name == nil {
		sourceRefused(w, "nothing to change", reasonNoChange, "", nil)
		return
	}
	if body.Enabled != nil && t.setEnabled == nil {
		sourceRefused(w, "this source has no switch", reasonFieldUnsupported, "enabled", map[string]string{"field": "enabled", "kind": t.kind})
		return
	}
	if body.Name != nil {
		if t.setName == nil {
			sourceRefused(w, "this source has no name of its own", reasonFieldUnsupported, "name", map[string]string{"field": "name", "kind": t.kind})
			return
		}
		n := strings.TrimSpace(*body.Name)
		if n == "" || len(n) > 100 || strings.ContainsAny(n, "\x00\r\n") {
			sourceRefused(w, "the name is empty or too long", reasonNameInvalid, "name", map[string]string{"field": "name", "kind": t.kind})
			return
		}
		body.Name = &n
	}
	// Both fields are checked before either is applied, so a refused call changes nothing.
	if body.Enabled != nil && *body.Enabled != t.enabled {
		if err := t.setEnabled(*body.Enabled); err != nil {
			a.sourcePatchFail(w, err)
			return
		}
		a.auditSource(r, auditSourceEnabled, t.kind, id, map[string]any{"enabled": *body.Enabled})
	}
	if body.Name != nil && *body.Name != t.name {
		if err := t.setName(*body.Name); err != nil {
			a.sourcePatchFail(w, err)
			return
		}
		a.auditSource(r, auditSourceRenamed, t.kind, id, map[string]any{"from": t.name, "to": *body.Name})
	}
	for _, d := range a.sourceList(r.Context()) {
		if d.ID == id {
			w.Header().Set("Cache-Control", "no-store")
			writeJSON(w, http.StatusOK, d)
			return
		}
	}
	writeErr(w, http.StatusNotFound, "source not found", "")
}

var errSourceNotFound = errors.New("api: source not found")
var errSourceUnavailable = errors.New("api: source kind not available")

func (a *API) sourcePatchFail(w http.ResponseWriter, err error) {
	var ve *servers.ValidationError
	var fe *remote.FieldError
	switch {
	case errors.Is(err, errSourceNotFound), errors.Is(err, servers.ErrNotFound), errors.Is(err, debrid.ErrAccountNotFound), errors.Is(err, remotedl.ErrNoSource):
		writeErr(w, http.StatusNotFound, "source not found", "")
	case errors.Is(err, errSourceUnavailable):
		writeErr(w, http.StatusNotImplemented, "this kind of source is not available", "")
	case errors.As(err, &ve):
		sourceRefused(w, ve.Msg, reasonNameInvalid, "name", map[string]string{"field": ve.Field})
	case errors.Is(err, debrid.ErrInvalid), errors.As(err, &fe):
		sourceRefused(w, "the name cannot be used", reasonNameInvalid, "name", map[string]string{"field": "name"})
	case errors.Is(err, debrid.ErrExists):
		sourceRefused(w, "an account of that name exists", reasonNameInvalid, "name", map[string]string{"field": "name"})
	default:
		a.fail(w, err)
	}
}

// sourceTarget looks the source up and says what can change on it.
func (a *API) sourceTarget(ctx context.Context, typ, key string) (*sourceTarget, error) {
	switch typ {
	case sourceServer:
		ed, ok := a.srvSource.(sourceServerEditor)
		if a.srvSource == nil || !ok {
			return nil, errSourceUnavailable
		}
		for _, s := range a.srvSource.Snapshots() {
			if s.ID != key {
				continue
			}
			return &sourceTarget{kind: "nzb", name: s.Name, enabled: s.Enabled,
				setEnabled: func(on bool) error { _, err := ed.Patch(ctx, key, &on, nil); return err },
				setName:    func(n string) error { _, err := ed.Patch(ctx, key, nil, &n); return err },
			}, nil
		}
	case sourceDebrid:
		if a.debrid == nil {
			return nil, errSourceUnavailable
		}
		store := a.debrid.Accounts()
		acc, err := store.Get(ctx, key)
		if err != nil {
			return nil, err
		}
		return &sourceTarget{kind: "debrid", name: acc.Name, setName: func(n string) error {
			acc.Name = n // the token stays: Update keeps the stored one when it is empty
			acc.Token = ""
			_, err := store.Update(ctx, key, acc)
			a.probes.forget("debrid:" + key)
			return err
		}}, nil
	case sourceRemote:
		if a.remoteSources == nil {
			return nil, errSourceUnavailable
		}
		src, err := a.remoteSources.Get(ctx, key)
		if err != nil {
			return nil, err
		}
		return &sourceTarget{kind: "remote", name: src.Name, setName: func(n string) error {
			src.Name = n
			err := a.remoteSources.Save(ctx, &src)
			a.probes.forget("remote:" + key)
			return err
		}}, nil
	case sourceSite:
		if a.httpSites == nil {
			return nil, errSourceUnavailable
		}
		if _, found, err := a.httpSites.Get(ctx, key); err != nil || !found {
			if err == nil {
				err = errSourceNotFound
			}
			return nil, err
		}
		return &sourceTarget{kind: "http", name: key}, nil
	case sourceTorrent:
		if key == "network" {
			return &sourceTarget{kind: "torrent"}, nil
		}
	}
	return nil, errSourceNotFound
}

// auditSource records a change once: in the audit log, which the activity log mirrors with the same
// type, target and parameters.
func (a *API) auditSource(r *http.Request, action, kind, id string, params map[string]any) {
	if a.audit == nil {
		return
	}
	who, _ := actor(r)
	detail, _ := json.Marshal(params)
	if err := a.audit.Append(r.Context(), audit.Entry{
		Actor: who, Action: action, TargetType: kind, TargetID: id, Detail: string(detail), Params: params,
	}); err != nil {
		a.log.Error("api: audit entry failed", "err", err)
	}
}
