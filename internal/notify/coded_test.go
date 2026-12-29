package notify

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/store"
)

var codedNow = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

// codedEvents are the two events of GONZBD-327 as the app emits them.
func codedEvents() []activity.Event {
	return []activity.Event{
		SeedingGoalEvent("job1", "Cosmos.Laundromat", SeedGoalRatio, 2.014, 90, 25<<30),
		KillSwitchEvent(true, "interface_down", map[string]any{"interface": "wg0"}),
		KillSwitchEvent(false, "", nil),
	}
}

// TestNotifyEventsSeedingAndKillSwitch: both events are in the lists Settings shows (channels,
// webhooks, push), are accepted by a channel and a webhook, map from their activity types, and are
// delivered only to the channels that subscribe to them. Fails if an event key is missing from Events
// or from EventKey, or if a channel is notified without subscribing.
func TestNotifyEventsSeedingAndKillSwitch(t *testing.T) {
	for _, k := range []string{EventSeedingGoal, EventKillSwitch} {
		if !contains(Events, k) || !contains(WebhookEvents, k) {
			t.Errorf("%s is not listed in Events and WebhookEvents", k)
		}
		if EventKey(k) != k {
			t.Errorf("EventKey(%q) = %q", k, EventKey(k))
		}
		ch := Channel{Kind: KindWebhook, Name: "x", Events: []string{k}, Config: Config{URL: "https://h/x"}}
		if err := ch.Validate(); err != nil {
			t.Errorf("a channel cannot subscribe to %s: %v", k, err)
		}
		w := Webhook{Name: "w", URL: "https://h/x", Enabled: true, Events: []string{k}}
		if err := w.Validate(); err != nil {
			t.Errorf("a webhook cannot subscribe to %s: %v", k, err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repo, _ := newRepo(t)
	var mu sync.Mutex
	got := map[string][]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m Message
		_ = json.NewDecoder(r.Body).Decode(&m)
		mu.Lock()
		got[strings.TrimPrefix(r.URL.Path, "/")] = append(got[strings.TrimPrefix(r.URL.Path, "/")], m.Type)
		mu.Unlock()
	}))
	defer srv.Close()
	if err := repo.Replace(ctx, []Channel{
		{ID: "goal", Kind: KindWebhook, Name: "goal", Enabled: true, Events: []string{EventSeedingGoal}, Config: Config{URL: srv.URL + "/goal"}},
		{ID: "kill", Kind: KindWebhook, Name: "kill", Enabled: true, Events: []string{EventKillSwitch}, Config: Config{URL: srv.URL + "/kill"}},
		{ID: "both", Kind: KindWebhook, Name: "both", Enabled: true, Events: []string{EventSeedingGoal, EventKillSwitch}, Config: Config{URL: srv.URL + "/both"}},
		{ID: "off", Kind: KindWebhook, Name: "off", Enabled: false, Events: []string{EventSeedingGoal, EventKillSwitch}, Config: Config{URL: srv.URL + "/off"}},
		{ID: "none", Kind: KindWebhook, Name: "none", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: srv.URL + "/none"}},
	}); err != nil {
		t.Fatal(err)
	}
	d := NewDispatcher(Options{Repo: repo, Recorder: &noteRec{}})
	go func() { _ = d.Run(ctx) }()
	for _, e := range codedEvents()[:2] {
		e.At = codedNow
		d.Notify(e)
	}
	waitFor(t, "the deliveries", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got["goal"]) == 1 && len(got["kill"]) == 1 && len(got["both"]) == 2
	})
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if got["goal"][0] != EventSeedingGoal || got["kill"][0] != EventKillSwitch || len(got["off"]) != 0 || len(got["none"]) != 0 {
		t.Errorf("deliveries = %v", got)
	}
}

// TestEventActivityOnceAllChannels: each event is one entry in the activity log, however many
// channels it goes to, and every kind of channel (ntfy, webhook, Apprise, email, a chat provider,
// web push and a custom webhook) gets it, with words for the ones that need words. Fails if an entry
// is written twice or if a channel kind is sent an empty title.
func TestEventActivityOnceAllChannels(t *testing.T) {
	ctx := t.Context()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	act := activity.New(st)
	repo := NewRepo(st)

	var mu sync.Mutex
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := new(bytes.Buffer)
		_, _ = b.ReadFrom(r.Body)
		mu.Lock()
		bodies = append(bodies, r.URL.Path+" "+b.String())
		mu.Unlock()
	}))
	defer srv.Close()
	all := []string{EventSeedingGoal, EventKillSwitch}
	if err := repo.Replace(ctx, []Channel{
		{ID: "a", Kind: KindNtfy, Name: "ntfy", Enabled: true, Events: all, Config: Config{URL: srv.URL + "/ntfy", Topic: "t"}},
		{ID: "b", Kind: KindWebhook, Name: "hook", Enabled: true, Events: all, Config: Config{URL: srv.URL + "/hook"}},
		{ID: "c", Kind: KindApprise, Name: "apprise", Enabled: true, Events: all, Config: Config{URL: srv.URL + "/apprise"}},
	}); err != nil {
		t.Fatal(err)
	}
	d := NewDispatcher(Options{Repo: repo, Recorder: act})
	act.OnRecord(d.Notify)
	dctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { _ = d.Run(dctx) }()

	evs := codedEvents()
	for _, e := range evs {
		act.Note(ctx, e)
	}
	waitFor(t, "every channel to be sent every event", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(bodies) == 3*len(evs)
	})
	time.Sleep(50 * time.Millisecond)
	page, err := act.List(ctx, activity.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, e := range page.Events {
		if IsCoded(e.Type) {
			seen[e.Type+"/"+str(e.Params, "state")]++
		}
	}
	if seen["seeding.goal_reached/"] != 1 || seen["torrent.killswitch/down"] != 1 || seen["torrent.killswitch/up"] != 1 || len(seen) != 3 {
		t.Errorf("activity entries = %v, want each event once", seen)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, b := range bodies {
		switch {
		case strings.HasPrefix(b, "/hook "):
			var m Message
			if err := json.Unmarshal([]byte(strings.TrimPrefix(b, "/hook ")), &m); err != nil || m.Code == "" || len(m.Params) == 0 || m.Title != "" || m.Detail != "" {
				t.Errorf("a webhook channel gets the code and params, no words: %s", b)
			}
		case strings.HasPrefix(b, "/ntfy "):
			if !strings.Contains(b, `"title":"`) || strings.Contains(b, `"title":""`) {
				t.Errorf("ntfy got no title: %s", b)
			}
		case strings.HasPrefix(b, "/apprise "):
			if strings.Contains(b, `"title":""`) {
				t.Errorf("apprise got no title: %s", b)
			}
		}
	}

	// The other kinds go through the same Send and PushFor: email, a chat provider, push, and a custom webhook.
	cert, pool := trustServer(t)
	s := NewSender()
	s.TLS = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	f := newFakeSMTP(t, cert, false, false)
	mail := Channel{Kind: KindEmail, Config: Config{Host: "127.0.0.1", Port: f.port(), Security: SecNone, From: "gonzo@example.com", To: "a@example.com"}}
	m := MessageOf(evs[0])
	if err := s.Send(ctx, mail, m); err != nil {
		t.Fatal(err)
	}
	if msgs, _, _ := f.got(); len(msgs) != 1 || !strings.Contains(msgs[0], "Subject: [Gonzo] Cosmos.Laundromat reached its seeding goal") || !strings.Contains(msgs[0], "Ratio 2.01 reached.") {
		t.Errorf("email = %q", msgs)
	}
	for kind, p := range registry {
		if r := s.render(Texted(m)); r.Title == "" || r.Title == "gonzo" || p.Kind != kind {
			t.Errorf("provider %s would send %+v", kind, r)
		}
	}
	if pm := PushFor(m); pm.Title != "Cosmos.Laundromat reached its seeding goal" || pm.URL != "#/job/job1" {
		t.Errorf("push = %+v", pm)
	}
	pk := PushFor(MessageOf(evs[1]))
	if pk.Title != "Torrent network down: torrents are paused" || pk.Body != "Interface wg0 is down." {
		t.Errorf("push = %+v", pk)
	}
	pl := RenderPayload(Webhook{PayloadTemplate: `{"c":"{{code}}","t":"{{title}}"}`}, m, nil)
	if string(pl) != `{"c":"seeding.goal_reached","t":""}` {
		t.Errorf("custom webhook payload = %s", pl)
	}
}

// TestEventPayloadsCodesOnly: the activity entry, the notification message, the default webhook body
// and the log hold the code, ids and params and no sentence: no title, no detail. The English words are
// made only for the channels that need them. Fails if a title or detail is stored or sent for these
// events.
func TestEventPayloadsCodesOnly(t *testing.T) {
	for _, e := range codedEvents() {
		if e.Title != "" || e.Detail != "" {
			t.Errorf("%s: the activity entry has text: %q / %q", e.Type, e.Title, e.Detail)
		}
		m := MessageOf(e)
		if m.Title != "" || m.Detail != "" || m.Code != e.Type || len(m.Params) == 0 {
			t.Errorf("%s: message = %+v", e.Type, m)
		}
		for k, v := range m.Params {
			if s, ok := v.(string); ok && strings.Contains(s, " ") {
				t.Errorf("%s: param %s is a sentence: %q", e.Type, k, s)
			}
		}
		var body struct {
			Title  string         `json:"title"`
			Detail string         `json:"detail"`
			Code   string         `json:"code"`
			Params map[string]any `json:"params"`
		}
		if err := json.Unmarshal(RenderPayload(Webhook{}, m, nil), &body); err != nil || body.Title != "" || body.Detail != "" || body.Code != e.Type || len(body.Params) == 0 {
			t.Errorf("%s: webhook body = %+v, %v", e.Type, body, err)
		}
		if tx := Texted(m); tx.Title == "" {
			t.Errorf("%s: Texted made no title", e.Type)
		}
	}
	ge := codedEvents()[0]
	ge.At = time.Now()
	g := MessageOf(ge)
	if g.TargetType != "job" || g.TargetID != "job1" || g.Params["reason"] != SeedGoalRatio || g.Params["ratio"] != 2.01 {
		t.Errorf("seeding message = %+v", g)
	}
	k := MessageOf(codedEvents()[1])
	if k.Params["state"] != KillSwitchDown || k.Params["reason"] != "interface_down" || k.Params["interface"] != "wg0" {
		t.Errorf("kill switch message = %+v", k)
	}

	// The log keeps the code and params, so a re-send and the web app have them, and no text.
	ctx := t.Context()
	_, st := newRepo(t)
	l := NewLog(st)
	id, err := l.RecordEvent(ctx, g, "")
	if err != nil {
		t.Fatal(err)
	}
	back, ok, err := l.Event(ctx, id)
	if err != nil || !ok || back.Code != g.Code || back.Title != "" || back.Params["reason"] != SeedGoalRatio {
		t.Fatalf("logged = %+v, %v, %v", back, ok, err)
	}
	evs, _, err := l.Events(ctx, LogFilter{})
	if err != nil || len(evs) != 1 || evs[0].Code != g.Code || evs[0].Subject != "" || evs[0].Message != "" || evs[0].Params["reason"] != SeedGoalRatio {
		t.Fatalf("log events = %+v, %v", evs, err)
	}
}

// TestExistingEventPayloadsUnchanged: the webhook body and the message of every event that existed
// before GONZBD-327 are byte for byte what they were (testdata/existing_payloads.golden, written from
// the code before the change). Fails if a field is added to or removed from them.
func TestExistingEventPayloadsUnchanged(t *testing.T) {
	raw, err := os.ReadFile("testdata/existing_payloads.golden")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	n := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		parts := strings.SplitN(line, "\t", 3)
		want[parts[0]+" "+parts[1]] = parts[2]
		n++
	}
	if n != 26 {
		t.Fatalf("golden has %d lines", n)
	}
	for _, e := range WebhookEvents {
		if e == EventSeedingGoal || e == EventKillSwitch || e == EventDebridPremium || e == EventSourceDown { // coded since GONZBD-327/328
			continue
		}
		m, j := SampleMessage(e, codedNow)
		if got := string(RenderPayload(Webhook{}, m, j)); got != want["GOLD "+e] {
			t.Errorf("%s: webhook body changed:\n got %s\nwant %s", e, got, want["GOLD "+e])
		}
		b, _ := json.Marshal(m)
		if string(b) != want["GOLDM "+e] {
			t.Errorf("%s: message changed:\n got %s\nwant %s", e, b, want["GOLDM "+e])
		}
		// An activity entry of an existing type keeps its text and gets no code.
		if IsCoded(e) {
			t.Errorf("%s became coded", e)
		}
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
