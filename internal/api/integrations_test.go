package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/stats"
)

func TestIntegrationSettingsEndpoint(t *testing.T) {
	// Fails if report failures stops defaulting to on, a bad mapping is stored,
	// a field left out of the PUT is overwritten, or the change is not recorded.
	e := newEnv(t, 0)
	act := activity.New(e.st)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Activity: act})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)

	var got integrationsDTO
	e.json(t, "GET", "/api/v1/settings/integrations", "", 200, &got)
	if !got.ReportFailures || got.PathMappings == nil || len(got.PathMappings) != 0 {
		t.Fatalf("defaults = %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/integrations", `{"path_mappings":[{"from":"/downloads/","to":"/data/usenet/"},{"from":"/downloads/tv","to":"/tv"}]}`, 200, &got)
	if !got.ReportFailures || len(got.PathMappings) != 2 || got.PathMappings[0].From != "/downloads" || got.PathMappings[0].To != "/data/usenet" {
		t.Fatalf("after mappings = %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/integrations", `{"report_failures":false}`, 200, &got)
	if got.ReportFailures || len(got.PathMappings) != 2 {
		t.Fatalf("a field left out must keep its value: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/integrations", `{"local_folders":["/data/nzbs/","/data/nzbs","/mnt/in"]}`, 200, &got)
	if len(got.LocalFolders) != 2 || got.LocalFolders[0] != "/data/nzbs" || got.ReportFailures || len(got.PathMappings) != 2 {
		t.Fatalf("local folders = %+v", got)
	}
	for _, bad := range []string{
		`{"local_folders":["relative"]}`, `{"local_folders":["/a/../b"]}`, `{"local_folders":["/"]}`,
		`{"path_mappings":[{"from":"downloads","to":"/x"}]}`,
		`{"path_mappings":[{"from":"/d","to":"x"}]}`,
		`{"path_mappings":[{"from":"/d","to":"/x"},{"from":"/d","to":"/y"}]}`,
		`{"path_mappings":[{"from":"/d/../e","to":"/x"}]}`,
		`{"nope":1}`,
	} {
		e.json(t, "PUT", "/api/v1/settings/integrations", bad, 400, nil)
	}
	e.json(t, "GET", "/api/v1/settings/integrations", "", 200, &got)
	if got.ReportFailures || len(got.PathMappings) != 2 {
		t.Errorf("a refused update changed the settings: %+v", got)
	}
	evs, err := act.List(context.Background(), activity.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	titles := ""
	for _, ev := range evs.Events {
		titles += ev.Title + "|"
	}
	if !strings.Contains(titles, "Path mappings changed") || !strings.Contains(titles, "Report failures turned off") {
		t.Errorf("activity = %s", titles)
	}
}

type recordResetter struct {
	name  string
	calls *[]string
}

func (r recordResetter) Reset(context.Context) error { *r.calls = append(*r.calls, r.name); return nil }

func TestResetStatistics(t *testing.T) {
	// Fails if resetting runs without {"confirm": true}, leaves rollups, server
	// counters or tuner learning behind, records no activity entry, or lets a
	// viewer do it.
	e := newEnv(t, 0)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.Local)
	counters := []stats.ServerInfo{{ID: "a", Name: "Alpha"}}
	svc := stats.New(stats.Options{
		Store: e.st, Now: func() time.Time { return now },
		Servers: func() []stats.ServerInfo { return counters },
		Speed:   func() float64 { return 50e6 },
	})
	svc.Sample()
	counters = []stats.ServerInfo{{ID: "a", Name: "Alpha", Bytes: 9e9, OK: 900, Missing: 2}}
	svc.Sample()
	svc.Observe(job.Job{ID: "1", State: job.Completed, Category: "tv", Bytes: 8e9, CreatedAt: now.Add(-10 * time.Minute), UpdatedAt: now})
	svc.Observe(job.Job{ID: "2", State: job.Failed, Category: "tv", Explanation: "fetching NZB: HTTP 404", CreatedAt: now.Add(-time.Minute), UpdatedAt: now})
	if err := svc.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	svc.Observe(job.Job{ID: "3", State: job.Completed, Category: "movies", Bytes: 1e9, CreatedAt: now.Add(-time.Minute), UpdatedAt: now}) // counted, not yet flushed

	var calls []string
	act := activity.New(e.st)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Activity: act, Stats: svc,
		StatsResetters: []StatsResetter{recordResetter{"counters", &calls}, recordResetter{"tuner", &calls}},
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	summary := func() stats.SummaryResult {
		t.Helper()
		var s stats.SummaryResult
		e.json(t, "GET", "/api/v1/stats/summary", "", 200, &s)
		return s
	}
	if s := summary(); s.Bytes != 9e9 || s.Jobs != 2 {
		t.Fatalf("before: %+v", s)
	}

	// Without the confirmation nothing is cleared.
	e.json(t, "POST", "/api/v1/stats/reset", `{}`, 400, nil)
	e.json(t, "POST", "/api/v1/stats/reset", `{"confirm":false}`, 400, nil)
	if s := summary(); s.Jobs != 2 || len(calls) != 0 {
		t.Fatalf("an unconfirmed reset changed something: %+v, calls %v", s, calls)
	}

	e.json(t, "POST", "/api/v1/stats/reset", `{"confirm":true}`, 200, nil)
	if s := summary(); s.Bytes != 0 || s.Jobs != 0 {
		t.Errorf("rollups after reset: %+v", s)
	}
	if strings.Join(calls, ",") != "counters,tuner" {
		t.Errorf("resetters ran %v, want counters then tuner", calls)
	}
	// What was counted but not flushed is gone too, and the next sample is only a baseline.
	if err := svc.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	counters = []stats.ServerInfo{{ID: "a", Name: "Alpha", Bytes: 9e9, OK: 900, Missing: 2}}
	svc.Sample()
	if err := svc.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s := summary(); s.Bytes != 0 || s.Jobs != 0 {
		t.Errorf("a later flush brought old counts back: %+v", s)
	}

	evs, err := act.List(context.Background(), activity.Filter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ev := range evs.Events {
		found = found || ev.Type == "stats.reset"
	}
	if !found {
		t.Errorf("no stats.reset activity entry: %+v", evs.Events)
	}

	// Admin-only: behind the session middleware a viewer is refused.
	authSvc := auth.New(e.st, auth.Options{})
	mux := http.NewServeMux()
	authSvc.Routes(mux)
	mux.Handle("/", e.mux)
	h := authSvc.Middleware(mux)
	do := func(method, path, body string, ck *http.Cookie, csrf string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host, r.RemoteAddr = "gonzbd.test", "192.0.2.1:5555"
		r.Header.Set("Origin", "http://gonzbd.test")
		if ck != nil {
			r.AddCookie(ck)
			r.Header.Set(auth.CSRFHeader, csrf)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	login := func(w *httptest.ResponseRecorder) (*http.Cookie, string) {
		t.Helper()
		if w.Code != 200 {
			t.Fatalf("sign-in = %d %s", w.Code, w.Body)
		}
		var s struct{ CSRFToken string }
		if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		for _, c := range w.Result().Cookies() {
			if c.Name == auth.CookieName {
				return c, s.CSRFToken
			}
		}
		t.Fatal("no cookie")
		return nil, ""
	}
	const pw = "correct horse battery"
	adminCk, adminCSRF := login(do("POST", "/api/v1/auth/setup", `{"username":"root","password":"`+pw+`"}`, nil, ""))
	if w := do("POST", "/api/v1/users", `{"username":"guest","password":"`+pw+`","role":"viewer"}`, adminCk, adminCSRF); w.Code != 201 {
		t.Fatalf("create viewer = %d %s", w.Code, w.Body)
	}
	viewerCk, viewerCSRF := login(do("POST", "/api/v1/auth/login", `{"username":"guest","password":"`+pw+`"}`, nil, ""))
	calls = nil
	if w := do("POST", "/api/v1/stats/reset", `{"confirm":true}`, viewerCk, viewerCSRF); w.Code != http.StatusForbidden || len(calls) != 0 {
		t.Errorf("viewer reset = %d %s, calls %v; want 403 and nothing reset", w.Code, w.Body, calls)
	}
	if w := do("PUT", "/api/v1/settings/integrations", `{"report_failures":true}`, viewerCk, viewerCSRF); w.Code != http.StatusForbidden {
		t.Errorf("viewer PUT integrations = %d, want 403", w.Code)
	}
	if w := do("POST", "/api/v1/stats/reset", `{"confirm":true}`, adminCk, adminCSRF); w.Code != 200 || len(calls) != 2 {
		t.Errorf("admin reset = %d %s, calls %v", w.Code, w.Body, calls)
	}
}
