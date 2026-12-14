package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/integrations"
)

func newIntegEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	run := integrations.NewRunner(integrations.Options{Repo: integrations.NewRepo(e.st)})
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Integrations: run})
	e.api.Routes(e.mux)
	return e
}

// TestIntegrationsAPI covers the integrations endpoints: the schema, create,
// update with masked secrets kept, validation errors with the field, the test
// button reading from the app, the run history and delete.
func TestIntegrationsAPI(t *testing.T) {
	e := newIntegEnv(t)
	var gotKey, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotPath = r.Header.Get("X-Api-Key"), r.URL.Path
		_, _ = io.WriteString(w, `{"appName":"Sonarr","version":"4.0.9"}`)
	}))
	defer srv.Close()

	var list struct {
		Integrations []integrations.Integration
		Apps         []integrations.AppInfo
		Triggers     []struct{ Key, Label string }
	}
	e.json(t, "GET", "/api/v1/integrations", "", 200, &list)
	if len(list.Integrations) != 0 || len(list.Apps) < 10 || len(list.Triggers) != 10 || list.Apps[0].Group != integrations.GroupMedia || list.Apps[len(list.Apps)-1].Kind != "custom" {
		t.Fatalf("empty list = %d integrations, %d apps, %d triggers", len(list.Integrations), len(list.Apps), len(list.Triggers))
	}

	// Validation names the field.
	var bad struct{ Field string }
	e.json(t, "POST", "/api/v1/integrations", `{"kind":"sonarr","name":"S","fields":{"url":"`+srv.URL+`"}}`, 400, &bad)
	if bad.Field != "fields.api_key" {
		t.Errorf("missing key: field %q", bad.Field)
	}
	e.json(t, "POST", "/api/v1/integrations", `{"kind":"sonarr","name":"S","fields":{"url":"`+srv.URL+`","api_key":"********"}}`, 400, nil)

	body := `{"kind":"sonarr","name":"Sonarr","fields":{"url":"` + srv.URL + `","api_key":"sonarr-secret-key"},"rules":[{"trigger":"job.completed","action":"rescan"}],"categories":["tv"]}`
	var made integrations.Integration
	e.json(t, "POST", "/api/v1/integrations", body, 201, &made)
	if made.Fields["api_key"] != "********" || made.Fields["url"] != srv.URL || len(made.Rules) != 1 || !made.Enabled {
		t.Fatalf("created = %+v", made)
	}
	raw := e.do("GET", "/api/v1/integrations", nil, "").Body.String()
	if strings.Contains(raw, "sonarr-secret-key") {
		t.Errorf("the list shows the key: %s", raw)
	}

	// An update with the mask keeps the key; a new value replaces it.
	e.json(t, "PUT", "/api/v1/integrations/"+made.ID, `{"name":"Sonarr 2","fields":{"url":"`+srv.URL+`","api_key":"********"},"rules":[]}`, 200, &made)
	if made.Name != "Sonarr 2" || len(made.Rules) != 0 {
		t.Fatalf("updated = %+v", made)
	}
	stored, _, _ := e.api.integ.Get(t.Context(), made.ID)
	if stored.Fields["api_key"] != "sonarr-secret-key" {
		t.Errorf("the masked key replaced the stored one: %q", stored.Fields["api_key"])
	}

	// The test button reads from the app with the stored key, and logs a run.
	var res integrations.TestResult
	e.json(t, "POST", "/api/v1/integrations/"+made.ID+"/test", "", 200, &res)
	if !res.OK || !res.Read || res.Info != "Sonarr 4.0.9" || gotKey != "sonarr-secret-key" || gotPath != "/api/v3/system/status" {
		t.Errorf("test = %+v key %q path %q", res, gotKey, gotPath)
	}
	// Unsaved settings can be tested; a masked key comes from the stored integration named by id.
	gotKey = ""
	e.json(t, "POST", "/api/v1/integrations/test", `{"id":"`+made.ID+`","kind":"sonarr","name":"x","fields":{"url":"`+srv.URL+`","api_key":"********"}}`, 200, &res)
	if !res.OK || gotKey != "sonarr-secret-key" {
		t.Errorf("form test = %+v key %q", res, gotKey)
	}
	var runs struct {
		Runs []integrations.Run
	}
	e.json(t, "GET", "/api/v1/integrations/runs?integration="+made.ID, "", 200, &runs)
	if len(runs.Runs) != 2 || runs.Runs[0].Trigger != "test" || strings.Contains(e.do("GET", "/api/v1/integrations/runs", nil, "").Body.String(), "sonarr-secret-key") {
		t.Errorf("runs = %+v", runs.Runs)
	}
	e.json(t, "GET", "/api/v1/integrations/runs?result=bogus", "", 400, nil)
	e.json(t, "POST", "/api/v1/integrations/runs/"+strconv.FormatInt(runs.Runs[0].ID, 10)+"/rerun", "", 409, nil)
	e.json(t, "POST", "/api/v1/integrations/runs/99999/rerun", "", 404, nil)

	// A custom webhook, its secret and its preview.
	e.json(t, "PUT", "/api/v1/integrations/secrets/tok", `{"value":"abc-123-def"}`, 200, nil)
	e.json(t, "POST", "/api/v1/integrations", `{"kind":"custom","name":"Hook","custom":{"url":"`+srv.URL+`/h","headers":{"X-T":"{{secret:tok}}"},"signing_secret":"sign"},"rules":[{"trigger":"job.failed","action":"request"}]}`, 201, &made)
	if made.Custom == nil || made.Custom.SigningSecret != "********" || made.Custom.Method != "POST" {
		t.Errorf("custom = %+v", made.Custom)
	}
	e.json(t, "DELETE", "/api/v1/integrations/secrets/tok", "", 409, nil)
	e.json(t, "POST", "/api/v1/integrations/preview", `{"payload_template":"{\"t\":\"{{title}}\"}"}`, 200, nil)
	e.json(t, "DELETE", "/api/v1/integrations/"+made.ID, "", 204, nil)
	e.json(t, "GET", "/api/v1/integrations/"+made.ID, "", 404, nil)
	e.json(t, "DELETE", "/api/v1/integrations/secrets/tok", "", 204, nil)
}
