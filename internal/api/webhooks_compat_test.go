package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/integrations"
)

// TestWebhooksAPIAliases fails if the /api/v1/webhooks endpoints of v0.1.0
// stop working over the Custom webhook integrations: create, list, read,
// update with the masked signing secret kept, test, deliveries, history,
// preview, secrets and delete, in the v0.1.0 shapes, each marked deprecated,
// and an integration of another kind must not show up as a webhook.
func TestWebhooksAPIAliases(t *testing.T) {
	e := newIntegEnv(t)
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = io.WriteString(w, `ok`)
	}))
	defer srv.Close()

	rec := e.do("GET", "/api/v1/webhooks", nil, "")
	// The Deprecation header comes from api/openapi.yaml (TestDeprecationHeader), not the handler.
	if rec.Code != 200 {
		t.Fatalf("list: %d", rec.Code)
	}

	var created struct {
		ID, Name, URL, Method string
		Events                []string
		SigningSecret         string `json:"signing_secret"`
		Enabled               bool
	}
	body := `{"name":"Hook","url":"` + srv.URL + `/x","method":"POST","events":["job.completed","quota.low"],"signing_secret":"hmac","headers":{"X-A":"b"},"categories":["tv"]}`
	e.json(t, "POST", "/api/v1/webhooks", body, 201, &created)
	if created.ID == "" || created.Name != "Hook" || created.Method != "POST" || !created.Enabled || created.SigningSecret != "********" ||
		len(created.Events) != 2 || created.Events[1] != "quota.low" {
		t.Fatalf("created = %+v", created)
	}

	// It is a custom integration, and a stored integration of another kind is not a webhook.
	var integ integrations.Integration
	e.json(t, "GET", "/api/v1/integrations/"+created.ID, "", 200, &integ)
	if integ.Kind != "custom" || len(integ.Rules) != 2 || integ.Rules[0].Action != "request" {
		t.Fatalf("integration = %+v", integ)
	}
	var plex integrations.Integration
	e.json(t, "POST", "/api/v1/integrations", `{"kind":"plex","name":"Plex","fields":{"url":"http://plex.lan:32400","token":"t"},"rules":[]}`, 201, &plex)

	var list struct {
		Webhooks []struct{ ID string }
		Events   []string
	}
	e.json(t, "GET", "/api/v1/webhooks", "", 200, &list)
	if len(list.Webhooks) != 1 || list.Webhooks[0].ID != created.ID || len(list.Events) == 0 {
		t.Fatalf("list = %+v", list)
	}
	e.json(t, "GET", "/api/v1/webhooks/"+plex.ID, "", 404, nil)

	// Update keeps the secret sent back masked.
	var upd struct {
		URL           string
		SigningSecret string `json:"signing_secret"`
		Events        []string
	}
	e.json(t, "PUT", "/api/v1/webhooks/"+created.ID, `{"name":"Hook2","url":"`+srv.URL+`/y","method":"PUT","events":["job.failed"],"signing_secret":"********"}`, 200, &upd)
	if !strings.HasSuffix(upd.URL, "/y") || upd.SigningSecret != "********" || len(upd.Events) != 1 {
		t.Fatalf("updated = %+v", upd)
	}
	stored, _, _ := integrations.NewRepo(e.st).Get(t.Context(), created.ID)
	if stored.Custom == nil || stored.Custom.SigningSecret != "hmac" {
		t.Fatalf("stored signing secret = %+v", stored.Custom)
	}

	// Test makes one call and answers with the logged attempt.
	var tr struct {
		OK      bool
		Status  string
		Event   string
		Kind    string
		Target  string
		Attempt int
	}
	e.json(t, "POST", "/api/v1/webhooks/"+created.ID+"/test", "", 200, &tr)
	if !tr.OK || hits != 1 || tr.Kind != "webhook" || tr.Event != "test" || tr.Status != "ok" {
		t.Fatalf("test = %+v, hits %d", tr, hits)
	}
	var ds struct {
		Deliveries []struct {
			TargetID string `json:"target_id"`
			Status   string
		}
	}
	e.json(t, "GET", "/api/v1/webhooks/"+created.ID+"/deliveries?limit=5", "", 200, &ds)
	if len(ds.Deliveries) != 1 || ds.Deliveries[0].TargetID != created.ID {
		t.Fatalf("deliveries = %+v", ds)
	}
	e.json(t, "GET", "/api/v1/webhooks/"+created.ID+"/deliveries?limit=0", "", 400, nil)
	var hist struct {
		Deliveries []struct {
			TargetID string `json:"target_id"`
		}
		EventKeys []string `json:"event_keys"`
		Webhooks  []struct{ ID string }
	}
	e.json(t, "GET", "/api/v1/webhooks/history?webhook="+created.ID, "", 200, &hist)
	if len(hist.Deliveries) != 1 || len(hist.Webhooks) != 1 || len(hist.EventKeys) == 0 {
		t.Fatalf("history = %+v", hist)
	}
	e.json(t, "GET", "/api/v1/webhooks/history?result=maybe", "", 400, nil)

	// Preview and secrets answer as before.
	var pv struct{ Payload string }
	e.json(t, "POST", "/api/v1/webhooks/preview", `{"event":"job.completed","payload_template":"{\"t\":\"{{title}}\"}"}`, 200, &pv)
	if !strings.HasPrefix(pv.Payload, `{"t":`) {
		t.Fatalf("preview = %q", pv.Payload)
	}
	e.json(t, "PUT", "/api/v1/webhooks/secrets/tok", `{"value":"v"}`, 200, nil)
	var sec struct{ Secrets []struct{ Name string } }
	e.json(t, "GET", "/api/v1/webhooks/secrets", "", 200, &sec)
	if len(sec.Secrets) != 1 || sec.Secrets[0].Name != "tok" {
		t.Fatalf("secrets = %+v", sec)
	}
	e.json(t, "DELETE", "/api/v1/webhooks/secrets/tok", "", 204, nil)

	// Validation and delete.
	e.json(t, "POST", "/api/v1/webhooks", `{"name":"Bad","url":"ftp://x","events":[]}`, 400, nil)
	e.json(t, "DELETE", "/api/v1/webhooks/"+created.ID, "", 204, nil)
	e.json(t, "GET", "/api/v1/webhooks/"+created.ID, "", 404, nil)
	e.json(t, "GET", "/api/v1/integrations/"+plex.ID, "", 200, nil)
}
