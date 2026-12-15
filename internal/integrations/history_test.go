package integrations

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/notify"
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

func custom(name, url string, hdr map[string]string, trig ...string) Integration {
	rules := []Rule{}
	for _, tr := range trig {
		rules = append(rules, Rule{tr, ActionRequest})
	}
	return Integration{Kind: KindCustom, Name: name, Custom: &Custom{URL: url, Headers: hdr}, Rules: rules}
}

// TestIntegrationHistory covers GONZBD-211.
// Fails if a run is not recorded with its trigger, action, attempt, status,
// method, response code and a response without secrets; if a failing call is
// not retried a bounded number of times with backoff, or a 4xx is retried; if
// the category filter is not applied and logged as skipped; if a failed run
// cannot be run again; if the history is not bounded per integration; or if a
// secret reaches the history, the activity entry or the last result.
func TestIntegrationHistory(t *testing.T) {
	e := newEnv(t)
	if err := e.repo.SetSecret(e.ctx, "tok", "s3cr3t-token-value"); err != nil {
		t.Fatal(err)
	}
	flaky, flakyHits := hookServer(t, 500, 503, 200)
	dead, deadHits := hookServer(t, 502)
	refused, refusedHits := hookServer(t, 400)

	hdr := map[string]string{"X-Token": "{{secret:tok}}"} //nolint:gosec // a reference, not a credential
	fl := custom("Flaky", flaky.URL, hdr, JobCompleted)
	fl.Custom.SigningSecret, fl.Categories = "sign-key", []string{"movies"}
	f := e.save(t, fl)
	dd := e.save(t, custom("Dead", dead.URL, hdr, JobCompleted))
	rf := e.save(t, custom("Refused", refused.URL, map[string]string{"X-Token": "{secret:tok}"}, JobCompleted))

	fire(e.runner, JobCompleted, "j-movie")
	fire(e.runner, JobCompleted, "j-tv") // not in the category of the flaky one

	waitFor(t, "the flaky one to succeed on its third try", func() bool { return len(flakyHits()) == 3 })
	waitFor(t, "the dead one to use all its attempts", func() bool { return len(deadHits()) == 2*Attempts })
	waitFor(t, "the failure entries", func() bool { return len(e.notes.list()) == 4 })
	time.Sleep(60 * time.Millisecond)

	if n := len(deadHits()); n != 2*Attempts {
		t.Errorf("dead got %d calls, want %d (two jobs, %d attempts each)", n, 2*Attempts, Attempts)
	}
	if n := len(refusedHits()); n != 2 {
		t.Errorf("a 400 must not be retried: %d calls, want 2 (one per job)", n)
	}
	h := flakyHits()[2]
	if h.header.Get("X-Token") != "s3cr3t-token-value" {
		t.Errorf("the secret reference was not resolved: %q", h.header.Get("X-Token"))
	}
	if h.header.Get(notify.SignatureHeader) != notify.Sign("sign-key", h.body) || h.header.Get("X-Gonzbd-Event") != "job.completed" {
		t.Errorf("signature %q event %q", h.header.Get(notify.SignatureHeader), h.header.Get("X-Gonzbd-Event"))
	}
	if id := h.header.Get(notify.DeliveryIDHeader); id == "" || id != flakyHits()[0].header.Get(notify.DeliveryIDHeader) {
		t.Error("the delivery id must be the same over the retries")
	}
	var p struct {
		Event string
		Job   notify.JobInfo
	}
	if err := json.Unmarshal(h.body, &p); err != nil || p.Event != "job.completed" || p.Job.Category != "movies" || p.Job.Bytes != 42 {
		t.Errorf("payload = %s (%v)", h.body, err)
	}
	if refusedHits()[0].header.Get("X-Token") != "s3cr3t-token-value" {
		t.Error("the single-brace reference was not resolved")
	}

	// The history, newest first, one row per attempt.
	log, _, err := e.repo.Runs(e.ctx, RunFilter{Integration: f.ID})
	if err != nil || len(log) != 4 { // three attempts and the skipped job
		t.Fatalf("flaky history = %+v (%v)", log, err)
	}
	want := []struct {
		attempt, code int
		status        string
	}{{3, 200, StatusOK}, {2, 503, StatusRetrying}, {1, 500, StatusRetrying}}
	var tried []Run
	for _, r := range log {
		if r.Status != StatusSkipped {
			tried = append(tried, r)
		} else if r.Reason == "" || r.JobName != "Cosmos.Laundromat" {
			t.Errorf("skipped run = %+v", r)
		}
	}
	for i, w := range want {
		g := tried[i]
		if g.Attempt != w.attempt || g.ResponseCode != w.code || g.Status != w.status || g.Trigger != "job.completed" || g.Action != ActionRequest ||
			g.Kind != KindCustom || g.IntegrationName != "Flaky" || g.HTTPMethod != "POST" || !g.Signed || g.At.IsZero() || g.DurationMS < 0 {
			t.Errorf("row %d = %+v, want %+v", i, g, w)
		}
		if strings.Contains(g.ResponseBody, "s3cr3t-token-value") || !strings.Contains(g.ResponseBody, "[redacted]") {
			t.Errorf("the response body must not hold the secret: %q", g.ResponseBody)
		}
	}
	dlog, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: dd.ID, Result: StatusFailed})
	if len(dlog) != 2 || dlog[0].Attempt != Attempts || dlog[0].Error == "" {
		t.Errorf("dead failures = %+v", dlog)
	}
	rlog, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: rf.ID})
	if len(rlog) != 2 || rlog[0].Status != StatusFailed || rlog[0].Attempt != 1 || rlog[0].ResponseCode != 400 {
		t.Errorf("refused history = %+v", rlog)
	}
	got, _, _ := e.repo.Get(e.ctx, f.ID)
	if got.Last == nil || !got.Last.OK || got.Last.Code != 200 {
		t.Errorf("last = %+v", got.Last)
	}
	for _, n := range e.notes.list() {
		if n.Type != "integration.failed" || strings.Contains(n.Detail, dead.URL) || strings.Contains(n.Detail, "s3cr3t") {
			t.Errorf("activity entry = %+v", n)
		}
	}
	raw, _ := json.Marshal(log)
	if strings.Contains(string(raw), "sign-key") || strings.Contains(string(raw), "s3cr3t") {
		t.Errorf("the history carries a secret: %s", raw)
	}

	// A failed run can be run again as a new attempt, once; a run that worked cannot.
	refused2 := dlog[0]
	before := len(deadHits())
	if ok, err := e.runner.Rerun(e.ctx, refused2.ID); !ok || err != nil {
		t.Fatalf("rerun = %v %v", ok, err)
	}
	waitFor(t, "the dead one to be called again", func() bool { return len(deadHits()) >= before+1 })
	if _, err := e.runner.Rerun(e.ctx, tried[0].ID); !errors.Is(err, ErrNotRerunnable) {
		t.Errorf("rerun of a run that worked: %v", err)
	}
	if ok, err := e.runner.Rerun(e.ctx, 99999); ok || err != nil {
		t.Errorf("rerun of nothing: %v %v", ok, err)
	}

	// The history is bounded per integration, and a long body is cut.
	long := strings.Repeat("é", 2*notify.MaxResponseBody)
	for i := range RunsPerIntegration + 30 {
		if _, err := e.repo.AddRun(e.ctx, Run{IntegrationID: f.ID, IntegrationName: "Flaky", Kind: KindCustom, Trigger: "x", Action: "x", Status: StatusOK, ResponseBody: long, DurationMS: int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	all, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: f.ID, Limit: 200})
	n, next, _ := e.repo.Runs(e.ctx, RunFilter{Integration: f.ID, Limit: 1})
	if len(all) != 200 || n[0].DurationMS != RunsPerIntegration+29 || next == 0 {
		t.Fatalf("history has %d rows (newest %+v)", len(all), n[0])
	}
	if len(n[0].ResponseBody) > notify.MaxResponseBody+len("…") || !strings.HasSuffix(n[0].ResponseBody, "…") {
		t.Errorf("body not truncated: %d bytes", len(n[0].ResponseBody))
	}
	if other, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: dd.ID}); len(other) == 0 {
		t.Error("trimming one integration's history removed another's rows")
	}
	// Deleting an integration removes its history.
	if ok, err := e.repo.Delete(e.ctx, f.ID); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if rs, _, _ := e.repo.Runs(e.ctx, RunFilter{Integration: f.ID}); len(rs) != 0 {
		t.Errorf("the history of a deleted integration has %d rows", len(rs))
	}
}

// TestCustomIntegrationRequests covers the custom webhook as an integration:
// the test call, redirects that must not carry headers to another host, a
// missing secret, and the validation of the request.
func TestCustomIntegrationRequests(t *testing.T) {
	e := newEnv(t)
	_ = e.repo.SetSecret(e.ctx, "tok", "tok-value-123")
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

	mk := func(path string) Integration {
		return e.save(t, custom("R"+path, self.URL+path, map[string]string{"X-Token": "{{secret:tok}}"})) //nolint:gosec // a reference, not a credential
	}
	res, err := e.runner.Test(e.ctx, mk("/cross"))
	if err != nil || !res.OK || res.Read || res.Run.Trigger != "test" {
		t.Fatalf("cross-host redirect: %+v %v", res, err)
	}
	if elsewhereGot.Get("X-Token") != "" {
		t.Errorf("custom headers followed a redirect to another host: %v", elsewhereGot)
	}
	if res, _ = e.runner.Test(e.ctx, mk("/loop")); res.OK || !strings.Contains(res.Run.Error, "redirects") || hops > notify.MaxRedirects+1 {
		t.Errorf("redirect loop: %+v after %d hops", res.Run, hops)
	}
	if res, _ = e.runner.Test(e.ctx, mk("/ftp")); res.OK || !strings.Contains(res.Run.Error, "http or https") {
		t.Errorf("redirect to ftp: %+v", res.Run)
	}
	gone := mk("/cross")
	gone.Custom.Headers = map[string]string{"X-Token": "{{secret:gone}}"}
	if res, _ = e.runner.Test(e.ctx, gone); res.OK || !strings.Contains(res.Run.Error, "gone") {
		t.Errorf("missing secret: %+v", res.Run)
	}
	if _, err := e.repo.DeleteSecret(e.ctx, "tok"); !errors.Is(err, ErrSecretInUse) {
		t.Error("a secret that headers refer to was deleted")
	}
	// A header that refers to a secret that is not stored is refused on save.
	bad := custom("Bad", self.URL, map[string]string{"X-Token": "{{secret:nope}}"}) //nolint:gosec // a reference, not a credential
	bad.ID = "bad"
	if ve := bad.Validate(); ve != nil {
		t.Fatal(ve)
	}
	if ve, _ := e.repo.Save(e.ctx, bad, true); ve == nil || ve.Field != "custom.headers" {
		t.Errorf("a missing secret was accepted: %v", ve)
	}
}

// TestIntegrationValidation covers what is stored: unknown kinds, fields and
// triggers are refused, a rule must name an action of the app that can run on
// the trigger, a rule that needs a field says which, and secrets are masked
// and kept when a client sends the mask back.
func TestIntegrationValidation(t *testing.T) {
	ok := func() Integration {
		return Integration{Kind: "sonarr", Name: "Sonarr", Fields: map[string]string{"url": "http://sonarr.local:8989", "api_key": "k-123456"}, Rules: []Rule{{JobCompleted, "rescan"}}}
	}
	if i := ok(); i.Validate() != nil {
		t.Fatal("a valid integration was refused")
	}
	for name, mut := range map[string]func(*Integration){
		"kind":           func(i *Integration) { i.Kind = "nope" },
		"fields.url":     func(i *Integration) { i.Fields["url"] = "ftp://x" },
		"fields.api_key": func(i *Integration) { delete(i.Fields, "api_key") },
		"fields.stray":   func(i *Integration) { i.Fields["stray"] = "1" },
		"fields.path_to": func(i *Integration) { i.Fields["path_from"] = "/a" },
		"rules":          func(i *Integration) { i.Rules = []Rule{{"nope", "rescan"}} },
		"name":           func(i *Integration) { i.Name = " " },
		"categories":     func(i *Integration) { i.Categories = []string{""} },
	} {
		i := ok()
		mut(&i)
		if ve := i.Validate(); ve == nil || ve.Field != name {
			t.Errorf("%s: %v", name, ve)
		}
	}
	for _, r := range []Rule{{JobFailed, "rescan"}, {JobCompleted, "nothing"}, {JobCompleted, "rescan"}} {
		i := ok()
		i.Rules = []Rule{r, r}
		if i.Validate() == nil {
			t.Errorf("rules %+v accepted", i.Rules)
		}
	}
	ha := Integration{Kind: "homeassistant", Name: "HA", Fields: map[string]string{"url": "http://ha.local:8123"}, Rules: []Rule{{JobCompleted, "event"}}}
	if ve := ha.Validate(); ve == nil || ve.Field != "fields.token" {
		t.Errorf("an event rule without a token: %v", ve)
	}
	m := ok().Masked()
	if m.Fields["api_key"] != MaskedSecret || m.Fields["url"] == MaskedSecret {
		t.Errorf("masked = %+v", m.Fields)
	}
	m.KeepSecrets(ok())
	if m.Fields["api_key"] != "k-123456" {
		t.Errorf("the mask did not keep the stored secret: %+v", m.Fields)
	}
	if !m.Masked().HasMaskedSecret() || ok().HasMaskedSecret() {
		t.Error("HasMaskedSecret")
	}
	// The schema served to the form names every action's call and covers every app.
	kinds := map[string]bool{}
	for _, a := range Schema() {
		kinds[a.Kind] = true
		if a.Label == "" || a.Group == "" || a.Summary == "" || (len(a.Actions) == 0 && a.Kind != KindMQTT && a.Kind != KindProwlarr) {
			t.Errorf("incomplete schema entry %+v", a)
		}
		for _, act := range a.Actions {
			if act.Call == "" || len(act.Triggers) == 0 {
				t.Errorf("%s/%s lacks its call or triggers", a.Kind, act.Key)
			}
		}
	}
	for _, k := range []string{"sonarr", "radarr", "lidarr", "readarr", "plex", "jellyfin", "emby", "kodi", "homeassistant", "custom"} {
		if !kinds[k] {
			t.Errorf("app %s is missing", k)
		}
	}
}
