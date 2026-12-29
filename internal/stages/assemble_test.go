package stages

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// A killed extraction leaves its temporary file in _unpacked. Assembling the
// output must not link it into the tree that is published.
func TestAssembleSkipsInterruptedExtractionTempFiles(t *testing.T) {
	src, stage := t.TempDir(), t.TempDir()
	write(t, filepath.Join(src, UnpackedDir, "Movie.mkv"), []byte("movie"))
	write(t, filepath.Join(src, UnpackedDir, "sub", "Movie.srt"), []byte("subs"))
	write(t, filepath.Join(src, UnpackedDir, ".gonzo-e7e17208f288.part"), []byte("half"))
	write(t, filepath.Join(src, UnpackedDir, "sub", ".gonzo-0123456789ab.part"), []byte("half"))
	write(t, filepath.Join(src, UnpackedDir, ".gonzo-notmine.part"), []byte("a real file of that name"))
	s := &Set{log: slog.New(slog.NewTextHandler(io.Discard, nil))}

	n, err := s.assemble(src, stage, false)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	_ = filepath.WalkDir(stage, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(stage, p)
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	want := map[string]bool{"Movie.mkv": true, "sub/Movie.srt": true, ".gonzo-notmine.part": true}
	if n != len(want) || len(got) != len(want) {
		t.Fatalf("assembled %d files %v, want %v", n, got, want)
	}
	for _, g := range got {
		if !want[g] {
			t.Errorf("unexpected file %q in the output", g)
		}
	}
}
