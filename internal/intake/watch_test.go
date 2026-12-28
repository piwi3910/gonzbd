package intake

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

func writeFile(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil { //nolint:gosec // a path in the test's own temporary folder
		t.Fatal(err)
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func scanTwice(t *testing.T, w *Watcher) {
	t.Helper()
	for range 2 {
		if err := w.Scan(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}

// TestWatchedFolder covers GONZBD-72.1.
// Fails if: a dropped file does not become exactly one job (also across
// repeated scans), a sub-folder does not set the category, the source file is
// deleted instead of moved to .processed, or a rejected file is lost instead
// of moved to .failed with a reason.
func TestWatchedFolder(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, nil)
	if err := e.cats.Put(ctx, categoriesTV()); err != nil {
		t.Fatal(err)
	}
	watch := filepath.Join(t.TempDir(), "watch")
	w := NewWatcher(WatchOptions{Dir: watch, Submit: e.svc, Logger: e.svc.log})

	a := nzbXML("a.bin", 100, "a1@x")
	writeFile(t, filepath.Join(watch, "Movie.A.nzb"), a)
	writeFile(t, filepath.Join(watch, "tv", "Show.B.nzb"), nzbXML("b.bin", 100, "b1@x"))
	writeFile(t, filepath.Join(watch, "junk.nzb"), []byte("this is not an nzb"))
	writeFile(t, filepath.Join(watch, "notes.md"), []byte("ignored, not a kind of download"))
	scanTwice(t, w)

	jobs, err := e.jobs.List(ctx, job.ListFilter{})
	if err != nil || len(jobs) != 2 {
		t.Fatalf("%d jobs, %v; want exactly 2", len(jobs), err)
	}
	byName := map[string]job.Job{}
	for _, j := range jobs {
		byName[j.Name] = j
	}
	if byName["Movie.A"].Category != "" || byName["Show.B"].Category != "tv" || byName["Show.B"].Priority != 1 {
		t.Fatalf("jobs %+v", byName)
	}

	for _, p := range []string{"Movie.A.nzb", "tv/Show.B.nzb", "junk.nzb"} {
		if exists(filepath.Join(watch, p)) {
			t.Errorf("%s was left in the watched folder", p)
		}
	}
	for _, p := range []string{".processed/Movie.A.nzb", ".processed/Show.B.nzb", ".failed/junk.nzb", "notes.md"} {
		if !exists(filepath.Join(watch, p)) {
			t.Errorf("%s is missing", p)
		}
	}
	reason, _ := os.ReadFile(filepath.Join(watch, ".failed", "junk.nzb.reason.txt")) //nolint:gosec // test file
	if !strings.Contains(string(reason), "unsupported NZB") {
		t.Errorf("reason file %q", reason)
	}

	// More scans submit nothing more.
	scanTwice(t, w)
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 2 {
		t.Fatalf("%d jobs after more scans", n)
	}

	// The same content dropped again is a duplicate: moved to .failed, no job.
	writeFile(t, filepath.Join(watch, "Movie.A.again.nzb"), a)
	scanTwice(t, w)
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 2 {
		t.Fatalf("a duplicate file became a job (%d jobs)", n)
	}
	reason, _ = os.ReadFile(filepath.Join(watch, ".failed", "Movie.A.again.nzb.reason.txt")) //nolint:gosec // test file
	if !strings.Contains(string(reason), "duplicate") {
		t.Errorf("duplicate reason %q", reason)
	}
}

// TestWatchedFolderWaitsForStableFile covers GONZBD-72.2.
// Fails if: a file is submitted on first sight, while it is still growing, or
// after only its modification time changed.
func TestWatchedFolderWaitsForStableFile(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, nil)
	watch := t.TempDir()
	w := NewWatcher(WatchOptions{Dir: watch, Submit: e.svc})
	full := nzbXML("p.bin", 100, "p1@x", "p2@x")
	path := filepath.Join(watch, "partial.nzb")
	count := func() int { n, _ := e.jobs.Count(ctx, job.ListFilter{}); return n }
	scan := func() {
		t.Helper()
		if err := w.Scan(ctx); err != nil {
			t.Fatal(err)
		}
	}

	writeFile(t, path, full[:len(full)/2]) // half written
	scan()
	if count() != 0 {
		t.Fatal("submitted on first sight")
	}
	writeFile(t, path, full[:len(full)*3/4]) // still growing
	scan()
	if count() != 0 || !exists(path) {
		t.Fatal("submitted a file that grew between scans")
	}
	writeFile(t, path, full) // complete, but changed since the last scan
	scan()
	if count() != 0 {
		t.Fatal("submitted a file that changed since the last scan")
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	scan() // same size, new mtime: not stable yet
	if count() != 0 {
		t.Fatal("submitted after only the mtime changed")
	}
	scan() // unchanged across two scans
	if count() != 1 || exists(path) {
		t.Fatalf("stable file: %d jobs, still present %v", count(), exists(path))
	}
}
