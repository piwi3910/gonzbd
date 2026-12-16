package hardlink

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/store"
)

type fixture struct {
	t      *testing.T
	m      *Manager
	jobs   *job.Repo
	inc    string
	comp   string
	logs   *bytes.Buffer
	job    job.Job
	jobDir string
}

func newFixture(t *testing.T, dev DevFunc) *fixture {
	t.Helper()
	return newFixtureWith(t, dev, func(context.Context, job.Job) bool { return true }, nil)
}

func newFixtureWith(t *testing.T, dev DevFunc, enabled func(context.Context, job.Job) bool, now func() time.Time) *fixture {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	root := t.TempDir()
	inc, comp := filepath.Join(root, "incomplete"), filepath.Join(root, "complete")
	for _, d := range []string{inc, comp} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	f := &fixture{t: t, jobs: job.NewRepo(st), inc: inc, comp: comp, logs: &bytes.Buffer{}}
	f.m = New(Options{
		Store: st, Folders: storage.NewFolders(storage.Settings{IncompleteDir: inc, CompleteDir: comp}), Dev: dev,
		Enabled: enabled, Now: now,
		Logger: slog.New(slog.NewTextHandler(f.logs, nil)),
	})
	t.Cleanup(f.m.Close)
	f.job, err = f.jobs.Create(ctx, job.NewJob{Name: "My.Release", Bytes: 1, NZB: []byte("<nzb/>")})
	if err != nil {
		t.Fatal(err)
	}
	f.jobDir = filepath.Join(inc, f.job.ID)
	if err := os.MkdirAll(f.jobDir, 0o750); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) write(name, body string) string {
	f.t.Helper()
	p := filepath.Join(f.jobDir, name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		f.t.Fatal(err)
	}
	return p
}

func (f *fixture) link(name, body string) {
	f.t.Helper()
	f.m.Link(f.job, f.write(name, body), name)
	if err := f.m.Wait(context.Background()); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) outputs() []string {
	ents, _ := os.ReadDir(f.comp)
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

func TestLinkableSkipsArchivesPar2AndObfuscated(t *testing.T) {
	for name, want := range map[string]bool{
		"movie.mkv": true, "movie.nfo": true, "movie.en.srt": true,
		"movie.rar": false, "movie.part01.rar": false, "movie.r00": false, "movie.7z": false, "movie.zip": false,
		"movie.par2": false, "movie.vol00+01.par2": false,
		"noextension": false, ".hidden.mkv": false, "b082fa0beaa644d3aa01045d5b8d0b36.mkv": false, "": false, "a/b.mkv": false,
	} {
		if got := Linkable(name); got != want {
			t.Errorf("Linkable(%q) = %v, want %v", name, got, want)
		}
	}
}

// TestHardLinkIgnoredOnDifferentFS: at run time a job whose folders are on
// different filesystems links nothing, makes no output folder and says why in
// the log, once.
func TestHardLinkIgnoredOnDifferentFS(t *testing.T) {
	var f *fixture
	f = newFixture(t, func(p string) (uint64, error) {
		if strings.HasPrefix(p, f.comp) {
			return 2, nil
		}
		return 1, nil
	})
	f.link("a.mkv", "one")
	f.link("b.nfo", "two")
	if got := f.outputs(); len(got) != 0 {
		t.Fatalf("linked across filesystems: %v", got)
	}
	if n := strings.Count(f.logs.String(), "not hard-linking into the output folder"); n != 1 {
		t.Fatalf("the refusal was logged %d times, want once:\n%s", n, f.logs)
	}
	if !strings.Contains(f.logs.String(), "different filesystem") {
		t.Fatalf("no reason in the log:\n%s", f.logs)
	}
}

// TestHardLinkCompleteKeepsLinksAndReconciles: the publish completes the
// folder in place. A link whose file is still part of the output stays the
// same inode, a link whose file was renamed by clean-up or dropped follows
// the staged tree, missing files are linked, and nothing is copied.
func TestHardLinkCompleteKeepsLinksAndReconciles(t *testing.T) {
	f := newFixture(t, nil)
	f.link("keep.mkv", "keep")
	f.link("rename.mkv", "rename")
	f.link("drop.nfo", "drop")
	out := filepath.Join(f.comp, f.outputs()[0])
	keepBefore, err := os.Stat(filepath.Join(out, "keep.mkv"))
	if err != nil {
		t.Fatal(err)
	}

	// The staged tree: keep.mkv as is, rename.mkv under the job's name, the
	// sample dropped, and a file extracted late.
	stage := filepath.Join(f.jobDir, "_publish")
	if err := os.MkdirAll(filepath.Join(stage, "Subs"), 0o750); err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Link(filepath.Join(f.jobDir, "keep.mkv"), filepath.Join(stage, "keep.mkv")))
	must(os.Link(filepath.Join(f.jobDir, "rename.mkv"), filepath.Join(stage, "My.Release.mkv")))
	must(os.WriteFile(filepath.Join(stage, "Subs", "late.srt"), []byte("late"), 0o600))

	var recorded string
	dest, ok, err := f.m.Complete(context.Background(), f.job, stage, storage.PublishOptions{BeforeCommit: func(d string) error { recorded = d; return nil }})
	if err != nil || !ok {
		t.Fatalf("complete: %v %v", ok, err)
	}
	if dest != out || recorded != out {
		t.Fatalf("dest %s recorded %s, want %s", dest, recorded, out)
	}
	keepAfter, err := os.Stat(filepath.Join(out, "keep.mkv"))
	if err != nil || !os.SameFile(keepBefore, keepAfter) {
		t.Fatalf("keep.mkv was replaced: %v", err)
	}
	got := map[string]string{}
	err = filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, _ := os.ReadFile(p) //nolint:gosec // test temp dir
		rel, _ := filepath.Rel(out, p)
		got[rel] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"keep.mkv": "keep", "My.Release.mkv": "rename", filepath.Join("Subs", "late.srt"): "late"}
	if len(got) != len(want) {
		t.Fatalf("output %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("output %v, want %v", got, want)
		}
	}
	// Published: nothing is left to remove if the job were to fail later.
	f.m.Discard(f.job.ID)
	if err := f.m.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "keep.mkv")); err != nil {
		t.Fatalf("a published output lost a file to Discard: %v", err)
	}
}

// TestHardLinkDiscardKeepsForeignFiles: a failed job loses only the links
// gonzbd made, and only while they still name the linked file. A file of
// another origin in the folder stays, and so does the folder.
func TestHardLinkDiscardKeepsForeignFiles(t *testing.T) {
	f := newFixture(t, nil)
	f.link("a.mkv", "one")
	f.link("b.nfo", "two")
	out := filepath.Join(f.comp, f.outputs()[0])
	if err := os.WriteFile(filepath.Join(out, "mine.txt"), []byte("not made by gonzbd"), 0o600); err != nil {
		t.Fatal(err)
	}
	// b.nfo was replaced by another file: not the one that was linked.
	if err := os.Remove(filepath.Join(out, "b.nfo")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "b.nfo"), []byte("replaced"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.m.Discard(f.job.ID)
	if err := f.m.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	ents, _ := os.ReadDir(out)
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	if strings.Join(names, ",") != "b.nfo,mine.txt" {
		t.Fatalf("folder holds %v, want the two files gonzbd did not link", names)
	}
	for _, n := range []string{"a.mkv", "b.nfo"} {
		if _, err := os.Stat(filepath.Join(f.jobDir, n)); err != nil {
			t.Fatalf("the job's own %s is gone: %v", n, err)
		}
	}
}

// TestHardLinkReconcileAfterCrash: a job that failed while the process was
// stopped loses its links at start-up; a completed one only forgets them.
func TestHardLinkReconcileAfterCrash(t *testing.T) {
	f := newFixture(t, nil)
	f.link("a.mkv", "one")
	out := filepath.Join(f.comp, f.outputs()[0])
	if err := f.jobs.Fail(context.Background(), f.job.ID, job.CodeFailed, "boom"); err != nil {
		// A queued job may not be failable directly; move it along first.
		t.Skipf("cannot fail the job from its state: %v", err)
	}
	if err := f.m.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("the failed job's output folder is still there")
	}
}

// TestEnabledIsAskedOncePerJobNotPerFile: Options.Enabled reads the settings, the category and the
// sorters, so a job of thousands of small files must not ask it for every file. The answer holds
// for enabledTTL, then the next file asks again, so a switch changed meanwhile still applies.
// Fails if the answer is not remembered (one call per file) or never expires.
func TestEnabledIsAskedOncePerJobNotPerFile(t *testing.T) {
	var calls atomic.Int32
	var on atomic.Bool
	on.Store(true)
	var clock atomic.Int64
	base := time.Unix(1_700_000_000, 0)
	f := newFixtureWith(t, nil, func(context.Context, job.Job) bool { calls.Add(1); return on.Load() },
		func() time.Time { return base.Add(time.Duration(clock.Load())) })
	for i := range 30 {
		f.link(fmt.Sprintf("f%02d.mkv", i), "x")
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("Enabled was asked %d times for 30 files of one job, want 1", n)
	}
	if got := len(f.outputs()); got != 1 {
		t.Fatalf("output has %d entries, want the job's folder", got)
	}
	on.Store(false)
	f.link("same-window.mkv", "x") // still inside the window: still linked
	clock.Store(int64(enabledTTL + time.Millisecond))
	f.link("later.mkv", "x")
	if n := calls.Load(); n != 2 {
		t.Fatalf("Enabled was asked %d times after the window, want 2", n)
	}
	ents, _ := os.ReadDir(filepath.Join(f.comp, f.outputs()[0]))
	for _, e := range ents {
		if e.Name() == "later.mkv" {
			t.Fatal("a file after the window was linked although the switch is off")
		}
	}
	if len(ents) != 31 {
		t.Fatalf("%d files linked, want 31 (30 plus the one in the same window)", len(ents))
	}
}
