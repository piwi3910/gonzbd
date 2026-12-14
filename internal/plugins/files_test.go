package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stagingRig makes a staging folder next to a folder that must never be touched, with the
// kinds of path a hostile plugin would try: a link to a folder outside, a link to a file
// outside, and files with ordinary and odd names.
type stagingRig struct {
	stage, outside string
}

func newStagingRig(t *testing.T) stagingRig {
	t.Helper()
	base := t.TempDir()
	r := stagingRig{stage: filepath.Join(base, "stage"), outside: filepath.Join(base, "outside")}
	for _, d := range []string{r.stage, filepath.Join(r.stage, "sub", "deep"), filepath.Join(r.stage, "empty"), r.outside} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for p, body := range map[string]string{
		filepath.Join(r.stage, "movie.mkv"):             "movie",
		filepath.Join(r.stage, "movie.nfo"):             "nfo",
		filepath.Join(r.stage, "sub", "deep", "a.txt"):  "a",
		filepath.Join(r.stage, "sub", "b.txt"):          "bb",
		filepath.Join(r.outside, "secret.txt"):          "secret",
		filepath.Join(r.outside, "folder-file.txt"):     "folder",
		filepath.Join(r.stage, "sub", "..weird..name"):  "w",
		filepath.Join(r.stage, "back\\slash-name.file"): "bs",
	} {
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{
		filepath.Join(r.stage, "dirlink"):   r.outside,
		filepath.Join(r.stage, "filelink"):  filepath.Join(r.outside, "secret.txt"),
		filepath.Join(r.stage, "relescape"): filepath.Join("..", "outside", "secret.txt"),
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("no symbolic links here: %v", err)
		}
	}
	return r
}

func (r stagingRig) outsideIntact(t *testing.T) {
	t.Helper()
	for _, f := range []string{"secret.txt", "folder-file.txt"} {
		if _, err := os.Stat(filepath.Join(r.outside, f)); err != nil {
			t.Fatalf("a file outside the staging folder was touched: %s: %v", f, err)
		}
	}
}

func filesHost(t *testing.T, e *testEnv, caps []Capability, hook, dir string) *Host {
	t.Helper()
	e.write("files-x", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: caps, Hooks: []string{HookBeforePublish}},
		map[string][]byte{"index.js": []byte("function onEvent(){}")})
	e.enable("files-x")
	return &Host{m: e.mgr, p: e.mgr.get("files-x"), hook: hook, files: dir}
}

func hostCode(err error) string {
	var he *HostError
	if errors.As(err, &he) {
		return he.Code
	}
	return ""
}

// TestPluginFilesScope fails if the "files" capability reaches a path outside the staging folder
// of the job: with "..", an absolute path, a backslash, a path that is not in its plain form, a
// link to a folder outside (a path through it, or listing into it), or a link to a file outside
// (which may be removed itself, never followed). It fails too if one refused path in a call does
// not refuse the whole call before anything is removed, if a plugin without the capability or at
// another hook gets files, or a folder that still holds files is removed.
func TestPluginFilesScope(t *testing.T) {
	ctx := context.Background()
	rig := newStagingRig(t)
	e := newEnv(t)
	h := filesHost(t, e, []Capability{CapEvents, CapFiles}, HookBeforePublish, rig.stage)

	// Listing: files and links of the staged tree, nothing of what a link points at.
	out, err := h.Call(ctx, "files.list", nil)
	if err != nil {
		t.Fatal(err)
	}
	var listed struct {
		Files []stagedFile `json:"files"`
	}
	if err := json.Unmarshal(out, &listed); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range listed.Files {
		got[f.Path] = f.Kind
	}
	for p, kind := range map[string]string{
		"movie.mkv": "file", "movie.nfo": "file", "sub/b.txt": "file", "sub/deep/a.txt": "file",
		"dirlink": "link", "filelink": "link", "relescape": "link",
	} {
		if got[p] != kind {
			t.Errorf("files.list: %q is %q, want %q (all: %v)", p, got[p], kind, got)
		}
	}
	for p := range got {
		if strings.HasPrefix(p, "dirlink/") || strings.Contains(p, "secret") || strings.Contains(p, "folder-file") {
			t.Errorf("files.list went through a link: %q", p)
		}
	}

	abs := filepath.Join(rig.outside, "secret.txt")
	refused := []string{
		"../outside/secret.txt", "sub/../../outside/secret.txt", "..", "../", abs, "/etc/passwd", "C:/Windows/x", "C:x",
		"dirlink/secret.txt", "dirlink/folder-file.txt", "sub/../movie.nfo", "./movie.nfo", "sub//b.txt", "sub/", "", ".",
		"a\\b", "sub\\b.txt", "movie.nfo\x00", "sub/b.txt\n", strings.Repeat("a/", 600) + "x",
	}
	for _, p := range refused {
		args, _ := json.Marshal(map[string]any{"paths": []string{"movie.nfo", p}}) // a good path with it
		if _, err := h.Call(ctx, "files.remove", args); hostCode(err) != CodeBadRequest {
			t.Errorf("files.remove %q: %v, want bad_request", p, err)
		}
	}
	rig.outsideIntact(t)
	if _, err := os.Stat(filepath.Join(rig.stage, "movie.nfo")); err != nil {
		t.Fatalf("a refused call removed the good path it came with: %v", err)
	}

	// A link to a file outside is removed itself; what it points at stays.
	for _, link := range []string{"filelink", "relescape"} {
		if _, err := h.Call(ctx, "files.remove", []byte(`{"paths":["`+link+`"]}`)); err != nil {
			t.Fatalf("removing the link %s: %v", link, err)
		}
		if _, err := os.Lstat(filepath.Join(rig.stage, link)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the link %s is still there: %v", link, err)
		}
	}
	// A link to a folder outside is removed itself too, and the folder keeps its files.
	if _, err := h.Call(ctx, "files.remove", []byte(`{"paths":["dirlink"]}`)); err != nil {
		t.Fatal(err)
	}
	rig.outsideIntact(t)

	// Files, a folder that is empty, a missing path, and a folder that still holds files.
	out, err = h.Call(ctx, "files.remove", []byte(`{"paths":["sub/deep/a.txt","sub/deep","empty","nothing.txt","sub","movie.nfo"]}`))
	if err != nil {
		t.Fatal(err)
	}
	var res struct{ Removed, Missing, Kept int }
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	if res.Removed != 4 || res.Missing != 1 || res.Kept != 1 {
		t.Errorf("result = %+v, want 4 removed (a.txt, deep, empty, movie.nfo), 1 missing, 1 kept (sub)", res)
	}
	for _, p := range []string{"sub/deep", "empty", "movie.nfo"} {
		if _, err := os.Lstat(filepath.Join(rig.stage, p)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is still there", p)
		}
	}
	if _, err := os.Stat(filepath.Join(rig.stage, "sub", "b.txt")); err != nil {
		t.Errorf("a file of a folder that was kept is gone: %v", err)
	}
	rig.outsideIntact(t)

	// A call may not name more than the limit.
	many := make([]string, MaxFileRemovals+1)
	for i := range many {
		many[i] = "x.txt"
	}
	args, _ := json.Marshal(map[string]any{"paths": many})
	if _, err := h.Call(ctx, "files.remove", args); hostCode(err) != CodeBadRequest {
		t.Errorf("too many paths: %v", err)
	}

	// Another hook has no files; a plugin without the capability is denied.
	other := &Host{m: e.mgr, p: h.p, hook: HookJobAdded}
	for _, op := range []string{"files.list", "files.remove"} {
		if _, err := other.Call(ctx, op, []byte(`{"paths":["movie.mkv"]}`)); hostCode(err) != CodeNotFound {
			t.Errorf("%s outside the before-publish hook: %v", op, err)
		}
	}
	e2 := newEnv(t)
	denied := filesHost(t, e2, []Capability{CapEvents}, HookBeforePublish, rig.stage)
	for _, op := range []string{"files.list", "files.remove"} {
		if _, err := denied.Call(ctx, op, []byte(`{"paths":["movie.mkv"]}`)); hostCode(err) != CodeDenied {
			t.Errorf("%s without the capability: %v", op, err)
		}
	}
	if _, err := os.Stat(filepath.Join(rig.stage, "movie.mkv")); err != nil {
		t.Fatalf("a denied call removed a file: %v", err)
	}
}

// TestPluginFilesJavaScript runs the host API from a JavaScript plugin through the manager: the
// staging folder reaches a plugin only at postprocess.before_publish, a script that tries to
// leave it fails, and one that stays inside removes what it names.
func TestPluginFilesJavaScript(t *testing.T) {
	ctx := context.Background()
	rig := newStagingRig(t)
	e := newEnv(t, func(o *Options) { o.MaxFailures = 100 })
	e.write("js-files", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapFiles, CapLog},
		Hooks: []string{HookJobAdded, HookBeforePublish}}, map[string][]byte{"index.js": []byte(`
function onEvent(e) {
  if (e.type === "job.added") {
    try { gonzbd.files.list(); } catch (err) { console.log("added: " + err.code); }
    return;
  }
  var files = gonzbd.files.list().files.map(function (f) { return f.path; });
  console.log("listed " + files.length);
  try { gonzbd.files.remove(["../outside/secret.txt"]); console.log("escaped"); } catch (err) { console.log("refused: " + err.code); }
  var r = gonzbd.files.remove(["movie.nfo"]);
  console.log("removed " + r.removed);
}`)})
	e.enable("js-files")
	e.mgr.RunSync(ctx, HookJobAdded, e.job())
	e.mgr.RunSync(WithStagingDir(ctx, rig.stage), HookBeforePublish, e.job())
	rig.outsideIntact(t)
	if _, err := os.Stat(filepath.Join(rig.stage, "movie.nfo")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("movie.nfo was not removed: %v", err)
	}
	logs, _ := e.mgr.Logs("js-files")
	var text []string
	for _, l := range logs {
		text = append(text, l.Msg)
	}
	all := strings.Join(text, "\n")
	for _, want := range []string{"added: not_found", "refused: bad_request", "removed 1"} {
		if !strings.Contains(all, want) {
			t.Errorf("the plugin's log lacks %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "escaped") {
		t.Error("the plugin reached a file outside the staging folder")
	}
	// Without a staging folder in the context (every other caller) the hook has no files.
	e.mgr.RunSync(ctx, HookBeforePublish, e.job())
	logs, _ = e.mgr.Logs("js-files")
	last := logs[len(logs)-1].Msg
	if strings.Contains(last, "removed") {
		t.Errorf("a hook without a staging folder removed files: %s", last)
	}
}

// TestFilesCapabilityManifest fails if a manifest may ask for the capability without the hook it
// works at, or a remote plugin may ask for it.
func TestFilesCapabilityManifest(t *testing.T) {
	base := Manifest{ID: "x1", Name: "x", Version: "1.0.0", Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents, CapFiles}}
	ok := base
	ok.Hooks = []string{HookBeforePublish}
	if err := ok.Validate(); err != nil {
		t.Fatalf("a valid manifest: %v", err)
	}
	for name, m := range map[string]Manifest{
		"no hook":    base,
		"wrong hook": func() Manifest { m := base; m.Hooks = []string{HookJobAdded}; return m }(),
		"remote": func() Manifest {
			m := ok
			m.Kind, m.Entry, m.Hosts = KindRemote, "http://127.0.0.1:1/e", []string{"127.0.0.1:1"}
			return m
		}(),
	} {
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "files") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
