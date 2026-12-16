package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const fixtureDir = "../../testdata/archives"

const fixturePassword = "secret-pass"

// expectedTree parses testdata/archives/SHA256SUMS: relative path -> sha256 and size.
type wantFile struct {
	sha  string
	size int64
}

func expectedTree(t *testing.T) map[string]wantFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]wantFile{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		parts := strings.SplitN(line, "  ", 3)
		if len(parts) != 3 {
			t.Fatalf("bad SHA256SUMS line %q", line)
		}
		size, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		m[parts[2]] = wantFile{sha: parts[0], size: size}
	}
	return m
}

// assertTree fails unless dir holds exactly the files in want, byte for byte,
// with nothing else (no temp files, no empty extras).
func assertTree(t *testing.T, dir string, want map[string]wantFile) {
	t.Helper()
	got := map[string]wantFile{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			t.Errorf("non-regular file in output: %s", p)
			return nil
		}
		b, err := os.ReadFile(p) //nolint:gosec // walks the test output directory
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		rel, _ := filepath.Rel(dir, p)
		got[filepath.ToSlash(rel)] = wantFile{sha: hex.EncodeToString(sum[:]), size: int64(len(b))}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if g, ok := got[n]; !ok {
			t.Errorf("missing output file %q", n)
		} else if g != want[n] {
			t.Errorf("%q differs from the source: got %v, want %v", n, g, want[n])
		}
	}
	for n := range got {
		if _, ok := want[n]; !ok {
			t.Errorf("unexpected output file %q", n)
		}
	}
}

// TestExtractionMatrix extracts every fixture row of docs/archive-formats.md and
// compares the output byte for byte with the checksums of the source files.
// It fails if a row stops extracting, a supported variant silently drops or
// alters a file, or an unsupported variant stops failing with its typed error.
func TestExtractionMatrix(t *testing.T) {
	want := expectedTree(t)

	rows := []struct {
		name     string
		archive  string
		password string
	}{
		{"rar5-single", "rar5-single.rar", ""},
		{"rar5-stored", "rar5-stored.rar", ""},
		{"rar5-solid", "rar5-solid.rar", ""},
		{"rar5-multivolume", "rar5-multivolume.part1.rar", ""},
		{"rar5-encrypted-data", "rar5-enc-data.rar", fixturePassword},
		{"rar5-encrypted-headers", "rar5-enc-headers.rar", fixturePassword},
		{"rar5-recovery-record", "rar5-recovery.rar", ""},
		{"rar4-single", "rar4-single.rar", ""},
		{"rar4-solid", "rar4-solid.rar", ""},
		{"rar4-multivolume", "rar4-multivolume.rar", ""},
		{"rar4-encrypted-data", "rar4-enc-data.rar", fixturePassword},
		{"rar4-encrypted-headers", "rar4-enc-headers.rar", fixturePassword},
		{"rar4-recovery-record", "rar4-recovery.rar", ""},
		{"zip-stored", "zip-stored.zip", ""},
		{"zip-deflate", "zip-deflate.zip", ""},
		{"zip-zip64", "zip-zip64.zip", ""},
		{"zip-bzip2", "zip-method-bzip2.zip", ""},
		{"zip-lzma", "zip-method-lzma.zip", ""},
		{"zip-zstd", "zip-method-zstd.zip", ""},
		{"zip-xz", "zip-method-xz.zip", ""},
		{"zip-zipcrypto-deflate", "zip-encrypted.zip", fixturePassword},
		{"zip-zipcrypto-stored", "zip-zipcrypto-stored.zip", fixturePassword},
		{"zip-aes-128", "zip-aes-128.zip", fixturePassword},
		{"zip-aes-192", "zip-aes-192.zip", fixturePassword},
		{"zip-aes-256", "zip-aes-256.zip", fixturePassword},
		{"7z-single", "7z-single.7z", ""},
		{"7z-multivolume", "7z-multivolume.7z.001", ""},
		{"7z-encrypted-data", "7z-enc-data.7z", fixturePassword},
		{"7z-encrypted-headers", "7z-enc-headers.7z", fixturePassword},
		{"tar-plain", "tar-plain.tar", ""},
		{"tar-gzip", "tar-gzip.tar.gz", ""},
		{"tar-xz", "tar-xz.tar.xz", ""},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			dest := t.TempDir()
			res, err := Extract(context.Background(), filepath.Join(fixtureDir, row.archive), Options{Dest: dest, Password: row.password})
			if err != nil {
				t.Fatalf("Extract: %v", err)
			}
			if len(res.Rejected) != 0 {
				t.Errorf("unexpected rejections: %+v", res.Rejected)
			}
			assertTree(t, dest, want)
			if len(res.Files) != len(want) {
				t.Errorf("Result.Files has %d entries, want %d", len(res.Files), len(want))
			}
			var total int64
			for _, w := range want {
				total += w.size
			}
			if res.Bytes != total {
				t.Errorf("Result.Bytes = %d, want %d", res.Bytes, total)
			}
			fi, err := os.Stat(filepath.Join(dest, "run.sh"))
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().Perm() != 0o755 {
				t.Errorf("run.sh mode = %v, want 0755", fi.Mode().Perm())
			}
			if fi.ModTime().Year() != 2024 {
				t.Errorf("run.sh mtime = %v, want the archived 2024 time", fi.ModTime())
			}
		})
	}

	// Unsupported or damaged variants must fail with their typed error and
	// leave nothing behind.
	bad := []struct {
		name    string
		archive func(t *testing.T) string
		wantErr error
	}{
		{"zip-split-first-part", fixture("zip-split.z01"), ErrUnsupported},
		{"zip-split-last-part", fixture("zip-split.zip"), ErrUnsupported},
		{"zip-deflate64-method", fixture("zip-method-deflate64.zip"), ErrUnsupported},
		{"zip-ppmd-method", fixture("zip-method-ppmd.zip"), ErrUnsupported},
		{"zip-implode-method", zipWithMethod(6), ErrUnsupported},
		{"not-an-archive", writeTemp("notes.rar", []byte("this is just text, not an archive")), ErrUnsupported},
		{"rar5-truncated", truncated("rar5-single.rar", 15000), ErrCorrupt},
		{"rar5-flipped-byte", flipped("rar5-single.rar", 9000), ErrCorrupt},
		{"rar4-flipped-byte", flipped("rar4-single.rar", 9000), ErrCorrupt},
		{"rar5-multivolume-start-mid-archive", fixture("rar5-multivolume.part2.rar"), ErrUnsupported},
		{"missing-file", func(t *testing.T) string { return filepath.Join(t.TempDir(), "nope.rar") }, ErrMissingVolume},
	}
	for _, row := range bad {
		t.Run(row.name, func(t *testing.T) {
			dest := t.TempDir()
			_, err := Extract(context.Background(), row.archive(t), Options{Dest: dest})
			if !errors.Is(err, row.wantErr) {
				t.Fatalf("Extract error = %v, want %v", err, row.wantErr)
			}
			assertEmptyDir(t, dest)
		})
	}

	t.Run("rar5-dictionary-above-limit", func(t *testing.T) {
		dest := t.TempDir()
		_, err := Extract(context.Background(), filepath.Join(fixtureDir, "rar5-bigdict.rar"), Options{Dest: dest, MaxDictMB: 64})
		if !errors.Is(err, ErrUnsupported) {
			t.Fatalf("Extract error = %v, want ErrUnsupported", err)
		}
		assertEmptyDir(t, dest)
	})

	// The 7z header of this fixture asks for a 2 GiB LZMA2 dictionary.
	t.Run("7z-dictionary-above-limit", func(t *testing.T) {
		for _, mb := range []int{0, 64} { // the default of 1024 MiB, and an explicit limit
			dest := t.TempDir()
			_, err := Extract(context.Background(), filepath.Join(fixtureDir, "7z-bigdict.7z"), Options{Dest: dest, MaxDictMB: mb})
			if !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "dictionary") {
				t.Fatalf("MaxDictMB=%d: Extract error = %v, want ErrUnsupported naming the dictionary", mb, err)
			}
			assertEmptyDir(t, dest)
		}
	})
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		t.Errorf("leftover in destination: %s", e.Name())
	}
}

func fixture(name string) func(*testing.T) string {
	return func(*testing.T) string { return filepath.Join(fixtureDir, name) }
}

func writeTemp(name string, b []byte) func(*testing.T) string {
	return func(t *testing.T) string {
		p := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir, name)) //nolint:gosec // fixed fixture names
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func prefixed(name string, prefix []byte) func(*testing.T) string {
	return func(t *testing.T) string {
		return writeTemp(name, append(append([]byte{}, prefix...), readFixture(t, name)...))(t)
	}
}

func truncated(name string, n int) func(*testing.T) string {
	return func(t *testing.T) string { return writeTemp(name, readFixture(t, name)[:n])(t) }
}

func flipped(name string, at int) func(*testing.T) string {
	return func(t *testing.T) string {
		b := readFixture(t, name)
		b[at] ^= 0xff
		return writeTemp(name, b)(t)
	}
}

// zipWithMethod builds a one-entry ZIP that declares a compression method
// this package does not implement.
func zipWithMethod(method uint16) func(*testing.T) string {
	return func(t *testing.T) string {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.CreateRaw(&zip.FileHeader{Name: "a.txt", Method: method, CompressedSize64: 4, UncompressedSize64: 4})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("xxxx")); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return writeTemp("method.zip", buf.Bytes())(t)
	}
}
