package notify

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/webpush"
)

func TestPushQuietHours(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 12, h, m, 0, 0, time.UTC) }
	s := PushSettings{QuietStart: "23:00", QuietEnd: "07:00", TZ: "UTC"}
	for _, c := range []struct {
		h, m  int
		quiet bool
	}{{22, 59, false}, {23, 0, true}, {3, 30, true}, {6, 59, true}, {7, 0, false}, {12, 0, false}} {
		if got := s.Quiet(at(c.h, c.m)); got != c.quiet {
			t.Errorf("%02d:%02d quiet = %v, want %v", c.h, c.m, got, c.quiet)
		}
	}
	day := PushSettings{QuietStart: "09:00", QuietEnd: "17:00", TZ: "UTC"}
	if !day.Quiet(at(12, 0)) || day.Quiet(at(8, 0)) {
		t.Error("a window inside one day")
	}
	if (PushSettings{}).Quiet(at(3, 0)) || (PushSettings{QuietStart: "10:00", QuietEnd: "10:00"}).Quiet(at(10, 0)) {
		t.Error("no window means never quiet")
	}
	// The zone decides: 23:30 UTC is 00:30 in Berlin in winter.
	if !(PushSettings{QuietStart: "00:00", QuietEnd: "06:00", TZ: "Europe/Berlin"}).Quiet(at(23, 30)) {
		t.Error("the window must be read in its zone")
	}
	for _, bad := range []PushSettings{{QuietStart: "23:00"}, {QuietStart: "25:00", QuietEnd: "07:00"}, {TZ: "Mars/Base"}, {Events: []string{"x"}}} {
		if bad.Validate() == nil {
			t.Errorf("%+v must not validate", bad)
		}
	}
}

// TestPushDispatch sends events through the dispatcher to two fake devices:
// one live, one expired (410), which is removed. Quiet hours hold back
// everything except job failures.
func TestPushDispatch(t *testing.T) {
	_, st := newRepo(t)
	push := NewPushRepo(st)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	devPriv, _ := ecdh.P256().GenerateKey(rand.Reader)
	auth := make([]byte, 16)
	_, _ = rand.Read(auth)

	var mu sync.Mutex
	var bodies [][]byte
	live := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, b)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer live.Close()
	gone := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusGone) }))
	defer gone.Close()

	for name, srv := range map[string]*httptest.Server{"Live phone": live, "Old laptop": gone} {
		sub := PushSub{
			Endpoint: srv.URL + "/push/" + name, Device: name,
			P256dh: base64.RawURLEncoding.EncodeToString(devPriv.PublicKey().Bytes()), Auth: base64.RawURLEncoding.EncodeToString(auth),
		}
		if ve := sub.Validate(); ve != nil {
			t.Fatal(ve)
		}
		if err := push.Upsert(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	// Both servers share one test CA; one client trusts it.
	httpc := live.Client()
	d := NewDispatcher(Options{Repo: NewRepo(st), Push: push, PushHTTP: httpc, Backoff: []time.Duration{5 * time.Millisecond}})
	go func() { _ = d.Run(ctx) }()

	// A VAPID key is made on first use and stays.
	k1, err := push.Keys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if k2, _ := push.Keys(ctx); k2.Public() != k1.Public() {
		t.Fatal("the VAPID key changed between calls")
	}

	d.Notify(activity.Event{Type: "job.failed", Source: "job", Level: "error", Title: "Elephants.Dream failed", Detail: "Verify: 1.7% short", TargetType: "job", TargetID: "j1", At: time.Now()})
	waitFor(t, "the live device to get the push", func() bool { mu.Lock(); defer mu.Unlock(); return len(bodies) == 1 })
	waitFor(t, "the expired device to be removed", func() bool { s, _ := push.Subs(ctx); return len(s) == 1 })
	// The live device's success is recorded after its push server answers,
	// so the body can arrive first.
	waitFor(t, "the live device's delivery to be recorded", func() bool { s, _ := push.Subs(ctx); return len(s) == 1 && s[0].LastOK })

	mu.Lock()
	plain, err := webpush.Decrypt(bodies[0], devPriv, auth)
	mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"title":"Elephants.Dream failed","body":"Verify: 1.7% short","url":"#/job/j1","event":"job.failed","tag":"job-j1"}`; string(plain) != want {
		t.Errorf("push = %s", plain)
	}
	if s, _ := push.Subs(ctx); s[0].Device != "Live phone" || !s[0].LastOK {
		t.Errorf("subs = %+v", s)
	}

	// Quiet hours now: a completed job is held back, a failure is not.
	now := time.Now()
	st1 := PushSettings{Enabled: true, QuietStart: now.Add(-time.Hour).Format("15:04"), QuietEnd: now.Add(time.Hour).Format("15:04"), Events: Events}
	if err := push.SetSettings(ctx, st1); err != nil {
		t.Fatal(err)
	}
	d.Notify(activity.Event{Type: "job.completed", Title: "quiet", At: now})
	d.Notify(activity.Event{Type: "job.failed", Title: "loud", At: now, TargetType: "job", TargetID: "j2"})
	waitFor(t, "the failure to push in quiet hours", func() bool { mu.Lock(); defer mu.Unlock(); return len(bodies) == 2 })
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	n := len(bodies)
	mu.Unlock()
	if n != 2 {
		t.Errorf("%d pushes, want 2: the completed job must be held back", n)
	}

	// Switched off: nothing, but a test push still goes.
	st1.Enabled, st1.QuietStart, st1.QuietEnd = false, "", ""
	_ = push.SetSettings(ctx, st1)
	d.Notify(activity.Event{Type: "job.failed", Title: "off", At: now})
	time.Sleep(50 * time.Millisecond)
	sent, failed, err := d.TestPush(ctx)
	if err != nil || sent != 1 || failed != 0 {
		t.Fatalf("test push: %d %d %v", sent, failed, err)
	}
	mu.Lock()
	n = len(bodies)
	mu.Unlock()
	if n != 3 {
		t.Errorf("%d pushes, want 3 (the test push only)", n)
	}
}
