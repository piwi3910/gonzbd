package notify

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
)

type hit struct {
	header http.Header
	body   []byte
}

// hookServer answers with the status codes in order, then the last one; it
// records what it received. Every answer echoes the X-Token header, as a
// careless endpoint would.
func hookServer(t *testing.T, codes ...int) (*httptest.Server, func() []hit) {
	t.Helper()
	var mu sync.Mutex
	var hits []hit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		hits = append(hits, hit{r.Header.Clone(), b})
		code := codes[min(len(hits)-1, len(codes)-1)]
		mu.Unlock()
		w.WriteHeader(code)
		_, _ = w.Write([]byte("denied for token " + r.Header.Get("X-Token"))) //nolint:gosec // test server
	}))
	t.Cleanup(srv.Close)
	return srv, func() []hit {
		mu.Lock()
		defer mu.Unlock()
		return append([]hit(nil), hits...)
	}
}

func newHooks(t *testing.T) (*WebhookRepo, *Dispatcher, *noteRec, context.Context) {
	t.Helper()
	_, st := newRepo(t)
	repo := NewWebhookRepo(st)
	rec := &noteRec{}
	d := NewDispatcher(Options{Repo: NewRepo(st), Webhooks: repo, Recorder: rec, Backoff: []time.Duration{5 * time.Millisecond},
		Job: func(_ context.Context, id string) (JobInfo, bool) {
			cat := map[string]string{"j-movie": "movies", "j-tv": "tv"}[id]
			return JobInfo{ID: id, Name: "Job " + id, Category: cat, State: "completed", Bytes: 42}, true
		}})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = d.Run(ctx) }()
	return repo, d, rec, ctx
}

func saveHook(t *testing.T, repo *WebhookRepo, w Webhook) Webhook {
	t.Helper()
	if w.ID == "" {
		w.ID = NewID()
	}
	w.Enabled = true
	if ve := w.Validate(); ve != nil {
		t.Fatalf("validate: %v", ve)
	}
	if ve, err := repo.Save(context.Background(), w, true); ve != nil || err != nil {
		t.Fatalf("save: %v %v", ve, err)
	}
	return w
}

// TestWebhookDeliveryLog covers the delivery log: one row per attempt with
// status, duration, attempt, response code and a truncated response body
// without secrets; retries with backoff that stop at the bound; a bounded log.
func TestWebhookDeliveryLog(t *testing.T) {
	repo, d, rec, ctx := newHooks(t)
	if err := repo.SetSecret(ctx, "tok", "s3cr3t-token-value"); err != nil {
		t.Fatal(err)
	}

	flaky, flakyHits := hookServer(t, 500, 503, 200)
	dead, deadHits := hookServer(t, 502)
	refused, refusedHits := hookServer(t, 400)

	hdr := map[string]string{"X-Token": "{{secret:tok}}"} //nolint:gosec // a reference, not a credential
	f := saveHook(t, repo, Webhook{Name: "Flaky", URL: flaky.URL, Headers: hdr, Events: []string{EventJobCompleted}, SigningSecret: "sign-key", Categories: []string{"movies"}})
	dd := saveHook(t, repo, Webhook{Name: "Dead", URL: dead.URL, Headers: hdr, Events: []string{EventJobCompleted}})
	rf := saveHook(t, repo, Webhook{Name: "Refused", URL: refused.URL, Headers: map[string]string{"X-Token": "{secret:tok}"}, Events: []string{EventJobCompleted}})

	ev := func(job string) activity.Event {
		return activity.Event{Type: "job.completed", Source: "job", Level: "success", Title: job + " completed", At: time.Now(), TargetType: "job", TargetID: job}
	}
	d.Notify(ev("j-movie"))
	d.Notify(ev("j-tv")) // not in the category of the flaky hook

	waitFor(t, "the flaky hook to succeed on its third try", func() bool { return len(flakyHits()) == 3 })
	waitFor(t, "the dead hook to use all its attempts", func() bool { return len(deadHits()) == 2*WebhookAttempts })
	waitFor(t, "the dead hook's failure entry", func() bool { return len(rec.list()) == 4 })
	time.Sleep(60 * time.Millisecond)

	// Hits: flaky saw only the movie, 2 jobs reached the others.
	if n := len(flakyHits()); n != 3 {
		t.Errorf("flaky hook got %d calls, want 3 (the tv job is filtered out)", n)
	}
	if n := len(deadHits()); n != 2*WebhookAttempts {
		t.Errorf("dead hook got %d calls, want %d (two jobs, %d attempts each)", n, 2*WebhookAttempts, WebhookAttempts)
	}
	if n := len(refusedHits()); n != 2 {
		t.Errorf("a 400 must not be retried: %d calls, want 2 (one per job)", n)
	}

	// What the endpoint received.
	h := flakyHits()[2]
	if h.header.Get("X-Token") != "s3cr3t-token-value" {
		t.Errorf("the secret reference was not resolved: %q", h.header.Get("X-Token"))
	}
	if h.header.Get(SignatureHeader) != Sign("sign-key", h.body) || h.header.Get("X-Gonzbd-Event") != "job.completed" {
		t.Errorf("signature %q event %q", h.header.Get(SignatureHeader), h.header.Get("X-Gonzbd-Event"))
	}
	if h.header.Get(DeliveryIDHeader) == "" || h.header.Get(DeliveryIDHeader) != flakyHits()[0].header.Get(DeliveryIDHeader) {
		t.Error("the delivery id must be the same over the retries")
	}
	var p struct {
		Event string
		Job   JobInfo
	}
	if err := json.Unmarshal(h.body, &p); err != nil || p.Event != "job.completed" || p.Job.Category != "movies" || p.Job.Bytes != 42 {
		t.Errorf("payload = %s (%v)", h.body, err)
	}
	if refusedHits()[0].header.Get("X-Token") != "s3cr3t-token-value" {
		t.Error("the single-brace reference was not resolved")
	}

	// The log, newest first.
	log, err := repo.Deliveries(ctx, f.ID, 0)
	if err != nil || len(log) != 3 {
		t.Fatalf("flaky log = %+v (%v)", log, err)
	}
	want := []struct {
		attempt, code int
		status        string
	}{{3, 200, StatusOK}, {2, 503, StatusRetrying}, {1, 500, StatusRetrying}}
	for i, w := range want {
		g := log[i]
		if g.Attempt != w.attempt || g.ResponseCode != w.code || g.Status != w.status || g.Event != "job.completed" || g.At.IsZero() || g.DurationMS < 0 {
			t.Errorf("row %d = %+v, want %+v", i, g, w)
		}
	}
	for _, row := range log {
		if strings.Contains(row.ResponseBody, "s3cr3t-token-value") || !strings.Contains(row.ResponseBody, "[redacted]") {
			t.Errorf("the response body must not hold the secret: %q", row.ResponseBody)
		}
	}
	dlog, _ := repo.Deliveries(ctx, dd.ID, 0)
	fails := 0
	for _, row := range dlog {
		if row.Status == StatusFailed {
			fails++
			if row.Attempt != WebhookAttempts || row.Error == "" {
				t.Errorf("final row = %+v", row)
			}
		}
	}
	if fails != 2 {
		t.Errorf("dead hook: %d final failures, want 2", fails)
	}
	rlog, _ := repo.Deliveries(ctx, rf.ID, 0)
	if len(rlog) != 2 || rlog[0].Status != StatusFailed || rlog[0].Attempt != 1 || rlog[0].ResponseCode != 400 {
		t.Errorf("refused log = %+v", rlog)
	}
	got, _, _ := repo.Get(ctx, f.ID)
	if got.Last == nil || !got.Last.OK || got.Last.Code != 200 {
		t.Errorf("last = %+v", got.Last)
	}
	for _, e := range rec.list() {
		if e.Type != "notify.failed" || strings.Contains(e.Detail, dead.URL) || strings.Contains(e.Detail, "s3cr3t") {
			t.Errorf("activity entry = %+v", e)
		}
	}

	// The log is bounded per webhook, and a long body is cut.
	long := strings.Repeat("é", 2*MaxResponseBody)
	for i := range DeliveryLogSize + 30 {
		if err := repo.Log(ctx, f.ID, Delivery{At: time.Now(), Event: "x", Attempt: 1, Status: StatusOK, ResponseBody: cleanBody(long, nil), DurationMS: int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	log, _ = repo.Deliveries(ctx, f.ID, 0)
	if len(log) != DeliveryLogSize || log[0].DurationMS != DeliveryLogSize+29 {
		t.Fatalf("log has %d rows, newest %+v", len(log), log[0])
	}
	if len(log[0].ResponseBody) > MaxResponseBody+len("…") || !strings.HasSuffix(log[0].ResponseBody, "…") {
		t.Errorf("body not truncated: %d bytes", len(log[0].ResponseBody))
	}
	if other, _ := repo.Deliveries(ctx, dd.ID, 0); len(other) == 0 {
		t.Error("trimming one webhook's log removed another's rows")
	}

	// Deleting a webhook removes its log.
	if ok, err := repo.Delete(ctx, f.ID); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if log, _ = repo.Deliveries(ctx, f.ID, 0); len(log) != 0 {
		t.Errorf("log of a deleted webhook has %d rows", len(log))
	}
}

func TestWebhookTestCallAndRedirects(t *testing.T) {
	repo, d, _, ctx := newHooks(t)
	_ = repo.SetSecret(ctx, "tok", "tok-value-123")

	// A cross-host redirect must not carry the custom headers.
	var elsewhereGot http.Header
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		elsewhereGot = r.Header.Clone()
		_, _ = w.Write([]byte("ok"))
	}))
	defer elsewhere.Close()
	hops := 0
	var self *httptest.Server
	self = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cross":
			http.Redirect(w, r, elsewhere.URL+"/x", http.StatusTemporaryRedirect)
		case "/loop":
			hops++
			http.Redirect(w, r, self.URL+"/loop", http.StatusFound)
		case "/ftp":
			http.Redirect(w, r, "ftp://example.com/x", http.StatusFound)
		}
	}))
	defer self.Close()

	mk := func(path string) Webhook {
		return saveHook(t, repo, Webhook{Name: "R" + path, URL: self.URL + path, Headers: map[string]string{"X-Token": "{{secret:tok}}"}, Events: []string{}}) //nolint:gosec // a reference, not a credential
	}
	row, err := d.TestWebhook(ctx, mk("/cross"))
	if err != nil || row.Status != StatusOK || row.Event != "test" {
		t.Fatalf("cross-host redirect: %+v %v", row, err)
	}
	if elsewhereGot.Get("X-Token") != "" || elsewhereGot.Get(SignatureHeader) != "" {
		t.Errorf("custom headers followed a redirect to another host: %v", elsewhereGot)
	}
	row, _ = d.TestWebhook(ctx, mk("/loop"))
	if row.Status != StatusFailed || !strings.Contains(row.Error, "redirects") || hops > MaxRedirects+1 {
		t.Errorf("redirect loop: %+v after %d hops", row, hops)
	}
	row, _ = d.TestWebhook(ctx, mk("/ftp"))
	if row.Status != StatusFailed || !strings.Contains(row.Error, "http or https") {
		t.Errorf("redirect to ftp: %+v", row)
	}

	// A reference to a secret that is gone fails clearly, without a call.
	w := mk("/cross")
	w.Headers = map[string]string{"X-Token": "{{secret:gone}}"}
	row, _ = d.TestWebhook(ctx, w)
	if row.Status != StatusFailed || !strings.Contains(row.Error, "gone") {
		t.Errorf("missing secret: %+v", row)
	}
	if _, err := repo.DeleteSecret(ctx, "tok"); !errors.Is(err, ErrSecretInUse) {
		// in use: the hooks above refer to it
		t.Error("a secret that headers refer to was deleted")
	}
}

func TestWebhookValidateAndRender(t *testing.T) {
	ok := func() Webhook {
		return Webhook{Name: "A", URL: "http://192.168.1.5:8123/hook", Events: []string{"job.added"}, Headers: map[string]string{"X-A": "1"}}
	}
	if w := ok(); w.Validate() != nil || w.Method != "POST" {
		t.Fatalf("a LAN URL must be valid: %+v", w)
	}
	for name, mut := range map[string]func(*Webhook){
		"url":              func(w *Webhook) { w.URL = "ftp://x/y" },
		"method":           func(w *Webhook) { w.Method = "DELETE" },
		"events":           func(w *Webhook) { w.Events = []string{"nope"} },
		"headers":          func(w *Webhook) { w.Headers = map[string]string{"Host": "x"} },
		"payload_template": func(w *Webhook) { w.PayloadTemplate = `{"x":"{{job.secret}}"}` },
		"name":             func(w *Webhook) { w.Name = " " },
	} {
		w := ok()
		mut(&w)
		if ve := w.Validate(); ve == nil || ve.Field != name {
			t.Errorf("%s: %v", name, ve)
		}
	}
	w := ok()
	w.Headers = map[string]string{"X-A": "line\r\nInjected: 1"}
	if w.Validate() == nil {
		t.Error("a header value with a line break must be refused")
	}

	w = ok()
	w.PayloadTemplate = `{"text":"{{title}}","n":{{job.bytes}},"cat":"{{ job.category }}"}`
	m, job := SampleMessage(EventJobCompleted, time.Now())
	m.Title = `He said "hi"` + "\n"
	got := RenderPayload(w, m, job)
	var parsed map[string]any
	if err := json.Unmarshal(got, &parsed); err != nil || parsed["text"] != m.Title || parsed["n"] != float64(job.Bytes) || parsed["cat"] != "movies" {
		t.Errorf("template output %s: %v", got, err)
	}
	def := RenderPayload(ok(), m, job)
	var dp struct {
		Event, Title string
		Job          *JobInfo
	}
	if json.Unmarshal(def, &dp) != nil || dp.Event != "job.completed" || dp.Job == nil || dp.Job.Name != job.Name {
		t.Errorf("default payload = %s", def)
	}
}
