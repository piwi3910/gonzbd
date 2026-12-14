package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func fsAPI(t *testing.T, complete string) *http.ServeMux {
	t.Helper()
	a := &API{completeDir: complete}
	mux := http.NewServeMux()
	a.fsRoutes(func(p string, f http.HandlerFunc) { mux.Handle(p, f) })
	return mux
}

func fsGet(t *testing.T, mux *http.ServeMux, path string) (int, fsListing, string) {
	t.Helper()
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/fs/dirs?path="+url.QueryEscape(path), nil))
	var l fsListing
	_ = json.Unmarshal(w.Body.Bytes(), &l)
	return w.Code, l, w.Body.String()
}

func TestFSListsOnlyDirectories(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"tv", "Movies"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "secret.nzb"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "tv"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "secret.nzb"), filepath.Join(root, "filelink")); err != nil {
		t.Fatal(err)
	}
	code, l, body := fsGet(t, fsAPI(t, root), root)
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	var names []string
	for _, d := range l.Dirs {
		names = append(names, d.Name)
	}
	if got := strings.Join(names, ","); got != "link,Movies,tv" {
		t.Errorf("dirs = %s, want link,Movies,tv", got)
	}
	if strings.Contains(body, "secret") || strings.Contains(body, "filelink") {
		t.Errorf("a file name leaked: %s", body)
	}
	real, _ := filepath.EvalSymlinks(root)
	if l.Path != real || l.Parent != filepath.Dir(real) || l.Fallback || !l.Writable || l.FreeBytes == nil {
		t.Errorf("listing = %+v", l)
	}
}

func TestFSRefusesRelativeAndDotDot(t *testing.T) {
	root := t.TempDir()
	mux := fsAPI(t, root)
	for _, p := range []string{"relative/dir", "./x", root + "/../etc", "/a/../../etc", "/x\x00y"} {
		if code, _, body := fsGet(t, mux, p); code != 400 {
			t.Errorf("path %q = %d %s, want 400", p, code, body)
		}
	}
}

func TestFSFallsBackToNearestParent(t *testing.T) {
	root := t.TempDir()
	real, _ := filepath.EvalSymlinks(root)
	code, l, _ := fsGet(t, fsAPI(t, root), filepath.Join(root, "nope", "deeper"))
	if code != 200 || l.Path != real || !l.Fallback {
		t.Errorf("= %d %+v, want fallback to %s", code, l, real)
	}
	code, l, _ = fsGet(t, fsAPI(t, root), "")
	if code != 200 || l.Path != real || !l.Fallback {
		t.Errorf("empty path = %d %+v, want the complete folder", code, l)
	}
}

func TestFSPermissionDenied(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) }) //nolint:gosec // a folder needs its search bit
	if code, _, body := fsGet(t, fsAPI(t, root), locked); code != 403 || !strings.Contains(body, "permission denied") {
		t.Errorf("= %d %s, want 403 permission denied", code, body)
	}
	// In its parent it shows as neither readable nor writable.
	_, l, _ := fsGet(t, fsAPI(t, root), root)
	if len(l.Dirs) != 1 || l.Dirs[0].Readable || l.Dirs[0].Writable {
		t.Errorf("dirs = %+v", l.Dirs)
	}
}

func TestFSCapsTheListing(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < fsMaxDirs+5; i++ {
		if err := os.Mkdir(filepath.Join(root, "d"+strconv.Itoa(i)), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	_, l, _ := fsGet(t, fsAPI(t, root), root)
	if len(l.Dirs) != fsMaxDirs || !l.Truncated {
		t.Errorf("len=%d truncated=%v, want %d and true", len(l.Dirs), l.Truncated, fsMaxDirs)
	}
}

func TestFSSymlinkLoopAndHidden(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(filepath.Join(root, "b"), filepath.Join(root, "a")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "b")); err != nil {
		t.Fatal(err)
	}
	mux := fsAPI(t, root)
	if code, l, _ := fsGet(t, mux, filepath.Join(root, "a")); code != 200 || !l.Fallback {
		t.Errorf("loop = %d %+v, want a fallback to the parent", code, l)
	}
	for _, p := range []string{"/proc", "/sys/kernel", "/dev"} {
		if code, _, _ := fsGet(t, mux, p); code != 403 {
			t.Errorf("%s = %d, want 403", p, code)
		}
	}
}

func TestFSCreateFolder(t *testing.T) {
	root := t.TempDir()
	mux := fsAPI(t, root)
	post := func(body string) (int, string) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/fs/dirs", strings.NewReader(body)))
		return w.Code, w.Body.String()
	}
	q := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	if code, body := post(`{"path":` + q(root) + `,"name":"new"}`); code != 201 {
		t.Fatalf("create = %d %s", code, body)
	}
	if st, err := os.Stat(filepath.Join(root, "new")); err != nil || !st.IsDir() {
		t.Fatal("folder not created")
	}
	for _, name := range []string{"", "..", "a/b", `a\b`, "new"} {
		if code, body := post(`{"path":` + q(root) + `,"name":` + q(name) + `}`); code != 400 {
			t.Errorf("name %q = %d %s, want 400", name, code, body)
		}
	}
	if code, _ := post(`{"path":"rel","name":"x"}`); code != 400 {
		t.Errorf("relative parent = %d, want 400", code)
	}
	if code, _ := post(`{"path":` + q(filepath.Join(root, "missing")) + `,"name":"x"}`); code != 400 {
		t.Errorf("missing parent = %d, want 400", code)
	}
}
