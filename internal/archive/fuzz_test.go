package archive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// FuzzExtractRAR feeds malformed RAR bytes (seeded from the fixtures) through
// Extract and requires that it neither crashes nor writes outside Dest. A
// crash inside the C++ library would kill the test process, which is exactly
// what this catches; running it as a supervised worker (GONZBD-50) is what
// contains such a crash in production. It fails if a malformed archive makes
// UnRAR or the sink panic, hang past the timeout or escape the destination.
func FuzzExtractRAR(f *testing.F) {
	fuzzExtract(f, "fuzz.rar", []string{
		"rar5-tiny.rar", "rar4-tiny.rar", "rar5-tiny-enc.rar", "rar5-single.rar",
		"rar4-single.rar", "rar5-enc-headers.rar", "rar4-enc-data.rar", "rar5-traversal.rar",
		"rar5-symlink.rar", "rar5-multivolume.part1.rar", "rar4-multivolume.rar", "rar5-recovery.rar",
	})
}

// FuzzExtract7z does the same for 7z, including the dictionary limit.
func FuzzExtract7z(f *testing.F) {
	fuzzExtract(f, "fuzz.7z", []string{"7z-single.7z", "7z-enc-data.7z", "7z-enc-headers.7z", "7z-hostile.7z", "7z-bigdict.7z"})
}

// FuzzExtractZip does the same for ZIP: every compression method, seeded from
// the fixtures.
func FuzzExtractZip(f *testing.F) {
	fuzzExtract(f, "fuzz.zip", []string{
		"zip-stored.zip", "zip-deflate.zip", "zip-zip64.zip", "zip-method-bzip2.zip", "zip-method-lzma.zip",
		"zip-method-zstd.zip", "zip-method-xz.zip", "zip-method-deflate64.zip",
	})
}

func fuzzExtract(f *testing.F, archiveName string, seeds []string) {
	f.Helper()
	for _, name := range seeds {
		b, err := os.ReadFile(filepath.Join(fixtureDir, name)) //nolint:gosec // fixed fixture names
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		base := t.TempDir()
		arc := filepath.Join(base, archiveName)
		if err := os.WriteFile(arc, data, 0o600); err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(base, "dest")
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = Extract(ctx, arc, Options{
			Dest:       dest,
			Password:   "seed",
			MaxDictMB:  64,
			NextVolume: func(string) (string, error) { return "", os.ErrNotExist },
		})
		ents, err := os.ReadDir(base)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if e.Name() != archiveName && e.Name() != "dest" {
				t.Fatalf("extraction created %q outside the destination", e.Name())
			}
		}
	})
}
