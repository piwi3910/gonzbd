// Package sorting places and renames TV and movie downloads by format strings
// (GONZBD-191), the way SABnzbd 4.x sorters do (sabnzbd/sorting.py).
//
// A sorter names the categories and kinds of release it is for, a minimum file
// size, a label for multi-part files and a format such as
// "%sn/Season %s/%sn - S%0sE%0e.%ext". The first enabled sorter, in order, that
// fits a job decides its path; no sorter at all (the default) means no sorting.
// The result is always a path below the category's folder inside the complete
// folder: Render never lets a format climb out of it.
package sorting

import (
	"errors"
	"strings"

	"github.com/piwi3910/gonzbd/internal/intake"
)

// Limits.
const (
	MaxSorters       = 50
	MaxFormatLength  = 500
	MaxLabelLength   = 50
	DefaultMinSize   = 50 << 20
	DefaultCategory  = "*" // the name SABnzbd gives the default category, and a job without one
	maxCategoryCount = 200
)

// Kinds a sorter can be limited to. An empty list is every kind, including a name that is none
// of them, as in SABnzbd.
var Kinds = []string{intake.KindTV, intake.KindDate, intake.KindMovie, intake.KindUnknown}

// Sorter is one sorting rule.
type Sorter struct {
	ID       string
	Name     string
	Position int
	Enabled  bool
	// Categories are the category names it applies to, case-insensitive; empty is every category.
	Categories []string
	// Types are the kinds of release it applies to; empty is every kind.
	Types []string
	// MinSize is the size in bytes below which a file is moved but not renamed.
	MinSize int64
	// MultipartLabel is appended to the file name of each part of a multi-part release ("CD%1").
	MultipartLabel string
	Format         string
	// IncludeAPI also sorts jobs another tool added through the SABnzbd API or the native API.
	IncludeAPI bool
}

// FieldError names the field a sorter is refused for.
type FieldError struct{ Field, Detail string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Detail }

// ErrNotFound means no sorter has that id.
var ErrNotFound = errors.New("sorting: not found")

// ErrTooMany means the list is full.
var ErrTooMany = errors.New("sorting: too many sorters")

// Validate checks what a user sets.
func (s *Sorter) Validate() *FieldError {
	s.Name, s.Format = strings.TrimSpace(s.Name), strings.TrimSpace(s.Format)
	switch {
	case s.Name == "" || len(s.Name) > 100:
		return &FieldError{"name", "give the sorter a name of up to 100 characters"}
	case s.Format == "":
		return &FieldError{"format", "enter a format, for example %sn/Season %s/%sn - S%0sE%0e.%ext"}
	case len(s.Format) > MaxFormatLength:
		return &FieldError{"format", "the format is too long"}
	case strings.ContainsAny(s.Format, "\x00\r\n"):
		return &FieldError{"format", "the format is one line of text"}
	case strings.HasPrefix(s.Format, "/") || strings.HasPrefix(s.Format, `\`) || strings.HasPrefix(s.Format, "~") || (len(s.Format) > 1 && s.Format[1] == ':'):
		return &FieldError{"format", "the format is a path inside the category's folder: it cannot start with a slash, ~ or a drive letter"}
	case s.MinSize < 0:
		return &FieldError{"min_size", "the minimum size cannot be negative"}
	case len(s.MultipartLabel) > MaxLabelLength || strings.ContainsAny(s.MultipartLabel, "/\\\x00\r\n"):
		return &FieldError{"multipart_label", "the label is up to 50 characters and holds no slash"}
	case len(s.Categories) > maxCategoryCount:
		return &FieldError{"categories", "too many categories"}
	}
	for _, c := range s.Categories {
		if strings.TrimSpace(c) == "" || len(c) > 100 {
			return &FieldError{"categories", "a category name is empty or too long"}
		}
	}
	for _, t := range s.Types {
		if !validKind(t) {
			return &FieldError{"types", "the kinds are tv, date, movie and unknown"}
		}
	}
	if r := Render(s.Format, NewName("Some Show S01E02")); len(r.Dir) == 0 && !r.RenameFiles {
		return &FieldError{"format", "the format gives no folder or file name"}
	}
	return nil
}

func validKind(k string) bool {
	for _, v := range Kinds {
		if v == k {
			return true
		}
	}
	return false
}

// Job is what Select reads of a job.
type Job struct {
	Name     string
	Category string
	// ViaAPI is true for a job another tool added through an API.
	ViaAPI bool
}

// Skip says why a sorter did not take a job; "" means it did.
type Skip string

// Why a sorter did not apply.
const (
	SkipOff      Skip = "disabled"
	SkipCategory Skip = "category"
	SkipType     Skip = "type"
	SkipAPI      Skip = "api"
	SkipNone     Skip = ""
)

// Applies reports whether sorter s takes job j, whose release kind is kind, and if not why.
func (s Sorter) Applies(j Job, kind string) Skip {
	switch {
	case !s.Enabled || s.Format == "":
		return SkipOff
	case !s.matchesCategory(j.Category):
		return SkipCategory
	case len(s.Types) > 0 && !contains(s.Types, kind):
		return SkipType
	case j.ViaAPI && !s.IncludeAPI:
		return SkipAPI
	}
	return SkipNone
}

func (s Sorter) matchesCategory(cat string) bool {
	if len(s.Categories) == 0 {
		return true
	}
	if cat == "" {
		cat = DefaultCategory
	}
	for _, c := range s.Categories {
		if strings.EqualFold(c, cat) {
			return true
		}
	}
	return false
}

func contains(l []string, v string) bool {
	for _, x := range l {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}

// Select returns the first sorter, in the order given, that takes the job, or nil. The list is in
// position order.
func Select(list []Sorter, j Job, n Name) *Sorter {
	for i := range list {
		if list[i].Applies(j, n.Kind) == SkipNone {
			return &list[i]
		}
	}
	return nil
}
