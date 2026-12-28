package intake

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// maxImportFailures bounds the rejected files an import lists by name.
const maxImportFailures = 50

// MaxImportFiles is the most NZB files one import takes: a folder with more is
// refused, so one request cannot queue an unbounded batch.
const MaxImportFiles = 2000

// ImportFailure is one file an import could not add, and why.
type ImportFailure struct {
	File   string `json:"file"`
	Reason string `json:"reason"`
}

// ImportResult is what an import of a folder did.
type ImportResult struct {
	Path     string          `json:"path"`
	Added    int             `json:"added"`
	Failed   int             `json:"failed"`
	Failures []ImportFailure `json:"failures"`
	// Moved says the files were moved aside, as the watched folder does; it is
	// false for any other folder, whose files stay where they are.
	Moved bool `json:"moved"`
}

// ImportOptions configure ImportFolder.
type ImportOptions struct {
	// CategoryFromSubfolder files <dir>/<category>/x.nzb in that category.
	CategoryFromSubfolder bool
	// Gap is the pause between the two scans that tell a finished file from
	// one still being copied; it defaults to scanGap.
	Gap time.Duration
	// MaxBytes caps one file like the watched folder does.
	MaxBytes int64
	Logger   *slog.Logger
}

// ErrImportPath is a folder the import refuses; its text says why.
var ErrImportPath = errors.New("intake: unusable import folder")

// ValidateImportPath checks a server-side folder an import is asked to read
// and returns it cleaned: it must be an absolute path without ".." parts, an
// existing directory Gonzo can list.
func ValidateImportPath(p string) (string, error) {
	p = strings.TrimSpace(p)
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s", ErrImportPath, fmt.Sprintf(format, a...))
	}
	switch {
	case p == "":
		return "", bad("enter the folder to import")
	case strings.ContainsRune(p, 0):
		return "", bad("the path contains a NUL character")
	case !filepath.IsAbs(p):
		return "", bad("use an absolute path, such as /data/nzbs")
	}
	for _, part := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == filepath.Separator }) {
		if part == ".." {
			return "", bad("a path may not contain \"..\"")
		}
	}
	p = filepath.Clean(p)
	fi, err := os.Stat(p)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "", bad("%s does not exist", p)
	case errors.Is(err, os.ErrPermission):
		return "", bad("%s cannot be read: permission denied", p)
	case err != nil:
		return "", bad("%s cannot be read: %v", p, err)
	case !fi.IsDir():
		return "", bad("%s is not a folder", p)
	}
	if _, err := os.ReadDir(p); err != nil {
		return "", bad("%s cannot be listed: %v", p, err)
	}
	return p, nil
}

// ImportFolder adds every NZB in dir through the watched-folder path: the same
// scan, stability check, size cap and submission, so categories, duplicates
// and limits behave as they do for a dropped file. The files stay where they
// are; the watched folder itself is scanned through its controller instead,
// which moves what it submitted aside like every scan of it does.
func ImportFolder(ctx context.Context, sub Submitter, dir string, o ImportOptions) (ImportResult, error) {
	dir, err := ValidateImportPath(dir)
	if err != nil {
		return ImportResult{}, err
	}
	if o.Gap <= 0 {
		o.Gap = scanGap
	}
	w := NewWatcher(WatchOptions{
		Dir: dir, Submit: sub, MaxBytes: o.MaxBytes, Logger: o.Logger,
		NoSubfolderCategory: !o.CategoryFromSubfolder, KeepFiles: true, NZBOnly: true,
	})
	if cands, err := w.list(); err != nil {
		return ImportResult{}, fmt.Errorf("%w: %w", ErrImportPath, err)
	} else if len(cands) > MaxImportFiles {
		return ImportResult{}, fmt.Errorf("%w: %s holds %d NZB files; the limit is %d, import a smaller folder", ErrImportPath, dir, len(cands), MaxImportFiles)
	}
	added, failed, err := w.ScanStable(ctx, o.Gap)
	if err != nil {
		return ImportResult{}, err
	}
	res := ImportResult{Path: dir, Added: added, Failed: failed, Failures: w.failures}
	if res.Failures == nil {
		res.Failures = []ImportFailure{}
	}
	return res, nil
}
