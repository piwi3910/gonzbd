package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzo/internal/job"
)

// Turn a protocol off (GONZBD-308): GET and PUT /api/v1/settings/protocols. A protocol that is off takes
// no new job (the native API refuses it with the reason code protocol_disabled and the param protocol),
// its queued and downloading jobs are paused with the hold protocol_disabled and keep their files, and
// switching it on resumes exactly those jobs. Its sources list as disabled with the same reason code.

func (a *API) protocolRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/protocols", a.getProtocols)
	h("PUT /api/v1/settings/protocols", a.putProtocols)
}

// reasonProtocolDisabled is the code of a refusal, of a source that is disabled by its protocol and of
// a job paused by the switch.
const reasonProtocolDisabled = string(job.ReasonProtocolDisabled)

// auditProtocolEnabled is the audit and activity type of a switch; params: protocol, enabled, jobs (how
// many jobs it paused or resumed).
const auditProtocolEnabled = "protocol.enabled"

type protocolDTO struct {
	Enabled bool `json:"enabled"`
}

type protocolsDTO struct {
	// Protocols has one entry for each of nzb, http, remote, debrid and torrent; all are on by default.
	Protocols map[string]protocolDTO `json:"protocols"`
}

func (a *API) protocolsDoc(ctx context.Context) (protocolsDTO, error) {
	doc := protocolsDTO{Protocols: make(map[string]protocolDTO, len(job.AllKinds))}
	var off map[job.Kind]bool
	if a.settings != nil {
		var err error
		if off, err = a.settings.ProtocolsDisabled(ctx); err != nil {
			return doc, err
		}
	}
	for _, k := range job.AllKinds {
		doc.Protocols[string(k)] = protocolDTO{Enabled: !off[k]}
	}
	return doc, nil
}

func (a *API) getProtocols(w http.ResponseWriter, r *http.Request) {
	doc, err := a.protocolsDoc(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, doc)
}

func (a *API) putProtocols(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		Protocols map[string]struct {
			Enabled *bool `json:"enabled"`
		} `json:"protocols"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if len(body.Protocols) == 0 {
		writeFieldErr(w, "nothing to change", "name a protocol and its enabled value in protocols", "protocols")
		return
	}
	// Everything is checked before anything changes, so a refused call changes nothing.
	type change struct {
		kind job.Kind
		on   bool
	}
	var changes []change
	for _, k := range job.AllKinds {
		p, ok := body.Protocols[string(k)]
		if !ok {
			continue
		}
		if p.Enabled == nil {
			writeFieldErr(w, "enabled is missing", "send enabled as true or false", "protocols."+string(k)+".enabled")
			return
		}
		changes = append(changes, change{k, *p.Enabled})
	}
	if len(changes) != len(body.Protocols) {
		for name := range body.Protocols {
			if _, ok := job.ParseKind(name); !ok {
				writeFieldErr(w, "unknown protocol", "use "+knownProtocols(), "protocols."+name)
				return
			}
		}
	}
	ctx := r.Context()
	off, err := a.settings.ProtocolsDisabled(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	for _, c := range changes {
		if off[c.kind] != c.on { // already as asked: not a change, not audited
			continue
		}
		if err := a.settings.SetProtocolEnabled(ctx, c.kind, c.on); err != nil {
			a.fail(w, err)
			return
		}
		var n int
		var err error
		if c.on {
			n, err = a.jobs.ResumeProtocols(ctx, []job.Kind{c.kind})
		} else {
			n, err = a.jobs.PauseProtocols(ctx, []job.Kind{c.kind})
		}
		a.auditSource(r, auditProtocolEnabled, "protocol", string(c.kind), map[string]any{"protocol": string(c.kind), "enabled": c.on, "jobs": n})
		if err != nil {
			a.fail(w, err)
			return
		}
	}
	a.getProtocols(w, r)
}

// knownProtocols lists the protocol names for an error message.
func knownProtocols() string {
	names := make([]string, len(job.AllKinds))
	for i, k := range job.AllKinds {
		names[i] = string(k)
	}
	return strings.Join(names, ", ")
}

// refuseDisabledProtocol answers a submission that failed because its protocol is off: 422 with the
// reason code and the protocol as param. It reports whether err was that.
func refuseDisabledProtocol(w http.ResponseWriter, err error) bool {
	var pd *job.ProtocolDisabledError
	if !errors.As(err, &pd) {
		return false
	}
	writeJSON(w, http.StatusUnprocessableEntity, errorBody{
		Error: "this protocol is switched off", Detail: "switch " + string(pd.Protocol) + " on in Settings, Protocols, to add jobs of it",
		Reason: reasonProtocolDisabled, Params: map[string]string{"protocol": string(pd.Protocol)},
	})
	return true
}
