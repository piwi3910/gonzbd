package plugins

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Pack writes the files of the plugin folder root as a .zip package at out (which must not
// exist) and returns how many files it holds. The package is reproducible: the files are
// stored in path order, with no time stamps or owners, so the same files give the same bytes
// (for the same Go version), which keeps a checksum and a signature over the package valid.
// A link or special file is refused: a package holds plain files.
func Pack(root, out string) (int, error) {
	mb, err := os.ReadFile(filepath.Join(root, ManifestFile)) //nolint:gosec // the author's plugin folder
	if err != nil {
		return 0, err
	}
	if _, err := ParseManifest(mb); err != nil {
		return 0, err
	}
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // the author's chosen path
	if err != nil {
		return 0, err
	}
	zw := zip.NewWriter(f)
	n := 0
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is a link or special file: a package holds plain files", p)
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return rerr
		}
		w, cerr := zw.Create(filepath.ToSlash(rel))
		if cerr != nil {
			return cerr
		}
		in, oerr := os.Open(p) //nolint:gosec // the author's plugin folder
		if oerr != nil {
			return oerr
		}
		_, cerr = io.Copy(w, in)
		_ = in.Close()
		n++
		return cerr
	})
	if err == nil {
		err = zw.Close()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(out)
		return 0, err
	}
	return n, nil
}
