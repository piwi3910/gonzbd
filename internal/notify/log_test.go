package notify

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
)

// TestNotificationLogRecordsDeliveries covers GONZBD-207.
// Fails if an event that fired is not in the log once, or a delivery attempt
// is missing its channel name, type, result, error or a retry row, or a
// webhook skipped by its category filter is not recorded as skipped, or a
// re-send of a failed delivery does not add an attempt to the same event.
func TestNotificationLogRecordsDeliveries(t *testing.T) {
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer good.Close()
	var broken bool
	flaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if broken {
			w.WriteHeader(500)
			_, _ = io.WriteString(w, "boom")
			return
		}
		w.WriteHeader(204)
	}))
	defer flaky.Close()
	broken = true

	repo, st := newRepo(t)
	hooks := NewWebhookRepo(st)
	published := make(chan string, 16)
	d := NewDispatcher(Options{Repo: repo, Webhooks: hooks, Recorder: &noteRec{}, Backoff: []time.Duration{5 * time.Millisecond},
		Job: func(_ context.Context, id string) (JobInfo, bool) {
			return JobInfo{ID: id, Name: "Elephants.Dream", Category: "tv"}, true
		},
		Publish: func(topic, key string, _ any) { published <- topic + "/" + key }})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = d.Run(ctx) }()

	if err := repo.Replace(ctx, []Channel{
		{ID: "ok", Kind: "discord", Name: "Discord main", Enabled: true, Events: []string{"job.failed"}, Config: Config{Fields: map[string]string{"webhook_url": good.URL + "/api/webhooks/1/TOKEN"}}},
		{ID: "bad", Kind: "gotify", Name: "Gotify", Enabled: true, Events: []string{"job.failed"}, Config: Config{Fields: map[string]string{"url": flaky.URL, "app_token": "gotifysecret"}}},
		{ID: "other", Kind: "slack", Name: "Slack", Enabled: true, Events: []string{"job.completed"}, Config: Config{Fields: map[string]string{"webhook_url": good.URL + "/s"}}},
	}); err != nil {
		t.Fatal(err)
	}
	saveHook(t, hooks, Webhook{ID: "wh", Name: "Movies only", URL: good.URL + "/hook", Method: "POST", Events: []string{"job.failed"}, Categories: []string{"movies"}})

	d.Notify(activity.Event{Type: "job.failed", At: time.Now(), Level: "error", Source: "job", Title: "Elephants.Dream failed", Detail: "Verify: 1.7% short", TargetType: "job", TargetID: "j1"})
	select {
	case k := <-published:
		if !strings.HasPrefix(k, "notifications/") {
			t.Fatalf("published %q", k)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no live event")
	}
	lg := NewLog(st)
	waitFor(t, "the failing channel to give up", func() bool {
		evs, _, _ := lg.Events(ctx, LogFilter{Result: StatusFailed})
		return len(evs) == 1
	})
	evs, _, err := lg.Events(ctx, LogFilter{})
	if err != nil || len(evs) != 1 {
		t.Fatalf("events = %d, %v; want the one that fired", len(evs), err)
	}
	e := evs[0]
	if e.Type != "job.failed" || e.Subject != "Elephants.Dream" || e.Message != "Verify: 1.7% short" || e.Level != "error" {
		t.Errorf("event = %+v", e)
	}
	by := map[string][]Delivery{}
	for _, dl := range e.Deliveries {
		by[dl.TargetName] = append(by[dl.TargetName], dl)
	}
	if len(by["Slack"]) != 0 {
		t.Errorf("a channel not subscribed to the event has deliveries: %+v", by["Slack"])
	}
	if g := by["Discord main"]; len(g) != 1 || g[0].Status != StatusOK || g[0].Method != "discord" || g[0].Kind != TargetChannel || g[0].HTTPMethod != "POST" || g[0].ResponseCode != 204 {
		t.Errorf("discord = %+v", g)
	}
	g := by["Gotify"]
	if len(g) != Attempts || g[0].Status != StatusRetrying || g[len(g)-1].Status != StatusFailed || g[0].Attempt != 1 || g[len(g)-1].Attempt != Attempts ||
		g[0].ResponseCode != 500 || !strings.Contains(g[0].Error, "500") || g[0].Method != "gotify" {
		t.Errorf("gotify = %+v", g)
	}
	if w := by["Movies only"]; len(w) != 1 || w[0].Status != StatusSkipped || w[0].Reason == "" || w[0].Method != "webhook" || w[0].Kind != TargetWebhook {
		t.Errorf("webhook = %+v", w)
	}

	// Filters: channel, result, event.
	for name, f := range map[string]LogFilter{
		"target": {Target: "bad"}, "result": {Result: StatusSkipped}, "event": {Event: "job.failed"}, "kind": {Kind: TargetWebhook},
	} {
		if got, _, _ := lg.Events(ctx, f); len(got) != 1 {
			t.Errorf("filter %s: %d events", name, len(got))
		}
	}
	for name, f := range map[string]LogFilter{"event": {Event: "disk.low"}, "target": {Target: "nobody"}, "result": {Result: "retrying", Target: "ok"}} {
		if got, _, _ := lg.Events(ctx, f); len(got) != 0 {
			t.Errorf("filter %s: %d events, want none", name, len(got))
		}
	}

	// Re-send the failed delivery once the endpoint works again: a new
	// attempt of the same event; a delivery that did not fail cannot be re-sent.
	broken = false
	if _, err := d.Resend(ctx, g[len(g)-1].ID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the re-send", func() bool {
		evs, _, _ := lg.Events(ctx, LogFilter{Target: "bad", Result: StatusOK})
		return len(evs) == 1
	})
	if _, err := d.Resend(ctx, by["Discord main"][0].ID); !errors.Is(err, ErrNotResendable) {
		t.Errorf("re-send of a sent delivery: %v", err)
	}
	if found, err := d.Resend(ctx, 99999); found || err != nil {
		t.Errorf("re-send of nothing: %v %v", found, err)
	}
	if evs, _, _ = lg.Events(ctx, LogFilter{}); len(evs) != 1 {
		t.Errorf("the re-send made %d events, want it on the same one", len(evs))
	}

	// A test message is logged as an event of type test; newest first, paged.
	if err := d.Test(ctx, Channel{ID: "ok", Kind: "discord", Name: "Discord main", Config: Config{Fields: map[string]string{"webhook_url": good.URL + "/api/webhooks/1/TOKEN"}}}); err != nil {
		t.Fatal(err)
	}
	page, next, _ := lg.Events(ctx, LogFilter{Limit: 1})
	if len(page) != 1 || page[0].Type != "test" || next == 0 {
		t.Fatalf("page 1 = %+v next=%d", page, next)
	}
	page, next, _ = lg.Events(ctx, LogFilter{Limit: 1, Before: next})
	if len(page) != 1 || page[0].Type != "job.failed" || next != 0 {
		t.Fatalf("page 2 = %+v next=%d", page, next)
	}
}

// TestNotificationLogRedacted covers GONZBD-207.
// Fails if a token, a secret URL path, a query parameter or a secret in a
// request body or an echoed response reaches the log, whichever way it was
// recorded.
func TestNotificationLogRedacted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(400)
		_, _ = io.WriteString(w, "bad request "+r.URL.String()+" "+string(b)) //nolint:gosec // a test server echoing the request into a plain-text answer
	}))
	defer srv.Close()
	repo, st := newRepo(t)
	hooks := NewWebhookRepo(st)
	d := NewDispatcher(Options{Repo: repo, Webhooks: hooks, Recorder: &noteRec{}})
	ctx := t.Context()
	secrets := []string{"DiscordSecretToken", "gotifysecretvalue", "hooksecretvalue", "queryTokenValue", "hookqueryvalue123"}
	chs := []Channel{
		{ID: "a", Kind: "discord", Name: "A", Config: Config{Fields: map[string]string{"webhook_url": srv.URL + "/api/webhooks/1000000000000000/DiscordSecretToken?wait=true"}}},
		{ID: "b", Kind: "gotify", Name: "B", Config: Config{Fields: map[string]string{"url": srv.URL, "app_token": "gotifysecretvalue"}}},
		{ID: "c", Kind: "webhook", Name: "C", Config: Config{URL: srv.URL + "/in?token=queryTokenValue", Secret: "hooksecretvalue"}},
	}
	for _, c := range chs {
		_ = d.Test(ctx, c) // fails: the endpoint refuses
	}
	saveHook(t, hooks, Webhook{ID: "h", Name: "H", URL: srv.URL + "/x/Segment0Segment0Segment0?ref=hookqueryvalue123", Method: "POST", Events: []string{"job.failed"}, SigningSecret: "hooksecretvalue"})
	w, _, _ := hooks.Get(ctx, "h")
	if _, err := d.TestWebhook(ctx, w); err != nil {
		t.Fatal(err)
	}
	lg := NewLog(st)
	evs, _, _ := lg.Events(ctx, LogFilter{})
	raw, _ := json.Marshal(evs)
	if len(evs) != 4 {
		t.Fatalf("%d events: %s", len(evs), raw)
	}
	for _, s := range append(secrets, "Segment0Segment0Segment0", "1000000000000000") {
		if strings.Contains(string(raw), s) {
			t.Errorf("the log carries %q: %s", s, raw)
		}
	}
	if !strings.Contains(string(raw), "127.0.0.1") {
		t.Errorf("the log has no target host: %s", raw)
	}
	for _, c := range []struct{ raw, want string }{
		{"https://discord.com/api/webhooks/1000000000000000/tok100000000000000078?wait=1", "discord.com/api/webhooks/…/…"},
		{"https://user:pw@hooks.example.com/hook?key=abc", "hooks.example.com/hook"},
		{"https://api.telegram.org/bot123456:ABCDEFGHIJKLMNOPQRSTUV/sendMessage", "api.telegram.org/…/sendMessage"},
	} {
		if got := SafeTarget(c.raw, []string{"123456:ABCDEFGHIJKLMNOPQRSTUV"}); got != c.want {
			t.Errorf("SafeTarget(%s) = %s, want %s", c.raw, got, c.want)
		}
	}
}

// TestNotificationLogPruned covers GONZBD-207.
// Fails if events older than the retention days, or beyond the retention
// count, stay in the log, or their deliveries outlive them, or a newer entry
// is removed, or an out-of-range retention is accepted.
func TestNotificationLogPruned(t *testing.T) {
	_, st := newRepo(t)
	lg := NewLog(st)
	lg.prunedAt = time.Now() // old events are added on purpose; only Prune removes them
	ctx := t.Context()
	now := time.Now()
	add := func(at time.Time, title string) int64 {
		id, err := lg.RecordEvent(ctx, Message{Type: "job.failed", At: at, Level: "error", Title: title}, title)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lg.AddDelivery(ctx, Delivery{EventID: id, Kind: TargetChannel, TargetID: "c", TargetName: "C", Method: "discord", Status: StatusOK, Event: "job.failed", At: at}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	add(now.AddDate(0, 0, -40), "old")
	add(now.AddDate(0, 0, -31), "old 2")
	add(now.AddDate(0, 0, -29), "recent")
	for i := range 150 {
		add(now.Add(-time.Duration(i)*time.Minute), "n")
	}
	if err := lg.Prune(ctx, now); err != nil {
		t.Fatal(err)
	}
	evs, _, _ := lg.Events(ctx, LogFilter{Limit: 200})
	if len(evs) != 151 {
		t.Fatalf("%d events after the age prune, want 151", len(evs))
	}
	for _, e := range evs {
		if strings.HasPrefix(e.Subject, "old") {
			t.Errorf("%q outlived the retention", e.Subject)
		}
	}
	if err := lg.SetRetention(ctx, Retention{Days: 30, Rows: 100}); err != nil {
		t.Fatal(err)
	}
	evs, _, _ = lg.Events(ctx, LogFilter{Limit: 200})
	if len(evs) != 100 || evs[0].Subject != "n" {
		t.Fatalf("%d events after the count prune, want the newest 100", len(evs))
	}
	var orphans int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM notification_deliveries WHERE event_id NOT IN (SELECT id FROM notification_events)`).Scan(&orphans); err != nil || orphans != 0 {
		t.Errorf("%d deliveries outlived their event (%v)", orphans, err)
	}
	var total int
	_ = st.Read().QueryRow(`SELECT COUNT(*) FROM notification_deliveries`).Scan(&total)
	if total != 100 {
		t.Errorf("%d deliveries, want 100", total)
	}
	if r := lg.Retention(ctx); r.Days != 30 || r.Rows != 100 {
		t.Errorf("retention = %+v", r)
	}
	for _, bad := range []Retention{{Days: 0, Rows: 1000}, {Days: 30, Rows: 10}, {Days: 9999, Rows: 1000}, {Days: 30, Rows: MaxLogRows + 1}} {
		if lg.SetRetention(ctx, bad) == nil {
			t.Errorf("retention %+v accepted", bad)
		}
	}
}

// TestWebhookHistory covers GONZBD-207.
// Fails if a webhook fire does not record the method, the status, the
// duration, the attempt number with its retries, the signature flag, or if the
// target or the body preview shows a secret, or the filters or paging of the
// history do not select what they name.
func TestWebhookHistory(t *testing.T) {
	var fail bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail {
			w.WriteHeader(503)
			_, _ = io.WriteString(w, "down for "+r.Header.Get("X-Api-Key")) //nolint:gosec // a test server echoing a header into a plain-text answer
			return
		}
		w.WriteHeader(200)
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()
	hooks, d, _, ctx := newHooks(t)
	a := saveHook(t, hooks, Webhook{Name: "Signed", URL: srv.URL + "/in/Zx9Zx9Zx9Zx9Zx9Zx9Zx9?token=querysecretvalue", Method: "POST",
		Events: []string{"job.completed", "job.failed"}, SigningSecret: "signsecretvalue", Headers: map[string]string{"X-Api-Key": "headersecretvalue"}})
	b := saveHook(t, hooks, Webhook{Name: "Other", URL: srv.URL + "/other", Method: "GET", Events: []string{"job.completed"}})
	st := hooks.st
	lg := NewLog(st)

	d.Notify(activity.Event{Type: "job.completed", At: time.Now(), Level: "success", Source: "job", Title: "A completed", TargetType: "job", TargetID: "j-movie"})
	waitFor(t, "two deliveries", func() bool {
		ds, _, _ := lg.Deliveries(ctx, LogFilter{Kind: TargetWebhook})
		return len(ds) == 2
	})
	fail = true
	d.Notify(activity.Event{Type: "job.failed", At: time.Now(), Level: "error", Source: "job", Title: "B failed", TargetType: "job", TargetID: "j-tv"})
	waitFor(t, "the retries to end", func() bool {
		ds, _, _ := lg.Deliveries(ctx, LogFilter{Kind: TargetWebhook, Result: StatusFailed})
		return len(ds) > 0
	})

	ds, _, err := lg.Deliveries(ctx, LogFilter{Target: a.ID, Event: "job.completed"})
	if err != nil || len(ds) != 1 {
		t.Fatalf("deliveries = %+v, %v", ds, err)
	}
	g := ds[0]
	if g.HTTPMethod != "POST" || g.Status != StatusOK || g.ResponseCode != 200 || g.Attempt != 1 || !g.Signed || g.TargetName != "Signed" || g.Kind != TargetWebhook ||
		g.Event != "job.completed" || g.EventID == 0 || g.ResponseBody != `{"ok":true}` || g.DurationMS < 0 {
		t.Errorf("a fire = %+v", g)
	}
	if !strings.HasSuffix(g.Target, "/in/…") || strings.Contains(g.Target, "?") || !strings.Contains(g.Request, `"event":"job.completed"`) {
		t.Errorf("target %q request %q", g.Target, g.Request)
	}
	gets, _, _ := lg.Deliveries(ctx, LogFilter{Target: b.ID})
	if len(gets) != 1 || gets[0].HTTPMethod != "GET" || gets[0].Signed {
		t.Errorf("get webhook = %+v", gets)
	}
	failed, _, _ := lg.Deliveries(ctx, LogFilter{Target: a.ID, Event: "job.failed"})
	if len(failed) < 3 || failed[0].Status == StatusOK || failed[len(failed)-1].Attempt != 1 || failed[0].Attempt != len(failed) ||
		failed[len(failed)-1].Status != StatusRetrying || failed[0].ResponseCode != 503 {
		t.Errorf("retries = %+v", failed)
	}
	if r, _, _ := lg.Deliveries(ctx, LogFilter{Kind: TargetWebhook, Result: StatusRetrying}); len(r) == 0 {
		t.Error("the result filter finds no retrying attempt")
	}
	raw, _ := json.Marshal([]any{ds, gets, failed})
	for _, s := range []string{"signsecretvalue", "querysecretvalue", "headersecretvalue", "Zx9Zx9Zx9Zx9Zx9Zx9Zx9"} {
		if strings.Contains(string(raw), s) {
			t.Errorf("the history carries %q", s)
		}
	}
	// Paging: newest first, a cursor to the next page.
	all, _, _ := lg.Deliveries(ctx, LogFilter{Kind: TargetWebhook})
	p1, next, _ := lg.Deliveries(ctx, LogFilter{Kind: TargetWebhook, Limit: 2})
	p2, _, _ := lg.Deliveries(ctx, LogFilter{Kind: TargetWebhook, Limit: 2, Before: next})
	if len(p1) != 2 || next != p1[1].ID || len(p2) == 0 || p2[0].ID != all[2].ID || all[0].ID <= all[1].ID {
		t.Errorf("paging: %d %d next=%d", len(p1), len(p2), next)
	}
}
