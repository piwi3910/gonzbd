package remote

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup/remote/remotetest"
)

// seedTree writes the tree every protocol is read from: files at the top, a folder with a deeper folder,
// and (where the server's disk allows it) a symbolic link out of the folder.
func seedTree(t *testing.T, root string) {
	t.Helper()
	files := map[string]string{
		"a.txt":            "0123456789",
		"sub/b.bin":        strings.Repeat("abcdefgh", 1000),
		"sub/deep/c.txt":   "deep file",
		"sp ace/d e.txt":   "spaces",
		"../outside/s.txt": "secret outside the folder",
	}
	for p, c := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func names(es []TreeEntry) []string {
	var out []string
	for _, e := range es {
		n := e.Name
		if e.Dir {
			n += "/"
		}
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// exerciseTree is the contract of a Tree: list, stat, read from an offset, remove, and the folder never
// reaching outside what the source names.
func exerciseTree(t *testing.T, tr Tree, symlinks bool) {
	t.Helper()
	ctx := context.Background()
	es, err := tr.List(ctx, "")
	if err != nil {
		t.Fatalf("list the root: %v", err)
	}
	want := []string{"a.txt", "sp ace/", "sub/"}
	_ = symlinks // the servers that have links have one, "link", which must not be listed
	if got := names(es); !slices.Equal(got, want) {
		t.Errorf("root = %v, want %v (a symbolic link must not be listed)", got, want)
	}
	es, err = tr.List(ctx, "sub")
	if err != nil {
		t.Fatalf("list sub: %v", err)
	}
	if got := names(es); !slices.Equal(got, []string{"b.bin", "deep/"}) {
		t.Errorf("sub = %v", got)
	}
	if es, err = tr.List(ctx, "sp ace"); err != nil || len(es) != 1 || es[0].Name != "d e.txt" || es[0].Size != 6 {
		t.Errorf("sp ace = %v, %v", es, err)
	}
	fi, err := tr.Stat(ctx, "sub/b.bin")
	if err != nil || fi.Dir || fi.Size != 8000 {
		t.Fatalf("stat file = %+v, %v", fi, err)
	}
	if fi, err = tr.Stat(ctx, "sub"); err != nil || !fi.Dir {
		t.Errorf("stat folder = %+v, %v", fi, err)
	}
	if fi, err = tr.Stat(ctx, ""); err != nil || !fi.Dir {
		t.Errorf("stat root = %+v, %v", fi, err)
	}
	if _, err = tr.Stat(ctx, "nope.txt"); !errors.Is(err, ErrNotFound) {
		t.Errorf("stat a missing file: %v", err)
	}
	read := func(p string, off int64) string {
		t.Helper()
		rc, err := tr.OpenAt(ctx, p, off)
		if err != nil {
			t.Fatalf("open %s at %d: %v", p, off, err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read %s at %d: %v", p, off, err)
		}
		return string(b)
	}
	if got := read("a.txt", 0); got != "0123456789" {
		t.Errorf("a.txt = %q", got)
	}
	if got := read("a.txt", 4); got != "456789" {
		t.Errorf("a.txt from 4 = %q", got)
	}
	if got := read("sub/b.bin", 7990); got != "abcdefgh"[6:]+"abcdefgh" {
		t.Errorf("b.bin tail = %q", got)
	}
	if got := read("a.txt", 10); got != "" {
		t.Errorf("a.txt at its end = %q", got)
	}
	if got := read("sp ace/d e.txt", 0); got != "spaces" {
		t.Errorf("a name with a space = %q", got)
	}
	if _, err := tr.OpenAt(ctx, "gone.txt", 0); err == nil {
		t.Error("opening a missing file worked")
	}
	if err := tr.Remove(ctx, "sub/deep/c.txt"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := tr.Stat(ctx, "sub/deep/c.txt"); !errors.Is(err, ErrNotFound) {
		t.Errorf("removed file still there: %v", err)
	}
	for _, bad := range []string{"../outside/s.txt", "/etc/passwd", "sub/../../x", `sub\b.bin`} {
		if _, err := tr.OpenAt(ctx, bad, 0); err == nil {
			t.Errorf("OpenAt(%q) was accepted", bad)
		}
		if err := tr.Remove(ctx, bad); err == nil {
			t.Errorf("Remove(%q) was accepted", bad)
		}
	}
}

func TestCleanRel(t *testing.T) {
	for in, want := range map[string]string{"": "", ".": "", "a": "a", "a/b/": "a/b", "./a//b": "a/b"} {
		if got, err := CleanRel(in); err != nil || got != want {
			t.Errorf("CleanRel(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"..", "../a", "a/../../b", "/abs", `a\b`, "a\x00b", "a/./../.."} {
		if _, err := CleanRel(in); err == nil {
			t.Errorf("CleanRel(%q) was accepted", in)
		}
	}
}

// TestTreeContract runs the contract over FTP (plain and explicit FTPS), SFTP, WebDAV and S3.
func TestTreeContract(t *testing.T) {
	ctx := context.Background()
	t.Run("ftp", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		seedTree(t, root)
		if err := os.Symlink(filepath.Join(base, "outside"), filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
		s := remotetest.StartFTP(t, base, false, false)
		tr, err := OpenTree(ctx, KindFTP, Config{Host: "127.0.0.1", Port: s.Port(), Username: "gonzbd", Path: "/root"}, Secrets{Password: "ftp-pass"}, Env{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tr.Close() }()
		exerciseTree(t, tr, true)
		if got := s.RetrOffsets(); !slices.Contains(got, 4) {
			t.Errorf("no RETR restarted at 4 (REST): %v", got)
		}
	})
	t.Run("ftps", func(t *testing.T) {
		base := t.TempDir()
		seedTree(t, filepath.Join(base, "root"))
		s := remotetest.StartFTP(t, base, true, false)
		tr, err := OpenTree(ctx, KindFTP, Config{Host: "127.0.0.1", Port: s.Port(), Username: "gonzbd", Path: "/root", TLS: TLSExplicit, SkipVerify: true}, Secrets{Password: "ftp-pass"}, Env{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tr.Close() }()
		exerciseTree(t, tr, false)
	})
	t.Run("sftp", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		seedTree(t, root)
		if err := os.Symlink(filepath.Join(base, "outside"), filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
		srv := remotetest.StartSFTP(t, "pw", nil)
		tr, err := OpenTree(ctx, KindSFTP, sftpCfg(srv, root), Secrets{Password: "pw"}, Env{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tr.Close() }()
		exerciseTree(t, tr, true)
	})
	t.Run("webdav", func(t *testing.T) {
		base := t.TempDir()
		seedTree(t, filepath.Join(base, "root"))
		srv := remotetest.StartDAV(t, base, false)
		tr, err := OpenTree(ctx, KindWebDAV, Config{URL: srv.URL + "/dav/root", Username: "gonzbd"}, Secrets{Password: "dav-pass"}, Env{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tr.Close() }()
		exerciseTree(t, tr, false)
		if !slices.Contains(srv.Ranges(), "bytes=4-") {
			t.Errorf("no ranged GET from 4: %q", srv.Ranges())
		}
	})
	t.Run("s3", func(t *testing.T) {
		srv := remotetest.StartS3(t, "bk", "AKIATEST")
		for p, c := range map[string]string{
			"in/a.txt": "0123456789", "in/sub/b.bin": strings.Repeat("abcdefgh", 1000), "in/sub/deep/c.txt": "deep file",
			"in/sp ace/d e.txt": "spaces", "other/s.txt": "outside the prefix",
		} {
			srv.Put(p, []byte(c))
		}
		tr, err := OpenTree(ctx, KindS3, Config{Endpoint: srv.URL, Bucket: "bk", PathStyle: true, AccessKey: "AKIATEST", Path: "in"}, Secrets{SecretKey: "k"}, Env{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tr.Close() }()
		exerciseTree(t, tr, false)
		if !slices.Contains(srv.Ranges(), "bytes=4-") {
			t.Errorf("no ranged GET from 4: %q", srv.Ranges())
		}
		if !srv.Has("other/s.txt") {
			t.Error("an object outside the prefix was removed")
		}
	})
}
