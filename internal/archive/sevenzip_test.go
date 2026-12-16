package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ulikunitz/xz"
)

func extractFixture(t *testing.T, name, password string) (string, Result, error) {
	t.Helper()
	dest := t.TempDir()
	res, err := Extract(context.Background(), filepath.Join(fixtureDir, name), Options{Dest: dest, Password: password})
	return dest, res, err
}

// copyFixtures copies the named fixtures into a new directory.
func copyFixtures(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(fixtureDir, n)) //nolint:gosec // fixed fixture names
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o600); err != nil { //nolint:gosec // fixed fixture names
			t.Fatal(err)
		}
	}
	return dir
}

// TestExtract7z extracts a plain 7z archive byte for byte, with the archived
// modes and times. It fails if a file is dropped or altered or the executable
// bit and modification time are lost.
func TestExtract7z(t *testing.T) {
	dest, res, err := extractFixture(t, "7z-single.7z", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rejected) != 0 {
		t.Errorf("unexpected rejections: %+v", res.Rejected)
	}
	assertTree(t, dest, expectedTree(t))
	fi, err := os.Stat(filepath.Join(dest, "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o755 || fi.ModTime().Year() != 2024 {
		t.Errorf("run.sh mode %v, mtime %v: want 0755 and the archived 2024 time", fi.Mode().Perm(), fi.ModTime())
	}
}

// TestExtract7zMultiVolume extracts a set opened from its .7z.001 volume, and
// reports a missing or mid-set volume with a typed error instead of a damaged
// archive.
func TestExtract7zMultiVolume(t *testing.T) {
	dest, _, err := extractFixture(t, "7z-multivolume.7z.001", "")
	if err != nil {
		t.Fatal(err)
	}
	assertTree(t, dest, expectedTree(t))

	t.Run("gap", func(t *testing.T) {
		dir := copyFixtures(t, "7z-multivolume.7z.001", "7z-multivolume.7z.003")
		out := t.TempDir()
		_, err := Extract(context.Background(), filepath.Join(dir, "7z-multivolume.7z.001"), Options{Dest: out})
		if !errors.Is(err, ErrMissingVolume) {
			t.Fatalf("error = %v, want ErrMissingVolume", err)
		}
		assertEmptyDir(t, out)
	})
	t.Run("last-volume-missing", func(t *testing.T) {
		dir := copyFixtures(t, "7z-multivolume.7z.001", "7z-multivolume.7z.002")
		out := t.TempDir()
		_, err := Extract(context.Background(), filepath.Join(dir, "7z-multivolume.7z.001"), Options{Dest: out})
		if !errors.Is(err, ErrCorrupt) {
			t.Fatalf("error = %v, want ErrCorrupt", err)
		}
		assertEmptyDir(t, out)
	})
	t.Run("opened-from-a-later-volume", func(t *testing.T) {
		out := t.TempDir()
		_, err := Extract(context.Background(), filepath.Join(fixtureDir, "7z-multivolume.7z.002"), Options{Dest: out})
		if !errors.Is(err, ErrUnsupported) {
			t.Fatalf("error = %v, want ErrUnsupported", err)
		}
		assertEmptyDir(t, out)
	})
}

// TestExtract7zEncrypted covers data-only and header encryption with the right,
// a wrong and no password: typed errors, nothing left behind, and no password
// in an error. It fails if the three cases are confused or output is left.
func TestExtract7zEncrypted(t *testing.T) {
	const wrong = "not-the-password-0xBEEF"
	for _, name := range []string{"7z-enc-data.7z", "7z-enc-headers.7z"} {
		t.Run(name+"/right", func(t *testing.T) {
			dest, _, err := extractFixture(t, name, fixturePassword)
			if err != nil {
				t.Fatal(err)
			}
			assertTree(t, dest, expectedTree(t))
		})
		t.Run(name+"/wrong", func(t *testing.T) {
			dest, _, err := extractFixture(t, name, wrong)
			if !errors.Is(err, ErrWrongPassword) {
				t.Fatalf("error = %v, want ErrWrongPassword", err)
			}
			if strings.Contains(err.Error(), wrong) || strings.Contains(err.Error(), fixturePassword) {
				t.Errorf("error contains a password: %v", err)
			}
			assertEmptyDir(t, dest)
		})
		t.Run(name+"/missing", func(t *testing.T) {
			dest, _, err := extractFixture(t, name, "")
			if !errors.Is(err, ErrPasswordRequired) {
				t.Fatalf("error = %v, want ErrPasswordRequired", err)
			}
			assertEmptyDir(t, dest)
		})
	}
}

// TestExtract7zPathGuards feeds hostile 7z archives: traversal and absolute
// names, a case collision, a symlink and a FIFO. Nothing may be created
// outside Dest, every refusal is reported with its kind, the clean entries
// still extract, and the case collision keeps the first entry. It fails if a
// guard that ZIP has is missing for 7z.
func TestExtract7zPathGuards(t *testing.T) {
	l := newLayout(t)
	res, _, err := extractCollect(t, filepath.Join(fixtureDir, "7z-hostile.7z"), l.dest)
	if err != nil {
		t.Fatal(err)
	}
	l.assertContained(t)
	kinds := map[string]RejectKind{}
	for _, r := range res.Rejected {
		kinds[r.Name] = r.Kind
		if r.Reason == "" {
			t.Errorf("%q rejected without a reason", r.Name)
		}
	}
	if kinds["../evil.txt"] != RejectTraversal {
		t.Errorf("../evil.txt: %q, want traversal", kinds["../evil.txt"])
	}
	if kinds["SAME000.TXT"] != RejectCollision {
		t.Errorf("SAME000.TXT: %q, want collision", kinds["SAME000.TXT"])
	}
	if got, want := l.files(t), []string{"Same000.txt", "abs/ev.txt", "ok0000.txt"}; !slices.Equal(got, want) {
		t.Errorf("files = %q, want %q", got, want)
	}

	for name, want := range map[string]struct {
		archive, entry string
		kind           RejectKind
	}{
		"symlink": {"7z-symlink.7z", "link0000", RejectLink},
		"fifo":    {"7z-fifo.7z", "pipe0000", RejectType},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLayout(t)
			res, _, err := extractCollect(t, filepath.Join(fixtureDir, want.archive), l.dest)
			if err != nil {
				t.Fatal(err)
			}
			l.assertContained(t)
			if len(res.Rejected) != 1 || res.Rejected[0].Name != want.entry || res.Rejected[0].Kind != want.kind {
				t.Fatalf("rejected = %+v, want %s as %s", res.Rejected, want.entry, want.kind)
			}
			if got := l.files(t); !slices.Equal(got, []string{"ok0000.txt"}) {
				t.Errorf("files = %q, want only ok0000.txt", got)
			}
		})
	}
}

// TestExtractTar extracts tar, tar.gz and tar.xz byte for byte, and refuses a
// gzip or xz file that does not hold a tar archive.
func TestExtractTar(t *testing.T) {
	for _, name := range []string{"tar-plain.tar", "tar-gzip.tar.gz", "tar-xz.tar.xz", "tar-bzip2.tar.bz2", "tar-zstd.tar.zst"} {
		t.Run(name, func(t *testing.T) {
			dest, res, err := extractFixture(t, name, "")
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Rejected) != 0 {
				t.Errorf("unexpected rejections: %+v", res.Rejected)
			}
			assertTree(t, dest, expectedTree(t))
			fi, err := os.Stat(filepath.Join(dest, "run.sh"))
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().Perm() != 0o755 || fi.ModTime().Year() != 2024 {
				t.Errorf("run.sh mode %v, mtime %v", fi.Mode().Perm(), fi.ModTime())
			}
		})
	}
	t.Run("progress", func(t *testing.T) {
		var last, total int64
		dest := t.TempDir()
		_, err := Extract(context.Background(), filepath.Join(fixtureDir, "tar-gzip.tar.gz"), Options{Dest: dest, OnProgress: func(d, tot int64) { last, total = d, tot }})
		if err != nil {
			t.Fatal(err)
		}
		if total == 0 || last != total {
			t.Errorf("progress ended at %d of %d, want complete", last, total)
		}
	})
	t.Run("gzip-that-is-not-a-tar", func(t *testing.T) {
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		_, _ = zw.Write(bytes.Repeat([]byte("plain text, not a tar archive\n"), 100))
		_ = zw.Close()
		dest := t.TempDir()
		_, err := Extract(context.Background(), writeTemp("notes.tar.gz", b.Bytes())(t), Options{Dest: dest})
		if !errors.Is(err, ErrUnsupported) { // the name says it is a tar
			t.Fatalf("error = %v, want ErrUnsupported", err)
		}
		assertEmptyDir(t, dest)
	})
	t.Run("truncated", func(t *testing.T) {
		dest := t.TempDir()
		_, err := Extract(context.Background(), truncated("tar-gzip.tar.gz", 9000)(t), Options{Dest: dest})
		if !errors.Is(err, ErrCorrupt) {
			t.Fatalf("error = %v, want ErrCorrupt", err)
		}
		assertEmptyDir(t, dest)
	})
}

type tarEntry struct {
	name, body, link string
	typ              byte
}

func buildTar(t *testing.T, entries []tarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, e := range entries {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		h := &tar.Header{Name: e.name, Typeflag: typ, Mode: 0o644, Linkname: e.link}
		if typ == tar.TypeReg {
			h.Size = int64(len(e.body))
		}
		if typ == tar.TypeDir {
			h.Mode = 0o755
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if typ == tar.TypeReg {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestExtractTarPathGuards feeds hostile tar archives (plain, gzip and xz):
// traversal and absolute names, symlinks, hard links, devices and FIFOs, a
// case collision and a write through a symlink. Nothing may leave Dest and
// every refusal is reported. It fails if a tar entry type bypasses a guard.
func TestExtractTarPathGuards(t *testing.T) {
	absTarget := "/tmp/gonzbd-tar-test-evil"
	raw := buildTar(t, []tarEntry{
		{name: "../evil", body: "x"},
		{name: "a/../../evil2", body: "x"},
		{name: absTarget, body: "abs"},
		{name: "link", typ: tar.TypeSymlink, link: "../../outside"},
		{name: "link/pwn.txt", body: "through the link"},
		{name: "hard", typ: tar.TypeLink, link: "ok.txt"},
		{name: "dev", typ: tar.TypeChar},
		{name: "blk", typ: tar.TypeBlock},
		{name: "pipe", typ: tar.TypeFifo},
		{name: "Dup.txt", body: "first"},
		{name: "dup.TXT", body: "second"},
		{name: "ok.txt", body: "ok"},
	})
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write(raw)
	_ = zw.Close()
	var xzb bytes.Buffer
	xw, err := xz.NewWriter(&xzb)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = xw.Write(raw)
	_ = xw.Close()

	for name, b := range map[string][]byte{"hostile.tar": raw, "hostile.tar.gz": gz.Bytes(), "hostile.tar.xz": xzb.Bytes()} {
		t.Run(name, func(t *testing.T) {
			l := newLayout(t)
			res, _, err := extractCollect(t, writeTemp(name, b)(t), l.dest)
			if err != nil {
				t.Fatal(err)
			}
			l.assertContained(t)
			if _, err := os.Lstat(absTarget); err == nil {
				_ = os.Remove(absTarget)
				t.Fatalf("absolute entry escaped to %s", absTarget)
			}
			kinds := map[string]RejectKind{}
			for _, r := range res.Rejected {
				kinds[r.Name] = r.Kind
				if r.Reason == "" {
					t.Errorf("%q rejected without a reason", r.Name)
				}
			}
			want := map[string]RejectKind{
				"../evil": RejectTraversal, "a/../../evil2": RejectTraversal,
				"link": RejectLink, "hard": RejectLink,
				"dev": RejectType, "blk": RejectType, "pipe": RejectType,
				"dup.TXT": RejectCollision,
			}
			for n, k := range want {
				if kinds[n] != k {
					t.Errorf("%q rejected as %q, want %q", n, kinds[n], k)
				}
			}
			if k := kinds["link/pwn.txt"]; k == "" {
				// The symlink was never created, so "link/pwn.txt" is an
				// ordinary file in a new directory; it must be inside Dest.
				if _, err := os.Stat(filepath.Join(l.dest, "link", "pwn.txt")); err != nil {
					t.Errorf("link/pwn.txt neither rejected nor extracted inside Dest: %v", err)
				}
			}
			if _, err := os.Lstat(filepath.Join(l.dest, "ok.txt")); err != nil {
				t.Errorf("clean entry was not extracted: %v", err)
			}
		})
	}
}
