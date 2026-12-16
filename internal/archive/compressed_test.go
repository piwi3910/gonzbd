package archive

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestExtractSingleCompressed covers a .gz, .xz, .bz2 or .zst file that holds
// one file, not a tar: it is written out under the archive's name without the
// extension, byte for byte, found by its magic bytes rather than its name.
// It fails if the output name, the content or the limits are wrong.
func TestExtractSingleCompressed(t *testing.T) {
	want := expectedTree(t)["docs/readme.txt"]
	for _, ext := range []string{"gz", "xz", "bz2", "zst"} {
		name := "single-readme.txt." + ext
		t.Run(ext, func(t *testing.T) {
			dest := t.TempDir()
			res, err := Extract(context.Background(), filepath.Join(fixtureDir, name), Options{Dest: dest})
			if err != nil {
				t.Fatal(err)
			}
			assertTree(t, dest, map[string]wantFile{"single-readme.txt": want})
			if len(res.Files) != 1 || res.Bytes != want.size {
				t.Errorf("Result = %+v", res)
			}
		})
		t.Run(ext+"/renamed-to-a-name-without-extension", func(t *testing.T) {
			dest := t.TempDir()
			if _, err := Extract(context.Background(), writeTemp("obfuscated", readFixture(t, name))(t), Options{Dest: dest}); err != nil {
				t.Fatal(err)
			}
			assertTree(t, dest, map[string]wantFile{"obfuscated.out": want})
		})
		t.Run(ext+"/size-limit", func(t *testing.T) {
			dest := t.TempDir()
			_, err := Extract(context.Background(), filepath.Join(fixtureDir, name), Options{Dest: dest, MaxBytes: 100})
			if !errors.Is(err, ErrLimit) {
				t.Fatalf("error = %v, want ErrLimit", err)
			}
			assertEmptyDir(t, dest)
		})
		t.Run(ext+"/truncated", func(t *testing.T) {
			dest := t.TempDir()
			b := readFixture(t, name)
			_, err := Extract(context.Background(), writeTemp("cut."+ext, b[:len(b)-len(b)/3])(t), Options{Dest: dest})
			if !errors.Is(err, ErrCorrupt) {
				t.Fatalf("error = %v, want ErrCorrupt", err)
			}
			assertEmptyDir(t, dest)
		})
	}
	t.Run("existing-file-is-not-overwritten", func(t *testing.T) {
		dest := t.TempDir()
		if err := os.WriteFile(filepath.Join(dest, "single-readme.txt"), []byte("mine"), 0o600); err != nil {
			t.Fatal(err)
		}
		res, err := Extract(context.Background(), filepath.Join(fixtureDir, "single-readme.txt.gz"), Options{Dest: dest})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Rejected) != 1 || res.Rejected[0].Kind != RejectCollision {
			t.Fatalf("Rejected = %+v, want one collision", res.Rejected)
		}
		if b, _ := os.ReadFile(filepath.Join(dest, "single-readme.txt")); string(b) != "mine" { //nolint:gosec // test path
			t.Errorf("the existing file was overwritten")
		}
	})
}

// FuzzExtractTar feeds malformed tar, tar.gz, tar.xz, tar.bz2, tar.zst and
// single compressed files through Extract. It fails if a malformed input makes
// a decoder or the sink panic, hang past the timeout, or write outside Dest.
func FuzzExtractTar(f *testing.F) {
	names := []string{
		"tar-plain.tar", "tar-gzip.tar.gz", "tar-xz.tar.xz", "tar-bzip2.tar.bz2", "tar-zstd.tar.zst",
		"single-readme.txt.gz", "single-readme.txt.xz", "single-readme.txt.bz2", "single-readme.txt.zst",
	}
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(fixtureDir, name)) //nolint:gosec // fixed fixture names
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		base := t.TempDir()
		arc := filepath.Join(base, "fuzz.tar.gz") // detection goes by the magic bytes, not the name
		if err := os.WriteFile(arc, data, 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = Extract(ctx, arc, Options{Dest: filepath.Join(base, "dest"), MaxDictMB: 64, MaxBytes: 64 << 20})
		ents, err := os.ReadDir(base)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if e.Name() != "fuzz.tar.gz" && e.Name() != "dest" {
				t.Fatalf("extraction created %q outside the destination", e.Name())
			}
		}
	})
}
