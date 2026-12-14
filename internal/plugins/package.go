package plugins

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

// Bounds of a plugin package. They apply to the bytes as received and, because
// a compressed file can be a bomb, to the bytes as written.
const (
	// MaxPackageBytes is the largest package that is downloaded or uploaded.
	MaxPackageBytes = 32 << 20
	// MaxExtractedBytes is the most a package may unpack to.
	MaxExtractedBytes = 64 << 20
	// MaxPackageFiles is the most files (and folders) a package may hold.
	MaxPackageFiles = 256
	// MaxPackageDepth is the deepest folder nesting.
	MaxPackageDepth = 8
)

// ErrPackage means a package is refused; the message says why and is safe to show.
type ErrPackage struct{ Msg string }

func (e *ErrPackage) Error() string { return e.Msg }

func pkgErr(format string, a ...any) error { return &ErrPackage{Msg: fmt.Sprintf(format, a...)} }

// cleanEntryName checks the name of an archive entry. Only a plain relative
// path of ordinary segments passes: no absolute path, no "..", no backslash or
// drive letter, no control characters.
func cleanEntryName(name string) (string, error) {
	if name == "" {
		return "", pkgErr("the package has an entry with no name")
	}
	if len(name) > 240 {
		return "", pkgErr("the package has an entry name that is too long")
	}
	for _, r := range name {
		if r == 0 || r == '\\' || unicode.IsControl(r) {
			return "", pkgErr("the package has an entry with a forbidden character in its name: %q", name)
		}
	}
	if strings.HasPrefix(name, "/") || (len(name) > 1 && name[1] == ':') {
		return "", pkgErr("the package has an absolute path: %q", name)
	}
	trimmed := strings.TrimSuffix(name, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) > MaxPackageDepth {
		return "", pkgErr("the package nests folders deeper than %d levels", MaxPackageDepth)
	}
	for _, p := range parts {
		if p == ".." {
			return "", pkgErr("the package tries to leave its folder: %q", name)
		}
		if p == "" || p == "." {
			if len(parts) == 1 && trimmed == "." {
				return ".", nil
			}
			return "", pkgErr("the package has an entry with an empty path segment: %q", name)
		}
	}
	return path.Clean(trimmed), nil
}

type packageEntry struct {
	name string // clean, slash separated
	dir  bool
	open func() (io.ReadCloser, error)
	size int64
}

// ExtractPackage unpacks the .zip or .tar.gz at src into dest (an empty
// directory that exists) and returns the directory that holds the manifest: dest
// itself, or the single folder the package wraps its files in.
//
// It is as careful as archive extraction elsewhere in gonzbd: it refuses
// absolute paths, "..", links of every kind and devices, caps the number of
// files and the bytes written, and never writes outside dest.
func ExtractPackage(src, dest string) (string, error) {
	f, err := os.Open(src) //nolint:gosec // a temp file of ours
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	var magic [4]byte
	n, _ := io.ReadFull(f, magic[:])
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	var entries []packageEntry
	var closers []io.Closer
	defer func() {
		for _, c := range closers {
			_ = c.Close()
		}
	}()
	switch {
	case n >= 4 && string(magic[:4]) == "PK\x03\x04":
		st, serr := f.Stat()
		if serr != nil {
			return "", serr
		}
		zr, zerr := zip.NewReader(f, st.Size())
		if zerr != nil {
			return "", pkgErr("the file is not a valid zip package: %v", zerr)
		}
		if len(zr.File) > MaxPackageFiles {
			return "", pkgErr("the package holds more than %d files", MaxPackageFiles)
		}
		for _, zf := range zr.File {
			name, nerr := cleanEntryName(zf.Name)
			if nerr != nil {
				return "", nerr
			}
			mode := zf.Mode()
			if mode&fs.ModeSymlink != 0 || (!mode.IsRegular() && !mode.IsDir()) {
				return "", pkgErr("the package holds a link or special file: %q", zf.Name)
			}
			if zf.UncompressedSize64 > MaxExtractedBytes {
				return "", pkgErr("the package unpacks to more than %d MiB", MaxExtractedBytes>>20)
			}
			entries = append(entries, packageEntry{name: name, dir: mode.IsDir(), size: int64(zf.UncompressedSize64), open: zf.Open}) //nolint:gosec // bounded above
		}
	case n >= 2 && magic[0] == 0x1f && magic[1] == 0x8b:
		gz, gerr := gzip.NewReader(f)
		if gerr != nil {
			return "", pkgErr("the file is not a valid tar.gz package: %v", gerr)
		}
		closers = append(closers, gz)
		// A tar stream cannot be read twice; the entries are read in order below.
		return extractTar(tar.NewReader(gz), dest)
	default:
		return "", pkgErr("the file is neither a .zip nor a .tar.gz package")
	}
	return extractEntries(entries, dest)
}

func extractTar(tr *tar.Reader, dest string) (string, error) {
	var total int64
	count := 0
	seen := map[string]bool{}
	var names []string
	var dirs = map[string]bool{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", pkgErr("the tar.gz package is damaged: %v", err)
		}
		count++
		if count > MaxPackageFiles {
			return "", pkgErr("the package holds more than %d files", MaxPackageFiles)
		}
		name, nerr := cleanEntryName(h.Name)
		if nerr != nil {
			return "", nerr
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if name != "." {
				if err := ensureDir(dest, name); err != nil {
					return "", err
				}
				dirs[name] = true
			}
		case tar.TypeReg:
			if seen[name] {
				return "", pkgErr("the package lists %q twice", name)
			}
			seen[name] = true
			if total+h.Size > MaxExtractedBytes || h.Size > MaxExtractedBytes {
				return "", pkgErr("the package unpacks to more than %d MiB", MaxExtractedBytes>>20)
			}
			w, err := writeEntry(dest, name, tr)
			if err != nil {
				return "", err
			}
			total += w
			names = append(names, name)
		case tar.TypeXGlobalHeader:
		default:
			return "", pkgErr("the package holds a link or special file: %q", h.Name)
		}
	}
	return finishPackage(dest, names, dirs)
}

func extractEntries(entries []packageEntry, dest string) (string, error) {
	var total int64
	seen := map[string]bool{}
	var names []string
	dirs := map[string]bool{}
	for _, e := range entries {
		if e.name == "." {
			continue
		}
		if e.dir {
			if err := ensureDir(dest, e.name); err != nil {
				return "", err
			}
			dirs[e.name] = true
			continue
		}
		if seen[e.name] {
			return "", pkgErr("the package lists %q twice", e.name)
		}
		seen[e.name] = true
		rc, err := e.open()
		if err != nil {
			return "", pkgErr("the package is damaged: %v", err)
		}
		w, werr := writeEntry(dest, e.name, io.LimitReader(rc, MaxExtractedBytes-total+1))
		_ = rc.Close()
		if werr != nil {
			return "", werr
		}
		total += w
		if total > MaxExtractedBytes {
			return "", pkgErr("the package unpacks to more than %d MiB", MaxExtractedBytes>>20)
		}
		names = append(names, e.name)
	}
	return finishPackage(dest, names, dirs)
}

// ensureDir creates the folder name under root.
func ensureDir(root, name string) error {
	p := filepath.Join(root, filepath.FromSlash(name))
	if rel, err := filepath.Rel(root, p); err != nil || strings.HasPrefix(rel, "..") {
		return pkgErr("the package tries to leave its folder: %q", name)
	}
	return os.MkdirAll(p, 0o750)
}

// writeEntry writes one regular file under root, creating it exclusively (so
// nothing is overwritten and a link planted earlier is not followed), and
// returns the bytes written.
func writeEntry(root, name string, r io.Reader) (int64, error) {
	p := filepath.Join(root, filepath.FromSlash(name))
	if rel, err := filepath.Rel(root, p); err != nil || strings.HasPrefix(rel, "..") {
		return 0, pkgErr("the package tries to leave its folder: %q", name)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return 0, err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640) //nolint:gosec // a path checked above, under a directory of ours
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return 0, pkgErr("the package lists %q twice", name)
		}
		return 0, err
	}
	n, err := io.Copy(f, io.LimitReader(r, MaxExtractedBytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, pkgErr("the package is damaged: %v", err)
	}
	if n > MaxExtractedBytes {
		return 0, pkgErr("the package unpacks to more than %d MiB", MaxExtractedBytes>>20)
	}
	return n, nil
}

// finishPackage finds the folder with the manifest: the root, or the one folder
// every file sits in.
func finishPackage(dest string, names []string, dirs map[string]bool) (string, error) {
	if len(names) == 0 {
		return "", pkgErr("the package is empty")
	}
	has := func(n string) bool {
		for _, x := range names {
			if x == n {
				return true
			}
		}
		return false
	}
	if has(ManifestFile) {
		return dest, nil
	}
	top := ""
	for _, n := range names {
		first, _, ok := strings.Cut(n, "/")
		if !ok {
			return "", pkgErr("the package has no %s", ManifestFile)
		}
		if top == "" {
			top = first
		} else if top != first {
			return "", pkgErr("the package has no %s at its top", ManifestFile)
		}
	}
	if !has(top + "/" + ManifestFile) {
		return "", pkgErr("the package has no %s", ManifestFile)
	}
	_ = dirs
	return filepath.Join(dest, top), nil
}
