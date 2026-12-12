package logring

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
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

func newLogger(t *testing.T) (*slog.Logger, *Ring, *clock, *bytes.Buffer) {
	t.Helper()
	ck := &clock{t: time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)}
	r := New(slog.LevelInfo)
	r.SetClock(ck.now)
	var out bytes.Buffer
	h := r.Handler(slog.NewJSONHandler(&out, &slog.HandlerOptions{Level: r.Level()}))
	return slog.New(h), r, ck, &out
}

// A level that never reverts would leave debug logging on (and filling the
// ring) after the operator forgot about it.
func TestLogLevelUntil(t *testing.T) {
	log, r, ck, out := newLogger(t)
	log.Debug("quiet before")
	if r.Len() != 0 {
		t.Fatal("debug passed at the info level")
	}
	r.Level().Set(slog.LevelDebug, ck.now().Add(15*time.Minute))
	log.Debug("loud while raised")
	if r.Len() != 1 || !strings.Contains(out.String(), "loud while raised") {
		t.Fatalf("debug not kept while raised: ring=%d out=%q", r.Len(), out.String())
	}
	if lv, until, ok := r.Level().Override(); !ok || lv != slog.LevelDebug || !until.Equal(ck.now().Add(15*time.Minute)) {
		t.Fatalf("override = %v %v %v", lv, until, ok)
	}
	ck.add(14 * time.Minute)
	log.Debug("still raised")
	if r.Len() != 2 {
		t.Fatalf("ring = %d before the deadline", r.Len())
	}
	ck.add(2 * time.Minute)
	log.Debug("quiet again")
	if r.Len() != 2 || strings.Contains(out.String(), "quiet again") {
		t.Fatal("debug still passes after the deadline")
	}
	if r.Level().Level() != slog.LevelInfo {
		t.Fatalf("level = %v after the deadline", r.Level().Level())
	}
	// A deadline in the past clears an override instead of setting one.
	r.Level().Set(slog.LevelDebug, ck.now().Add(time.Hour))
	r.Level().Set(slog.LevelDebug, ck.now().Add(-time.Second))
	if _, _, ok := r.Level().Override(); ok {
		t.Fatal("past deadline kept the override")
	}
}

// Secrets in the ring would be served to every signed-in client and end up in
// support bundles.
func TestLogTailRedacted(t *testing.T) {
	log, r, _, _ := newLogger(t)
	log.Info("fetching https://user:hunter2@news.example.com/x?apikey=SECRETKEY&q=1",
		"password", "hunter2", "api_key", "SECRETKEY", "url", "https://h.example/p?token=TOKENVAL")
	log.With("secret", "TOPSECRET").Info("with attrs", slog.Group("g", "password", "GROUPPW"))
	for _, e := range r.Tail(10) {
		for _, bad := range []string{"hunter2", "SECRETKEY", "TOKENVAL", "TOPSECRET", "GROUPPW"} {
			if strings.Contains(e.Line, bad) || strings.Contains(e.Msg, bad) {
				t.Errorf("%q leaked into %q", bad, e.Line)
			}
		}
	}
	got := r.Tail(10)
	if len(got) != 2 || got[0].Level != "INFO" || !strings.Contains(got[0].Msg, "fetching") {
		t.Fatalf("tail = %+v", got)
	}
}

func TestSelectFilters(t *testing.T) {
	log, r, _, _ := newLogger(t)
	log.Warn("disk low", "vol", "/data")
	time.Sleep(5 * time.Millisecond)
	cut := time.Now()
	time.Sleep(5 * time.Millisecond)
	log.Info("tuner hold")
	log.Error("verify failed", "job", "j1")
	if n := len(r.Select(Query{Level: slog.LevelWarn})); n != 2 {
		t.Errorf("warn+ = %d, want 2", n)
	}
	if n := len(r.Select(Query{Q: "VERIFY"})); n != 1 {
		t.Errorf("q = %d, want 1", n)
	}
	if n := len(r.Select(Query{Level: slog.LevelInfo, Since: cut})); n != 2 {
		t.Errorf("since = %d, want 2", n)
	}
}

// An unbounded ring would grow with the log volume for as long as gonzbd runs.
func TestRingBounded(t *testing.T) {
	log, r, _, _ := newLogger(t)
	for i := range MaxEntries + 500 {
		log.Info("line", "i", i)
	}
	if r.Len() != MaxEntries {
		t.Fatalf("len = %d, want %d", r.Len(), MaxEntries)
	}
	tail := r.Tail(1)
	if !strings.Contains(tail[0].Line, fmt.Sprintf(`"i":%d`, MaxEntries+499)) {
		t.Fatalf("newest line lost: %s", tail[0].Line)
	}
	r.max = 64 << 10
	big := strings.Repeat("x", 1000)
	for range 200 {
		log.Info(big)
	}
	if r.Bytes() > r.max || r.Len() >= 200 {
		t.Fatalf("bytes = %d (len %d), over %d", r.Bytes(), r.Len(), r.max)
	}
}

type fakePub struct {
	mu    sync.Mutex
	items []Batch
}

func (p *fakePub) Publish(_, _ string, data any) {
	p.mu.Lock()
	p.items = append(p.items, data.(Batch))
	p.mu.Unlock()
}

func (p *fakePub) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.items)
}

// Streaming with nobody watching would cost every log call a publish.
func TestStreamOnlyWhileSubscribed(t *testing.T) {
	log, r, _, _ := newLogger(t)
	pub := &fakePub{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Stream(ctx, pub)

	log.Info("nobody listens")
	time.Sleep(3 * StreamEvery)
	if pub.count() != 0 {
		t.Fatal("published without a subscriber")
	}
	r.Subscribe()
	log.Info("someone listens")
	deadline := time.Now().Add(2 * time.Second)
	for pub.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	pub.mu.Lock()
	defer pub.mu.Unlock()
	if len(pub.items) == 0 || len(pub.items[0].Lines) != 1 || pub.items[0].Lines[0].Msg != "someone listens" {
		t.Fatalf("items = %+v", pub.items)
	}
}
