package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// FieldError is a rejected setting: Field is the JSON field at fault.
type FieldError struct {
	Field, Message string
}

func (e *FieldError) Error() string { return e.Message }

// Service keeps the live Folders and the stored row in step. Only the main
// process writes the row.
type Service struct {
	st *store.Store
	f  *Folders

	mu sync.Mutex // serialises saves
}

// NewService returns a Service over the store and the live settings.
func NewService(st *store.Store, f *Folders) *Service { return &Service{st: st, f: f} }

// Folders returns the live settings.
func (s *Service) Folders() *Folders { return s.f }

// Load applies the stored settings over the environment's values; with
// nothing stored the environment's values stay. legacyFloor is the free-space
// threshold of the scheduler's low-disk override from before the two were one
// setting: when nothing is stored and it is larger than the environment's, it
// is the initial value, so an install keeps the stricter of its two.
func (s *Service) Load(ctx context.Context, legacyFloor int64) error {
	stored, ok, err := Load(ctx, s.st.Read())
	if err != nil {
		return err
	}
	if ok {
		s.f.Set(stored)
		return nil
	}
	if legacyFloor > s.f.Get().MinFreeBytes {
		s.f.SetMinFreeBytes(legacyFloor)
	}
	return nil
}

// Reload re-reads the stored row and, when there is none, goes back to the
// environment's values. A rolled back import uses it.
func (s *Service) Reload(ctx context.Context) error {
	stored, ok, err := Load(ctx, s.st.Read())
	if err != nil {
		return err
	}
	if !ok {
		stored = s.f.Defaults()
	}
	s.f.Set(stored)
	return nil
}

// MinFreeBytes is the stored pause-intake threshold in bytes.
func (s *Service) MinFreeBytes() int64 { return s.f.Get().MinFreeBytes }

// SetMinFreeBytes stores a new byte threshold and clears the percentage. It is
// the write side of the scheduler's low-disk override, which is the same
// setting as the Storage pane's "Pause intake below".
func (s *Service) SetMinFreeBytes(ctx context.Context, n int64) error {
	if n < 0 || n > MaxMinFreeBytes {
		return &FieldError{Field: "min_free_bytes", Message: fmt.Sprintf("use a size from 0 (off) up to %d bytes", MaxMinFreeBytes)}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.f.Get()
	cur.MinFreeBytes, cur.MinFreePercent = n, 0
	if err := s.persist(ctx, cur); err != nil {
		return err
	}
	s.f.SetMinFreeBytes(n)
	return nil
}

// Save validates in against the disk and stores it. A folder that changed
// must exist and be writable; one that did not is left alone, so an unrelated
// change is never refused for a folder that was already in use. The earlier
// incomplete folder is remembered, so the files of running jobs stay in reach.
func (s *Service) Save(ctx context.Context, in Settings) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.f.Get()
	in, field, err := in.Validate()
	if err != nil {
		return cur, &FieldError{Field: field, Message: err.Error()}
	}
	in.IncompleteDir, in.CompleteDir = filepath.Clean(in.IncompleteDir), filepath.Clean(in.CompleteDir)
	for _, d := range []struct{ field, now, was string }{
		{"incomplete_dir", in.IncompleteDir, cur.IncompleteDir},
		{"complete_dir", in.CompleteDir, cur.CompleteDir},
	} {
		if d.now == d.was {
			continue
		}
		if err := ValidateDir(d.now, ValidateOptions{MustExist: true}); err != nil {
			return cur, &FieldError{Field: d.field, Message: err.Error()}
		}
	}
	if in.IncompleteDir != cur.IncompleteDir || in.CompleteDir != cur.CompleteDir {
		if Nested(in.IncompleteDir, in.CompleteDir) {
			return cur, &FieldError{Field: "complete_dir", Message: "the incomplete and the complete folder must be separate folders, neither inside the other"}
		}
	}
	in.PrevIncomplete = Remember(cur.PrevIncomplete, cur.IncompleteDir, in.IncompleteDir)
	in.OrphanScannedAt, in.OrphanFound, in.OrphanBytes = cur.OrphanScannedAt, cur.OrphanFound, cur.OrphanBytes
	if err := s.persist(ctx, in); err != nil {
		return cur, err
	}
	s.f.Set(in)
	return s.f.Get(), nil
}

// NoteOrphanScan records the result of the weekly scan.
func (s *Service) NoteOrphanScan(ctx context.Context, at time.Time, count int, bytes int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.f.Get()
	cur.OrphanScannedAt, cur.OrphanFound, cur.OrphanBytes = at, count, bytes
	if err := s.persist(ctx, cur); err != nil {
		return err
	}
	s.f.Set(cur)
	return nil
}

func (s *Service) persist(ctx context.Context, v Settings) error {
	return s.st.Tx(ctx, func(tx *sql.Tx) error { return SaveTx(ctx, tx, v) })
}

// Nested reports whether a is b or one is inside the other.
func Nested(a, b string) bool {
	in := func(x, y string) bool {
		rel, err := filepath.Rel(x, y)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	return in(a, b) || in(b, a)
}

// IsFieldError returns the FieldError in err's chain.
func IsFieldError(err error) (*FieldError, bool) {
	var fe *FieldError
	return fe, errors.As(err, &fe)
}
