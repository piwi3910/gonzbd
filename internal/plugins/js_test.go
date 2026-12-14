package plugins

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const jsHello = `
function onEvent(event) {
  if (event.type === "job.added") {
    var n = Number(gonzbd.kv.get("seen") || 0) + 1;
    gonzbd.kv.set("seen", String(n));
    var j = gonzbd.job.get(event.job.id);
    console.info("job " + n + " " + j.name);
    return { change: { category: "proper", priority: 1 } };
  }
  if (event.type === "job.completed") {
    gonzbd.kv.set("done", event.job.id);
  }
}
`

// TestPluginJSRuntime fails if a JavaScript plugin cannot be loaded from a
// plain file (no build step), does not see the event, cannot use the host API
// it declared, or its reply does not reach the job.
func TestPluginJSRuntime(t *testing.T) {
	e := newEnv(t)
	e.write("js-hello", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapJobRead, CapJobWrite, CapKV, CapLog},
		Hooks: []string{HookJobAdded, HookJobCompleted}}, map[string][]byte{"index.js": []byte(jsHello)})
	info, creds := e.enable("js-hello")
	if info.State != "enabled" || creds != nil {
		t.Fatalf("info = %+v, creds %v", info, creds)
	}

	why := e.mgr.RunSync(context.Background(), HookJobAdded, e.job())
	if why != "" {
		t.Fatal("the plugin failed the job")
	}
	if ch := e.jobs.appliedChanges(); len(ch) != 1 || ch[0].Category == nil || *ch[0].Category != "proper" || *ch[0].Priority != 1 {
		t.Fatalf("applied = %+v", ch)
	}
	if v, found, _ := e.mgr.repo.kvGet(context.Background(), "js-hello", "seen"); !found || v != "1" {
		t.Fatalf("kv seen = %q %v", v, found)
	}
	logs, _ := e.mgr.Logs("js-hello")
	var saw bool
	for _, l := range logs {
		saw = saw || (l.Source == "plugin" && strings.Contains(l.Msg, "job 1 Show.S01E01.PROPER"))
	}
	if !saw {
		t.Fatalf("the plugin's log line is missing: %+v", logs)
	}

	// An event that is told after the fact reaches the plugin through its queue.
	e.mgr.enqueue(e.mgr.get("js-hello"), Event{ID: "e2", Type: HookJobCompleted, Job: &JobInfo{ID: "j1"}})
	waitFor(t, "the completed event", func() bool {
		v, found, _ := e.mgr.repo.kvGet(context.Background(), "js-hello", "done")
		return found && v == "j1"
	})

	// A script that does not compile is refused at enable time, with the reason.
	e.write("js-bad", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapLog}}, map[string][]byte{"index.js": []byte("function (")})
	_ = e.mgr.Scan(context.Background())
	if _, _, err := e.mgr.Enable(context.Background(), "js-bad"); err == nil || !strings.Contains(err.Error(), "does not compile") {
		t.Fatalf("enabling a broken script: %v", err)
	}
	// A symbolic link that leaves the plugin's directory is refused.
	e.write("js-link", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapLog}}, map[string][]byte{})
	outside := filepath.Join(t.TempDir(), "x.js")
	_ = os.WriteFile(outside, []byte("function onEvent(){}"), 0o600)
	if err := os.Symlink(outside, filepath.Join(e.dir, "js-link", "index.js")); err != nil {
		t.Skip("no symbolic links here")
	}
	_ = e.mgr.Scan(context.Background())
	if _, _, err := e.mgr.Enable(context.Background(), "js-link"); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("enabling a plugin whose entry is a link out of its folder: %v", err)
	}
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func limitErr(t *testing.T, err error, what string) *LimitError {
	t.Helper()
	var le *LimitError
	if !errors.As(err, &le) || le.What != what {
		t.Fatalf("error = %v, want a %s limit", err, what)
	}
	return le
}

// TestPluginJSLimits fails if a script in an endless loop, one that allocates
// without end or one that recurses without end is not stopped at its limit, or
// if the caller is held longer than the limit plus its grace.
func TestPluginJSLimits(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.MaxFailures = 100 })
	script := `
function onEvent(event) {
  var t = event.title;
  if (t === "loop") { var n = 0; while (true) { n++; } }
  if (t === "alloc") { var keep = []; while (true) { keep.push(new Array(100000).fill(1)); } }
  if (t === "recurse") { var f = function () { return f() + 1; }; return f(); }
  if (t === "string") { return { change: { name: "x".repeat(1 << 28) } }; }
  if (t === "throw") { throw new Error("boom"); }
  if (t === "bad") { return { chnage: {} }; }
  if (t === "promise") { return Promise.resolve({}); }
  return { change: { name: "ok" } };
}`
	e.write("js-limits", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapJobWrite},
		Limits: Limits{TimeoutMS: 300, MemoryMB: 16}}, map[string][]byte{"index.js": []byte(script)})
	e.enable("js-limits")

	// The memory limit gets a long time limit so only the memory can stop it, race detector or not.
	e.write("js-memory", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents},
		Limits: Limits{TimeoutMS: 8000, MemoryMB: 16}}, map[string][]byte{"index.js": []byte(script)})
	e.enable("js-memory")
	run := func(title string) (time.Duration, *Reply, error) {
		start := time.Now()
		id := "js-limits"
		if title == "alloc" {
			id = "js-memory"
		}
		r, err := e.invoke(id, Event{Type: HookJobAdded, Title: title, Reply: true})
		return time.Since(start), r, err
	}

	d, _, err := run("loop")
	_ = limitErr(t, err, "time")
	if d > 1500*time.Millisecond {
		t.Fatalf("an endless loop held the caller for %v", d)
	}
	d, _, err = run("alloc")
	le := limitErr(t, err, "memory")
	if d > 6*time.Second || !strings.Contains(le.Detail, "16 MB") {
		t.Fatalf("memory limit: %v %q", d, le.Detail)
	}
	_, _, err = run("recurse")
	_ = limitErr(t, err, "memory")
	if _, _, err = run("string"); err == nil || !strings.Contains(err.Error(), "memory limit") {
		t.Fatalf("a huge string: %v", err)
	}
	if _, _, err = run("throw"); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("a thrown error: %v", err)
	}
	if _, _, err = run("bad"); err == nil || !strings.Contains(err.Error(), "not valid") {
		t.Fatalf("a misspelt reply: %v", err)
	}
	if _, _, err = run("promise"); err == nil || !strings.Contains(err.Error(), "Promise") {
		t.Fatalf("a promise: %v", err)
	}
	// After all that the plugin still answers: a call has its own engine.
	if _, r, err := run("fine"); err != nil || r == nil || *r.Change.Name != "ok" {
		t.Fatalf("after the limits: %v %+v", err, r)
	}
}

// TestPluginJSLimitsAbandon fails if a call that does not return at its
// deadline (here a runtime that ignores its context) holds the caller.
func TestPluginJSLimitsAbandon(t *testing.T) {
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	e := newEnv(t, func(o *Options) {
		o.Loaders = map[Kind]Loader{KindJS: func(context.Context, *Manager, *plugin) (Instance, error) { return stuck{block}, nil }}
	})
	e.write("stuck", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents}, Limits: Limits{TimeoutMS: 100}},
		map[string][]byte{"index.js": []byte("")})
	e.enable("stuck")
	start := time.Now()
	_, err := e.invoke("stuck", addedEvent(e.job()))
	if !errors.Is(err, ErrAbandoned) || time.Since(start) > time.Second {
		t.Fatalf("err = %v after %v", err, time.Since(start))
	}
}

type stuck struct{ block chan struct{} }

func (s stuck) Handle(context.Context, *Host, Event) (*Reply, error) {
	<-s.block
	return nil, nil
}
func (stuck) Close() error { return nil }

// TestPluginJSRegexTimeout fails if a regular expression that backtracks without
// end runs past the bound instead of ending the call as a time limit.
func TestPluginJSRegexTimeout(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.MaxFailures = 100 })
	script := `
function onEvent(event) {
  /^(a+)+$/.test("a".repeat(60) + "!");
  return { change: { name: "done" } };
}`
	e.write("js-regex", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapJobWrite},
		Limits: Limits{TimeoutMS: 10000, MemoryMB: 16}}, map[string][]byte{"index.js": []byte(script)})
	e.enable("js-regex")
	start := time.Now()
	_, err := e.invoke("js-regex", Event{Type: HookJobAdded, Title: "plain", Reply: true})
	le := limitErr(t, err, "time")
	if d := time.Since(start); d > 5*time.Second || !strings.Contains(le.Detail, "regular expression") {
		t.Fatalf("a pathological regex held the call for %v (limit %v): %s", d, jsRegexTimeout, le.Detail)
	}
}

// TestPluginJobAddedOnce fails if the job.added hook runs again for a job: in the
// same process, or after the process restarted and the job was started again.
func TestPluginJobAddedOnce(t *testing.T) {
	e := newEnv(t)
	e.write("js-once", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapJobRead, CapJobWrite, CapKV, CapLog},
		Hooks: []string{HookJobAdded}}, map[string][]byte{"index.js": []byte(jsHello)})
	e.enable("js-once")
	ctx := context.Background()
	// The jobs exist in the database, as they do in a real restart (Scan forgets the rest).
	for _, id := range []string{"j1", "j2"} {
		if err := e.st.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO jobs(id, name, state, position, created_at, updated_at) VALUES (?, 'x', 'downloading', 1, 'now', 'now')`, id)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	seen := func() string {
		v, _, _ := e.mgr.repo.kvGet(ctx, "js-once", "seen")
		return v
	}

	e.mgr.JobAdded(ctx, e.job())
	e.mgr.JobAdded(ctx, e.job())
	if v := seen(); v != "1" {
		t.Fatalf("the hook ran %q times in one process, want 1", v)
	}

	e.start() // a restart: a new manager over the same database
	if err := e.mgr.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	e.mgr.JobAdded(ctx, e.job())
	if v := seen(); v != "1" {
		t.Fatalf("the hook ran %q times across a restart, want 1", v)
	}

	other := e.job()
	other.ID = "j2"
	e.mgr.JobAdded(ctx, other)
	if v := seen(); v != "2" {
		t.Fatalf("a different job did not run the hook: %q", v)
	}
}
