package api

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// Limits of the folder browser. The listing never returns more than
// fsMaxDirs folders, and never reads more than fsMaxScan entries of one
// directory, so a folder with millions of files costs a bounded amount.
const (
	fsMaxDirs  = 2000
	fsMaxScan  = 50000
	fsBatch    = 512
	fsMaxName  = 255
	fsNewPerms = 0o755
)

// fsHidden are the top-level directories of pseudo filesystems: they hold no
// download folders, so the browser neither lists them nor enters them.
var fsHidden = map[string]bool{"/proc": true, "/sys": true, "/dev": true}

var errFsHidden = errors.New("this location cannot be browsed")

func (a *API) fsRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/fs/dirs", a.fsList)
	h("POST /api/v1/fs/dirs", a.fsCreate)
}

type fsDir struct {
	Name     string `json:"name"`
	Readable bool   `json:"readable"`
	Writable bool   `json:"writable"`
}

type fsShortcut struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

type fsListing struct {
	// Path is the directory listed, absolute and with symlinks resolved.
	Path string `json:"path"`
	// Parent is the directory above, empty at the root.
	Parent string `json:"parent"`
	// Fallback is true when the requested path did not exist (or was not
	// listable) and Path is its nearest existing parent or the default start.
	Fallback  bool         `json:"fallback"`
	Dirs      []fsDir      `json:"dirs"`
	Truncated bool         `json:"truncated"`
	Writable  bool         `json:"writable"`
	FreeBytes *uint64      `json:"free_bytes,omitempty"`
	Roots     []fsShortcut `json:"roots"`
}

// fsHiddenPath reports whether p is, or is inside, a hidden pseudo filesystem.
func fsHiddenPath(p string) bool {
	for h := range fsHidden {
		if p == h || strings.HasPrefix(p, h+"/") {
			return true
		}
	}
	return false
}

func fsAccess(p string, mode uint32) bool { return unix.Access(p, mode) == nil }

// fsResolve cleans an absolute path and resolves symlinks. A symlink loop or a
// path into a hidden filesystem is an error.
func fsResolve(p string) (string, error) {
	r, err := filepath.EvalSymlinks(filepath.Clean(p)) //nolint:gosec // admin-only folder browser
	if err != nil {
		return "", err
	}
	if fsHiddenPath(r) {
		return "", errFsHidden
	}
	return r, nil
}

// fsValidate rejects what a folder browser must never accept: a relative
// path, a NUL byte, or a ".." component (Clean would hide those, so the
// request is refused rather than quietly resolved).
func fsValidate(p string) string {
	switch {
	case strings.ContainsRune(p, 0):
		return "the path contains a NUL byte"
	case !filepath.IsAbs(p):
		return "the path must be absolute"
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return `the path must not contain ".."`
		}
	}
	return ""
}

// fsStart picks the directory to list: the requested path, else its nearest
// existing parent, else the complete folder, else the root.
func (a *API) fsStart(req string) (dir string, fallback bool) {
	if req != "" {
		want := filepath.Clean(req)
		p := want
		for {
			if r, err := fsResolve(p); err == nil {
				if st, serr := os.Stat(r); serr == nil && st.IsDir() { //nolint:gosec // admin-only folder browser
					return r, p != want
				}
			}
			next := filepath.Dir(p)
			if next == p {
				break
			}
			p = next
		}
	}
	for _, d := range []string{a.complete(), a.incomplete()} {
		if d == "" {
			continue
		}
		if r, err := fsResolve(d); err == nil {
			return r, true
		}
	}
	return "/", true
}

// fsList serves GET /api/v1/fs/dirs?path=: the sub-folders of a directory on
// the server, never files. Administrators only (see auth.viewerMay).
func (a *API) fsList(w http.ResponseWriter, r *http.Request) {
	req := strings.TrimSpace(r.URL.Query().Get("path"))
	if req != "" {
		if msg := fsValidate(req); msg != "" {
			writeErr(w, http.StatusBadRequest, msg, "")
			return
		}
		if fsHiddenPath(req) {
			writeErr(w, http.StatusForbidden, errFsHidden.Error(), "")
			return
		}
	}
	dir, fallback := a.fsStart(req)
	dirs, truncated, err := fsReadDirs(dir)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			writeErr(w, http.StatusForbidden, "permission denied", "gonzbd cannot read this folder")
		} else {
			writeErr(w, http.StatusInternalServerError, "could not read the folder", "")
		}
		return
	}
	out := fsListing{Path: dir, Fallback: fallback, Dirs: dirs, Truncated: truncated, Writable: fsAccess(dir, unix.W_OK)}
	if p := filepath.Dir(dir); p != dir {
		out.Parent = p
	}
	if free, ferr := storage.FreeSpace(dir); ferr == nil {
		out.FreeBytes = &free
	}
	out.Roots = a.fsRoots()
	writeJSON(w, http.StatusOK, out)
}

// fsRoots are the folders gonzbd manages, as starting points for the browser.
func (a *API) fsRoots() []fsShortcut {
	out := []fsShortcut{}
	seen := map[string]bool{}
	add := func(label, p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, fsShortcut{Label: label, Path: p})
	}
	add("Complete", a.complete())
	add("Incomplete", a.incomplete())
	add("Root", "/")
	return out
}

// fsReadDirs lists the sub-folders of dir, sorted by name. Symlinks to
// folders count as folders; files and everything else are never returned.
func fsReadDirs(dir string) ([]fsDir, bool, error) {
	f, err := os.Open(dir) //nolint:gosec // browsing server folders is the feature; admin only, path cleaned and resolved
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	out := []fsDir{}
	scanned, truncated := 0, false
	for !truncated {
		ents, rerr := f.ReadDir(fsBatch)
		for _, e := range ents {
			scanned++
			name := e.Name()
			full := filepath.Join(dir, name)
			if fsHidden[full] {
				continue
			}
			isDir := e.IsDir()
			if e.Type()&fs.ModeSymlink != 0 {
				st, serr := os.Stat(full) //nolint:gosec // admin-only folder browser
				isDir = serr == nil && st.IsDir()
			}
			if !isDir {
				continue
			}
			if len(out) >= fsMaxDirs {
				truncated = true
				break
			}
			out = append(out, fsDir{
				Name:     name,
				Readable: fsAccess(full, unix.R_OK|unix.X_OK),
				Writable: fsAccess(full, unix.W_OK|unix.X_OK),
			})
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return nil, false, rerr
		}
		if scanned >= fsMaxScan {
			truncated = true
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if a != b {
			return a < b
		}
		return out[i].Name < out[j].Name
	})
	return out, truncated, nil
}

type fsCreateReq struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

// fsCreate serves POST /api/v1/fs/dirs: it makes one new folder, called name,
// inside the existing folder path. The name is a single path element.
func (a *API) fsCreate(w http.ResponseWriter, r *http.Request) {
	var in fsCreateReq
	if !decodeBody(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	switch {
	case name == "" || name == "." || name == "..":
		writeFieldErr(w, "enter a folder name", "", "name")
		return
	case strings.ContainsAny(name, "/\\\x00") || len(name) > fsMaxName:
		writeFieldErr(w, "a folder name cannot contain a slash and must be under 256 bytes", "", "name")
		return
	}
	if msg := fsValidate(in.Path); msg != "" {
		writeFieldErr(w, msg, "", "path")
		return
	}
	parent, err := fsResolve(in.Path)
	if err != nil {
		writeFieldErr(w, "the parent folder does not exist or cannot be used", "", "path")
		return
	}
	if err := os.Mkdir(filepath.Join(parent, name), fsNewPerms); err != nil { //nolint:gosec // one validated element under a resolved folder
		switch {
		case errors.Is(err, fs.ErrExist):
			writeFieldErr(w, "that name is already taken", "", "name")
		case errors.Is(err, fs.ErrPermission):
			writeErr(w, http.StatusForbidden, "permission denied", "gonzbd cannot write in this folder")
		default:
			writeErr(w, http.StatusInternalServerError, "could not create the folder", "")
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"path": filepath.Join(parent, name)})
}
