package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Defaults and limits of the storage settings.
const (
	// DefaultReserveFactor is what extraction of unknown size reserves: the
	// archive size plus 10%.
	DefaultReserveFactor = 1.1
	MinReserveFactor     = 1.0
	MaxReserveFactor     = 10.0
	// MaxMinFreePercent keeps a typo from pausing intake on a half-empty disk.
	MaxMinFreePercent = 50
	// MaxMinFreeBytes is a petabyte: a number that is a typo, not a threshold.
	MaxMinFreeBytes = int64(1) << 50
	// MaxPrevIncomplete bounds how many earlier incomplete folders are
	// remembered for jobs that were running when the folder changed.
	MaxPrevIncomplete = 8
	// DefaultUnimportedAfterMinutes is the initial time before finished output is
	// marked "Not imported"; MaxUnimportedAfterMinutes bounds it at 30 days.
	DefaultUnimportedAfterMinutes = 120
	MaxUnimportedAfterMinutes     = 30 * 24 * 60
)

// Settings are the storage settings an admin changes at runtime. The
// environment gives the initial values; once saved, the stored row wins.
type Settings struct {
	// IncompleteDir and CompleteDir are where new jobs download and publish.
	// A job already running keeps the folder it started in.
	IncompleteDir string `json:"incomplete_dir"`
	CompleteDir   string `json:"complete_dir"`
	// MinFreeBytes pauses intake while the incomplete folder has less free
	// space (0 = off). MinFreePercent is the same as a share of the volume;
	// the larger of the two applies. The scheduler's low-disk override is the
	// same setting, not a second one.
	MinFreeBytes   int64 `json:"min_free_bytes"`
	MinFreePercent int   `json:"min_free_percent"`
	// MinFreeCompleteBytes is kept free on the complete folder.
	MinFreeCompleteBytes int64 `json:"min_free_complete_bytes"`
	// ReserveFactor multiplies the archive size of an extraction whose
	// unpacked size is unknown.
	ReserveFactor float64 `json:"reserve_factor"`
	// OrphanScan runs a scan for files no job owns every week; OrphanCleanup
	// removes what it finds (only files no job owns, see FindOrphans).
	OrphanScan    bool `json:"orphan_scan"`
	OrphanCleanup bool `json:"orphan_cleanup"`
	// FileOwner ("uid:gid") and FileMode (octal) are applied to published
	// files; empty leaves them as written.
	FileOwner string `json:"file_owner"`
	FileMode  string `json:"file_mode"`
	// UnimportedAfterMinutes is how long a finished job's output folder may stay in
	// place before the job is marked "Not imported" (GONZBD-261); 0 is off.
	UnimportedAfterMinutes int `json:"unimported_after_minutes"`

	// PrevIncomplete are earlier incomplete folders that may still hold the
	// files of jobs that were running when the folder changed.
	PrevIncomplete []string `json:"-"`
	// The last weekly orphan scan.
	OrphanScannedAt time.Time `json:"-"`
	OrphanFound     int       `json:"-"`
	OrphanBytes     int64     `json:"-"`
}

// Normalize fills the zero values of a settings struct with defaults.
func (s Settings) Normalize() Settings {
	if s.ReserveFactor <= 0 {
		s.ReserveFactor = DefaultReserveFactor
	}
	return s
}

// Floor is the free space in bytes the incomplete folder must keep, given the
// size of its volume (0 when unknown): the larger of the byte and the
// percentage threshold.
func (s Settings) Floor(total uint64) int64 {
	f := s.MinFreeBytes
	if s.MinFreePercent > 0 && total > 0 {
		f = max(f, int64(total/100)*int64(s.MinFreePercent)) //nolint:gosec // total/100 fits an int64
	}
	return f
}

// Validate checks the settings that do not touch the disk and returns them
// normalised. field names the JSON field at fault.
func (s Settings) Validate() (Settings, string, error) {
	s = s.Normalize()
	switch {
	case s.MinFreeBytes < 0 || s.MinFreeBytes > MaxMinFreeBytes:
		return s, "min_free_bytes", fmt.Errorf("use a size from 0 (off) up to %d bytes", MaxMinFreeBytes)
	case s.MinFreeCompleteBytes < 0 || s.MinFreeCompleteBytes > MaxMinFreeBytes:
		return s, "min_free_complete_bytes", fmt.Errorf("use a size from 0 (off) up to %d bytes", MaxMinFreeBytes)
	case s.MinFreePercent < 0 || s.MinFreePercent > MaxMinFreePercent:
		return s, "min_free_percent", fmt.Errorf("use a share from 0%% (off) to %d%%", MaxMinFreePercent)
	case math.IsNaN(s.ReserveFactor) || s.ReserveFactor < MinReserveFactor || s.ReserveFactor > MaxReserveFactor:
		return s, "reserve_factor", fmt.Errorf("use a factor from %.1f to %.1f", MinReserveFactor, MaxReserveFactor)
	}
	s.ReserveFactor = math.Round(s.ReserveFactor*100) / 100
	if err := ValidateFolderPath(s.IncompleteDir); err != nil {
		return s, "incomplete_dir", err
	}
	if err := ValidateFolderPath(s.CompleteDir); err != nil {
		return s, "complete_dir", err
	}
	if _, _, err := ParseOwner(s.FileOwner); err != nil {
		return s, "file_owner", err
	}
	if _, err := ParseMode(s.FileMode); err != nil {
		return s, "file_mode", err
	}
	if s.UnimportedAfterMinutes < 0 || s.UnimportedAfterMinutes > MaxUnimportedAfterMinutes {
		return s, "unimported_after_minutes", fmt.Errorf("use a time from 0 (off) up to %d minutes", MaxUnimportedAfterMinutes)
	}
	return s, "", nil
}

// ValidateFolderPath rejects a folder that is not an absolute path without
// ".." segments: relative paths, "..", NUL bytes and over-long paths never
// reach the disk.
func ValidateFolderPath(p string) error {
	if err := ValidateCheckPath(p); err != nil {
		return err
	}
	if !filepath.IsAbs(p) {
		return errors.New("use an absolute path, one that starts with /")
	}
	return nil
}

// Folders is the live copy of the storage settings that the engine, the
// stages and the API read. It is safe for concurrent use. Its zero value is
// not usable; call NewFolders.
type Folders struct {
	mu       sync.RWMutex
	defaults Settings
	cur      Settings
}

// NewFolders returns the live settings holding def, the values the
// environment gave, until Set is called.
func NewFolders(def Settings) *Folders {
	def = def.Normalize()
	return &Folders{defaults: def, cur: def}
}

// Defaults returns the values the environment gave at start-up.
func (f *Folders) Defaults() Settings {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.defaults
}

// Get returns a copy of the live settings.
func (f *Folders) Get() Settings {
	f.mu.RLock()
	defer f.mu.RUnlock()
	s := f.cur
	s.PrevIncomplete = slices.Clone(s.PrevIncomplete)
	return s
}

// Set replaces the live settings. When the incomplete folder changes, the old
// one is remembered so the files of jobs that are running in it are found.
func (f *Folders) Set(s Settings) {
	s = s.Normalize()
	f.mu.Lock()
	defer f.mu.Unlock()
	if s.PrevIncomplete == nil {
		s.PrevIncomplete = slices.Clone(f.cur.PrevIncomplete)
	}
	s.PrevIncomplete = Remember(s.PrevIncomplete, f.cur.IncompleteDir, s.IncompleteDir)
	f.cur = s
}

// Remember returns prev with old added when the incomplete folder moves away
// from it to now, without duplicates and bounded by MaxPrevIncomplete.
func Remember(prev []string, old, now string) []string {
	out := make([]string, 0, len(prev)+1)
	if old != "" && old != now {
		out = append(out, old)
	}
	for _, p := range prev {
		if p != now && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	if len(out) > MaxPrevIncomplete {
		out = out[:MaxPrevIncomplete]
	}
	return out
}

// Incomplete is the folder new jobs download into.
func (f *Folders) Incomplete() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.cur.IncompleteDir
}

// Complete is the folder finished jobs are published into.
func (f *Folders) Complete() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.cur.CompleteDir
}

// ReserveFactor is the multiplier for extraction of unknown size.
func (f *Folders) ReserveFactor() float64 {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.cur.ReserveFactor
}

// IncompleteRoots lists the incomplete folder followed by the earlier ones
// that may still hold running jobs' files.
func (f *Folders) IncompleteRoots() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return append([]string{f.cur.IncompleteDir}, f.cur.PrevIncomplete...)
}

// JobDir is where job id keeps its files. A job whose directory exists in an
// earlier incomplete folder keeps using it, so changing the folder never
// moves or orphans the files of a running job; every other job (new, queued
// or finished) gets the current folder.
func (f *Folders) JobDir(id string) (string, error) {
	roots := f.IncompleteRoots()
	cur, err := JobDir(roots[0], id)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(cur); err == nil {
		return cur, nil
	}
	for _, r := range roots[1:] {
		p, err := JobDir(r, id)
		if err != nil {
			continue
		}
		if _, err := os.Lstat(p); err == nil {
			return p, nil
		}
	}
	return cur, nil
}

// Floor is the pause-intake threshold of the incomplete folder in bytes.
func (f *Folders) Floor(total func(string) (uint64, error)) int64 {
	s := f.Get()
	var t uint64
	if s.MinFreePercent > 0 && total != nil {
		t, _ = total(s.IncompleteDir)
	}
	return s.Floor(t)
}

// SetMinFreeBytes changes only the byte threshold and clears the percentage:
// it is what the scheduler's low-disk override writes.
func (f *Folders) SetMinFreeBytes(n int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cur.MinFreeBytes, f.cur.MinFreePercent = n, 0
}

// Ownership returns the owner and mode to give published files, nil when none
// is configured. canChown says whether the process may change owners.
func (f *Folders) Ownership(canChown bool) *Ownership {
	return f.Get().OwnershipOf(canChown)
}

// ---- persistence ----

// DB is what Load reads through: the store's read connection.
type DB interface {
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

const selectSettings = `SELECT incomplete_dir, complete_dir, min_free_bytes, min_free_percent, min_free_complete, reserve_factor,
	orphan_scan, orphan_cleanup, file_owner, file_mode, prev_incomplete, orphan_scanned_at, orphan_found_count, orphan_found_bytes, unimported_after
	FROM storage_settings WHERE id = 1`

// Load returns the stored settings; ok is false when nothing was saved yet.
func Load(ctx context.Context, db DB) (s Settings, ok bool, err error) {
	return scanSettings(db.QueryRowContext(ctx, selectSettings))
}

func scanSettings(row *sql.Row) (s Settings, ok bool, err error) {
	var prev, scanned string
	err = row.Scan(&s.IncompleteDir, &s.CompleteDir, &s.MinFreeBytes, &s.MinFreePercent, &s.MinFreeCompleteBytes, &s.ReserveFactor,
		&s.OrphanScan, &s.OrphanCleanup, &s.FileOwner, &s.FileMode, &prev, &scanned, &s.OrphanFound, &s.OrphanBytes, &s.UnimportedAfterMinutes)
	if errors.Is(err, sql.ErrNoRows) {
		return Settings{}, false, nil
	}
	if err != nil {
		return Settings{}, false, fmt.Errorf("storage: read settings: %w", err)
	}
	_ = json.Unmarshal([]byte(prev), &s.PrevIncomplete)
	if scanned != "" {
		s.OrphanScannedAt, _ = time.Parse(time.RFC3339Nano, scanned)
	}
	return s.Normalize(), true, nil
}

// SaveTx stores s, which must have passed Validate.
func SaveTx(ctx context.Context, tx *sql.Tx, s Settings) error {
	prev, err := json.Marshal(append([]string{}, s.PrevIncomplete...))
	if err != nil {
		return err
	}
	scanned := ""
	if !s.OrphanScannedAt.IsZero() {
		scanned = s.OrphanScannedAt.UTC().Format(time.RFC3339Nano)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO storage_settings(id, incomplete_dir, complete_dir, min_free_bytes, min_free_percent, min_free_complete, reserve_factor,
		   orphan_scan, orphan_cleanup, file_owner, file_mode, prev_incomplete, orphan_scanned_at, orphan_found_count, orphan_found_bytes, unimported_after, updated_at)
		 VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET incomplete_dir = excluded.incomplete_dir, complete_dir = excluded.complete_dir,
		   min_free_bytes = excluded.min_free_bytes, min_free_percent = excluded.min_free_percent,
		   min_free_complete = excluded.min_free_complete, reserve_factor = excluded.reserve_factor,
		   orphan_scan = excluded.orphan_scan, orphan_cleanup = excluded.orphan_cleanup, file_owner = excluded.file_owner,
		   file_mode = excluded.file_mode, prev_incomplete = excluded.prev_incomplete, orphan_scanned_at = excluded.orphan_scanned_at,
		   orphan_found_count = excluded.orphan_found_count, orphan_found_bytes = excluded.orphan_found_bytes,
		   unimported_after = excluded.unimported_after, updated_at = excluded.updated_at`,
		s.IncompleteDir, s.CompleteDir, s.MinFreeBytes, s.MinFreePercent, s.MinFreeCompleteBytes, s.ReserveFactor,
		s.OrphanScan, s.OrphanCleanup, s.FileOwner, s.FileMode, string(prev), scanned, s.OrphanFound, s.OrphanBytes, s.UnimportedAfterMinutes,
		time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("storage: save settings: %w", err)
	}
	return nil
}

// DeleteTx removes the stored row, so the environment's values apply again.
func DeleteTx(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM storage_settings WHERE id = 1`)
	return err
}

// ---- owner and mode ----

// ParseOwner reads "uid:gid" (both numeric). Empty means leave as written and
// returns -1, -1.
func ParseOwner(s string) (uid, gid int, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return -1, -1, nil
	}
	a, b, ok := strings.Cut(s, ":")
	u, err1 := strconv.ParseUint(a, 10, 31)
	g, err2 := strconv.ParseUint(b, 10, 31)
	if !ok || err1 != nil || err2 != nil {
		return 0, 0, errors.New("use uid:gid with numbers, for example 1000:1000")
	}
	return int(u), int(g), nil
}

// ParseMode reads an octal file mode such as "0664" (permission bits only).
// Empty returns 0, meaning leave as written.
func ParseMode(s string) (os.FileMode, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	n, err := strconv.ParseUint(s, 8, 32)
	if err != nil || n > 0o777 || n&0o600 != 0o600 {
		return 0, errors.New("use an octal mode such as 0664 that lets the owner read and write")
	}
	return os.FileMode(n), nil
}
