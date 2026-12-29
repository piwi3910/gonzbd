package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/settings"
)

// The speed limits (GONZBD-251): the global limit, the limit of each protocol group and of the
// BitTorrent upload, each with an alternative value, and the switch of the alternative speeds.
// GET and PUT /api/v1/settings/speed-limits carry all of them; GET /api/v1/status carries the same
// document as "speed", for the header menu.

func (a *API) speedLimitRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/speed-limits", a.getSpeedLimits)
	h("PUT /api/v1/settings/speed-limits", a.putSpeedLimits)
}

// speedValuesDTO is one limit per target in bytes per second, 0 for none.
type speedValuesDTO struct {
	Global    int64 `json:"global"`
	Usenet    int64 `json:"usenet"`
	Direct    int64 `json:"direct"`
	HTTP      int64 `json:"http"`
	Remote    int64 `json:"remote"`
	Debrid    int64 `json:"debrid"`
	Torrent   int64 `json:"torrent"`
	TorrentUp int64 `json:"torrent_up"`
}

func toSpeedValues(l settings.SpeedLimits) speedValuesDTO {
	return speedValuesDTO{Global: l.Global, Usenet: l.Usenet, Direct: l.Direct, HTTP: l.HTTP, Remote: l.Remote, Debrid: l.Debrid, Torrent: l.Torrent, TorrentUp: l.TorrentUp}
}

// speedSourcesDTO says where the limit in force of each target comes from: "manual", "rule", "alt"
// (the alternative value) or "none".
type speedSourcesDTO struct {
	Global    string `json:"global"`
	Usenet    string `json:"usenet"`
	Direct    string `json:"direct"`
	HTTP      string `json:"http"`
	Remote    string `json:"remote"`
	Debrid    string `json:"debrid"`
	Torrent   string `json:"torrent"`
	TorrentUp string `json:"torrent_up"`
}

func toSpeedSources(m map[string]string) speedSourcesDTO {
	return speedSourcesDTO{Global: m[settings.TargetGlobal], Usenet: m[settings.TargetUsenet], Direct: m[settings.TargetDirect],
		HTTP: m[settings.TargetHTTP], Remote: m[settings.TargetRemote], Debrid: m[settings.TargetDebrid],
		Torrent: m[settings.TargetTorrent], TorrentUp: m[settings.TargetTorrentUp]}
}

// speedDTO is the speed limits as the API reports them.
type speedDTO struct {
	// Limits are the normal limits as stored. A protocol limit above the global one, or none while the
	// global one is set, is brought down to it when it applies (see Effective).
	Limits speedValuesDTO `json:"limits"`
	// Alt are the alternative limits; 0 is none, and the normal limit stays while they are on.
	Alt speedValuesDTO `json:"alt"`
	// AltActive says the alternative speeds are on, by hand or by a schedule rule.
	AltActive bool `json:"alt_active"`
	// Effective is what applies now: the alternative values while they are on, and no protocol
	// limit above the global limit. The upload is not capped by the global limit.
	Effective speedValuesDTO `json:"effective"`
	// EffectiveSource says where each effective limit comes from. A limit brought down to the one
	// over it names the source of that one.
	EffectiveSource speedSourcesDTO `json:"effective_source"`
}

func toSpeedDTO(s settings.SpeedState) speedDTO {
	return speedDTO{Limits: toSpeedValues(s.Limits), Alt: toSpeedValues(s.Alt), AltActive: s.AltActive, Effective: toSpeedValues(s.Effective()),
		EffectiveSource: toSpeedSources(s.EffectiveSources())}
}

func (a *API) getSpeedLimits(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeJSON(w, http.StatusOK, speedDTO{})
		return
	}
	s, err := a.settings.SpeedState(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSpeedDTO(s))
}

// speedBody is the limits a PUT names; the others keep their stored value.
type speedBody struct {
	Global    *int64 `json:"global"`
	Usenet    *int64 `json:"usenet"`
	Direct    *int64 `json:"direct"`
	HTTP      *int64 `json:"http"`
	Remote    *int64 `json:"remote"`
	Debrid    *int64 `json:"debrid"`
	Torrent   *int64 `json:"torrent"`
	TorrentUp *int64 `json:"torrent_up"`
}

func (b speedBody) each(f func(target string, n int64)) {
	for _, e := range []struct {
		t string
		n *int64
	}{{settings.TargetGlobal, b.Global}, {settings.TargetUsenet, b.Usenet}, {settings.TargetDirect, b.Direct},
		{settings.TargetHTTP, b.HTTP}, {settings.TargetRemote, b.Remote}, {settings.TargetDebrid, b.Debrid},
		{settings.TargetTorrent, b.Torrent}, {settings.TargetTorrentUp, b.TorrentUp}} {
		if e.n != nil {
			f(e.t, *e.n)
		}
	}
}

// limitRefresher is what a controller offers to have the engine read the stored limits again.
type limitRefresher interface{ RefreshLimits() }

// dimMarker is what a controller offers to tell the schedule that a switch was changed by hand.
type dimMarker interface{ ManualDim(dim string) }

func (a *API) putSpeedLimits(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Limits    *speedBody `json:"limits"`
		Alt       *speedBody `json:"alt"`
		AltActive *bool      `json:"alt_active"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.Limits == nil && body.Alt == nil && body.AltActive == nil {
		writeFieldErr(w, "nothing to change", "send limits, alt or alt_active", "limits")
		return
	}
	bad := false
	check := func(group string) func(string, int64) {
		return func(target string, n int64) {
			if n < 0 && !bad {
				bad = true
				writeFieldErr(w, "invalid bandwidth limit", "must be 0 (none) or more bytes per second", group+"."+target)
			}
		}
	}
	if body.Limits != nil {
		body.Limits.each(check("limits"))
	}
	if body.Alt != nil {
		body.Alt.each(check("alt"))
	}
	if bad {
		return
	}
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	ctx := r.Context()
	mark, _ := a.control.(dimMarker)
	var failed error
	detail := ""
	add := func(s string) {
		if detail != "" {
			detail += "; "
		}
		detail += s
	}
	if body.Limits != nil {
		body.Limits.each(func(target string, n int64) {
			if failed != nil {
				return
			}
			if failed = a.settings.SetTargetLimit(ctx, target, n); failed != nil {
				return
			}
			if mark != nil {
				if target == settings.TargetGlobal {
					mark.ManualDim(schedule.DimBandwidth)
				} else {
					mark.ManualDim(schedule.DimProtocolLimit(target))
				}
			}
			add("Speed limit " + target + ": " + activity.FormatBytes(n) + "/s")
		})
	}
	if body.Alt != nil {
		body.Alt.each(func(target string, n int64) {
			if failed != nil {
				return
			}
			if failed = a.settings.SetAltLimit(ctx, target, n); failed != nil {
				return
			}
			add("Alternative speed limit " + target + ": " + strconv.FormatInt(n, 10) + " bytes/s")
		})
	}
	if failed == nil && body.AltActive != nil {
		if failed = a.settings.SetAltSpeed(ctx, *body.AltActive); failed == nil {
			if mark != nil {
				mark.ManualDim(schedule.DimAltSpeed)
			}
			add("Alternative speeds: " + map[bool]string{true: "on", false: "off"}[*body.AltActive])
		}
	}
	if failed != nil {
		a.fail(w, failed)
		return
	}
	if rf, ok := a.control.(limitRefresher); ok {
		rf.RefreshLimits()
	} else if a.control != nil {
		n, _ := a.settings.BandwidthLimit(ctx)
		a.control.SetBandwidthLimit(n)
	}
	if a.timer != nil && body.Limits != nil && body.Limits.Global != nil {
		a.timer.Reschedule()
	}
	a.note(r, "settings.speed", activity.SourceSettings, activity.LevelInfo, "Speed limits changed", detail)
	s, err := a.settings.SpeedState(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	if st, err := a.readStatus(ctx); err == nil {
		a.qs.Invalidate()
		if a.bus != nil {
			a.bus.Publish("status", "global", st)
		}
	}
	writeJSON(w, http.StatusOK, toSpeedDTO(s))
}
