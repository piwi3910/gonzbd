package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func put(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(p string) string {
	b, _ := os.ReadFile(p) //nolint:gosec // a file of the test
	return string(b)
}

func list(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func TestPublishFiles(t *testing.T) {
	// Fails if a file lands on one that is there, a link out of the category folder is followed,
	// a copy is not validated, or a rerun of a stopped publish puts a second copy.
	for _, name := range []string{"link", "copy"} {
		t.Run(name, func(t *testing.T) {
			root, stage := t.TempDir(), t.TempDir()
			dest := filepath.Join(root, "Show", "Season 1")
			put(t, stage, "a.mkv", "episode")
			put(t, stage, "sub/a.srt", "subs")
			put(t, dest, "other.mkv", "other episode")
			o := PublishOptions{}
			if name == "copy" {
				o.SameFS = func(a, b string) (bool, error) { return false, nil }
			}
			crossed := 0
			o.OnCrossDevice = func() { crossed++ }
			moves := []FileMove{{From: "a.mkv", To: "Show - S01E01.mkv"}, {From: "sub/a.srt", To: "x/Show - S01E01.srt"}}
			if err := PublishFiles(context.Background(), root, stage, dest, moves, o, false); err != nil {
				t.Fatal(err)
			}
			if got := list(t, dest); !reflect.DeepEqual(got, []string{"Show - S01E01.mkv", "other.mkv", "x/Show - S01E01.srt"}) {
				t.Fatalf("destination holds %v", got)
			}
			if got := list(t, stage); len(got) != 0 {
				t.Errorf("staged files left: %v", got)
			}
			if read(filepath.Join(dest, "other.mkv")) != "other episode" {
				t.Error("another job's file was touched")
			}
			if (name == "copy") != (crossed == 1) {
				t.Errorf("cross-device notified %d times", crossed)
			}

			// A name that is taken is refused, never overwritten.
			put(t, stage, "b.mkv", "second")
			err := PublishFiles(context.Background(), root, stage, dest, []FileMove{{From: "b.mkv", To: "other.mkv"}}, o, false)
			if !errors.Is(err, ErrDestinationFile) {
				t.Fatalf("got %v, want ErrDestinationFile", err)
			}
			if read(filepath.Join(dest, "other.mkv")) != "other episode" {
				t.Error("a taken name was overwritten")
			}

			// A stopped run comes back with the same moves: what is placed counts, the rest follows.
			put(t, stage, "c.mkv", "third")
			put(t, stage, "c.nfo", "nfo")
			put(t, dest, "C.mkv", "third")
			again := []FileMove{{From: "c.mkv", To: "C.mkv"}, {From: "c.nfo", To: "C.nfo"}}
			if err := PublishFiles(context.Background(), root, stage, dest, again, o, false); !errors.Is(err, ErrDestinationFile) {
				t.Fatalf("without resume got %v", err)
			}
			if err := PublishFiles(context.Background(), root, stage, dest, again, o, true); err != nil {
				t.Fatalf("resume: %v", err)
			}
			if got := list(t, dest); !reflect.DeepEqual(got, []string{"C.mkv", "C.nfo", "Show - S01E01.mkv", "other.mkv", "x/Show - S01E01.srt"}) {
				t.Errorf("after resume %v", got)
			}
		})
	}
}

func TestPublishFilesStaysInTheCategoryFolder(t *testing.T) {
	root, outside, stage := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skip("no symlinks:", err)
	}
	put(t, stage, "a.mkv", "x")
	err := PublishFiles(context.Background(), root, stage, filepath.Join(root, "link", "Show"), []FileMove{{From: "a.mkv", To: "a.mkv"}}, PublishOptions{}, false)
	if !errors.Is(err, ErrOutsideDestination) {
		t.Fatalf("got %v, want ErrOutsideDestination", err)
	}
	if got := list(t, outside); len(got) != 0 {
		t.Errorf("a file was published outside: %v", got)
	}
	for _, to := range []string{"../escape.mkv", "a/../../escape.mkv"} {
		put(t, stage, "a.mkv", "x")
		err := PublishFiles(context.Background(), root, stage, filepath.Join(root, "ok"), []FileMove{{From: "a.mkv", To: to}}, PublishOptions{}, false)
		if !errors.Is(err, ErrOutsideDestination) {
			t.Errorf("%q: got %v", to, err)
		}
	}
}

func TestRemoveOutputFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "tv", "Show", "Season 1")
	put(t, dir, "mine.mkv", "1")
	put(t, dir, "mine.srt", "2")
	put(t, dir, "theirs.mkv", "3")
	put(t, root, "tv/Other/Season 1/only.mkv", "4")
	roots := []string{root, filepath.Join(root, "tv")}
	if err := RemoveOutputFiles(roots, dir, []string{"mine.mkv", "mine.srt", "../../../../etc/passwd", "gone.mkv"}); err != nil {
		t.Fatal(err)
	}
	if got := list(t, root); !reflect.DeepEqual(got, []string{"tv/Other/Season 1/only.mkv", "tv/Show/Season 1/theirs.mkv"}) {
		t.Fatalf("after removing one job's files: %v", got)
	}
	// The last files of a folder take the empty folders with them, never the category folder.
	if err := RemoveOutputFiles(roots, dir, []string{"theirs.mkv"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "tv", "Show")); !os.IsNotExist(err) {
		t.Errorf("empty show folder left: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "tv")); err != nil {
		t.Errorf("category folder removed: %v", err)
	}
	// A folder outside the roots is refused.
	other := t.TempDir()
	put(t, other, "x.mkv", "x")
	if err := RemoveOutputFiles(roots, other, []string{"x.mkv"}); !errors.Is(err, ErrUnsafePath) {
		t.Errorf("got %v", err)
	}
}

func TestFreeFile(t *testing.T) {
	taken := map[string]bool{"a.mkv": true, "a (2).mkv": true, "d/b": true, "noext (2)": false}
	for in, want := range map[string]string{"a.mkv": "a (3).mkv", "d/b": "d/b (2)", "free.mkv": "free.mkv"} {
		if got := FreeFile(in, func(p string) bool { return taken[p] }); got != want {
			t.Errorf("FreeFile(%q) = %q, want %q", in, got, want)
		}
	}
}
