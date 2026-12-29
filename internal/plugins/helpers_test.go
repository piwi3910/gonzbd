package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/store"
)

// fakeJobs is the job queue the host sees in tests.
type fakeJobs struct {
	mu      sync.Mutex
	jobs    map[string]JobInfo
	applied []JobChange
}

func newFakeJobs(js ...JobInfo) *fakeJobs {
	f := &fakeJobs{jobs: map[string]JobInfo{}}
	for _, j := range js {
		f.jobs[j.ID] = j
	}
	return f
}

func (f *fakeJobs) Get(_ context.Context, id string) (JobInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	j, ok := f.jobs[id]
	if !ok {
		return JobInfo{}, errors.New("not found")
	}
	return j, nil
}

func (f *fakeJobs) Apply(_ context.Context, id string, c JobChange) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	j, ok := f.jobs[id]
	if !ok {
		return errors.New("not found")
	}
	if c.Name != nil {
		j.Name = *c.Name
	}
	if c.Category != nil {
		j.Category = *c.Category
	}
	if c.Priority != nil {
		j.Priority = *c.Priority
	}
	if c.Fail != nil {
		j.State = "failed"
	}
	f.jobs[id] = j
	f.applied = append(f.applied, c)
	return nil
}

func (f *fakeJobs) appliedChanges() []JobChange {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]JobChange(nil), f.applied...)
}

type testEnv struct {
	t      *testing.T
	dir    string
	st     *store.Store
	jobs   *fakeJobs
	mgr    *Manager
	mu     sync.Mutex
	events []activity.Event
}

func newEnv(t *testing.T, opts ...func(*Options)) *testEnv {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &testEnv{t: t, dir: filepath.Join(t.TempDir(), "plugins"), st: st, jobs: newFakeJobs(JobInfo{ID: "j1", Name: "Show.S01E01.PROPER", Category: "tv", State: "downloading"})}
	e.start(opts...)
	return e
}

// start makes (or replaces) the manager over the same store and folder.
func (e *testEnv) start(opts ...func(*Options)) {
	o := Options{Store: e.st, Dir: e.dir, Jobs: e.jobs, Version: "1.0.0",
		AllowUnsigned: func(context.Context) bool { return true }, // the tests that matter switch it off
		Activity: func(ev activity.Event) {
			e.mu.Lock()
			e.events = append(e.events, ev)
			e.mu.Unlock()
		}}
	for _, f := range opts {
		f(&o)
	}
	if e.mgr != nil {
		e.mgr.Close()
	}
	e.mgr = NewManager(o)
	e.t.Cleanup(e.mgr.Close)
}

func (e *testEnv) activity() []activity.Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]activity.Event(nil), e.events...)
}

// write makes the plugin's directory with its manifest and files.
func (e *testEnv) write(id string, m Manifest, files map[string][]byte) {
	e.t.Helper()
	dir := filepath.Join(e.dir, id)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		e.t.Fatal(err)
	}
	m.ID = id
	if m.Name == "" {
		m.Name = id
	}
	if m.Version == "" {
		m.Version = "1.0.0"
	}
	b, _ := json.Marshal(m)
	files[ManifestFile] = b
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			e.t.Fatal(err)
		}
	}
}

// enable scans, enables and returns the plugin.
func (e *testEnv) enable(id string) (Info, *Credentials) {
	e.t.Helper()
	ctx := context.Background()
	if err := e.mgr.Scan(ctx); err != nil {
		e.t.Fatal(err)
	}
	i, c, err := e.mgr.Enable(ctx, id)
	if err != nil {
		e.t.Fatalf("enable %s: %v", id, err)
	}
	return i, c
}

func (e *testEnv) job() JobInfo {
	j, _ := e.jobs.Get(context.Background(), "j1")
	return j
}

func addedEvent(j JobInfo) Event {
	return Event{ID: "e1", Type: HookJobAdded, At: time.Now().UTC().Format(time.RFC3339), Job: &j, Reply: true}
}

// invoke calls a plugin directly (no subscription check).
func (e *testEnv) invoke(id string, ev Event) (*Reply, error) {
	e.t.Helper()
	p := e.mgr.get(id)
	if p == nil {
		e.t.Fatalf("no plugin %s", id)
	}
	return e.mgr.invoke(context.Background(), p, ev)
}

// buildWasm builds a Go main package for WebAssembly once per test binary.
var (
	wasmMu    sync.Mutex
	wasmBuilt = map[string][]byte{}
)

func buildWasm(t *testing.T, pkg string) []byte {
	t.Helper()
	wasmMu.Lock()
	defer wasmMu.Unlock()
	if b, ok := wasmBuilt[pkg]; ok {
		return b
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("the go tool is not available to build the WebAssembly plugin")
	}
	out := filepath.Join(t.TempDir(), "plugin.wasm")
	cmd := exec.Command(gobin, "build", "-o", out, pkg) //nolint:gosec // the test builds its own fixtures
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Dir = filepath.Join("..", "..")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building %s for wasip1: %v\n%s", pkg, err, b)
	}
	b, err := os.ReadFile(out) //nolint:gosec // the file this test just built
	if err != nil {
		t.Fatal(err)
	}
	wasmBuilt[pkg] = b
	return b
}
