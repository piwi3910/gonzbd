package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnsafePath is returned when a cleanup target is not exactly root/<id>.
var ErrUnsafePath = errors.New("storage: refusing to remove a path outside the job's own directory")

// RemoveJobDir deletes root/<jobID> and nothing else. It refuses ids that are
// empty, ".", "..", or contain a separator, an empty root, and a job
// directory that is a symlink (never followed, and not removed either:
// gonzbd did not create it). root itself may be a symlink; it is resolved
// first and the job directory must lie directly inside it. A missing
// directory is not an error.
func RemoveJobDir(root, jobID string) error {
	p, err := JobDir(root, jobID)
	if err != nil {
		return err
	}
	fi, err := os.Lstat(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return fmt.Errorf("%w: %s is not a plain directory", ErrUnsafePath, p)
	}
	// RemoveAll does not follow symlinks inside the tree: it unlinks them.
	return os.RemoveAll(p)
}

// JobDir returns the validated path root/<jobID> with root's symlinks
// resolved, or ErrUnsafePath.
func JobDir(root, jobID string) (string, error) {
	switch {
	case root == "":
		return "", fmt.Errorf("%w: empty root", ErrUnsafePath)
	case jobID == "", jobID == ".", jobID == "..",
		strings.ContainsAny(jobID, "/\\\x00"), filepath.Base(jobID) != jobID:
		return "", fmt.Errorf("%w: invalid job id %q", ErrUnsafePath, jobID)
	}
	rr, err := filepath.EvalSymlinks(root)
	if errors.Is(err, os.ErrNotExist) {
		return filepath.Join(filepath.Clean(root), jobID), nil
	}
	if err != nil {
		return "", err
	}
	p := filepath.Join(rr, jobID)
	if filepath.Dir(p) != rr {
		return "", fmt.Errorf("%w: %s", ErrUnsafePath, p)
	}
	return p, nil
}
