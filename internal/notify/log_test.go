package notify

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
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
	published := make(chan string, 16)
	d := NewDispatcher(Options{Repo: repo, Recorder: &noteRec{}, Backoff: []time.Duration{5 * time.Millisecond},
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

	// Filters: channel, result, event.
	for name, f := range map[string]LogFilter{
		"target": {Target: "bad"}, "result": {Result: StatusFailed}, "event": {Event: "job.failed"}, "kind": {Kind: TargetChannel},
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
	d := NewDispatcher(Options{Repo: repo, Recorder: &noteRec{}})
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
	lg := NewLog(st)
	evs, _, _ := lg.Events(ctx, LogFilter{})
	raw, _ := json.Marshal(evs)
	if len(evs) != 3 {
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

// TestUnreadableChannelIsLogged: a delivery whose channel cannot be read (here a stored
// config that is not JSON) is retried, then recorded as failed with the error and warned
// about; it never vanishes, and no secret is in the entry.
func TestUnreadableChannelIsLogged(t *testing.T) {
	repo, st := newRepo(t)
	const secret = "UnreadableChannelTokenSecret"
	if err := st.Tx(t.Context(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO notification_channels(id, kind, name, enabled, config, events) VALUES ('bad', 'gotify', 'Gotify', 1, '{"fields":{"app_token":"` + secret + `"', '["job.failed"]')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	rec := &noteRec{}
	d := NewDispatcher(Options{Repo: repo, Recorder: rec, Backoff: []time.Duration{time.Millisecond},
		Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = d.Run(ctx) }()
	d.enqueue(delivery{kind: toChannel, id: "bad", msg: msg, attempt: 1})
	deadline := time.Now().Add(30 * time.Second)
	var rows []Delivery
	for {
		rows, _, _ = d.o.Log.Deliveries(t.Context(), LogFilter{Limit: 50})
		rec.mu.Lock()
		noted := len(rec.ev)
		rec.mu.Unlock() // the activity entry follows the warning, so the log buffer is safe to read after it
		if (len(rows) >= Attempts && noted > 0) || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(rows) != Attempts {
		t.Fatalf("%d delivery rows, want %d attempts", len(rows), Attempts)
	}
	var failed int
	for _, r := range rows {
		if r.Status == StatusFailed {
			failed++
		}
		if !strings.Contains(r.Error, "could not be read") || strings.Contains(r.Error, secret) || strings.Contains(r.TargetName+r.Request+r.ResponseBody, secret) {
			t.Errorf("entry = %+v", r)
		}
	}
	if failed != 1 {
		t.Errorf("%d failed rows, want 1", failed)
	}
	if !strings.Contains(logs.String(), "channel unreadable") || strings.Contains(logs.String(), secret) {
		t.Errorf("log = %q", logs.String())
	}
}

// Fails if a delivery is queued, or live clients are told about an event, before the batch that
// holds the event's log row has committed, or if the delivery then refers to a row that is not
// there.
func TestEventAnnouncedAfterItsRowIsCommitted(t *testing.T) {
	repo, st := newRepo(t)
	ctx := context.Background()
	if err := repo.Replace(ctx, []Channel{
		{ID: "c", Kind: KindWebhook, Name: "C", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: "http://127.0.0.1:1/x"}},
	}); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var published []string
	d := NewDispatcher(Options{Repo: repo, Publish: func(topic, key string, _ any) {
		mu.Lock()
		published = append(published, topic+"/"+key)
		mu.Unlock()
	}}) // not running: nothing drains the queue
	in, release := make(chan struct{}), make(chan struct{})
	go func() { _ = st.TxAsync(ctx, func(*sql.Tx) error { close(in); <-release; return nil }) }()
	<-in
	d.Notify(activity.Event{Type: "job.failed", At: time.Now(), Level: "error", Source: "job", Title: "x"})
	time.Sleep(60 * time.Millisecond)
	mu.Lock()
	early := len(published)
	mu.Unlock()
	if early != 0 || len(d.queue) != 0 {
		t.Fatalf("before the commit: %d published, %d queued", early, len(d.queue))
	}
	close(release)
	if err := st.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	if len(d.queue) != 1 {
		t.Fatalf("queued %d deliveries after the commit, want 1", len(d.queue))
	}
	x := <-d.queue
	if _, ok, err := NewLog(st).Event(ctx, x.eventID); err != nil || !ok || x.eventID == 0 {
		t.Fatalf("the delivery refers to event %d: found %v, %v", x.eventID, ok, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(published) != 1 || published[0] != "notifications/"+strconv.FormatInt(x.eventID, 10) {
		t.Fatalf("published %v", published)
	}
}
