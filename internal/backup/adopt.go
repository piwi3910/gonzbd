package backup

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// maxAdoptBytes bounds a backup fetched from a destination.
const maxAdoptBytes = 64 << 30

// Item returns the stored backup name.
func (s *Service) Item(name string) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.Path(name)
	if err != nil {
		return Item{}, err
	}
	fi, err := os.Stat(p)
	if err != nil {
		return Item{}, err
	}
	m, err := ReadManifest(p)
	if err != nil {
		return Item{}, err
	}
	return itemOf(name, fi.Size(), m), nil
}

// Adopt stores the archive read from r in the backup folder as name, once it
// has been checked to be a gonzbd backup (a gzip archive that begins with a
// valid manifest). The file appears under its name only when complete and
// valid. A backup of that name already stored is an error.
func (s *Service) Adopt(name string, r io.Reader) (Item, error) {
	if !ValidName(name) {
		return Item{}, ErrBadName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	final := filepath.Join(s.Dir(), name)
	if _, err := os.Lstat(final); err == nil {
		return Item{}, fmt.Errorf("backup: %s is already in the backup folder", name)
	}
	tmp, err := os.CreateTemp(s.Dir(), ".fetch-*")
	if err != nil {
		return Item{}, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	n, err := io.Copy(tmp, io.LimitReader(r, maxAdoptBytes+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return Item{}, fmt.Errorf("backup: downloading %s: %w", name, err)
	}
	if n > maxAdoptBytes {
		return Item{}, errors.New("backup: the file is larger than a backup can be")
	}
	m, err := ReadManifest(tmp.Name())
	if err != nil {
		return Item{}, fmt.Errorf("backup: %s is not a usable gonzbd backup: %w", name, err)
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return Item{}, err
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		return Item{}, fmt.Errorf("backup: %w", err)
	}
	return itemOf(name, n, m), nil
}
