package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestWebhookGet (GONZBD-150): a webhook set to GET is accepted by
// validation and sends the payload's fields as query parameters, without a
// body, keeping the query the URL already has; the signature and the secret
// headers still go with it.
// Fails if: Validate refuses GET, the call is made as POST, the payload is
// sent as a body, a nested field (job.name) is not flattened, the URL's own
// query is dropped, or a custom template that is not JSON is lost.
func TestWebhookGet(t *testing.T) {
	var got *http.Request
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, body = r.Clone(context.Background()), nil
		body, _ = io.ReadAll(r.Body)
	}))
	defer srv.Close()

	w := Webhook{Name: "G", URL: srv.URL + "/hook?token=abc", Method: http.MethodGet, Events: []string{"job.completed"}, SigningSecret: "s3cret-value", Headers: map[string]string{"X-Token": "{{secret:tok}}"}} //nolint:gosec // test values
	if ve := w.Validate(); ve != nil {
		t.Fatalf("GET refused: %v", ve)
	}
	w.Method = "DELETE"
	if w.Validate() == nil {
		t.Fatal("DELETE must still be refused")
	}
	w.Method = http.MethodGet

	m, job := SampleMessage("job.completed", time.Now())
	res := (&Sender{}).SendWebhook(context.Background(), w, map[string]string{"tok": "tok-value-123"}, m, job, "d1")
	if !res.OK() {
		t.Fatalf("send: %+v", res)
	}
	if got.Method != http.MethodGet || len(body) != 0 {
		t.Errorf("method %s, body %q; want GET without a body", got.Method, body)
	}
	q := got.URL.Query()
	for k, want := range map[string]string{"token": "abc", "event": "job.completed", "job.name": "Cosmos.Laundromat.2160p", "job.category": "movies", "job.bytes": "25877823488", "job.repaired": "false"} {
		if q.Get(k) != want {
			t.Errorf("query %s = %q, want %q (query %v)", k, q.Get(k), want, q)
		}
	}
	if got.Header.Get("Content-Type") != "" || got.Header.Get("X-Token") != "tok-value-123" || got.Header.Get(SignatureHeader) == "" {
		t.Errorf("headers = %v", got.Header)
	}

	// A template that is not JSON travels whole.
	w.PayloadTemplate = "job {{job.name}} done"
	if res = (&Sender{}).SendWebhook(context.Background(), w, map[string]string{"tok": "x"}, m, job, "d2"); !res.OK() {
		t.Fatalf("send: %+v", res)
	}
	if v := got.URL.Query().Get("payload"); v != "job Cosmos.Laundromat.2160p done" {
		t.Errorf("payload = %q", v)
	}
}
