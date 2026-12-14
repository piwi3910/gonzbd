package stages

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tree(t *testing.T, root string, files map[string]int) {
	t.Helper()
	for name, size := range files {
		write(t, filepath.Join(root, name), make([]byte, size))
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestRemoveSamples(t *testing.T) {
	root := t.TempDir()
	tree(t, root, map[string]int{
		"Movie.2020.1080p.mkv":        200000,
		"Movie.2020.1080p.nfo":        100,
		"movie-sample.mkv":            3000,
		"Sample/movie.mkv":            3000,
		"Sample/preview.jpg":          50,
		"proof.jpg":                   400,
		"Proof/proof.jpg":             400,
		"Movie.Sampler.Edition.mkv":   3000, // "Sampler" is not the word
		"resample.mkv":                3000,
		"Big.Sample.Of.Love.mkv":      150000, // named sample but not small
		"Extras/Sample.Reel.mkv":      9000,   // 4.5%: small enough
		"Extras/Sample.Long.Reel.mkv": 12000,  // 6%: too big to be a sample
	})
	var log bytes.Buffer
	n, err := RemoveSamples(root, &log)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"movie-sample.mkv", "Sample/movie.mkv", "Sample/preview.jpg", "proof.jpg", "Proof/proof.jpg", "Extras/Sample.Reel.mkv"}
	if n != len(want) {
		t.Fatalf("removed %d, want %d\n%s", n, len(want), log.String())
	}
	for _, rel := range want {
		if exists(filepath.Join(root, rel)) {
			t.Errorf("%s was not removed", rel)
		}
		if !strings.Contains(log.String(), filepath.FromSlash(rel)) {
			t.Errorf("the log does not list %s:\n%s", rel, log.String())
		}
	}
	for _, rel := range []string{
		"Movie.2020.1080p.mkv", "Movie.2020.1080p.nfo", "Movie.Sampler.Edition.mkv", "resample.mkv",
		"Big.Sample.Of.Love.mkv", "Extras/Sample.Long.Reel.mkv",
	} {
		if !exists(filepath.Join(root, rel)) {
			t.Errorf("%s was removed", rel)
		}
	}
	// The folders the removal emptied are gone; the one still holding a file stays.
	for _, rel := range []string{"Sample", "Proof"} {
		if exists(filepath.Join(root, rel)) {
			t.Errorf("the empty folder %s is still there", rel)
		}
	}
	if !exists(filepath.Join(root, "Extras")) {
		t.Error("a folder with files left was removed")
	}
}

func TestRemoveSamplesKeepsTheOnlyMedia(t *testing.T) {
	root := t.TempDir()
	tree(t, root, map[string]int{"Sample.mkv": 5000, "movie.nfo": 10})
	if n, _ := RemoveSamples(root, &bytes.Buffer{}); n != 0 {
		t.Fatalf("removed %d", n)
	}
	if !exists(filepath.Join(root, "Sample.mkv")) {
		t.Fatal("the only media file was removed")
	}
	// Without any media file there is nothing to compare with.
	root = t.TempDir()
	tree(t, root, map[string]int{"proof.jpg": 50, "book.pdf": 5000})
	if n, _ := RemoveSamples(root, &bytes.Buffer{}); n != 0 {
		t.Fatalf("removed %d", n)
	}
}

func TestRemoveSamplesOwnedOnly(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "job", ".publish")
	outside := filepath.Join(base, "library")
	tree(t, root, map[string]int{"Movie.mkv": 200000, "Sample/sample.mkv": 1000, "Keep/notes.txt": 5})
	tree(t, outside, map[string]int{"sample.mkv": 1000, "Sample/sample.mkv": 1000})
	if err := os.MkdirAll(filepath.Join(root, "Empty"), 0o750); err != nil { // empty before, not left behind by us
		t.Fatal(err)
	}
	// A link inside the job's tree to a file outside it, and one to a folder.
	linked := true
	if err := os.Symlink(filepath.Join(outside, "sample.mkv"), filepath.Join(root, "linked-sample.mkv")); err != nil {
		linked = false
	}
	if linked {
		if err := os.Symlink(filepath.Join(outside, "Sample"), filepath.Join(root, "Keep", "Sample")); err != nil {
			t.Fatal(err)
		}
	}
	var log bytes.Buffer
	n, err := RemoveSamples(root, &log)
	if err != nil || n != 1 {
		t.Fatalf("removed %d, %v\n%s", n, err, log.String())
	}
	if exists(filepath.Join(root, "Sample")) {
		t.Error("the folder the removal emptied is still there")
	}
	for _, p := range []string{filepath.Join(root, "Empty"), filepath.Join(root, "Keep", "notes.txt"), filepath.Join(root, "Movie.mkv"),
		filepath.Join(outside, "sample.mkv"), filepath.Join(outside, "Sample", "sample.mkv")} {
		if !exists(p) {
			t.Errorf("%s is gone", p)
		}
	}
	if linked && !exists(filepath.Join(root, "linked-sample.mkv")) {
		t.Error("a link was removed")
	}
	if !exists(base) || !exists(root) {
		t.Fatal("the job's folders are gone")
	}
}
