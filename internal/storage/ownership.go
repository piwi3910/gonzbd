package storage

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Ownership is the owner and mode published files get. A zero field leaves
// that property as written.
type Ownership struct {
	// UID and GID are -1 when the owner is left alone.
	UID, GID int
	// FileMode is the permission bits of files; directories get the same
	// bits plus execute wherever read is set. 0 leaves the mode alone.
	FileMode os.FileMode
	// CanChown says the process may change owners (root or CAP_CHOWN). When
	// it cannot, the owner is not applied and OwnershipResult says so.
	CanChown bool
	// Chown changes an owner without following a symlink; default os.Lchown.
	Chown func(path string, uid, gid int) error
}

// OwnershipResult reports what ApplyOwnership did.
type OwnershipResult struct {
	Files, Dirs int
	// OwnerSkipped explains why a configured owner was not applied.
	OwnerSkipped string
}

// OwnershipOf builds the Ownership of the settings; nil when nothing is to be
// applied.
func (s Settings) OwnershipOf(canChown bool) *Ownership {
	uid, gid, _ := ParseOwner(s.FileOwner)
	mode, _ := ParseMode(s.FileMode)
	if uid < 0 && mode == 0 {
		return nil
	}
	return &Ownership{UID: uid, GID: gid, FileMode: mode, CanChown: canChown}
}

// DirMode is the directory mode that goes with a file mode: execute wherever
// read is set.
func DirMode(file os.FileMode) os.FileMode { return file | (file&0o444)>>2 }

// NoChownReason is the sentence that says why an owner cannot be applied.
func NoChownReason() string {
	return fmt.Sprintf("gonzbd runs as %d:%d without the privilege to change owners (root or CAP_CHOWN), so the owner is not applied; the mode is",
		os.Geteuid(), os.Getegid())
}

// ApplyOwnership sets the owner and mode of root and everything below it.
// Symbolic links are never followed or changed. It stops at the first error.
func ApplyOwnership(root string, o Ownership) (OwnershipResult, error) {
	var res OwnershipResult
	chown := o.Chown
	if chown == nil {
		chown = os.Lchown
	}
	wantOwner := o.UID >= 0
	if wantOwner && !o.CanChown {
		res.OwnerSkipped = NoChownReason()
		wantOwner = false
	}
	if !wantOwner && o.FileMode == 0 {
		return res, nil
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if wantOwner {
			if err := chown(p, o.UID, o.GID); err != nil { //nolint:gosec // Lchown by default; the tree is the job's own staging directory
				return err
			}
		}
		if o.FileMode != 0 {
			m := o.FileMode
			if d.IsDir() {
				m = DirMode(m)
			}
			if err := os.Chmod(p, m); err != nil { //nolint:gosec // the tree is the job's own staging directory; symlinks are skipped above
				return err
			}
		}
		if d.IsDir() {
			res.Dirs++
		} else if d.Type().IsRegular() {
			res.Files++
		}
		return nil
	})
	if err != nil {
		return res, fmt.Errorf("storage: set owner and mode of the published files: %w", err)
	}
	return res, nil
}
