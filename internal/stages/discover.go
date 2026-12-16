package stages

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/archive"
	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Names inside a job directory that belong to post-processing, not to the
// download: extraction output and the publish staging tree.
const (
	// UnpackedDir is where extraction writes inside the job directory.
	UnpackedDir = "_unpacked"
	// StagingDir is where finalizing assembles the output before publishing.
	StagingDir = ".publish"
	// LinksDir is where direct unpack links volumes of an obfuscated download
	// under their real names while it extracts (directunpack.LinksName).
	LinksDir = ".gonzbd-dulinks"
)

var (
	rePartRar = lazyre.New(`(?i)^(.*)\.part0*(\d+)\.rar$`)
	reOldVol  = lazyre.New(`(?i)^(.*)\.r\d{2,3}$`)
	reZipPart = lazyre.New(`(?i)^(.*)\.z\d{2,}$`)
	// reZipNum is a part of a byte-split ZIP (name.zip.001, .002, ...).
	reZipNum = lazyre.New(`(?i)^(.*\.zip)\.(\d{3,})$`)
	// re7zVol is a volume of a multi-volume 7z set (name.7z.001, .002, ...).
	re7zVol = lazyre.New(`(?i)^(.*\.7z)\.(\d{3,})$`)
)

// isSingleArchive reports whether name is a self-contained archive: ZIP, 7z, a
// tar, or a tar or a single file compressed with gzip, xz, bzip2 or zstd.
func isSingleArchive(name string) bool {
	l := strings.ToLower(name)
	for _, ext := range []string{".zip", ".7z", ".tar", ".tar.gz", ".tgz", ".tar.xz", ".txz", ".tar.bz2", ".tbz2", ".tbz", ".tar.zst", ".tzst", ".gz", ".xz", ".bz2", ".zst"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

// isSFXName reports whether name could be a self-extracting archive. Only the
// file's content tells (archive.IsRARSFX).
func isSFXName(name string) bool { return strings.HasSuffix(strings.ToLower(name), ".exe") }

// IsArchiveFile reports whether name is a volume of a RAR, ZIP, 7z or tar set
// by its name alone.
func IsArchiveFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".rar") || isSingleArchive(name) ||
		reOldVol.MatchString(name) || reZipPart.MatchString(name) || re7zVol.MatchString(name) || reZipNum.MatchString(name)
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
			if skipWork && filepath.Dir(p) == root && (d.Name() == UnpackedDir || d.Name() == StagingDir || d.Name() == LinksDir) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && (IsArchiveFile(d.Name()) || (isSFXName(d.Name()) && archive.IsRARSFX(p))) {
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
		case strings.HasSuffix(l, ".rar"), isSingleArchive(base), isSFXName(base):
			f.First = append(f.First, p)
		case re7zVol.MatchString(base):
			m := re7zVol.FindStringSubmatch(base)
			if n, _ := strconv.Atoi(m[2]); n == 1 {
				f.First = append(f.First, p)
			} else if !names[strings.ToLower(filepath.Join(dir, m[1]+".001"))] {
				f.Orphans = append(f.Orphans, p)
			}
		case reZipNum.MatchString(base):
			m := reZipNum.FindStringSubmatch(base)
			if n, _ := strconv.Atoi(m[2]); n == 1 {
				f.First = append(f.First, p)
			} else if !names[strings.ToLower(filepath.Join(dir, m[1]+".001"))] {
				f.Orphans = append(f.Orphans, p)
			}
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
	case re7zVol.MatchString(base):
		prefix = re7zVol.FindStringSubmatch(base)[1]
		match = func(n string) bool {
			m := re7zVol.FindStringSubmatch(n)
			return m != nil && strings.EqualFold(m[1], prefix)
		}
	case reZipNum.MatchString(base):
		prefix = reZipNum.FindStringSubmatch(base)[1]
		match = func(n string) bool {
			m := reZipNum.FindStringSubmatch(n)
			return m != nil && strings.EqualFold(m[1], prefix)
		}
	case !strings.HasSuffix(strings.ToLower(base), ".zip"):
		return []string{first} // a single-file archive: .7z, .tar, .tar.gz, ...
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
