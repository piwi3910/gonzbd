package archive

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// splitWant is the content of the zip-split-tree, zip-split-enc and
// zip-bytesplit fixtures: the tree of SHA256SUMS plus a random 150 KB file
// that makes entries cross part boundaries.
func splitWant(t *testing.T) map[string]wantFile {
	t.Helper()
	m := expectedTree(t)
	m["big.bin"] = wantFile{sha: "0937e426c1b97cc09ee8259b4ce241fca7fd3272b5dff2b1afdaf296f0578134", size: 150000}
	return m
}

// copyParts copies the named fixtures into a fresh directory.
func copyParts(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), readFixture(t, n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestExtractSplitZIP covers spanned (.z01, .z02, .zip) and byte-split
// (.zip.001, ...) archives, plain and password-protected: every entry comes
// out byte for byte, a missing part is ErrMissingVolume and leaves nothing
// behind, and the set can be opened from the .zip, from a .zNN, or (byte
// split) from the first part only. It fails if offsets of a later part are
// read from the first one, an entry crossing a boundary is cut, or a gap is
// reported as corruption.
func TestExtractSplitZIP(t *testing.T) {
	want := splitWant(t)
	spanned := []string{"zip-split-tree.z01", "zip-split-tree.z02", "zip-split-tree.zip"}
	enc := []string{"zip-split-enc.z01", "zip-split-enc.z02", "zip-split-enc.zip"}
	bytesplit := []string{"zip-bytesplit.zip.001", "zip-bytesplit.zip.002", "zip-bytesplit.zip.003"}

	extract := func(t *testing.T, dir, name, pw string) (string, error) {
		t.Helper()
		dest := t.TempDir()
		_, err := Extract(context.Background(), filepath.Join(dir, name), Options{Dest: dest, Password: pw})
		return dest, err
	}
	for _, c := range []struct {
		name, open, pw string
		parts          []string
	}{
		{"spanned/from-the-zip", "zip-split-tree.zip", "", spanned},
		{"spanned/from-a-part", "zip-split-tree.z01", "", spanned},
		{"spanned-encrypted", "zip-split-enc.zip", fixturePassword, enc},
		{"byte-split", "zip-bytesplit.zip.001", "", bytesplit},
	} {
		t.Run(c.name, func(t *testing.T) {
			dest, err := extract(t, copyParts(t, c.parts...), c.open, c.pw)
			if err != nil {
				t.Fatal(err)
			}
			assertTree(t, dest, want)
		})
	}
	t.Run("the-single-part-fixture", func(t *testing.T) {
		dir := copyParts(t, "zip-split.z01", "zip-split.z02", "zip-split.zip")
		dest, err := extract(t, dir, "zip-split.zip", "")
		if err != nil {
			t.Fatal(err)
		}
		if ents, _ := os.ReadDir(dest); len(ents) != 1 || ents[0].Name() != "big.bin" {
			t.Fatalf("output %v, want big.bin", ents)
		}
	})
	t.Run("encrypted-wrong-and-missing-password", func(t *testing.T) {
		dir := copyParts(t, enc...)
		if dest, err := extract(t, dir, "zip-split-enc.zip", "nope"); !errors.Is(err, ErrWrongPassword) {
			t.Fatalf("wrong password: %v", err)
		} else {
			assertEmptyDir(t, dest)
		}
		if _, err := extract(t, dir, "zip-split-enc.zip", ""); !errors.Is(err, ErrPasswordRequired) {
			t.Fatalf("missing password: %v", err)
		}
	})

	for _, c := range []struct {
		name, open string
		parts      []string
		missing    string
	}{
		{"spanned/first-part-missing", "zip-split-tree.zip", spanned[1:], "z01"},
		{"spanned/middle-part-missing", "zip-split-tree.zip", []string{spanned[0], spanned[2]}, "z02"},
		{"spanned/only-the-last-part", "zip-split-tree.zip", spanned[2:], "z01"},
		{"spanned/opened-from-a-part-without-the-last", "zip-split-tree.z01", spanned[:2], "zip-split-tree.zip"},
		{"byte-split/middle-part-missing", "zip-bytesplit.zip.001", []string{bytesplit[0], bytesplit[2]}, ".002"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dest, err := extract(t, copyParts(t, c.parts...), c.open, "")
			if !errors.Is(err, ErrMissingVolume) || !strings.Contains(err.Error(), c.missing) {
				t.Fatalf("error = %v, want ErrMissingVolume naming %s", err, c.missing)
			}
			assertEmptyDir(t, dest)
		})
	}
	t.Run("byte-split/last-part-missing", func(t *testing.T) {
		// Without its last part the directory is gone: the archive is damaged.
		dest, err := extract(t, copyParts(t, bytesplit[:2]...), "zip-bytesplit.zip.001", "")
		if !errors.Is(err, ErrCorrupt) {
			t.Fatalf("error = %v, want ErrCorrupt", err)
		}
		assertEmptyDir(t, dest)
	})
	t.Run("byte-split/opened-from-a-later-part", func(t *testing.T) {
		dest, err := extract(t, copyParts(t, bytesplit...), "zip-bytesplit.zip.002", "")
		if !errors.Is(err, ErrUnsupported) {
			t.Fatalf("error = %v, want ErrUnsupported", err)
		}
		assertEmptyDir(t, dest)
	})
}

// FuzzExtractSplitZip fuzzes the last part of a spanned archive (the part with
// the central directory that is rewritten) next to its intact earlier parts.
// It fails if a malformed directory makes the reader panic or hang, or writes
// outside Dest.
func FuzzExtractSplitZip(f *testing.F) {
	f.Add(readFixtureF(f, "zip-split-tree.zip"))
	f.Add(readFixtureF(f, "zip-split-enc.zip"))
	z01, z02 := readFixtureF(f, "zip-split-tree.z01"), readFixtureF(f, "zip-split-tree.z02")
	f.Fuzz(func(t *testing.T, last []byte) {
		base := t.TempDir()
		dir := filepath.Join(base, "set")
		if err := os.Mkdir(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		for name, b := range map[string][]byte{"s.z01": z01, "s.z02": z02, "s.zip": last} {
			if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = Extract(ctx, filepath.Join(dir, "s.zip"), Options{Dest: filepath.Join(base, "dest"), Password: "seed", MaxDictMB: 64})
		ents, err := os.ReadDir(base)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if e.Name() != "set" && e.Name() != "dest" {
				t.Fatalf("extraction created %q outside the destination", e.Name())
			}
		}
	})
}

func readFixtureF(f *testing.F, name string) []byte {
	f.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir, name)) //nolint:gosec // fixed fixture names
	if err != nil {
		f.Fatal(err)
	}
	return b
}
