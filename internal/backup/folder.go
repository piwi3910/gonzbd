package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FolderError says why a backup folder was refused; Reason is written for
// the person who typed the path.
type FolderError struct{ Reason string }

func (e *FolderError) Error() string { return "backup folder: " + e.Reason }

// ValidateFolder checks a folder chosen for backups and creates it (mode
// 0700) when it is missing. The path must be absolute and writable, and must
// not be, or lie inside, one of the protected folders (the incomplete and
// complete folders: a backup there would be picked up as downloaded data, or
// cleaned up with it). Symlinks are resolved before the comparison. It
// returns the cleaned path.
func ValidateFolder(dir string, protected []string) (string, error) {
	if strings.TrimSpace(dir) == "" || strings.ContainsRune(dir, 0) {
		return "", &FolderError{"enter a folder path"}
	}
	if !filepath.IsAbs(dir) {
		return "", &FolderError{"use an absolute path, one that starts with /"}
	}
	dir = filepath.Clean(dir)
	real, err := resolveLoose(dir)
	if err != nil {
		return "", &FolderError{"the path cannot be resolved: " + err.Error()}
	}
	for _, p := range protected {
		if p == "" {
			continue
		}
		pr, err := resolveLoose(filepath.Clean(p))
		if err != nil {
			continue
		}
		if within(real, pr) {
			return "", &FolderError{fmt.Sprintf("it is inside %s, which holds downloads; choose a folder outside the incomplete and complete folders", p)}
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", &FolderError{"the folder cannot be created: " + err.Error()}
	}
	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() {
		return "", &FolderError{"that path is not a folder"}
	}
	probe, err := os.CreateTemp(dir, ".gonzbd-write-test-*")
	if err != nil {
		return "", &FolderError{"the folder is not writable: " + err.Error()}
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return dir, nil
}

// within reports whether path is dir or lies inside it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// resolveLoose resolves symlinks in the longest existing prefix of path and
// appends the part that does not exist yet.
func resolveLoose(path string) (string, error) {
	rest := ""
	cur := path
	for {
		r, err := filepath.EvalSymlinks(cur)
		if err == nil {
			return filepath.Join(r, rest), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return path, nil
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// SetDir moves the service to a new backup folder after ValidateFolder
// accepted it. Backups already made stay where they were; the list shows
// only the current folder.
func (s *Service) SetDir(dir string) error {
	var protected []string
	if s.o.Protected != nil {
		protected = s.o.Protected()
	}
	dir, err := ValidateFolder(dir, protected)
	if err != nil {
		return err
	}
	s.mu.Lock() // not while a backup is being written
	defer s.mu.Unlock()
	s.dirMu.Lock()
	s.dir = dir
	s.dirMu.Unlock()
	return nil
}

// CheckFolder validates dir the way SetDir does without switching to it.
func (s *Service) CheckFolder(dir string) (string, error) {
	var protected []string
	if s.o.Protected != nil {
		protected = s.o.Protected()
	}
	return ValidateFolder(dir, protected)
}

// CheckDestinationFolder checks a folder chosen as a backup destination: an
// absolute path that is not, and is not inside, the folders that hold
// downloads, and that is not the local backup folder or inside it (retention
// there would delete the local backups). Nothing is created.
func (s *Service) CheckDestinationFolder(dir string) error {
	if strings.TrimSpace(dir) == "" || !filepath.IsAbs(dir) || strings.ContainsRune(dir, 0) {
		return &FolderError{"use an absolute path, one that starts with /"}
	}
	real, err := resolveLoose(filepath.Clean(dir))
	if err != nil {
		return &FolderError{"the path cannot be resolved: " + err.Error()}
	}
	var protected []string
	if s.o.Protected != nil {
		protected = s.o.Protected()
	}
	for _, p := range protected {
		if p == "" {
			continue
		}
		if pr, err := resolveLoose(filepath.Clean(p)); err == nil && within(real, pr) {
			return &FolderError{fmt.Sprintf("it is inside %s, which holds downloads; choose a folder outside the incomplete and complete folders", p)}
		}
	}
	if local, err := resolveLoose(s.Dir()); err == nil && within(real, local) {
		return &FolderError{"that is the folder gonzbd keeps its own backups in; choose another place to copy them to"}
	}
	return nil
}
