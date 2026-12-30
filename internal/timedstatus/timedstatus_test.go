package timedstatus

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

type fakeClock struct {
	mu    sync.Mutex
	now   time.Time
	after chan time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) After(time.Duration) <-chan time.Time { return c.after }

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

type applier struct {
	mu     sync.Mutex
	pauses []bool
	limits []int64
}

func (a *applier) PauseDownloads(p bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pauses = append(a.pauses, p)
}

func (a *applier) SetBandwidthLimit(n int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.limits = append(a.limits, n)
}

func (a *applier) snapshot() (pauses []bool, limits []int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]bool(nil), a.pauses...), append([]int64(nil), a.limits...)
}

func openSettings(t *testing.T, path string) *settings.Store {
	t.Helper()
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return settings.New(st)
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// TestTimedPauseExpires: a timed pause and a timed limit end when their time
// comes, the limit that was in force before comes back, and the end times
// survive a restart: a timer that ran out while Gonzo was down fires at start.
func TestTimedPauseExpires(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "s.db")
	sets := openSettings(t, path)
	t0 := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	clock := &fakeClock{now: t0, after: make(chan time.Time)}
	ap := &applier{}
	var fired []string
	var fmu sync.Mutex
	tm := New(Options{Settings: sets, Apply: ap, Clock: clock, OnExpired: func(_ context.Context, kind string) {
		time.Sleep(50 * time.Millisecond) // a slow callback, as under load: the checks below must wait for it
		fmu.Lock()
		fired = append(fired, kind)
		fmu.Unlock()
	}})

	if err := sets.SetBandwidthLimit(ctx, 5_000_000); err != nil {
		t.Fatal(err)
	}
	if err := sets.SetPausedUntil(ctx, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := sets.SetLimitUntil(ctx, 1_000, t0.Add(30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = tm.Run(ctx); close(done) }()

	// Nothing is due yet.
	time.Sleep(20 * time.Millisecond)
	if p, l := ap.snapshot(); len(p) != 0 || len(l) != 0 {
		t.Fatalf("applied %v %v before the time", p, l)
	}

	// The limit ends first and restores the earlier one; the pause stays.
	clock.advance(31 * time.Minute)
	clock.after <- clock.Now()
	eventually(t, "the limit to lift", func() bool { _, l := ap.snapshot(); return len(l) == 1 })
	if _, l := ap.snapshot(); l[0] != 5_000_000 {
		t.Fatalf("limit restored to %d, want 5000000", l[0])
	}
	if n, _ := sets.BandwidthLimit(ctx); n != 5_000_000 {
		t.Fatalf("stored limit = %d", n)
	}
	if _, ok, _ := sets.LimitUntil(ctx); ok {
		t.Fatal("limit_until is still set")
	}
	if p, _ := ap.snapshot(); len(p) != 0 {
		t.Fatalf("the pause ended early: %v", p)
	}
	if v, _ := sets.DownloadsPaused(ctx); !v {
		t.Fatal("downloads are not paused before the pause ends")
	}

	// The pause ends next and resumes downloads.
	clock.advance(time.Hour)
	clock.after <- clock.Now()
	eventually(t, "the pause to end", func() bool { p, _ := ap.snapshot(); return len(p) == 1 })
	if p, _ := ap.snapshot(); p[0] {
		t.Fatal("expiry paused instead of resuming")
	}
	if v, _ := sets.DownloadsPaused(ctx); v {
		t.Fatal("downloads are still paused in settings")
	}
	if _, ok, _ := sets.PausedUntil(ctx); ok {
		t.Fatal("pause_until is still set")
	}
	// OnExpired runs after the switch was applied, so the wait above can end before it ran.
	eventually(t, "the expiry callbacks", func() bool { fmu.Lock(); defer fmu.Unlock(); return len(fired) == 2 })
	fmu.Lock()
	if fired[0] != "limit" || fired[1] != "pause" {
		t.Fatalf("expiry callbacks = %v", fired)
	}
	fmu.Unlock()
	cancel()
	<-done

	// A restart: the end time passed while Gonzo was down.
	if err := sets.SetPausedUntil(context.Background(), t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	sets2 := openSettings(t, path) // a second handle on the same file, as after a restart
	clock2 := &fakeClock{now: t0.Add(3 * time.Hour), after: make(chan time.Time)}
	ap2 := &applier{}
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	tm2 := New(Options{Settings: sets2, Apply: ap2, Clock: clock2})
	done2 := make(chan struct{})
	go func() { _ = tm2.Run(ctx2); close(done2) }()
	eventually(t, "the missed expiry to fire at start", func() bool { p, _ := ap2.snapshot(); return len(p) == 1 })
	if v, _ := sets2.DownloadsPaused(ctx2); v {
		t.Fatal("downloads are still paused after the restart")
	}
	cancel2()
	<-done2
}

// TestManualChangeEndsTimer: setting the switch by hand drops the timer, so an
// old end time cannot undo the new setting.
func TestManualChangeEndsTimer(t *testing.T) {
	ctx := context.Background()
	sets := openSettings(t, filepath.Join(t.TempDir(), "s.db"))
	until := time.Now().Add(time.Hour)
	if err := sets.SetPausedUntil(ctx, until); err != nil {
		t.Fatal(err)
	}
	if err := sets.SetDownloadsPaused(ctx, true); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := sets.PausedUntil(ctx); ok {
		t.Fatal("a manual pause kept the timer")
	}
	if err := sets.SetLimitUntil(ctx, 10, until); err != nil {
		t.Fatal(err)
	}
	if err := sets.SetBandwidthLimitFrom(ctx, 20, settings.LimitRule); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := sets.LimitUntil(ctx); ok {
		t.Fatal("a rule kept the timed limit")
	}
	if src, _ := sets.LimitSource(ctx); src != settings.LimitRule {
		t.Fatalf("source = %q", src)
	}
}

// TestTimedProtocolPauseExpires: GONZBD-311. A timed protocol pause ends at its time: the protocol
// leaves the stored set, its jobs are resumed through ResumeProtocols, and the other protocols (one
// timed later, one without an end) and the global pause stay as they were. A pause that ran out while
// Gonzo was down ends at start.
// Fails if: a pause ends early or late, a pause without an end is lifted, the callback misses a kind,
// or the global pause moves.
func TestTimedProtocolPauseExpires(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "s.db")
	sets := openSettings(t, path)
	t0 := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	clock := &fakeClock{now: t0, after: make(chan time.Time)}
	ap := &applier{}
	var mu sync.Mutex
	var resumed [][]job.Kind
	var fired []string
	tm := New(Options{Settings: sets, Apply: ap, Clock: clock,
		ResumeProtocols: func(_ context.Context, ks []job.Kind) error {
			mu.Lock()
			defer mu.Unlock()
			resumed = append(resumed, ks)
			return nil
		},
		OnExpired: func(_ context.Context, kind string) { mu.Lock(); fired = append(fired, kind); mu.Unlock() },
	})
	if err := sets.SetProtocolsPaused(ctx, settings.PausedProtocols{
		job.KindTorrent: t0.Add(time.Hour), job.KindHTTP: t0.Add(3 * time.Hour), job.KindNZB: {},
	}); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = tm.Run(ctx); close(done) }()
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	if len(resumed) != 0 {
		t.Fatalf("resumed %v before the time", resumed)
	}
	mu.Unlock()

	clock.advance(61 * time.Minute)
	clock.after <- clock.Now()
	eventually(t, "the torrent pause to end", func() bool { mu.Lock(); defer mu.Unlock(); return len(resumed) == 1 })
	mu.Lock()
	if len(resumed[0]) != 1 || resumed[0][0] != job.KindTorrent || len(fired) != 1 || fired[0] != "protocol_pause" {
		t.Fatalf("resumed %v fired %v, want torrent and protocol_pause", resumed, fired)
	}
	mu.Unlock()
	cur, _ := sets.ProtocolsPaused(ctx)
	if _, ok := cur[job.KindTorrent]; ok || len(cur) != 2 {
		t.Fatalf("stored pauses = %v, want http and nzb only", cur)
	}
	if p, _ := ap.snapshot(); len(p) != 0 {
		t.Fatalf("the global pause moved: %v", p)
	}
	cancel()
	<-done

	// A restart: the http pause ended while Gonzo was down; the pause without an end stays.
	sets2 := openSettings(t, path)
	clock2 := &fakeClock{now: t0.Add(4 * time.Hour), after: make(chan time.Time)}
	var got []job.Kind
	var gmu sync.Mutex
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	tm2 := New(Options{Settings: sets2, Apply: &applier{}, Clock: clock2, ResumeProtocols: func(_ context.Context, ks []job.Kind) error {
		gmu.Lock()
		defer gmu.Unlock()
		got = append(got, ks...)
		return nil
	}})
	done2 := make(chan struct{})
	go func() { _ = tm2.Run(ctx2); close(done2) }()
	eventually(t, "the missed expiry to fire at start", func() bool { gmu.Lock(); defer gmu.Unlock(); return len(got) == 1 })
	if cur, _ := sets2.ProtocolsPaused(ctx2); len(cur) != 1 || cur[job.KindNZB] != (time.Time{}) {
		t.Fatalf("after the restart the pauses are %v, want only nzb without an end", cur)
	}
	cancel2()
	<-done2
}
