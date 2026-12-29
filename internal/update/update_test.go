package update

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/notify"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type fixture struct {
	sets *settings.Store
	st   *store.Store
	clk  *clock
	hits atomic.Int32
	ua   atomic.Value
	srv  *httptest.Server
	tag  atomic.Value
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "u.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	f := &fixture{st: st, sets: settings.New(st), clk: &clock{t: time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)}}
	f.tag.Store("v1.4.0")
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		f.ua.Store(r.UserAgent())
		if len(r.Header.Values("Authorization"))+len(r.Header.Values("Cookie")) != 0 {
			http.Error(w, "identifying header", http.StatusTeapot)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": f.tag.Load(), "html_url": "https://github.com/piwi3910/gonzo/releases/tag/" + f.tag.Load().(string)})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fixture) checker(version string, notifyFn func(context.Context, Release)) *Checker {
	return New(Options{Settings: f.sets, Version: version, URL: f.srv.URL, Now: f.clk.now, Notify: notifyFn})
}

// TestUpdateCheckOptIn covers GONZBD-154.2 (the check).
// Fails if: the check asks the release server before an admin turned it on,
// runs more than once a day, sends anything but "gonzo/<version>" as its
// identity, reports a release that is not newer, or a failing server makes
// the check retry before the day is over or raise an error.
func TestUpdateCheckOptIn(t *testing.T) {
	ctx := t.Context()
	f := newFixture(t)
	c := f.checker("1.2.0", nil)

	if ran, err := c.CheckIfDue(ctx); err != nil || ran || f.hits.Load() != 0 {
		t.Fatalf("with the check off: ran=%v err=%v hits=%d, want no request", ran, err, f.hits.Load())
	}
	if st, _ := c.Status(ctx); st.Enabled || st.Newer {
		t.Fatalf("status before opt-in = %+v, want off", st)
	}

	if err := f.sets.Set(ctx, settings.KeyUpdateCheck, "true"); err != nil {
		t.Fatal(err)
	}
	if ran, err := c.CheckIfDue(ctx); err != nil || !ran || f.hits.Load() != 1 {
		t.Fatalf("first check: ran=%v err=%v hits=%d, want one request", ran, err, f.hits.Load())
	}
	if ua := f.ua.Load(); ua != "gonzo/1.2.0" {
		t.Errorf("User-Agent = %v, want gonzo/1.2.0", ua)
	}
	st, err := c.Status(ctx)
	if err != nil || !st.Enabled || !st.Newer || st.Latest != "1.4.0" || !st.OK || st.CheckedAt == nil {
		t.Fatalf("status = %+v (%v), want a newer 1.4.0", st, err)
	}

	f.clk.add(23 * time.Hour)
	if ran, _ := c.CheckIfDue(ctx); ran || f.hits.Load() != 1 {
		t.Fatalf("23 hours later: ran=%v hits=%d, want no second request", ran, f.hits.Load())
	}
	f.clk.add(2 * time.Hour)
	f.tag.Store("v1.2.0")
	if ran, _ := c.CheckIfDue(ctx); !ran || f.hits.Load() != 2 {
		t.Fatalf("a day later: ran=%v hits=%d, want the second request", ran, f.hits.Load())
	}
	if st, _ := c.Status(ctx); st.Newer {
		t.Errorf("the same version reported as newer: %+v", st)
	}

	// A failing server is quiet and is not retried before the day is over.
	f.srv.Close()
	f.clk.add(25 * time.Hour)
	ran, err := c.CheckIfDue(ctx)
	if err != nil || !ran {
		t.Fatalf("failing server: ran=%v err=%v, want a quiet attempt", ran, err)
	}
	if st, _ := c.Status(ctx); st.OK {
		t.Errorf("status after a failure = %+v, want ok=false", st)
	}
	f.clk.add(time.Hour)
	if ran, _ := c.CheckIfDue(ctx); ran {
		t.Error("the check retried an hour after a failure")
	}

	// Turning it off stops it and hides the newer release.
	if err := f.sets.Set(ctx, settings.KeyUpdateCheck, "false"); err != nil {
		t.Fatal(err)
	}
	f.clk.add(48 * time.Hour)
	if ran, _ := c.CheckIfDue(ctx); ran {
		t.Error("the check ran while off")
	}
}

func TestNewer(t *testing.T) {
	for _, tc := range []struct {
		release, running string
		want             bool
	}{
		{"1.4.0", "1.2.0", true},
		{"v1.10.0", "1.9.9", true},
		{"1.2.0", "1.2.0", false},
		{"1.2.0", "1.3.0", false},
		{"1.2.0", "1.2.0-rc.1", true},
		{"1.2.0", "v1.2.0-5-gabc1234", false}, // built after the tag
		{"1.2.1", "v1.2.0-5-gabc1234", true},
		{"1.2.0", "dev", false},
		{"nonsense", "1.0.0", false},
	} {
		if got := Newer(tc.release, tc.running); got != tc.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", tc.release, tc.running, got, tc.want)
		}
	}
}

// TestUpdateAvailableEvent covers GONZBD-154.2 (the event).
// Fails if: a newer release does not reach a channel subscribed to
// update.available, it is sent again at the next check, a channel that did
// not subscribe receives it, or a release that is not newer is announced.
func TestUpdateAvailableEvent(t *testing.T) {
	ctx := t.Context()
	f := newFixture(t)
	var got, other atomic.Int32
	var lastBody atomic.Value
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		lastBody.Store(b)
		got.Add(1) // after the body is stored: the test reads the body once it sees the count
		w.WriteHeader(http.StatusNoContent)
	}))
	defer hook.Close()
	bystander := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		other.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer bystander.Close()

	repo := notify.NewRepo(f.st)
	if err := repo.Replace(ctx, []notify.Channel{
		{ID: "a", Kind: notify.KindWebhook, Name: "A", Enabled: true, Events: []string{notify.EventUpdateAvailable}, Config: notify.Config{URL: hook.URL}},
		{ID: "b", Kind: notify.KindWebhook, Name: "B", Enabled: true, Events: []string{notify.EventJobFailed}, Config: notify.Config{URL: bystander.URL}},
	}); err != nil {
		t.Fatal(err)
	}
	act := activity.New(f.st)
	disp := notify.NewDispatcher(notify.Options{Repo: repo, Recorder: act})
	act.OnRecord(disp.Notify)
	go func() { _ = disp.Run(ctx) }()
	if err := f.sets.Set(ctx, settings.KeyUpdateCheck, "true"); err != nil {
		t.Fatal(err)
	}

	c := f.checker("1.2.0", func(ctx context.Context, r Release) {
		act.Note(ctx, activity.Event{Type: "update.available", Source: activity.SourceSettings, Level: activity.LevelInfo, Title: "Gonzo " + r.Version + " is available", Detail: r.URL})
	})
	if _, err := c.CheckIfDue(ctx); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for got.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got.Load() != 1 {
		t.Fatalf("subscribed channel got %d deliveries, want 1", got.Load())
	}
	if b, _ := lastBody.Load().(map[string]any); b["event"] != "update.available" {
		t.Errorf("delivered payload = %v, want event update.available", b)
	}

	// The next day's check finds the same release: not announced again.
	f.clk.add(25 * time.Hour)
	if _, err := c.CheckIfDue(ctx); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if got.Load() != 1 || other.Load() != 0 {
		t.Fatalf("after the repeat check: subscribed=%d bystander=%d, want 1 and 0", got.Load(), other.Load())
	}

	// A newer one is announced.
	f.tag.Store("v1.5.0")
	f.clk.add(25 * time.Hour)
	if _, err := c.CheckIfDue(ctx); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(5 * time.Second)
	for got.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got.Load() != 2 {
		t.Fatalf("after a newer release: %d deliveries, want 2", got.Load())
	}
}
