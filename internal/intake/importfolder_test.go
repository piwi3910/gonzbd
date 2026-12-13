package intake

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

func write(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, rel)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// Fails if "Import NZB folder" does not take every NZB of the folder through
// the intake (the watched-folder path), moves or deletes the user's files,
// lets the same files in twice, reads a folder it should refuse, or reports a
// rejected file without its reason.
func TestImportFolder(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, nil)
	dir := filepath.Join(t.TempDir(), "nzbs")
	write(t, filepath.Join(dir, "a.nzb"), nzbXML("a.bin", 1000, "a1@x", "a2@x"))
	write(t, filepath.Join(dir, "b.nzb"), nzbXML("b.bin", 1000, "b1@x"))
	write(t, filepath.Join(dir, "tv", "c.nzb"), nzbXML("c.bin", 1000, "c1@x"))
	write(t, filepath.Join(dir, "broken.nzb"), []byte("this is not an nzb"))
	write(t, filepath.Join(dir, "notes.txt"), []byte("ignored"))
	before := names(t, dir)
	opts := ImportOptions{Gap: 10 * time.Millisecond}

	t.Run("adds every NZB and leaves the folder as it was", func(t *testing.T) {
		res, err := ImportFolder(ctx, e.svc, dir, opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Added != 3 || res.Failed != 1 {
			t.Fatalf("added %d failed %d, want 3 and 1 (a, b and the sub-folder file added; broken rejected)", res.Added, res.Failed)
		}
		if len(res.Failures) != 1 || res.Failures[0].File != "broken.nzb" || res.Failures[0].Reason == "" {
			t.Fatalf("failures %+v, want broken.nzb with a reason", res.Failures)
		}
		if after := names(t, dir); !slices.Equal(before, after) {
			t.Fatalf("the folder changed: %v -> %v", before, after)
		}
		js, err := e.jobs.List(ctx, job.ListFilter{})
		if err != nil || len(js) != 3 {
			t.Fatalf("%d jobs (%v), want 3", len(js), err)
		}
	})

	t.Run("a second import adds nothing new: the jobs are duplicates", func(t *testing.T) {
		res, err := ImportFolder(ctx, e.svc, dir, opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Added != 0 || res.Failed != 4 {
			t.Fatalf("added %d failed %d, want 0 and 4", res.Added, res.Failed)
		}
		if after := names(t, dir); !slices.Equal(before, after) {
			t.Fatalf("the folder changed: %v -> %v", before, after)
		}
	})

	t.Run("sub-folders are categories when asked", func(t *testing.T) {
		e2 := newEnv(t, nil)
		res, err := ImportFolder(ctx, e2.svc, dir, ImportOptions{Gap: 10 * time.Millisecond, CategoryFromSubfolder: true})
		if err != nil {
			t.Fatal(err)
		}
		if res.Added != 3 {
			t.Fatalf("added %d, want 3", res.Added)
		}
		js, _ := e2.jobs.List(ctx, job.ListFilter{Category: "tv"})
		if len(js) != 1 || js[0].Name != "c" {
			t.Fatalf("tv jobs %+v, want the one from the tv sub-folder", js)
		}
	})

	t.Run("refuses folders it should not read", func(t *testing.T) {
		file := filepath.Join(dir, "a.nzb")
		for name, p := range map[string]string{
			"empty": "", "relative": "nzbs", "dotdot": dir + "/../nzbs", "missing": filepath.Join(dir, "nope"), "a file": file,
		} {
			if _, err := ImportFolder(ctx, e.svc, p, opts); !errors.Is(err, ErrImportPath) {
				t.Errorf("%s: err %v, want ErrImportPath", name, err)
			}
		}
		if os.Getuid() != 0 {
			locked := filepath.Join(t.TempDir(), "locked")
			if err := os.Mkdir(locked, 0o000); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(locked, 0o700) }) //nolint:gosec // a test folder, made removable again
			if _, err := ImportFolder(ctx, e.svc, locked, opts); !errors.Is(err, ErrImportPath) {
				t.Errorf("unreadable: err %v, want ErrImportPath", err)
			}
		}
	})

	t.Run("the watched folder behaviour is unchanged: it still moves what it took", func(t *testing.T) {
		watched := filepath.Join(t.TempDir(), "watched")
		write(t, filepath.Join(watched, "w.nzb"), nzbXML("w.bin", 1000, "w1@x"))
		w := NewWatcher(WatchOptions{Dir: watched, Submit: e.svc})
		if _, _, err := w.ScanStable(ctx, 10*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		if got := names(t, watched); !slices.Equal(got, []string{filepath.Join(ProcessedDir, "w.nzb")}) {
			t.Fatalf("watched folder holds %v, want the file under %s", got, ProcessedDir)
		}
	})
}
