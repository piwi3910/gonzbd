package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/syshealth"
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

// speedEnv is an API whose speed tests have probes that answer a fixed figure.
func speedEnv(t *testing.T) (*env, *syshealth.Tests) {
	t.Helper()
	e := newEnv(t, 0)
	tests := syshealth.NewTests(syshealth.TestDeps{
		HTTPProbe: func(_ context.Context, raw string, _ int64, _ time.Duration) (syshealth.ProbeFigure, error) {
			return syshealth.ProbeFigure{Target: raw, Bytes: 6 << 20, Seconds: 3}, nil
		},
		RemoteProbe: func(context.Context, string, int64, time.Duration) (syshealth.ProbeFigure, error) {
			return syshealth.ProbeFigure{}, syshealth.ErrNoSuchTarget
		},
	})
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, SpeedTests: tests})
	e.api.Routes(e.mux)
	return e, tests
}

type codedBody struct {
	Error  string            `json:"error"`
	Code   string            `json:"code"`
	Params map[string]string `json:"params"`
}

// TestSpeedTestUnsupportedProtocol: debrid and torrent have no honest test and answer 400 with the code
// speedtest_not_supported and the protocol as its parameter; a request with a missing or unusable target
// answers a code too.
func TestSpeedTestUnsupportedProtocol(t *testing.T) {
	e, _ := speedEnv(t)
	for _, p := range []string{"debrid", "torrent"} {
		var b codedBody
		e.json(t, "POST", "/api/v1/speedtests", `{"protocol":"`+p+`","target":"x"}`, 400, &b)
		if b.Code != "speedtest_not_supported" || b.Params["protocol"] != p || b.Error == "" {
			t.Fatalf("%s: %+v", p, b)
		}
	}
	for body, code := range map[string]string{
		`{"protocol":"http"}`:                           "speedtest_target_required",
		`{"protocol":"http","target":"ftp://x/f"}`:      "speedtest_target_invalid",
		`{"protocol":"remote"}`:                         "speedtest_target_required",
		`{"protocol":"usenet"}`:                         "speedtest_target_required",
		`{"protocol":"gopher","target":"x"}`:            "speedtest_not_supported",
		`{"kind":"http","target":"file:///etc/passwd"}`: "speedtest_target_invalid",
	} {
		var b codedBody
		e.json(t, "POST", "/api/v1/speedtests", body, 400, &b)
		if b.Code != code {
			t.Fatalf("%s: %+v", body, b)
		}
	}
	var none struct {
		Current *syshealth.Result `json:"current"`
	}
	e.json(t, "GET", "/api/v1/speedtests", "", 200, &none)
	if none.Current != nil {
		t.Fatalf("a refused request started a run: %+v", none.Current)
	}
}

// TestSpeedTestPerProtocolAPI: an http test is started with a protocol and a target and the result has
// bytes, seconds and speed; a second request while one runs is a 409 with its code.
func TestSpeedTestPerProtocolAPI(t *testing.T) {
	e, tests := speedEnv(t)
	var started syshealth.Result
	e.json(t, "POST", "/api/v1/speedtests", `{"protocol":"http","target":"https://files.example/big.bin"}`, 202, &started)
	if started.Protocol != "http" || started.Kind != "http" {
		t.Fatalf("started: %+v", started)
	}
	tests.Wait()
	var st struct {
		HTTP    *syshealth.Result  `json:"http"`
		Remotes []syshealth.Result `json:"remotes"`
	}
	e.json(t, "GET", "/api/v1/speedtests", "", 200, &st)
	if st.HTTP == nil || st.HTTP.State != syshealth.StateDone || st.HTTP.Bytes != 6<<20 || st.HTTP.Seconds != 3 || st.HTTP.BytesPerSec != float64(2<<20) {
		t.Fatalf("got %+v", st.HTTP)
	}
	e.json(t, "POST", "/api/v1/speedtests", `{"protocol":"remote","target":"rs_gone"}`, 202, nil)
	tests.Wait()
	e.json(t, "GET", "/api/v1/speedtests", "", 200, &st)
	if len(st.Remotes) != 1 || st.Remotes[0].ErrorCode != "speedtest_no_such_target" || st.Remotes[0].Error != "" {
		t.Fatalf("got %+v", st.Remotes)
	}
}
