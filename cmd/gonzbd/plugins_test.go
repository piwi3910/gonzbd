package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/plugins"
	"github.com/piwi3910/gonzbd/internal/store"
)

func pluginTestRig(t *testing.T, script string) (*pluginHooks, *job.Repo, job.Job) {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	jobs := job.NewRepo(st)
	j, err := jobs.Create(ctx, job.NewJob{Name: "Show.S01E01", NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Transition(ctx, j.ID, job.Downloading, ""); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "plugins", "hooks")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	man, _ := json.Marshal(plugins.Manifest{ID: "hooks", Name: "hooks", Version: "1.0.0", Kind: plugins.KindJS, Entry: "index.js",
		Capabilities: []plugins.Capability{plugins.CapEvents, plugins.CapJobWrite},
		Hooks:        []string{plugins.HookJobAdded, plugins.HookBeforePublish}})
	for name, data := range map[string][]byte{plugins.ManifestFile: man, "index.js": []byte(script)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m := plugins.NewManager(plugins.Options{Store: st, Dir: filepath.Dir(dir), Jobs: pluginJobs{jobs: jobs}, Version: "1.0.0"})
	t.Cleanup(m.Close)
	if err := m.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Enable(ctx, "hooks"); err != nil {
		t.Fatal(err)
	}
	h := &pluginHooks{}
	h.m.Store(m)
	return h, jobs, j
}

// TestPluginHooksWiring: the job.added hook can rename and re-prioritise a job
// before it downloads, or hold it back; the before-publish hook sees the job as
// the first hook left it and can fail it, and what the pipeline publishes is
// the job as the plugins left it.
// Fails if a change does not reach the repository, a paused job is reported as
// starting, or a failed job still publishes.
func TestPluginHooksWiring(t *testing.T) {
	ctx := context.Background()
	h, jobs, j := pluginTestRig(t, `
function onEvent(e) {
  if (e.type === "job.added") {
    if (e.job.name === "Hold.Me") return { change: { pause: true } };
    return { change: { name: "Renamed", priority: 1 } };
  }
  if (e.type === "postprocess.before_publish") {
    if (e.job.name === "Renamed") return { change: { name: "Final" } };
    return { change: { fail: "bad release" } };
  }
}`)
	cur, ok := h.beforeStart(ctx, jobs, j)
	if !ok || cur.Name != "Renamed" || cur.Priority != 1 {
		t.Fatalf("beforeStart = %+v %v", cur, ok)
	}
	// The same job again (a restart in the same process) does not run the hook twice.
	if again, _ := h.beforeStart(ctx, jobs, cur); again.Name != "Renamed" {
		t.Fatalf("again = %+v", again)
	}

	var published string
	bp := h.beforePublish(jobs)
	fin := func(ctx context.Context, j job.Job) error {
		j, err := bp(ctx, j, t.TempDir())
		if err == nil {
			published = j.Name
		}
		return err
	}
	if err := fin(ctx, cur); err != nil || published != "Final" {
		t.Fatalf("finalize: %v, published %q", err, published)
	}
	// A second pass sees "Final", not "Renamed", and the plugin fails the job: nothing is
	// published, and the error is permanent so the pipeline fails the job and does not retry.
	published = ""
	cur, _ = jobs.Get(ctx, j.ID)
	err := fin(ctx, cur)
	var perm interface{ Unwrap() error }
	if err == nil || published != "" || !strings.Contains(err.Error(), "bad release") || !errors.As(err, &perm) {
		t.Fatalf("a failing plugin: %v, published %q", err, published)
	}
}

func TestPluginHoldsJobBack(t *testing.T) {
	ctx := context.Background()
	h, jobs, j := pluginTestRig(t, `function onEvent(e) { return { change: { pause: true } }; }`)
	cur, ok := h.beforeStart(ctx, jobs, j)
	if ok || cur.State != job.Paused {
		t.Fatalf("beforeStart = %+v %v", cur, ok)
	}
}
