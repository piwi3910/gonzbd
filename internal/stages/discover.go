package stages

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Names inside a job directory that belong to post-processing, not to the
// download: extraction output and the publish staging tree.
const (
	// UnpackedDir is where extraction writes inside the job directory.
	UnpackedDir = "_unpacked"
	// StagingDir is where finalizing assembles the output before publishing.
	StagingDir = ".publish"
)

var (
	rePartRar = regexp.MustCompile(`(?i)^(.*)\.part0*(\d+)\.rar$`)
	reOldVol  = regexp.MustCompile(`(?i)^(.*)\.r\d{2,3}$`)
	reZipPart = regexp.MustCompile(`(?i)^(.*)\.z\d{2}$`)
)

// IsArchiveFile reports whether name is a volume of a RAR or ZIP set by its
// name alone.
func IsArchiveFile(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".rar") || strings.HasSuffix(l, ".zip") ||
		reOldVol.MatchString(name) || reZipPart.MatchString(name)
}

// IsPar2File reports whether name is a PAR2 file.
func IsPar2File(name string) bool { return strings.HasSuffix(strings.ToLower(name), ".par2") }

// Found is the result of looking for archives under a directory.
type Found struct {
	// First are the first volumes, one per set, sorted by path.
	First []string
	// Orphans are volumes whose first volume is not there (a .r00 without
	// its .rar, a .part02.rar without .part01.rar); the set cannot be opened.
	Orphans []string
}

// Discover finds the archive sets under root. The job's own working
// directories (UnpackedDir, StagingDir) directly under root are skipped when
// skipWork is true. The order is deterministic.
func Discover(root string, skipWork bool) (Found, error) {
	var f Found
	names := map[string]bool{} // lower-cased path -> exists
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipWork && filepath.Dir(p) == root && (d.Name() == UnpackedDir || d.Name() == StagingDir) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && IsArchiveFile(d.Name()) {
			files = append(files, p)
			names[strings.ToLower(p)] = true
		}
		return nil
	})
	if err != nil {
		return f, err
	}
	sort.Strings(files)
	for _, p := range files {
		base := filepath.Base(p)
		dir := filepath.Dir(p)
		l := strings.ToLower(base)
		switch {
		case rePartRar.MatchString(base):
			m := rePartRar.FindStringSubmatch(base)
			if n, _ := strconv.Atoi(m[2]); n == 1 {
				f.First = append(f.First, p)
			} else if !hasPartOne(files, dir, m[1]) {
				f.Orphans = append(f.Orphans, p)
			}
		case strings.HasSuffix(l, ".rar"), strings.HasSuffix(l, ".zip"):
			f.First = append(f.First, p)
		case reOldVol.MatchString(base):
			if !names[strings.ToLower(filepath.Join(dir, reOldVol.FindStringSubmatch(base)[1]+".rar"))] {
				f.Orphans = append(f.Orphans, p)
			}
		case reZipPart.MatchString(base):
			if !names[strings.ToLower(filepath.Join(dir, reZipPart.FindStringSubmatch(base)[1]+".zip"))] {
				f.Orphans = append(f.Orphans, p)
			}
		}
	}
	return f, nil
}

func hasPartOne(files []string, dir, prefix string) bool {
	for _, p := range files {
		if filepath.Dir(p) != dir {
			continue
		}
		if m := rePartRar.FindStringSubmatch(filepath.Base(p)); m != nil && strings.EqualFold(m[1], prefix) {
			if n, _ := strconv.Atoi(m[2]); n == 1 {
				return true
			}
		}
	}
	return false
}

// Volumes returns every file of the set whose first volume is first (the
// first volume included), for removing a set that was extracted.
func Volumes(first string) []string {
	dir, base := filepath.Dir(first), filepath.Base(first)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return []string{first}
	}
	var prefix string
	var match func(string) bool
	switch {
	case rePartRar.MatchString(base):
		prefix = rePartRar.FindStringSubmatch(base)[1]
		match = func(n string) bool {
			m := rePartRar.FindStringSubmatch(n)
			return m != nil && strings.EqualFold(m[1], prefix)
		}
	case strings.HasSuffix(strings.ToLower(base), ".rar"):
		prefix = base[:len(base)-4]
		match = func(n string) bool {
			if strings.EqualFold(n, base) {
				return true
			}
			m := reOldVol.FindStringSubmatch(n)
			return m != nil && strings.EqualFold(m[1], prefix)
		}
	default:
		prefix = strings.TrimSuffix(base, filepath.Ext(base))
		match = func(n string) bool {
			if strings.EqualFold(n, base) {
				return true
			}
			m := reZipPart.FindStringSubmatch(n)
			return m != nil && strings.EqualFold(m[1], prefix)
		}
	}
	var out []string
	for _, e := range ents {
		if e.Type().IsRegular() && match(e.Name()) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	if len(out) == 0 {
		return []string{first}
	}
	return out
}
