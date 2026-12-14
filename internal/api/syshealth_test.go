package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/syshealth"
)

func newHealthEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	dir := t.TempDir()
	health := syshealth.New(syshealth.Deps{
		Servers: func(context.Context) ([]servers.Server, error) { return nil, nil },
		Dirs:    func() []syshealth.Dir { return []syshealth.Dir{{Role: "incomplete", Path: dir}} },
	})
	tests := syshealth.NewTests(syshealth.TestDeps{Dirs: func() []syshealth.Dir { return []syshealth.Dir{{Role: "incomplete", Path: dir}} }})
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Health: health, SpeedTests: tests})
	e.api.Routes(e.mux)
	return e
}

// TestHealthAPI covers /api/v1/health and /api/v1/speedtests: the report is
// served before and after a refresh, a test starts with 202, a bad request is a 400, the network test
// address is validated and kept, and without the services the routes answer 501.
// Fails if a refresh does not clear pending, or an
// address with credentials or another scheme is saved.
func TestHealthAPI(t *testing.T) {
	e := newHealthEnv(t)
	var rep syshealth.Report
	e.json(t, "GET", "/api/v1/health", "", 200, &rep)
	if !rep.Pending || rep.Worst != syshealth.SevError || len(rep.Checks) == 0 || rep.Checks[0].Fix == nil {
		t.Fatalf("before a refresh: %+v", rep)
	}
	e.json(t, "POST", "/api/v1/health/refresh", "", 200, &rep)
	if rep.Pending || rep.CheckedAt.IsZero() {
		t.Fatalf("after a refresh: %+v", rep)
	}

	var st struct {
		Current  *syshealth.Result
		Settings struct {
			NetworkURL        string `json:"network_url"`
			DefaultNetworkURL string `json:"default_network_url"`
		}
	}
	e.json(t, "GET", "/api/v1/speedtests", "", 200, &st)
	if st.Current != nil || st.Settings.NetworkURL != syshealth.DefaultNetworkURL || st.Settings.DefaultNetworkURL != syshealth.DefaultNetworkURL {
		t.Fatalf("got %+v", st)
	}
	e.json(t, "POST", "/api/v1/speedtests", `{"kind":"bogus"}`, 400, nil)
	e.json(t, "POST", "/api/v1/speedtests", `{"kind":"server"}`, 400, nil)
	e.json(t, "DELETE", "/api/v1/speedtests/current", "", 404, nil)

	var started syshealth.Result
	e.json(t, "POST", "/api/v1/speedtests", `{"kind":"network"}`, 202, &started)
	if started.State != syshealth.StateRunning || started.Kind != "network" {
		t.Fatalf("got %+v", started)
	}
	e.json(t, "PUT", "/api/v1/speedtests/settings", `{"network_url":""}`, 200, nil)
	e.json(t, "PUT", "/api/v1/speedtests/settings", `{"network_url":"ftp://x/f"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/speedtests/settings", `{"network_url":"https://u:p@x.example/f"}`, 400, nil)
	var saved struct {
		NetworkURL string `json:"network_url"`
	}
	e.json(t, "PUT", "/api/v1/speedtests/settings", `{"network_url":" https://files.example/10M.bin "}`, 200, &saved)
	if saved.NetworkURL != "https://files.example/10M.bin" {
		t.Fatalf("got %q", saved.NetworkURL)
	}
	e.json(t, "GET", "/api/v1/speedtests", "", 200, &st)
	if st.Settings.NetworkURL != "https://files.example/10M.bin" {
		t.Fatalf("the address was not kept: %+v", st)
	}

	bare := newEnv(t, 0)
	for _, r := range [][2]string{{"GET", "/api/v1/health"}, {"POST", "/api/v1/health/refresh"}, {"GET", "/api/v1/speedtests"},
		{"POST", "/api/v1/speedtests"}, {"DELETE", "/api/v1/speedtests/current"}} {
		if rec := bare.do(r[0], r[1], nil, "application/json"); rec.Code != 501 {
			t.Errorf("%s %s: %d", r[0], r[1], rec.Code)
		}
	}
}
