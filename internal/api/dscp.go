package api

// Traffic marking (DSCP) per traffic class, Settings -> Network (GONZBD-258).

import (
	"context"
	"fmt"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/dscp"
	"github.com/piwi3910/gonzbd/internal/settings"
)

func (a *API) dscpRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/network/dscp", a.getDSCP)
	h("PUT /api/v1/settings/network/dscp", a.putDSCP)
}

// dscpClassDTO is one traffic class: its setting and whether marking took effect.
type dscpClassDTO struct {
	// Class is usenet, download, api or web.
	Class string `json:"class"`
	// DSCP is the class name (CS1, AF21, EF, LE) or the number as text; empty
	// leaves the class unmarked.
	DSCP string `json:"dscp"`
	// Value is the number 0 to 63, or -1 when the class is not marked.
	Value int `json:"value"`
	// On says marking is switched on and the class has a value.
	On bool `json:"on"`
	// Effect is off, pending (no connection made yet), ok (the value was set
	// and read back) or refused (the system refused the socket option).
	Effect string `json:"effect"`
	// Error says why the system refused; empty otherwise.
	Error string `json:"error,omitempty"`
	// Marked and Refused count the sockets since the setting last changed.
	Marked  int64 `json:"marked"`
	Refused int64 `json:"refused"`
}

type dscpDTO struct {
	// Enabled is the master switch; it is off by default.
	Enabled bool           `json:"enabled"`
	Classes []dscpClassDTO `json:"classes"`
}

func (a *API) dscpConfig(ctx context.Context) (dscp.Config, error) {
	if a.settings == nil {
		return dscp.Default(), nil
	}
	raw, err := a.settings.String(ctx, settings.KeyDSCP, "")
	if err != nil {
		return dscp.Default(), err
	}
	c, err := dscp.Unmarshal(raw)
	if err != nil {
		return dscp.Default(), nil // an unreadable value is treated as never saved
	}
	return c, nil
}

func (a *API) dscpView(cfg dscp.Config) dscpDTO {
	d := dscpDTO{Enabled: cfg.Enabled, Classes: []dscpClassDTO{}}
	status := map[dscp.Class]dscp.Status{}
	if a.dscp != nil {
		for _, s := range a.dscp.Statuses() {
			status[s.Class] = s
		}
	}
	for _, k := range dscp.Classes {
		v, ok := cfg.Value[k]
		if !ok {
			v = dscp.Unset
		}
		c := dscpClassDTO{Class: string(k), DSCP: dscp.Name(v), Value: v, Effect: string(dscp.EffectOff)}
		c.On = cfg.Enabled && v != dscp.Unset
		if s, ok := status[k]; ok && c.On {
			c.Effect, c.Error, c.Marked, c.Refused = string(s.Effect), s.Error, s.Marked, s.Refused
		}
		d.Classes = append(d.Classes, c)
	}
	return d
}

func (a *API) getDSCP(w http.ResponseWriter, r *http.Request) {
	cfg, err := a.dscpConfig(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.dscpView(cfg))
}

func (a *API) putDSCP(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		Enabled *bool `json:"enabled"`
		// Classes maps a class to its value: a name, a number or the empty
		// string for "not marked".
		Classes map[string]any `json:"classes"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	ctx := r.Context()
	cfg, err := a.dscpConfig(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	if body.Enabled != nil {
		cfg.Enabled = *body.Enabled
	}
	for name, raw := range body.Classes {
		k := dscp.Class(name)
		if !k.Valid() {
			writeFieldErr(w, "unknown traffic class", "the classes are usenet, download, api and web", "classes."+name)
			return
		}
		var text string
		switch t := raw.(type) {
		case string:
			text = t
		case float64:
			text = fmt.Sprint(t)
		case nil:
		default:
			writeFieldErr(w, "invalid value", "use a class name such as CS1 or a number from 0 to 63", "classes."+name)
			return
		}
		v, err := dscp.Parse(text)
		if err != nil {
			writeFieldErr(w, "invalid value", err.Error(), "classes."+name)
			return
		}
		cfg.Value[k] = v
	}
	if err := a.settings.Set(ctx, settings.KeyDSCP, dscp.Marshal(cfg)); err != nil {
		a.fail(w, err)
		return
	}
	a.dscp.Set(cfg) // new connections use it at once; a nil marker ignores it
	a.note(r, "settings.network.dscp", activity.SourceSettings, activity.LevelInfo, "Traffic marking changed", "")
	writeJSON(w, http.StatusOK, a.dscpView(cfg))
}
