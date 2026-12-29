package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/store"
)

func debridEvents() (ending, ended activity.Event) {
	end := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	return DebridPremiumEvent("deb_1", "main", "torbox", end, 3, false), DebridPremiumEvent("deb_1", "main", "torbox", end, -1, true)
}

// TestDebridExpiryEventCodeOnly: the expiry event carries the account id, the service and the end
// date as params and no English text anywhere it is stored or sent as a default body; the words are
// made only for channels that need them. Fails if a title or detail is stored or a param is missing.
func TestDebridExpiryEventCodeOnly(t *testing.T) {
	ending, ended := debridEvents()
	for _, e := range []activity.Event{ending, ended} {
		if e.Title != "" || e.Detail != "" || e.Type != EventDebridPremium {
			t.Fatalf("entry = %+v", e)
		}
		m := MessageOf(e)
		if m.Code != EventDebridPremium || m.Title != "" || m.Detail != "" || m.TargetType != "debrid_account" || m.TargetID != "deb_1" {
			t.Fatalf("message = %+v", m)
		}
		if m.Params["account_id"] != "deb_1" || m.Params["service"] != "torbox" || m.Params["expires_at"] != "2030-01-01T00:00:00Z" {
			t.Fatalf("params = %+v", m.Params)
		}
	}
	if x := Texted(MessageOf(ending)); x.Title != "main: the premium ends in 3 days" || !strings.Contains(x.Detail, "TorBox account main, premium until 2030-01-01") {
		t.Errorf("English text = %q / %q", x.Title, x.Detail)
	}
	if x := Texted(MessageOf(ended)); x.Title != "main: the premium has ended" {
		t.Errorf("English text of the end = %q", x.Title)
	}
	if ending.Level != activity.LevelWarn || ended.Level != activity.LevelError {
		t.Errorf("levels = %s, %s", ending.Level, ended.Level)
	}
}

// TestDebridExpiryChannelsAndActivity: the expiry event is one entry in the activity log however many
// channels it goes to, reaches a channel that subscribes to it with its code and params, and does not
// reach a channel that does not. Fails if the entry is written twice or an unsubscribed channel is sent.
func TestDebridExpiryChannelsAndActivity(t *testing.T) {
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
	if err := repo.Replace(ctx, []Channel{
		{ID: "a", Kind: KindNtfy, Name: "ntfy", Enabled: true, Events: []string{EventDebridPremium}, Config: Config{URL: srv.URL + "/ntfy", Topic: "t"}},
		{ID: "b", Kind: KindWebhook, Name: "hook", Enabled: true, Events: []string{EventDebridPremium}, Config: Config{URL: srv.URL + "/hook"}},
		{ID: "c", Kind: KindWebhook, Name: "other", Enabled: true, Events: []string{EventQueueDone}, Config: Config{URL: srv.URL + "/other"}},
		{ID: "d", Kind: KindWebhook, Name: "off", Enabled: false, Events: []string{EventDebridPremium}, Config: Config{URL: srv.URL + "/off"}},
	}); err != nil {
		t.Fatal(err)
	}
	d := NewDispatcher(Options{Repo: repo, Recorder: act})
	act.OnRecord(d.Notify)
	dctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { _ = d.Run(dctx) }()

	ending, _ := debridEvents()
	act.Note(ctx, ending)
	waitFor(t, "both subscribed channels to be sent the event", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(bodies) == 2
	})
	time.Sleep(100 * time.Millisecond)
	page, err := act.List(ctx, activity.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range page.Events {
		if e.Type == EventDebridPremium {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d activity entries, want 1", n)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 2 {
		t.Fatalf("sent to %d channels: %q", len(bodies), bodies)
	}
	for _, b := range bodies {
		switch {
		case strings.HasPrefix(b, "/hook "):
			var m Message
			if err := json.Unmarshal([]byte(strings.TrimPrefix(b, "/hook ")), &m); err != nil || m.Code != EventDebridPremium || m.Title != "" || m.Params["account_id"] != "deb_1" {
				t.Errorf("webhook body = %s", b)
			}
		case strings.HasPrefix(b, "/ntfy "):
			if !strings.Contains(b, "the premium ends in 3 days") {
				t.Errorf("ntfy body = %s", b)
			}
		default:
			t.Errorf("a channel that does not subscribe was sent %s", b)
		}
	}
}
