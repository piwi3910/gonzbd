package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/syshealth"
)

// healthRefreshTotal bounds POST /health/refresh: the write probes and the
// clock comparison must be done by then.
const healthRefreshTotal = 30 * time.Second

func (a *API) healthRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/health", a.getHealth)
	h("POST /api/v1/health/refresh", a.refreshHealth)
	h("GET /api/v1/speedtests", a.getSpeedTests)
	h("POST /api/v1/speedtests", a.startSpeedTest)
	h("DELETE /api/v1/speedtests/current", a.cancelSpeedTest)
	h("PUT /api/v1/speedtests/settings", a.putSpeedTestSettings)
}

// getHealth serves GET /api/v1/health: the findings of the system checks.
// The write probe and the clock comparison are kept for a few minutes; the
// rest is read from the live settings on every call.
func (a *API) getHealth(w http.ResponseWriter, r *http.Request) {
	if a.health == nil {
		writeErr(w, http.StatusNotImplemented, "health checks are not available", "")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, a.health.Report(r.Context()))
}

// refreshHealth serves POST /api/v1/health/refresh: it runs the write probe
// and the clock comparison again and answers with the new report.
func (a *API) refreshHealth(w http.ResponseWriter, r *http.Request) {
	if a.health == nil {
		writeErr(w, http.StatusNotImplemented, "health checks are not available", "")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), healthRefreshTotal)
	defer cancel()
	a.health.Refresh(ctx)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, a.health.Report(r.Context()))
}

type speedTestSettings struct {
	// NetworkURL is the file the network test downloads; "" turns that test off.
	NetworkURL string `json:"network_url"`
	// DefaultNetworkURL is the address used until one is saved.
	DefaultNetworkURL string `json:"default_network_url"`
}

type speedTestsResp struct {
	syshealth.Snapshot
	Settings speedTestSettings `json:"settings"`
}

// speedTestURL is the address of the network test file: the saved one, the
// default when none was saved, "" when the test was turned off.
func (a *API) speedTestURL(ctx context.Context) string {
	if a.settings == nil {
		return syshealth.DefaultNetworkURL
	}
	v, err := a.settings.String(ctx, settings.KeySpeedTestURL, syshealth.DefaultNetworkURL)
	if err != nil {
		return syshealth.DefaultNetworkURL
	}
	return v
}

func (a *API) getSpeedTests(w http.ResponseWriter, r *http.Request) {
	if a.speedTests == nil {
		writeErr(w, http.StatusNotImplemented, "speed tests are not available", "")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, speedTestsResp{
		Snapshot: a.speedTests.Snapshot(),
		Settings: speedTestSettings{NetworkURL: a.speedTestURL(r.Context()), DefaultNetworkURL: syshealth.DefaultNetworkURL},
	})
}

func (a *API) startSpeedTest(w http.ResponseWriter, r *http.Request) {
	if a.speedTests == nil {
		writeErr(w, http.StatusNotImplemented, "speed tests are not available", "")
		return
	}
	var req syshealth.Request
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := a.speedTests.Start(req)
	var msg *syshealth.Msg
	switch {
	case errors.Is(err, syshealth.ErrBusy):
		writeJSON(w, http.StatusConflict, errorBody{Error: "a speed test is already running", Detail: "wait for it to end or cancel it", Code: syshealth.CodeBusy})
		return
	case errors.As(err, &msg):
		params := map[string]string{}
		for k, v := range msg.Params {
			params[k] = fmt.Sprint(v)
		}
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid speed test", Detail: msg.Text, Code: msg.Code, Params: params})
		return
	case err != nil:
		writeErr(w, http.StatusBadRequest, "invalid speed test", err.Error())
		return
	}
	a.note(r, "diagnostics.speedtest", activity.SourceSettings, activity.LevelInfo, "Speed test started", cmp.Or(req.Protocol, req.Kind))
	writeJSON(w, http.StatusAccepted, res)
}

func (a *API) cancelSpeedTest(w http.ResponseWriter, _ *http.Request) {
	if a.speedTests == nil {
		writeErr(w, http.StatusNotImplemented, "speed tests are not available", "")
		return
	}
	if !a.speedTests.Cancel() {
		writeErr(w, http.StatusNotFound, "no speed test is running", "")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (a *API) putSpeedTestSettings(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		NetworkURL *string `json:"network_url"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.NetworkURL == nil {
		writeErr(w, http.StatusBadRequest, "nothing to change", "send network_url")
		return
	}
	raw := strings.TrimSpace(*body.NetworkURL)
	if err := syshealth.ParseNetworkURL(raw); err != nil {
		writeFieldErr(w, "invalid address", err.Error(), "network_url")
		return
	}
	if err := a.settings.Set(r.Context(), settings.KeySpeedTestURL, raw); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.speedtest", activity.SourceSettings, activity.LevelInfo, "Speed test file changed", "")
	writeJSON(w, http.StatusOK, speedTestSettings{NetworkURL: raw, DefaultNetworkURL: syshealth.DefaultNetworkURL})
}
