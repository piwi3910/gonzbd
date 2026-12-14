package plugins

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// exampleManifest reads the manifest of an example plugin of the SDK.
func exampleManifest(t *testing.T, dir string) Manifest {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "sdk", "examples", dir, ManifestFile)) //nolint:gosec // a fixed path in the repository
	if err != nil {
		t.Fatal(err)
	}
	m, err := ParseManifest(b)
	if err != nil {
		t.Fatalf("the manifest of %s: %v", dir, err)
	}
	return m
}

// TestPluginWasmRuntime builds the example plugin of the SDK with the standard
// Go toolchain (GOOS=wasip1 GOARCH=wasm), loads it and runs it: it fails if the
// module does not load without cgo, does not get the event, cannot use the host
// API it declared, or its reply does not reach the job.
func TestPluginWasmRuntime(t *testing.T) {
	bin := buildWasm(t, "./sdk/examples/wasm-hello")
	e := newEnv(t)
	e.write("wasm-hello", exampleManifest(t, "wasm-hello"), map[string][]byte{"plugin.wasm": bin})
	if i, _ := e.enable("wasm-hello"); i.State != "enabled" || i.Kind != KindWasm {
		t.Fatalf("info = %+v", i)
	}

	if why := e.mgr.RunSync(context.Background(), HookJobAdded, e.job()); why != "" {
		t.Fatal("the plugin failed the job")
	}
	ch := e.jobs.appliedChanges()
	if len(ch) != 1 || ch[0].Priority == nil || *ch[0].Priority != 1 {
		t.Fatalf("applied = %+v", ch)
	}
	if v, found, _ := e.mgr.repo.kvGet(context.Background(), "wasm-hello", "seen"); !found || v != "1" {
		t.Fatalf("kv seen = %q %v", v, found)
	}
	logs, _ := e.mgr.Logs("wasm-hello")
	var saw bool
	for _, l := range logs {
		saw = saw || strings.Contains(l.Msg, "job 1: Show.S01E01.PROPER")
	}
	if !saw {
		t.Fatalf("the plugin's log is missing its line: %+v", logs)
	}

	// A job the rule does not match is left alone.
	e.jobs.jobs["j2"] = JobInfo{ID: "j2", Name: "Other.Show.S01E01", State: "downloading"}
	if e.mgr.RunSync(context.Background(), HookJobAdded, e.jobs.jobs["j2"]); len(e.jobs.appliedChanges()) != 1 {
		t.Fatalf("a job that does not match was changed: %+v", e.jobs.appliedChanges())
	}

	// A file that is not WebAssembly is refused at enable time.
	e.write("wasm-bad", Manifest{Kind: KindWasm, Entry: "plugin.wasm", Capabilities: []Capability{CapLog}}, map[string][]byte{"plugin.wasm": []byte("not wasm")})
	_ = e.mgr.Scan(context.Background())
	if _, _, err := e.mgr.Enable(context.Background(), "wasm-bad"); err == nil || !strings.Contains(err.Error(), "not a valid WebAssembly") {
		t.Fatalf("enabling junk: %v", err)
	}
}

func probeEnv(t *testing.T, m Manifest) *testEnv {
	t.Helper()
	e := newEnv(t, func(o *Options) { o.MaxFailures = 100 })
	m.Kind, m.Entry = KindWasm, "plugin.wasm"
	e.write("probe", m, map[string][]byte{"plugin.wasm": buildWasm(t, "./internal/plugins/testdata/wasmprobe")})
	e.enable("probe")
	return e
}

// TestPluginWasmLimits fails if a module in an endless loop is not closed at
// its deadline, a module that allocates without end is not stopped at its
// memory limit, an error or a panic of the guest is not reported, or the plugin
// stops answering after them.
//
// A module that allocates without end has two limits to reach, and which one it reaches first
// is a race: the memory limit (16 MB, reached in well under a second on a quiet machine) and the
// deadline of the call. The allocation case therefore runs in a second copy of the plugin whose
// deadline is the longest the manifest allows, so a loaded machine that needs seconds to reach the
// memory limit still reports the memory limit (it failed on a CI runner with 1.5 s for both).
func TestPluginWasmLimits(t *testing.T) {
	e := probeEnv(t, Manifest{Capabilities: []Capability{CapEvents, CapJobWrite, CapKV, CapLog},
		Limits: Limits{TimeoutMS: 1500, MemoryMB: 16}})
	e.write("probe-mem", Manifest{Kind: KindWasm, Entry: "plugin.wasm", Capabilities: []Capability{CapEvents, CapJobWrite, CapKV, CapLog},
		Limits: Limits{TimeoutMS: MaxTimeoutMS, MemoryMB: 16}},
		map[string][]byte{"plugin.wasm": buildWasm(t, "./internal/plugins/testdata/wasmprobe")})
	e.enable("probe-mem")
	callAs := func(id, title string) (time.Duration, *Reply, error) {
		start := time.Now()
		r, err := e.invoke(id, Event{Type: HookJobAdded, Title: title, Job: &JobInfo{ID: "j1", Name: "n"}, Reply: true})
		return time.Since(start), r, err
	}
	call := func(title string) (time.Duration, *Reply, error) { return callAs("probe", title) }

	// The first call also pays for the instantiation; the deadline is what is measured.
	d, _, err := call("loop")
	_ = limitErr(t, err, "time")
	if d > 4*time.Second {
		t.Fatalf("an endless loop held the caller for %v", d)
	}
	d, _, err = callAs("probe-mem", "alloc")
	_ = limitErr(t, err, "memory")
	if d >= time.Duration(MaxTimeoutMS)*time.Millisecond {
		t.Fatalf("the allocation took %v to stop", d)
	}
	if _, _, err = call("panic"); err == nil || !strings.Contains(err.Error(), "exited with code 2") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("a panic: %v", err)
	}
	if _, _, err = call("error"); err == nil || !strings.Contains(err.Error(), "handler failed") {
		t.Fatalf("an error: %v", err)
	}
	// And it still works.
	if _, r, err := call("echo"); err != nil || r == nil || *r.Change.Name != "echo:n" {
		t.Fatalf("after the limits: %v %+v", err, r)
	}
}
