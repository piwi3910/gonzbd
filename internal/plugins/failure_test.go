package plugins

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeInst struct {
	f func(ctx context.Context, h *Host, ev Event) (*Reply, error)
}

func (i fakeInst) Handle(ctx context.Context, h *Host, ev Event) (*Reply, error) {
	return i.f(ctx, h, ev)
}
func (fakeInst) Close() error { return nil }

func fakeLoader(behaviors map[string]func(context.Context, *Host, Event) (*Reply, error)) map[Kind]Loader {
	return map[Kind]Loader{KindJS: func(_ context.Context, _ *Manager, p *plugin) (Instance, error) {
		return fakeInst{behaviors[p.manifest.ID]}, nil
	}}
}

func renameTo(s string) func(context.Context, *Host, Event) (*Reply, error) {
	return func(context.Context, *Host, Event) (*Reply, error) {
		return &Reply{Change: &JobChange{Name: &s}}, nil
	}
}

// TestPluginFailureIsolated fails if a plugin that errors, panics, hangs or
// times out holds the job back or stops the plugins after it, if its failure
// is not logged, if a plugin that keeps failing is not switched off with a
// reason that survives a restart, or if a success does not end a streak.
func TestPluginFailureIsolated(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	var flaky atomic.Int32
	behaviors := map[string]func(context.Context, *Host, Event) (*Reply, error){
		"a-error": func(context.Context, *Host, Event) (*Reply, error) { return nil, errors.New("it broke") },
		"b-panic": func(context.Context, *Host, Event) (*Reply, error) { panic("kaboom") },
		"c-hang": func(context.Context, *Host, Event) (*Reply, error) {
			<-release // ignores its context
			return nil, nil
		},
		"d-good": renameTo("Renamed"),
		"e-flaky": func(context.Context, *Host, Event) (*Reply, error) {
			if flaky.Add(1)%3 != 0 {
				return nil, errors.New("not yet")
			}
			return nil, nil
		},
	}
	e := newEnv(t, func(o *Options) { o.Loaders = fakeLoader(behaviors); o.MaxFailures = 3 })
	for id := range behaviors {
		e.write(id, Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapJobWrite}, Hooks: []string{HookJobAdded}, Limits: Limits{TimeoutMS: 100}},
			map[string][]byte{"index.js": nil})
		e.enable(id)
	}

	// Every plugin runs for the job; the three that fail do not stop the good one.
	start := time.Now()
	for range 3 {
		if why := e.mgr.RunSync(context.Background(), HookJobAdded, e.job()); why != "" {
			t.Fatal("a failing plugin failed the job")
		}
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("three rounds took %v: a plugin held the job", d)
	}
	if e.job().Name != "Renamed" {
		t.Fatalf("the good plugin did not run: job is %q", e.job().Name)
	}

	// After three failures in a row the three bad plugins are off, with a reason.
	for _, id := range []string{"a-error", "b-panic", "c-hang"} {
		i, err := e.mgr.Get(context.Background(), id)
		if err != nil || i.State != "disabled" || i.Enabled || !strings.Contains(i.DisabledReason, "3 failures in a row") {
			t.Fatalf("%s: %+v %v", id, i, err)
		}
	}
	if i, _ := e.mgr.Get(context.Background(), "a-error"); !strings.Contains(i.DisabledReason, "it broke") {
		t.Errorf("the reason does not say what failed: %q", i.DisabledReason)
	}
	if i, _ := e.mgr.Get(context.Background(), "b-panic"); !strings.Contains(i.LastError, "panicked: kaboom") {
		t.Errorf("a panic is not reported as one: %q", i.LastError)
	}
	if i, _ := e.mgr.Get(context.Background(), "c-hang"); !strings.Contains(i.LastError, "abandoned") && !strings.Contains(i.LastError, "time limit") {
		t.Errorf("a hang: %q", i.LastError)
	}
	// The good one and the flaky one (a success every third call) are still on.
	for _, id := range []string{"d-good", "e-flaky"} {
		if i, _ := e.mgr.Get(context.Background(), id); !i.Enabled {
			t.Errorf("%s was switched off: %+v", id, i)
		}
	}
	// The failure is in the plugin's log and in the activity log.
	logs, _ := e.mgr.Logs("a-error")
	var skipped, off bool
	for _, l := range logs {
		skipped = skipped || strings.Contains(l.Msg, "skipped job.added: it broke")
		off = off || strings.Contains(l.Msg, "disabled automatically")
	}
	if !skipped || !off {
		t.Errorf("log = %+v", logs)
	}
	var notified bool
	for _, a := range e.activity() {
		notified = notified || (a.Type == "plugin.disabled" && a.TargetID == "a-error" && a.Source == "plugin")
	}
	if !notified {
		t.Errorf("no activity entry for the switch-off: %+v", e.activity())
	}

	// The state survives a restart: the plugin stays off and says why; the good one comes back.
	e.start(func(o *Options) { o.Loaders = fakeLoader(behaviors); o.MaxFailures = 3 })
	if err := e.mgr.Scan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if i, _ := e.mgr.Get(context.Background(), "a-error"); i.Enabled || !strings.Contains(i.DisabledReason, "it broke") {
		t.Errorf("after a restart: %+v", i)
	}
	if i, _ := e.mgr.Get(context.Background(), "d-good"); !i.Enabled {
		t.Errorf("the good plugin did not come back: %+v", i)
	}
	// Enabling it again clears the reason.
	if i, _, err := e.mgr.Enable(context.Background(), "a-error"); err != nil || i.DisabledReason != "" || !i.Enabled {
		t.Errorf("re-enable: %+v %v", i, err)
	}
}

// TestPluginSyncHookDefaultsToNoChange fails if a reply that arrives after the
// time limit changes the job, or an asynchronous event is allowed to change it.
func TestPluginSyncHookDefaultsToNoChange(t *testing.T) {
	var mu sync.Mutex
	var asyncSeen []string
	behaviors := map[string]func(context.Context, *Host, Event) (*Reply, error){
		"slow": func(ctx context.Context, _ *Host, _ Event) (*Reply, error) {
			select {
			case <-time.After(400 * time.Millisecond):
			case <-ctx.Done():
			}
			n := "late"
			return &Reply{Change: &JobChange{Name: &n}}, nil
		},
		"after": func(_ context.Context, _ *Host, ev Event) (*Reply, error) {
			mu.Lock()
			asyncSeen = append(asyncSeen, ev.Type)
			mu.Unlock()
			n := "sneaky"
			return &Reply{Change: &JobChange{Name: &n}}, nil
		},
	}
	e := newEnv(t, func(o *Options) { o.Loaders = fakeLoader(behaviors) })
	e.write("slow", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapJobWrite}, Hooks: []string{HookJobAdded}, Limits: Limits{TimeoutMS: 100}}, map[string][]byte{"index.js": nil})
	e.write("after", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapJobWrite}, Hooks: []string{HookJobCompleted}}, map[string][]byte{"index.js": nil})
	e.enable("slow")
	e.enable("after")

	e.mgr.RunSync(context.Background(), HookJobAdded, e.job())
	if e.job().Name != "Show.S01E01.PROPER" {
		t.Fatalf("a reply after the time limit changed the job: %q", e.job().Name)
	}
	e.mgr.enqueue(e.mgr.get("after"), Event{ID: "x", Type: HookJobCompleted, Job: &JobInfo{ID: "j1"}})
	waitFor(t, "the event", func() bool { mu.Lock(); defer mu.Unlock(); return len(asyncSeen) == 1 })
	time.Sleep(50 * time.Millisecond)
	if e.job().Name != "Show.S01E01.PROPER" {
		t.Fatalf("an event after the fact changed the job: %q", e.job().Name)
	}
}

// TestPluginQueueIsBounded fails if a plugin that is slow makes the producer
// wait or grow the queue without end.
func TestPluginQueueIsBounded(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	behaviors := map[string]func(context.Context, *Host, Event) (*Reply, error){
		"blocked": func(ctx context.Context, _ *Host, _ Event) (*Reply, error) {
			select {
			case <-release:
			case <-ctx.Done():
			}
			return nil, nil
		},
	}
	e := newEnv(t, func(o *Options) { o.Loaders = fakeLoader(behaviors); o.MaxFailures = 1000 })
	e.write("blocked", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents}, Hooks: []string{HookJobCompleted}, Limits: Limits{TimeoutMS: 10000}}, map[string][]byte{"index.js": nil})
	e.enable("blocked")
	p := e.mgr.get("blocked")
	start := time.Now()
	for i := range QueueSize * 4 {
		e.mgr.enqueue(p, Event{ID: "x", Type: HookJobCompleted, Job: &JobInfo{ID: "j1"}})
		_ = i
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("producing %d events took %v", QueueSize*4, d)
	}
	if n := p.drops.Load(); n == 0 && len(p.queue) < QueueSize {
		t.Fatalf("nothing was dropped and the queue holds %d", len(p.queue))
	}
	if len(p.queue) > QueueSize {
		t.Fatalf("the queue holds %d", len(p.queue))
	}
}
