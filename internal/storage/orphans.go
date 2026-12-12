package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// OrphanRoot is a managed directory to look for files no job owns.
type OrphanRoot struct {
	Role string // incomplete, temp or complete
	Path string
}

// Orphan is a file or directory under a managed directory that no job owns.
type Orphan struct {
	Path   string `json:"path"`
	Role   string `json:"role"`
	Kind   string `json:"kind"` // dir, file or symlink
	Bytes  int64  `json:"bytes"`
	Reason string `json:"reason"`

	parent, name string // the resolved directory it is in, and its name
}

// OrphanScan configures FindOrphans.
type OrphanScan struct {
	Roots []OrphanRoot
	// Owned reports whether a top-level entry of the incomplete directory
	// belongs to a job (its name is the job id). It must answer true when it
	// cannot tell.
	Owned func(name string) bool
	// MinAge keeps entries of the temp and complete directories that are
	// younger than this out of the list: a backup or a publish may be using
	// them right now.
	MinAge time.Duration
	Now    time.Time
}

// ownPrefixes are the name prefixes of what gonzbd itself creates in the
// temp and complete directories (backup scratch space, publish staging, probe
// files). Nothing else there is ever listed: those directories may be shared
// with other software.
var ownPrefixes = []string{"gonzbd-", ".gonzbd-"}

func hasOwnPrefix(name string) bool {
	for _, p := range ownPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// FindOrphans lists what no job owns:
//
//   - in the incomplete directory, every top-level entry whose name is not a
//     job id (the same set the startup reconciliation reports);
//   - in the temp directory, leftovers gonzbd made itself (names starting
//     "gonzbd-" or ".gonzbd-") older than MinAge;
//   - in the complete directory and its direct subdirectories, publish
//     staging directories (".gonzbd-staging-*") older than MinAge.
//
// It never lists anything else, never follows a symlink (a symlink is listed
// as itself with size 0, and its target is never looked at) and reads only.
func FindOrphans(sc OrphanScan) ([]Orphan, error) {
	var out []Orphan
	var errs []error
	for _, r := range sc.Roots {
		var got []Orphan
		var err error
		switch r.Role {
		case "incomplete":
			got, err = scanDir(r, "", sc, func(name string) (string, bool) {
				if sc.Owned(name) {
					return "", false
				}
				return "no job has this id", true
			}, false)
		case "temp":
			got, err = scanDir(r, "", sc, func(name string) (string, bool) {
				return "left over by gonzbd in the temp directory", hasOwnPrefix(name)
			}, true)
		case "complete":
			pick := func(name string) (string, bool) {
				return "left over by an interrupted publish", strings.HasPrefix(name, StagingPrefix)
			}
			got, err = scanDir(r, "", sc, pick, true)
			if err == nil {
				got, err = scanSubdirs(r, sc, pick, got)
			}
		default:
			err = fmt.Errorf("storage: %q is not a directory that cleanup manages", r.Role)
		}
		out = append(out, got...)
		if err != nil {
			errs = append(errs, err)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, errors.Join(errs...)
}

// scanDir lists the top-level entries of root (or of its subdirectory sub,
// already validated) that pick selects.
func scanDir(r OrphanRoot, sub string, sc OrphanScan, pick func(string) (string, bool), aged bool) ([]Orphan, error) {
	rr, err := filepath.EvalSymlinks(r.Path) // the configured root itself may be a symlink
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("storage: %s: %w", r.Path, err)
	}
	dir, shown := rr, r.Path
	if sub != "" {
		dir, shown = filepath.Join(rr, sub), filepath.Join(r.Path, sub)
	}
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("storage: %s: %w", shown, err)
	}
	var out []Orphan
	for _, en := range ents {
		reason, ok := pick(en.Name())
		if !ok {
			continue
		}
		fi, err := os.Lstat(filepath.Join(dir, en.Name()))
		if err != nil {
			continue // gone since the listing
		}
		if aged && sc.MinAge > 0 && sc.Now.Sub(fi.ModTime()) < sc.MinAge {
			continue
		}
		o := Orphan{Path: filepath.Join(shown, en.Name()), Role: r.Role, Reason: reason, parent: dir, name: en.Name()}
		switch {
		case fi.Mode()&fs.ModeSymlink != 0:
			o.Kind = "symlink"
		case fi.IsDir():
			o.Kind = "dir"
			o.Bytes = treeBytes(filepath.Join(dir, en.Name()))
		case fi.Mode().IsRegular():
			o.Kind, o.Bytes = "file", fi.Size()
		default:
			continue // sockets, devices and the like are not ours
		}
		out = append(out, o)
	}
	return out, nil
}

// scanSubdirs adds the matches of the plain subdirectories of the root (a
// category's output directory), one level deep.
func scanSubdirs(r OrphanRoot, sc OrphanScan, pick func(string) (string, bool), acc []Orphan) ([]Orphan, error) {
	rr, err := filepath.EvalSymlinks(r.Path)
	if err != nil {
		return acc, nil //nolint:nilerr // a missing root has been reported by scanDir
	}
	ents, err := os.ReadDir(rr)
	if err != nil {
		return acc, nil //nolint:nilerr // reported by scanDir
	}
	var errs []error
	for _, en := range ents {
		if !en.IsDir() || en.Type()&fs.ModeSymlink != 0 {
			continue
		}
		got, err := scanDir(r, en.Name(), sc, pick, true)
		acc = append(acc, got...)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return acc, errors.Join(errs...)
}

// treeBytes sums the regular files under dir without following symlinks.
func treeBytes(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil //nolint:nilerr // best effort: an unreadable subtree counts as empty
		}
		if fi, err := d.Info(); err == nil {
			n += fi.Size()
		}
		return nil
	})
	return n
}

// RemoveOrphans removes the entries of found whose path is in want, and only
// those, and reports what it did. found must be a fresh FindOrphans result
// (the caller rescans so that ownership is judged now, not when the list was
// shown). A path in want that is not in found is skipped with a reason:
// the caller's list is never a source of paths, only a selection from the
// current orphans. A symlink is unlinked, never followed; a directory is
// removed with RemoveAll, which also unlinks symlinks inside it.
func RemoveOrphans(found []Orphan, want []string) (removed []Orphan, skipped map[string]string, err error) {
	byPath := make(map[string]Orphan, len(found))
	for _, o := range found {
		byPath[o.Path] = o
	}
	skipped = map[string]string{}
	var errs []error
	seen := map[string]bool{}
	for _, p := range want {
		if seen[p] {
			continue
		}
		seen[p] = true
		o, ok := byPath[p]
		if !ok {
			skipped[p] = "not an orphan any more, or not in a managed directory"
			continue
		}
		target := filepath.Join(o.parent, o.name)
		fi, lerr := os.Lstat(target)
		if lerr != nil {
			skipped[p] = "already gone"
			continue
		}
		if kind := kindOf(fi); kind != o.Kind {
			skipped[p] = "changed since it was listed"
			continue
		}
		var rerr error
		if o.Kind == "dir" {
			rerr = os.RemoveAll(target)
		} else {
			rerr = os.Remove(target)
		}
		if rerr != nil {
			errs = append(errs, fmt.Errorf("storage: remove %s: %w", p, rerr))
			skipped[p] = "could not be removed"
			continue
		}
		removed = append(removed, o)
	}
	return removed, skipped, errors.Join(errs...)
}

func kindOf(fi fs.FileInfo) string {
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return "symlink"
	case fi.IsDir():
		return "dir"
	default:
		return "file"
	}
}

// DeviceID returns the id of the filesystem holding path; two paths with the
// same id share their free space.
func DeviceID(path string) (uint64, error) { return devID(path) }
