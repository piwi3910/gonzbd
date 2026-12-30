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

// TestSourceDownChannelsAndActivity: source.down and source.up are one entry in the activity log however many
// channels it goes to, reaches a channel that subscribes to it with its code and params, and does not
// reach a channel that does not. Fails if the entry is written twice or an unsubscribed channel is sent.
func TestSourceDownChannelsAndActivity(t *testing.T) {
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
		{ID: "a", Kind: KindNtfy, Name: "ntfy", Enabled: true, Events: []string{EventSourceDown}, Config: Config{URL: srv.URL + "/ntfy", Topic: "t"}},
		{ID: "b", Kind: KindWebhook, Name: "hook", Enabled: true, Events: []string{EventSourceDown}, Config: Config{URL: srv.URL + "/hook"}},
		{ID: "c", Kind: KindWebhook, Name: "other", Enabled: true, Events: []string{EventQueueDone}, Config: Config{URL: srv.URL + "/other"}},
		{ID: "d", Kind: KindWebhook, Name: "off", Enabled: false, Events: []string{EventSourceDown}, Config: Config{URL: srv.URL + "/off"}},
	}); err != nil {
		t.Fatal(err)
	}
	d := NewDispatcher(Options{Repo: repo, Recorder: act})
	act.OnRecord(d.Notify)
	dctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { _ = d.Run(dctx) }()

	act.Note(ctx, SourceEvent(true, "debrid", "debrid:d1", "main", "token_refused"))
	act.Note(ctx, SourceEvent(false, "debrid", "debrid:d1", "main", ""))
	waitFor(t, "both subscribed channels to be sent both events", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(bodies) == 4
	})
	time.Sleep(100 * time.Millisecond)
	page, err := act.List(ctx, activity.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]int{}
	for _, e := range page.Events {
		n[e.Type]++
	}
	if n[TypeSourceDown] != 1 || n[TypeSourceUp] != 1 {
		t.Errorf("activity entries = %v, want each once", n)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 4 {
		t.Fatalf("sent %d messages: %q", len(bodies), bodies)
	}
	for _, b := range bodies {
		switch {
		case strings.HasPrefix(b, "/hook "):
			var m Message
			if err := json.Unmarshal([]byte(strings.TrimPrefix(b, "/hook ")), &m); err != nil || (m.Code != TypeSourceDown && m.Code != TypeSourceUp) || m.Title != "" || m.Params["id"] != "debrid:d1" || m.Params["kind"] != "debrid" {
				t.Errorf("webhook body = %s", b)
			}
		case strings.HasPrefix(b, "/ntfy "):
			if !strings.Contains(b, "Debrid account main is down") && !strings.Contains(b, "Debrid account main works again") {
				t.Errorf("ntfy body = %s", b)
			}
		default:
			t.Errorf("a channel that does not subscribe was sent %s", b)
		}
	}
}

// TestSourceEventCodeOnly: the source events carry the kind, id, name and reason code as params and no
// sentence; the English words are made for the channels that need them. Fails if a title or detail is stored.
func TestSourceEventCodeOnly(t *testing.T) {
	down := SourceEvent(true, "remote", "remote:r1", "Seedbox", "unreachable")
	up := SourceEvent(false, "remote", "remote:r1", "Seedbox", "")
	for _, e := range []activity.Event{down, up} {
		m := MessageOf(e)
		if e.Title != "" || e.Detail != "" || m.Code != e.Type || m.Title != "" || m.TargetType != "source" || m.TargetID != "remote:r1" || EventKey(e.Type) != EventSourceDown {
			t.Fatalf("entry = %+v message = %+v", e, m)
		}
	}
	if x := Texted(MessageOf(down)); x.Title != "Remote source Seedbox is down" || x.Detail != "The source cannot be reached." {
		t.Errorf("down text = %q / %q", x.Title, x.Detail)
	}
	if x := Texted(MessageOf(up)); x.Title != "Remote source Seedbox works again" {
		t.Errorf("up text = %q", x.Title)
	}
	if _, has := up.Params["reason"]; has || down.Level != activity.LevelWarn {
		t.Errorf("params %v level %s", up.Params, down.Level)
	}
}
