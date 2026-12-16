package storage

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func write(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Fails if ValidateDir stops probing writability or maps errors to the wrong reason.
func TestStorageValidation(t *testing.T) {
	base := t.TempDir()
	var de *DirError

	err := ValidateDir(filepath.Join(base, "nope"), ValidateOptions{MustExist: true})
	if !errors.As(err, &de) || de.Reason != ReasonNotExist || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("missing dir: got %v", err)
	}
	if err := ValidateDir(filepath.Join(base, "nope"), ValidateOptions{}); err == nil {
		t.Fatal("missing dir without Create must be rejected")
	}

	file := filepath.Join(base, "f")
	write(t, file, "x")
	err = ValidateDir(file, ValidateOptions{})
	if !errors.As(err, &de) || de.Reason != ReasonNotDir {
		t.Fatalf("file as dir: got %v", err)
	}

	made := filepath.Join(base, "a", "b")
	if err := ValidateDir(made, ValidateOptions{Create: true}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := ValidateDir(made, ValidateOptions{MustExist: true}); err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(made); len(ents) != 0 {
		t.Fatalf("probe file left behind: %v", ents)
	}

	if err := ValidateDir("", ValidateOptions{}); err == nil {
		t.Fatal("empty path accepted")
	}

	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	ro := filepath.Join(base, "ro")
	if err := os.Mkdir(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	err = ValidateDir(ro, ValidateOptions{MustExist: true})
	if !errors.As(err, &de) || de.Reason != ReasonPermission {
		t.Fatalf("unwritable dir: got %v", err)
	}
	// Creating below an unwritable parent is rejected with the reason too.
	err = ValidateDir(filepath.Join(ro, "sub"), ValidateOptions{Create: true})
	if !errors.As(err, &de) || de.Reason != ReasonPermission {
		t.Fatalf("create under unwritable dir: got %v", err)
	}
}

// Fails if the same-filesystem decision is inverted or ignores device ids.
func TestSameFilesystemDetection(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	same, err := SameFilesystem(a, b)
	if err != nil || !same {
		t.Fatalf("two temp dirs: same=%v err=%v", same, err)
	}
	if _, err := SameFilesystem(a, filepath.Join(a, "missing")); err == nil {
		t.Fatal("missing path must error")
	}
	dev := map[string]uint64{"x": 1, "y": 1, "z": 2}
	look := func(p string) (uint64, error) { return dev[p], nil }
	if s, _ := sameFS(look, "x", "y"); !s {
		t.Fatal("equal device ids must be the same filesystem")
	}
	if s, _ := sameFS(look, "x", "z"); s {
		t.Fatal("different device ids must not be the same filesystem")
	}
	// A real second filesystem, where the platform has one.
	if fi, err := os.Stat("/dev/shm"); err == nil && fi.IsDir() {
		same, err := SameFilesystem(a, "/dev/shm")
		t.Logf("TempDir vs /dev/shm: same=%v err=%v", same, err)
	}
}

func crossOpts() PublishOptions {
	return PublishOptions{SameFS: func(string, string) (bool, error) { return false, nil }}
}

func tree(t *testing.T, root string) {
	t.Helper()
	write(t, filepath.Join(root, "a.bin"), strings.Repeat("a", 3<<20))
	write(t, filepath.Join(root, "sub", "b.txt"), "hello")
	if err := os.MkdirAll(filepath.Join(root, "empty"), 0o750); err != nil {
		t.Fatal(err)
	}
}

func equalTrees(t *testing.T, a, b string) {
	t.Helper()
	var an, bn []string
	collect := func(root string, out *[]string) {
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, _ error) error {
			rel, _ := filepath.Rel(root, p)
			*out = append(*out, rel)
			if d.Type().IsRegular() {
				data, _ := os.ReadFile(p) //nolint:gosec // test path
				*out = append(*out, string(data))
			}
			return nil
		})
	}
	collect(a, &an)
	collect(b, &bn)
	if strings.Join(an, "\x00") != strings.Join(bn, "\x00") {
		t.Fatalf("trees differ:\n%q\n%q", an, bn)
	}
}

func noStaging(t *testing.T, parent string) {
	t.Helper()
	ents, _ := os.ReadDir(parent)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), StagingPrefix) {
			t.Fatalf("staging leftover %s", e.Name())
		}
	}
}

// Fails if the cross-filesystem path publishes before validating, leaves staging
// behind after a failed copy, or drops the source on failure.
func TestCrossFSPublish(t *testing.T) {
	ctx := context.Background()
	t.Run("copy failure leaves nothing", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "job")
		dstParent := t.TempDir()
		tree(t, src)
		o := crossOpts()
		var n atomic.Int32
		o.CopyFile = func(ctx context.Context, dst, from string) error {
			if n.Add(1) == 2 {
				return errors.New("disk exploded")
			}
			return copyFile(ctx, dst, from)
		}
		o.BeforeCommit = func(string) error { t.Fatal("must not commit after a failed copy"); return nil }
		if dest, err := Publish(ctx, src, dstParent, "out", o); err == nil || dest != "" {
			t.Fatalf("got %q, %v; want failure", dest, err)
		}
		if ents, _ := os.ReadDir(dstParent); len(ents) != 0 {
			t.Fatalf("destination not empty after failure: %v", ents)
		}
		if _, err := os.Stat(filepath.Join(src, "sub", "b.txt")); err != nil {
			t.Fatalf("source damaged: %v", err)
		}
	})
	t.Run("corrupt copy is caught by validation", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "job")
		dstParent := t.TempDir()
		tree(t, src)
		o := crossOpts()
		o.CopyFile = func(ctx context.Context, dst, from string) error {
			if err := copyFile(ctx, dst, from); err != nil {
				return err
			}
			if strings.HasSuffix(from, "b.txt") {
				return os.WriteFile(dst, []byte("hellO"), 0o600) // same size, flipped byte
			}
			return nil
		}
		if _, err := Publish(ctx, src, dstParent, "out", o); err == nil || !strings.Contains(err.Error(), "differs") {
			t.Fatalf("want validation failure, got %v", err)
		}
		if ents, _ := os.ReadDir(dstParent); len(ents) != 0 {
			t.Fatalf("destination not empty: %v", ents)
		}
	})
	t.Run("symlink refused", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "job")
		dstParent := t.TempDir()
		tree(t, src)
		if err := os.Symlink("/etc/passwd", filepath.Join(src, "link")); err != nil {
			t.Fatal(err)
		}
		if _, err := Publish(ctx, src, dstParent, "out", crossOpts()); !errors.Is(err, ErrUnsupportedEntry) {
			t.Fatalf("want ErrUnsupportedEntry, got %v", err)
		}
		noStaging(t, dstParent)
	})
	t.Run("success is byte identical, source kept by Publish", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "job")
		dstParent := t.TempDir()
		tree(t, src)
		var committed string
		o := crossOpts()
		o.BeforeCommit = func(d string) error { committed = d; return nil }
		dest, err := Publish(ctx, src, dstParent, "out", o)
		if err != nil {
			t.Fatal(err)
		}
		if dest != filepath.Join(dstParent, "out") || committed != dest {
			t.Fatalf("dest %q committed %q", dest, committed)
		}
		equalTrees(t, src, dest)
		noStaging(t, dstParent)
		if _, err := os.Stat(src); err != nil {
			t.Fatal("Publish must leave source removal to the caller")
		}
		if err := RemoveJobDir(filepath.Dir(src), filepath.Base(src)); err != nil {
			t.Fatal(err)
		}
		equalTrees(t, dest, dest)
	})
	t.Run("name collision gets a suffix", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "job")
		dstParent := t.TempDir()
		tree(t, src)
		if err := os.Mkdir(filepath.Join(dstParent, "out"), 0o750); err != nil {
			t.Fatal(err)
		}
		dest, err := Publish(ctx, src, dstParent, "out", crossOpts())
		if err != nil || filepath.Base(dest) != "out (2)" {
			t.Fatalf("got %q, %v", dest, err)
		}
	})
}

// Fails if same-filesystem publishing copies instead of renaming.
func TestSameFSPublishRenames(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "job")
	tree(t, src)
	before, _ := os.Stat(filepath.Join(src, "a.bin"))
	o := PublishOptions{CopyFile: func(context.Context, string, string) error {
		t.Fatal("same-filesystem publish must never copy")
		return nil
	}}
	dest, err := Publish(context.Background(), src, filepath.Join(base, "done"), "out", o)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filepath.Join(dest, "a.bin"))
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("file identity changed (copied): %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("source should be gone after rename")
	}
}

// Fails if the cross-device hook fires for a rename, does not fire for a copy,
// or fires for a copy that failed.
func TestPublishCrossDeviceHook(t *testing.T) {
	run := func(o PublishOptions) int {
		base := t.TempDir()
		src := filepath.Join(base, "job")
		tree(t, src)
		n := 0
		o.OnCrossDevice = func() { n++ }
		_, _ = Publish(context.Background(), src, filepath.Join(base, "done"), "out", o)
		return n
	}
	if n := run(PublishOptions{}); n != 0 {
		t.Errorf("same filesystem: hook called %d times", n)
	}
	if n := run(crossOpts()); n != 1 {
		t.Errorf("cross filesystem: hook called %d times, want 1", n)
	}
	failing := crossOpts()
	failing.CopyFile = func(context.Context, string, string) error { return os.ErrPermission }
	if n := run(failing); n != 0 {
		t.Errorf("failed copy: hook called %d times", n)
	}
}

// Fails if RemoveJobDir follows symlinks or accepts ids that escape root.
func TestCleanupScope(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "incomplete")
	outside := filepath.Join(base, "outside")
	write(t, filepath.Join(outside, "precious"), "keep")
	write(t, filepath.Join(root, "sibling", "f"), "keep")

	for _, id := range []string{"", ".", "..", "../outside", "a/b", "/abs", root, "x\x00y", `..\outside`} {
		if err := RemoveJobDir(root, id); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("id %q: want ErrUnsafePath, got %v", id, err)
		}
	}
	if err := RemoveJobDir("", "job"); !errors.Is(err, ErrUnsafePath) {
		t.Errorf("empty root: got %v", err)
	}

	// A job dir that is itself a symlink out of root is not followed or removed.
	if err := os.Symlink(outside, filepath.Join(root, "evil")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveJobDir(root, "evil"); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("symlinked job dir: got %v", err)
	}

	// A symlink inside a job dir is unlinked, its target survives.
	write(t, filepath.Join(root, "job1", "f"), "x")
	if err := os.Symlink(outside, filepath.Join(root, "job1", "ln")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveJobDir(root, "job1"); err != nil {
		t.Fatal(err)
	}
	// A root that is a symlink is resolved; the job dir still must be inside it.
	linkRoot := filepath.Join(base, "rootlink")
	if err := os.Symlink(root, linkRoot); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "job2", "f"), "x")
	if err := RemoveJobDir(linkRoot, "job2"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveJobDir(root, "never-existed"); err != nil {
		t.Fatalf("missing dir should be a no-op: %v", err)
	}

	for _, p := range []string{filepath.Join(outside, "precious"), filepath.Join(root, "sibling", "f")} {
		if b, err := os.ReadFile(p); err != nil || !bytes.Equal(b, []byte("keep")) { //nolint:gosec // test path
			t.Fatalf("%s was damaged: %v", p, err)
		}
	}
	for _, p := range []string{"job1", "job2"} {
		if _, err := os.Lstat(filepath.Join(root, p)); !os.IsNotExist(err) {
			t.Errorf("%s should be removed", p)
		}
	}
}

// Fails if a failed publish removes or alters the source.
func TestSourceKeptOnFailedPublish(t *testing.T) {
	src := filepath.Join(t.TempDir(), "job")
	tree(t, src)
	o := crossOpts()
	o.CopyFile = func(context.Context, string, string) error { return errors.New("boom") }
	if _, err := Publish(context.Background(), src, t.TempDir(), "out", o); err == nil {
		t.Fatal("want failure")
	}
	b, err := os.ReadFile(filepath.Join(src, "sub", "b.txt")) //nolint:gosec // test path
	if err != nil || string(b) != "hello" {
		t.Fatalf("source not intact: %v", err)
	}
}

// Fails if the estimate drops the overhead or hides uncertainty for unknown sizes.
func TestExtractionEstimate(t *testing.T) {
	e := EstimateExtraction(1000, 5000)
	if e.Bytes != 5500 || e.Uncertain || e.Reason == "" {
		t.Fatalf("known: %+v", e)
	}
	e = EstimateExtraction(1000, -1)
	if e.Bytes != 1100 || !e.Uncertain || !strings.Contains(e.Reason, "unknown") {
		t.Fatalf("unknown: %+v", e)
	}
	if e = EstimateExtraction(-5, -1); e.Bytes != 0 {
		t.Fatalf("negative clamp: %+v", e)
	}
}

func TestCleanStaging(t *testing.T) {
	p := t.TempDir()
	write(t, filepath.Join(p, StagingPrefix+"abc", "f"), "x")
	write(t, filepath.Join(p, "keep", "f"), "x")
	if err := CleanStaging(p); err != nil {
		t.Fatal(err)
	}
	noStaging(t, p)
	if _, err := os.Stat(filepath.Join(p, "keep", "f")); err != nil {
		t.Fatal(err)
	}
}
