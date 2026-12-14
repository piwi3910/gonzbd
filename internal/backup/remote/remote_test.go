package remote

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// exercise runs the contract every destination keeps: the probe passes, a
// file written appears under its final name only, can be read back, replaced
// and removed, and no temporary file is left behind.
func exercise(t *testing.T, b Backend) {
	t.Helper()
	ctx := context.Background()
	for _, s := range Probe(ctx, b) {
		if !s.OK {
			t.Fatalf("probe step %s failed: %s", s.Name, s.Error)
		}
	}
	first := bytes.Repeat([]byte("backup-one "), 5000)
	if err := b.Put(ctx, "backup-20261214T100000Z.tar.gz", bytes.NewReader(first)); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := b.Put(ctx, "nightly-20261215T100000Z.tar.gz", bytes.NewReader([]byte("two"))); err != nil {
		t.Fatalf("put 2: %v", err)
	}
	es, err := b.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name)
		if e.Name == "backup-20261214T100000Z.tar.gz" && e.Size != int64(len(first)) {
			t.Errorf("listed size %d, want %d", e.Size, len(first))
		}
	}
	slices.Sort(names)
	if want := []string{"backup-20261214T100000Z.tar.gz", "nightly-20261215T100000Z.tar.gz"}; !slices.Equal(names, want) {
		t.Fatalf("list = %v, want %v (no probe or temporary files)", names, want)
	}
	rc, err := b.Open(ctx, "backup-20261214T100000Z.tar.gz")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil || !bytes.Equal(got, first) {
		t.Fatalf("read back %d bytes, err %v; want %d identical bytes", len(got), err, len(first))
	}
	// Replacing a file that exists.
	if err := b.Put(ctx, "backup-20261214T100000Z.tar.gz", bytes.NewReader([]byte("replaced"))); err != nil {
		t.Fatalf("replace: %v", err)
	}
	rc, err = b.Open(ctx, "backup-20261214T100000Z.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	got, _ = io.ReadAll(rc)
	_ = rc.Close()
	if string(got) != "replaced" {
		t.Fatalf("after replace read %q", got)
	}
	if err := b.Remove(ctx, "nightly-20261215T100000Z.tar.gz"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	es, _ = b.List(ctx)
	if len(es) != 1 || es[0].Name != "backup-20261214T100000Z.tar.gz" {
		t.Fatalf("after remove list = %v", es)
	}
	if _, err := b.Open(ctx, "../escape"); err == nil {
		t.Error("a path was accepted as a file name")
	}
}

func TestFolderDestination(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mounted", "backups") // created on first use
	b, err := Open(context.Background(), KindFolder, Config{Path: dir}, Secrets{}, Env{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	exercise(t, b)
	// Only the final file is there: no temporary name remains.
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") {
			t.Errorf("left behind: %s", e.Name())
		}
	}
	if err := Validate(KindFolder, Config{Path: "relative/dir"}, Secrets{}); err == nil {
		t.Error("a relative folder was accepted")
	}
}

// fakeShare is a stand-in for a mounted SMB share: it keeps its files in a
// directory, as the SMB library's share would on a server, and speaks the
// same backslash paths.
type fakeShare struct {
	osAPI
	root string
}

func (f *fakeShare) p(p string) string {
	if strings.Contains(p, "/") {
		panic("an SMB path must use backslashes: " + p)
	}
	return filepath.Join(f.root, strings.ReplaceAll(p, `\`, "/"))
}
func (f *fakeShare) MkdirAll(p string, m os.FileMode) error { return os.MkdirAll(f.p(p), m) }
func (f *fakeShare) Create(p string) (io.WriteCloser, error) {
	return os.Create(f.p(p)) //nolint:gosec // test
}
func (f *fakeShare) Open(p string) (io.ReadCloser, error) { return os.Open(f.p(p)) } //nolint:gosec // test
func (f *fakeShare) Rename(a, b string) error {
	if _, err := os.Stat(f.p(b)); err == nil {
		return os.ErrExist // SMB does not replace by renaming
	}
	return os.Rename(f.p(a), f.p(b))
}
func (f *fakeShare) Remove(p string) error { return os.Remove(f.p(p)) }

// TestSMBDestination covers the SMB destination against a fake share, not a
// real server: no SMB server runs in-process in pure Go. What it proves is
// everything gonzbd adds around the library (the temporary name, the rename
// over an existing file, listing, the path translation); the library's own
// protocol code is the third-party part.
func TestSMBDestination(t *testing.T) {
	root := t.TempDir()
	shared := &fakeShare{root: root}
	old := smbMount
	t.Cleanup(func() { smbMount = old })
	var got Config
	smbMount = func(_ context.Context, c Config, s Secrets, _ Env) (fileAPI, error) {
		got = c
		if s.Password != "pw" {
			return nil, os.ErrPermission
		}
		return smbShareAPI{shared}, nil
	}
	cfg := Config{Host: "nas.lan", Share: "backups", Username: "gonzbd", Path: "/gonzbd/daily"}
	b, err := Open(context.Background(), KindSMB, cfg, Secrets{Password: "pw"}, Env{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	if got.Share != "backups" {
		t.Errorf("mounted %+v", got)
	}
	exercise(t, b)
	if _, err := os.Stat(filepath.Join(root, "gonzbd", "daily", "backup-20261214T100000Z.tar.gz")); err != nil {
		t.Errorf("the file is not in the share's directory: %v", err)
	}
	if _, err := Open(context.Background(), KindSMB, cfg, Secrets{Password: "wrong"}, Env{}); err == nil {
		t.Error("a wrong password was accepted")
	}
	if err := Validate(KindSMB, Config{Host: "h", Share: `a\b`, Username: "u"}, Secrets{}); err == nil {
		t.Error("a share name with a backslash was accepted")
	}
	if smbPath("/gonzbd/daily") != `gonzbd\daily` || smbPath("") != "." {
		t.Errorf("smbPath: %q %q", smbPath("/gonzbd/daily"), smbPath(""))
	}
}

// smbShareAPI turns the real smbAPI's path translation into the fake's: the
// fsBackend hands slash paths, smbAPI converts them with smbPath.
type smbShareAPI struct{ f *fakeShare }

func (s smbShareAPI) MkdirAll(p string, m os.FileMode) error  { return s.f.MkdirAll(smbPath(p), m) }
func (s smbShareAPI) Create(p string) (io.WriteCloser, error) { return s.f.Create(smbPath(p)) }
func (s smbShareAPI) Open(p string) (io.ReadCloser, error)    { return s.f.Open(smbPath(p)) }
func (s smbShareAPI) Rename(a, b string) error                { return s.f.Rename(smbPath(a), smbPath(b)) }
func (s smbShareAPI) Remove(p string) error                   { return s.f.Remove(smbPath(p)) }
func (s smbShareAPI) ReadDir(p string) ([]os.FileInfo, error) {
	es, err := os.ReadDir(s.f.p(smbPath(p)))
	if err != nil {
		return nil, err
	}
	var out []os.FileInfo
	for _, e := range es {
		if fi, err := e.Info(); err == nil {
			out = append(out, fi)
		}
	}
	return out, nil
}
func (s smbShareAPI) Close() error { return nil }

func TestLocation(t *testing.T) {
	for _, c := range []struct {
		kind string
		cfg  Config
		want string
	}{
		{KindSFTP, Config{Host: "h", Path: "/b"}, "sftp://h:22/b"},
		{KindFTP, Config{Host: "h", TLS: TLSImplicit, Path: "b"}, "ftps://h/b"},
		{KindSMB, Config{Host: "nas", Share: "s", Path: "/a/b"}, `\\nas\s\a\b`},
		{KindS3, Config{Bucket: "bk", Path: "/x/"}, "s3://bk/x"},
		{KindWebDAV, Config{URL: "https://u:p@dav.example/x?a=1"}, "https://dav.example/x"}, //nolint:gosec // fake
	} {
		if got := Location(c.kind, c.cfg); got != c.want {
			t.Errorf("Location(%s) = %q, want %q", c.kind, got, c.want)
		}
	}
}
