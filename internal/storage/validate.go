// Package storage holds the filesystem safety rules: validating the
// configured directories, free-space checks, publishing a finished job into
// the completed directory (rename on one filesystem, stage-validate-publish
// across filesystems) and cleanup that never leaves a job's own directory.
package storage

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Reason classifies why a directory was rejected.
type Reason string

// The reasons ValidateDir reports.
const (
	ReasonNotExist   Reason = "does not exist"
	ReasonNotDir     Reason = "is not a directory"
	ReasonReadOnlyFS Reason = "is on a read-only filesystem"
	ReasonPermission Reason = "is not writable: permission denied"
	ReasonEmpty      Reason = "path is empty"
	ReasonOther      Reason = "cannot be used"
)

// DirError is the typed error of ValidateDir. Error() is a plain sentence
// suitable for showing to a user.
type DirError struct {
	Path   string
	Reason Reason
	Err    error // underlying cause, may be nil
	// Creating is set when the directory was missing and could not be created.
	Creating bool
}

func (e *DirError) Error() string {
	if e.Reason == ReasonEmpty {
		return string(e.Reason)
	}
	s := fmt.Sprintf("%s %s", e.Path, e.Reason)
	if e.Creating {
		s = fmt.Sprintf("cannot create directory %s: %s", e.Path, e.Reason)
	}
	if e.Err != nil && e.Reason == ReasonOther {
		s += ": " + e.Err.Error()
	}
	return s
}

func (e *DirError) Unwrap() error { return e.Err }

// ValidateOptions selects how strict ValidateDir is.
type ValidateOptions struct {
	// MustExist rejects a missing directory. Otherwise a missing directory
	// is created (parents included, mode 0o750) when Create is set, and
	// rejected when it is not.
	MustExist bool
	Create    bool
}

// ValidateDir checks that path is an existing (or, with Create, creatable)
// directory the process can write into. Writability is proven by creating and
// removing a probe file, which is the only check that also catches read-only
// mounts and ACLs.
func ValidateDir(path string, o ValidateOptions) error {
	if path == "" {
		return &DirError{Path: path, Reason: ReasonEmpty}
	}
	fi, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if o.MustExist || !o.Create {
			return &DirError{Path: path, Reason: ReasonNotExist, Err: err}
		}
		if err := os.MkdirAll(path, 0o750); err != nil {
			de := classify(path, err)
			de.Creating = true
			return de
		}
		if fi, err = os.Stat(path); err != nil {
			return classify(path, err)
		}
	case err != nil:
		return classify(path, err)
	}
	if !fi.IsDir() {
		return &DirError{Path: path, Reason: ReasonNotDir}
	}
	f, err := os.CreateTemp(path, ".gonzbd-probe-*")
	if err != nil {
		return classify(path, err)
	}
	name := f.Name()
	_ = f.Close()
	if err := os.Remove(name); err != nil {
		return classify(path, err)
	}
	return nil
}

func classify(path string, err error) *DirError {
	switch {
	case errors.Is(err, syscall.EROFS):
		return &DirError{Path: path, Reason: ReasonReadOnlyFS, Err: err}
	case errors.Is(err, os.ErrPermission):
		return &DirError{Path: path, Reason: ReasonPermission, Err: err}
	case errors.Is(err, os.ErrNotExist):
		return &DirError{Path: path, Reason: ReasonNotExist, Err: err}
	case errors.Is(err, syscall.ENOTDIR):
		return &DirError{Path: path, Reason: ReasonNotDir, Err: err}
	}
	return &DirError{Path: path, Reason: ReasonOther, Err: err}
}
