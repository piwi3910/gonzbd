// Package unwanted decides whether a file name is unwanted by the user's
// block list or allow list of extensions (GONZBD-176). The same rules are
// applied to the file names of an NZB at intake and to the files extracted
// from its archives.
package unwanted

import (
	"fmt"
	"path"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Modes of the list.
const (
	ModeOff   = "off"   // no check
	ModeBlock = "block" // a file whose extension is on the list is unwanted
	ModeAllow = "allow" // a file whose extension is not on the list is unwanted
)

// Actions when a file is unwanted.
const (
	ActionPause = "pause"
	ActionFail  = "fail"
)

// Bounds of a list.
const (
	MaxEntries  = 200
	maxEntryLen = 40
)

// Rules are the user's extension list.
type Rules struct {
	Mode       string
	Extensions []string
	Action     string
}

// Normalize turns one entry the user typed (".exe", "*.exe", " EXE ", "r??")
// into the extension pattern it stands for: lower case, no dot, no "*." prefix.
func Normalize(e string) string {
	e = strings.ToLower(strings.TrimSpace(e))
	e = strings.TrimPrefix(e, "*")
	return strings.TrimPrefix(e, ".")
}

// Clean normalizes entries, drops empty ones and duplicates.
func Clean(in []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, e := range in {
		if n := Normalize(e); n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// Validate reports why r cannot be stored, naming the JSON field.
func (r Rules) Validate() (field, msg string) {
	switch r.Mode {
	case ModeOff, ModeBlock, ModeAllow:
	default:
		return "unwanted_mode", `use "off", "block" or "allow"`
	}
	switch r.Action {
	case ActionPause, ActionFail:
	default:
		return "unwanted_action", `use "pause" or "fail"`
	}
	if len(r.Extensions) > MaxEntries {
		return "unwanted_extensions", fmt.Sprintf("use at most %d extensions", MaxEntries)
	}
	for _, e := range r.Extensions {
		n := Normalize(e)
		if n == "" || len(n) > maxEntryLen || strings.ContainsAny(n, "/\\\x00. ") {
			return "unwanted_extensions", fmt.Sprintf("%q is not an extension; write it like exe, *.exe or r??", e)
		}
		if _, err := path.Match(n, "x"); err != nil {
			return "unwanted_extensions", fmt.Sprintf("%q is not a valid pattern", e)
		}
	}
	if r.Mode == ModeAllow && len(Clean(r.Extensions)) == 0 {
		return "unwanted_extensions", "an allow list needs at least one extension, or every file would be unwanted"
	}
	return "", ""
}

// Active reports whether r checks anything.
func (r Rules) Active() bool {
	return (r.Mode == ModeBlock || r.Mode == ModeAllow) && len(r.Extensions) > 0
}

// ext returns the extension of a file name without the dot, lower case; empty
// for a name without one.
func ext(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	return strings.ToLower(strings.TrimPrefix(path.Ext(path.Base(name)), "."))
}

func (r Rules) listed(e string) bool {
	for _, p := range r.Extensions {
		if ok, _ := path.Match(Normalize(p), e); ok {
			return true
		}
	}
	return false
}

var reArchivePart = lazyre.New(`(?i)\.(r\d{2,}|\d{3,})$`)

func isPar2(name string) bool { return ext(name) == "par2" }

// isArchiveVolume reports whether name is a volume of an archive set.
func isArchiveVolume(name string) bool {
	switch ext(name) {
	case "rar", "zip", "7z":
		return true
	}
	return reArchivePart.MatchString(name)
}

// Unwanted reports whether the file name is unwanted under r. With an allow
// list, a name without an extension is unwanted too.
func (r Rules) Unwanted(name string) bool {
	if !r.Active() {
		return false
	}
	e := ext(name)
	if r.Mode == ModeBlock {
		return e != "" && r.listed(e)
	}
	return !r.listed(e)
}

// FirstInNZB returns the first name of an NZB's file list that is unwanted.
// PAR2 files are never checked, and with an allow list neither are archive
// volumes: they carry the files the list is about, which are checked after
// extraction.
func (r Rules) FirstInNZB(names []string) (string, bool) {
	for _, n := range names {
		if r.UnwantedListed(n) {
			return n, true
		}
	}
	return "", false
}

// UnwantedListed reports whether a file named in a list of files that is not yet unpacked (an NZB's
// file list, a torrent's) is unwanted: PAR2 files never are, and with an allow list neither are
// archive volumes.
func (r Rules) UnwantedListed(name string) bool {
	if name == "" || isPar2(name) || (r.Mode == ModeAllow && isArchiveVolume(name)) {
		return false
	}
	return r.Unwanted(name)
}

// First returns the first name of extracted files that is unwanted.
func (r Rules) First(names []string) (string, bool) {
	for _, n := range names {
		if r.Unwanted(n) {
			return n, true
		}
	}
	return "", false
}

// Describe is the reason shown on a job for an unwanted file.
func (r Rules) Describe(name string) string {
	if r.Mode == ModeAllow {
		return fmt.Sprintf("%q is not on the allow list of file extensions", name)
	}
	return fmt.Sprintf("%q has an extension on the block list", name)
}
