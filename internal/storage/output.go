package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RemoveOutput deletes a job's published output at out, but only when it lies
// strictly inside one of roots (the completed folder and category folders).
// Anything else, a relative path, a root itself or a path that escapes a root
// through symlinks, is refused with ErrUnsafePath and left alone. A symlink at
// out is removed as a link, never followed. A path that is already gone is
// not an error.
func RemoveOutput(roots []string, out string) error {
	if !filepath.IsAbs(out) {
		return fmt.Errorf("%w: %s", ErrUnsafePath, out)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(filepath.Clean(out)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	target := filepath.Join(parent, filepath.Base(out))
	inside := false
	for _, root := range roots {
		if root == "" {
			continue
		}
		rr, err := filepath.EvalSymlinks(root)
		if err != nil {
			continue
		}
		if rel, err := filepath.Rel(rr, target); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			inside = true
			break
		}
	}
	if !inside {
		return fmt.Errorf("%w: %s", ErrUnsafePath, out)
	}
	fi, err := os.Lstat(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return os.Remove(target)
	}
	return os.RemoveAll(target)
}
