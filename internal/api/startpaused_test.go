package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
)

// TestGeneralSettingsStartPausedDefault (GONZBD-313): GET and PUT /settings/general carry
// start_paused_default, off until set.
// Fails if the field is missing from GET, is on by default, does not persist, is changed by a save that
// leaves it out, or a non-boolean is stored.
func TestGeneralSettingsStartPausedDefault(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	var raw map[string]any
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &raw)
	if v, ok := raw["start_paused_default"]; !ok || v != false {
		t.Fatalf("GET: start_paused_default = %v (present %v), want false", v, ok)
	}
	var g generalDTO
	e.json(t, "PUT", "/api/v1/settings/general", `{"start_paused_default":true}`, 200, &g)
	if !g.StartPausedDefault {
		t.Fatalf("PUT answered %+v", g)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"instance_name":"Box"}`, 200, &g)
	if !g.StartPausedDefault {
		t.Fatal("a save that leaves the default out turned it off")
	}
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if !g.StartPausedDefault || g.InstanceName != "Box" {
		t.Fatalf("GET after save: %+v", g)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"start_paused_default":"yes"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/general", `{"start_paused_default":false}`, 200, &g)
	if g.StartPausedDefault {
		t.Fatal("the default stayed on after turning it off")
	}
}

// TestNativeAddHonoursStartPausedDefault (GONZBD-313): with the default on, a native API add that leaves
// start_paused out is stored paused (POST /jobs and POST /jobs/links); an explicit
// false starts it; with the default off nothing changes.
// Fails if one of the two adds ignores the default, an explicit false is overridden, or the default off
// pauses a job.
func TestNativeAddHonoursStartPausedDefault(t *testing.T) {
	e := addEnv(t)
	ctx := context.Background()
	state := func(id string) job.State {
		t.Helper()
		j, err := e.jobs.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return j.State
	}
	add := func(n string, fields map[string]string) string {
		t.Helper()
		body, ct := form(t, fields, nil, [2]string{n + ".nzb", nzbWith(n)})
		rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
		var resp struct{ IDs []string }
		if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || len(resp.IDs) != 1 {
			t.Fatalf("add %s: %d %s", n, rec.Code, rec.Body)
		}
		return resp.IDs[0]
	}
	if s := state(add("off", nil)); s == job.Paused {
		t.Fatal("the default is off and the job was paused")
	}
	if err := e.set.Set(ctx, "start_paused_default", "true"); err != nil {
		t.Fatal(err)
	}
	if s := state(add("left-out", nil)); s != job.Paused {
		t.Fatalf("POST /jobs with the default on and start_paused left out: %s, want paused", s)
	}
	if s := state(add("explicit-false", map[string]string{"start_paused": "false"})); s == job.Paused {
		t.Fatal("POST /jobs: an explicit start_paused=false was overridden by the default")
	}
	if s := state(add("explicit-true", map[string]string{"start_paused": "true"})); s != job.Paused {
		t.Fatalf("POST /jobs: explicit start_paused=true: %s", s)
	}

	// The link list: the same rule, with the JSON body.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(nzbWith(strings.Trim(r.URL.Path, "/") + "@x"))) //nolint:gosec // a test server answering an NZB built from the test's own path
	}))
	defer srv.Close()
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set,
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: categories.NewRepo(e.st), AllowPrivate: func(context.Context) bool { return true }}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	post := func(body string) string {
		t.Helper()
		rec := e.do(http.MethodPost, "/api/v1/jobs/links", strings.NewReader(body), "application/json")
		var resp struct {
			IDs []string `json:"ids"`
		}
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || len(resp.IDs) != 1 {
			t.Fatalf("links %s: %d %s", body, rec.Code, rec.Body)
		}
		return resp.IDs[0]
	}
	if s := state(post(`{"links":["` + srv.URL + `/l1.nzb"]}`)); s != job.Paused {
		t.Fatalf("POST /jobs/links with the default on and start_paused left out: %s, want paused", s)
	}
	if s := state(post(`{"links":["` + srv.URL + `/l2.nzb"],"start_paused":false}`)); s == job.Paused {
		t.Fatal("POST /jobs/links: an explicit false was overridden by the default")
	}
}

// TestPausedJobReasonStartPaused (GONZBD-313): a job recorded paused at intake says so with the code
// start_paused, in the job's and the queue's answer, until it leaves paused; a job the user paused has none.
// Fails if the code is missing on a job added paused, survives the resume, or appears on a job paused by hand.
func TestPausedJobReasonStartPaused(t *testing.T) {
	e := addEnv(t)
	ctx := context.Background()
	body, ct := form(t, map[string]string{"start_paused": "true"}, nil, [2]string{"p.nzb", nzbWith("p")})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var resp struct{ IDs []string }
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || len(resp.IDs) != 1 {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	id := resp.IDs[0]
	reason := func() string {
		t.Helper()
		var q struct {
			Jobs []struct {
				ID           string `json:"id"`
				State        string `json:"state"`
				PausedReason string `json:"paused_reason"`
			}
		}
		e.json(t, "GET", "/api/v1/queue", "", 200, &q)
		for _, j := range q.Jobs {
			if j.ID == id {
				return j.State + "/" + j.PausedReason
			}
		}
		t.Fatalf("job %s not in the queue", id)
		return ""
	}
	if got := reason(); got != "paused/start_paused" {
		t.Fatalf("queue: %q, want paused/start_paused", got)
	}
	if err := e.jobs.Resume(ctx, id); err != nil {
		t.Fatal(err)
	}
	if got := reason(); strings.HasSuffix(got, "start_paused") {
		t.Fatalf("after resume: %q still carries the code", got)
	}
	if err := e.jobs.Pause(ctx, id); err != nil {
		t.Fatal(err)
	}
	if got := reason(); got != "paused/" {
		t.Fatalf("paused by hand: %q, want paused with no code", got)
	}
}
