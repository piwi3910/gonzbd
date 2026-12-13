package api

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/webpush"
)

func newHookEnv(t *testing.T) *actEnv {
	t.Helper()
	e := newEnv(t, 0)
	disp := notify.NewDispatcher(notify.Options{
		Repo: notify.NewRepo(e.st), Webhooks: notify.NewWebhookRepo(e.st), Push: notify.NewPushRepo(e.st),
		Backoff: []time.Duration{time.Millisecond},
		// The test push services use self-signed certificates.
		PushHTTP: &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}, //nolint:gosec // test servers
	})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = disp.Run(ctx) }()
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Notify: disp})
	e.api.Routes(e.mux)
	return &actEnv{env: e, disp: disp}
}

func TestWebhookCRUDAndSecrets(t *testing.T) {
	e := newHookEnv(t)
	var gotHdr http.Header
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHdr = r.Header.Clone()
		gotBody, _ = io.ReadAll(r.Body)
		_, _ = w.Write([]byte("hello " + r.Header.Get("X-Api-Key"))) //nolint:gosec // test server
	}))
	defer srv.Close()

	var list struct {
		Webhooks []notify.Webhook
		Events   []string
	}
	e.json(t, "GET", "/api/v1/webhooks", "", 200, &list)
	if len(list.Webhooks) != 0 || len(list.Events) != 6 || list.Events[0] != "job.added" {
		t.Fatalf("empty list = %+v", list)
	}

	// A header that refers to a secret that is not stored is refused.
	body := `{"name":"Jellyfin","url":"` + srv.URL + `/refresh","headers":{"X-Api-Key":"{{secret:jelly}}"},"events":["job.completed"],"categories":["movies"],"signing_secret":"hmac-key"}`
	var bad struct{ Field string }
	e.json(t, "POST", "/api/v1/webhooks", body, 400, &bad)
	if bad.Field != "headers" {
		t.Errorf("field = %q", bad.Field)
	}
	e.json(t, "PUT", "/api/v1/webhooks/secrets/bad%20name", `{"value":"x"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/webhooks/secrets/jelly", `{"value":""}`, 400, nil)
	var sec notify.Secret
	e.json(t, "PUT", "/api/v1/webhooks/secrets/jelly", `{"value":"top-secret-key"}`, 200, &sec)
	if sec.Name != "jelly" {
		t.Errorf("secret = %+v", sec)
	}
	rec := e.do("GET", "/api/v1/webhooks/secrets", nil, "")
	if strings.Contains(rec.Body.String(), "top-secret-key") || !strings.Contains(rec.Body.String(), `"jelly"`) {
		t.Errorf("secrets list = %s", rec.Body)
	}

	var created notify.Webhook
	e.json(t, "POST", "/api/v1/webhooks", body, 201, &created)
	if created.ID == "" || created.Method != "POST" || !created.Enabled || created.SigningSecret != notify.MaskedSecret || created.Headers["X-Api-Key"] != "{{secret:jelly}}" {
		t.Fatalf("created = %+v", created)
	}
	for _, path := range []string{"/api/v1/webhooks", "/api/v1/webhooks/" + created.ID} {
		rec := e.do("GET", path, nil, "")
		if strings.Contains(rec.Body.String(), "hmac-key") || strings.Contains(rec.Body.String(), "top-secret-key") {
			t.Errorf("%s leaks a secret: %s", path, rec.Body)
		}
	}

	// A secret in use cannot be deleted.
	e.json(t, "DELETE", "/api/v1/webhooks/secrets/jelly", "", 409, nil)

	// Update keeps the masked signing secret; the test call signs with it.
	var updated notify.Webhook
	e.json(t, "PUT", "/api/v1/webhooks/"+created.ID, `{"name":"Jellyfin scan","url":"`+srv.URL+`/refresh","method":"PUT","headers":{"X-Api-Key":"{{secret:jelly}}"},"events":["job.completed","job.failed"],"signing_secret":"********","enabled":true,"payload_template":"{\"t\":\"{{title}}\"}"}`, 200, &updated)
	if updated.Name != "Jellyfin scan" || updated.Method != "PUT" || len(updated.Events) != 2 {
		t.Fatalf("updated = %+v", updated)
	}
	var test struct {
		OK           bool
		Status       string
		ResponseCode int    `json:"response_code"`
		ResponseBody string `json:"response_body"`
		Event        string
	}
	e.json(t, "POST", "/api/v1/webhooks/"+created.ID+"/test", "", 200, &test)
	if !test.OK || test.Status != "ok" || test.ResponseCode != 200 || test.Event != "test" || strings.Contains(test.ResponseBody, "top-secret-key") {
		t.Errorf("test = %+v", test)
	}
	if gotHdr.Get("X-Api-Key") != "top-secret-key" || gotHdr.Get("X-Gonzbd-Signature") != notify.Sign("hmac-key", gotBody) {
		t.Errorf("headers = %v", gotHdr)
	}
	if !strings.HasPrefix(string(gotBody), `{"t":"gonzbd test webhook"}`) {
		t.Errorf("template body = %s", gotBody)
	}

	var dl struct{ Deliveries []notify.Delivery }
	e.json(t, "GET", "/api/v1/webhooks/"+created.ID+"/deliveries", "", 200, &dl)
	if len(dl.Deliveries) != 1 || dl.Deliveries[0].Status != "ok" || dl.Deliveries[0].Attempt != 1 {
		t.Errorf("deliveries = %+v", dl.Deliveries)
	}
	e.json(t, "GET", "/api/v1/webhooks/"+created.ID+"/deliveries?limit=0", "", 400, nil)
	e.json(t, "GET", "/api/v1/webhooks/"+created.ID, "", 200, &updated)
	if updated.Last == nil || !updated.Last.OK || updated.Last.Code != 200 {
		t.Errorf("last = %+v", updated.Last)
	}

	// Preview renders with the sample event.
	var pv struct{ Payload string }
	e.json(t, "POST", "/api/v1/webhooks/preview", `{"event":"job.failed","payload_template":"{\"j\":\"{{job.name}}\"}"}`, 200, &pv)
	if pv.Payload != `{"j":"Cosmos.Laundromat.2160p"}` {
		t.Errorf("preview = %s", pv.Payload)
	}
	e.json(t, "POST", "/api/v1/webhooks/preview", `{"payload_template":"{{nope}}"}`, 400, nil)
	e.json(t, "POST", "/api/v1/webhooks/preview", `{}`, 200, &pv)
	var dflt map[string]any
	if json.Unmarshal([]byte(pv.Payload), &dflt) != nil || dflt["event"] != "job.completed" {
		t.Errorf("default preview = %s", pv.Payload)
	}

	// Validation.
	for _, b := range []string{
		`{"name":"x","url":"ftp://h/x"}`,
		`{"name":"x","url":"http://h/x","method":"DELETE"}`,
		`{"name":"x","url":"http://h/x","events":["nope"]}`,
		`{"name":"x","url":"http://h/x","headers":{"Host":"evil"}}`,
		`{"name":"x","url":"http://h/x","signing_secret":"********"}`,
		`{"name":"x","url":"http://h/x","extra":1}`,
	} {
		e.json(t, "POST", "/api/v1/webhooks", b, 400, nil)
	}
	e.json(t, "GET", "/api/v1/webhooks/nope", "", 404, nil)
	e.json(t, "PUT", "/api/v1/webhooks/nope", body, 404, nil)
	e.json(t, "POST", "/api/v1/webhooks/nope/test", "", 404, nil)
	e.json(t, "GET", "/api/v1/webhooks/nope/deliveries", "", 404, nil)

	e.json(t, "DELETE", "/api/v1/webhooks/"+created.ID, "", 204, nil)
	e.json(t, "DELETE", "/api/v1/webhooks/"+created.ID, "", 404, nil)
	e.json(t, "DELETE", "/api/v1/webhooks/secrets/jelly", "", 204, nil)
	e.json(t, "DELETE", "/api/v1/webhooks/secrets/jelly", "", 404, nil)
}

func TestPushEndpoints(t *testing.T) {
	e := newHookEnv(t)
	var key struct {
		PublicKey string `json:"public_key"`
	}
	e.json(t, "GET", "/api/v1/push/vapid-key", "", 200, &key)
	raw, err := base64.RawURLEncoding.DecodeString(key.PublicKey)
	if err != nil || len(raw) != 65 || raw[0] != 4 {
		t.Fatalf("public key = %q (%v)", key.PublicKey, err)
	}
	var again struct {
		PublicKey string `json:"public_key"`
	}
	e.json(t, "GET", "/api/v1/push/vapid-key", "", 200, &again)
	if again.PublicKey != key.PublicKey {
		t.Error("the key must persist")
	}

	priv, _ := ecdh.P256().GenerateKey(rand.Reader)
	auth := make([]byte, 16)
	_, _ = rand.Read(auth)
	b64 := base64.RawURLEncoding.EncodeToString
	var gotAuth string
	var gotBody []byte
	push := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
	}))
	defer push.Close()

	sub := func(endpoint, device string) string {
		return `{"endpoint":"` + endpoint + `","keys":{"p256dh":"` + b64(priv.PublicKey().Bytes()) + `","auth":"` + b64(auth) + `"},"device":"` + device + `"}`
	}
	e.json(t, "POST", "/api/v1/push/subscriptions", sub("http://insecure.example/x", "a"), 400, nil)
	e.json(t, "POST", "/api/v1/push/subscriptions", `{"endpoint":"https://p.example/x","keys":{"p256dh":"AAAA","auth":"`+b64(auth)+`"}}`, 400, nil)
	e.json(t, "POST", "/api/v1/push/subscriptions", `{"endpoint":"https://p.example/x","keys":{"p256dh":"`+b64(priv.PublicKey().Bytes())+`","auth":"AAAA"}}`, 400, nil)
	e.json(t, "POST", "/api/v1/push/test", "", 409, nil)

	var made struct {
		ID, Device   string
		EndpointHost string `json:"endpoint_host"`
	}
	e.json(t, "POST", "/api/v1/push/subscriptions", sub(push.URL+"/s/1", "iPhone"), 201, &made)
	if made.ID != notify.SubID(push.URL+"/s/1") || made.Device != "iPhone" || made.EndpointHost == "" || strings.Contains(made.EndpointHost, "/s/1") {
		t.Fatalf("subscription = %+v", made)
	}
	e.json(t, "POST", "/api/v1/push/subscriptions", sub(push.URL+"/s/1", "iPhone 15"), 201, &made) // same browser: replaced
	var subs struct{ Subscriptions []struct{ ID, Device string } }
	e.json(t, "GET", "/api/v1/push/subscriptions", "", 200, &subs)
	if len(subs.Subscriptions) != 1 || subs.Subscriptions[0].Device != "iPhone 15" {
		t.Fatalf("subs = %+v", subs)
	}
	if rec := e.do("GET", "/api/v1/push/subscriptions", nil, ""); strings.Contains(rec.Body.String(), "/s/1") {
		t.Errorf("the endpoint leaked: %s", rec.Body)
	}

	// Settings: patch semantics and validation.
	var st struct {
		Enabled    bool
		QuietStart string   `json:"quiet_start"`
		Events     []string `json:"events"`
		AllEvents  []string `json:"all_events"`
	}
	e.json(t, "GET", "/api/v1/push/settings", "", 200, &st)
	if !st.Enabled || len(st.Events) != 5 || len(st.AllEvents) != 5 {
		t.Fatalf("defaults = %+v", st)
	}
	e.json(t, "PUT", "/api/v1/push/settings", `{"quiet_start":"23:00","quiet_end":"07:00","tz":"Europe/Berlin"}`, 200, &st)
	if st.QuietStart != "23:00" || !st.Enabled || len(st.Events) != 5 {
		t.Errorf("after put = %+v", st)
	}
	e.json(t, "PUT", "/api/v1/push/settings", `{"quiet_start":"25:00","quiet_end":"07:00"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/push/settings", `{"quiet_end":""}`, 400, nil)
	e.json(t, "PUT", "/api/v1/push/settings", `{"tz":"Nowhere/City"}`, 400, nil)

	// The test push is encrypted for the device and carries a VAPID header.
	var res struct{ Sent, Failed int }
	e.json(t, "POST", "/api/v1/push/test", "", 200, &res)
	if res.Sent != 1 || res.Failed != 0 {
		t.Fatalf("result = %+v", res)
	}
	plain, err := webpush.Decrypt(gotBody, priv, auth)
	if err != nil || !strings.Contains(string(plain), "gonzbd test notification") || !strings.HasPrefix(gotAuth, "vapid t=") {
		t.Errorf("push: %q %v %q", plain, err, gotAuth)
	}

	e.json(t, "DELETE", "/api/v1/push/subscriptions/"+made.ID, "", 204, nil)
	e.json(t, "DELETE", "/api/v1/push/subscriptions/"+made.ID, "", 404, nil)
}
