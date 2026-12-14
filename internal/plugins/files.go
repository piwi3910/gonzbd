package plugins

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The "files" capability (GONZBD-200): a plugin may list and remove files in the
// job's own staging folder, the tree that is about to be published, and nowhere
// else. It exists at postprocess.before_publish only, because that is the one
// moment the tree is complete and still unpublished. The staging tree is made of
// hard links to the job's downloaded files (or copies), so removing a file from
// it never touches the job's source files: a retry still has everything.
//
// The folder is enforced on the host, with the guards archive extraction uses:
// a path is relative, without "..", an absolute prefix, a backslash or a control
// character; it is already in its clean form; none of its folders is a link; and
// the removal goes through an os.Root on the staging folder, so even a link that
// appears between the check and the removal cannot lead out of it. The final
// element may be a link: it is removed itself, never followed.
const (
	// MaxFileListEntries bounds what files.list returns.
	MaxFileListEntries = 5000
	// MaxFileRemovals bounds the paths of one files.remove call.
	MaxFileRemovals  = 1000
	maxFilePathBytes = 1024
)

// stagedFile is an entry of files.list.
type stagedFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	// Kind is "file" or "link" (a symbolic link: removing it removes the link, not what it points to).
	Kind string `json:"kind"`
}

// filesRoot returns the staging folder this invocation may reach, or a refusal.
func (h *Host) filesRoot() (string, error) {
	if h.files == "" {
		return "", herr(CodeNotFound, "the job's files are offered at %s only", HookBeforePublish)
	}
	return h.files, nil
}

// opFilesList runs files.list: every regular file and link of the staging tree.
func (h *Host) opFilesList(_ context.Context, _ []byte) (any, error) {
	dir, err := h.filesRoot()
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, herr(CodeFailed, "the job's output folder cannot be read")
	}
	defer func() { _ = root.Close() }()
	out := []stagedFile{}
	truncated := false
	werr := fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if len(out) >= MaxFileListEntries {
			truncated = true
			return fs.SkipAll
		}
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			out = append(out, stagedFile{Path: p, Kind: "link"})
		case d.Type().IsRegular():
			info, ierr := d.Info()
			if ierr != nil {
				return ierr
			}
			out = append(out, stagedFile{Path: p, Size: info.Size(), Kind: "file"})
		}
		return nil
	})
	if werr != nil {
		return nil, herr(CodeFailed, "the job's output folder cannot be listed: %s", scrub(werr.Error()))
	}
	return map[string]any{"files": out, "truncated": truncated}, nil
}

// cleanStagedPath checks a path a plugin names: relative, plain, already clean.
func cleanStagedPath(p string) error {
	if p == "" || len(p) > maxFilePathBytes || !utf8.ValidString(p) {
		return herr(CodeBadRequest, "a path is 1 to %d bytes of text", maxFilePathBytes)
	}
	for _, r := range p {
		if r == 0 || r == '\\' || unicode.IsControl(r) {
			return herr(CodeBadRequest, "path %q has a forbidden character", p)
		}
	}
	if strings.HasPrefix(p, "/") || (len(p) > 1 && p[1] == ':') {
		return herr(CodeBadRequest, "path %q is absolute: a path is relative to the job's output folder", p)
	}
	if !filepath.IsLocal(filepath.FromSlash(p)) || path.Clean(p) != p || p == "." {
		return herr(CodeBadRequest, "path %q leaves the job's output folder or is not in its plain form", p)
	}
	return nil
}

// opFilesRemove runs files.remove: it removes the files, links and empty folders
// named in paths, all or none: a path that is refused refuses the call before
// anything is removed.
func (h *Host) opFilesRemove(_ context.Context, args []byte) (any, error) {
	var a struct {
		Paths []string `json:"paths"`
	}
	if err := decodeArgs(args, &a); err != nil {
		return nil, err
	}
	dir, err := h.filesRoot()
	if err != nil {
		return nil, err
	}
	if len(a.Paths) == 0 || len(a.Paths) > MaxFileRemovals {
		return nil, herr(CodeBadRequest, "paths is a list of 1 to %d paths", MaxFileRemovals)
	}
	for _, p := range a.Paths {
		if err := cleanStagedPath(p); err != nil {
			return nil, err
		}
		if linkInPath(dir, p) {
			return nil, herr(CodeBadRequest, "path %q goes through a link", p)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, herr(CodeFailed, "the job's output folder cannot be read")
	}
	defer func() { _ = root.Close() }()
	removed, missing, kept := 0, 0, 0
	for _, p := range a.Paths {
		info, err := root.Lstat(filepath.FromSlash(p))
		switch {
		case os.IsNotExist(err):
			missing++
			continue
		case err != nil:
			return nil, herr(CodeFailed, "%s: %s", p, scrub(err.Error()))
		}
		if err := root.Remove(filepath.FromSlash(p)); err != nil {
			if info.IsDir() { // a folder that still holds files stays
				kept++
				continue
			}
			return nil, herr(CodeFailed, "%s: %s", p, scrub(err.Error()))
		}
		removed++
	}
	return map[string]int{"removed": removed, "missing": missing, "kept": kept}, nil
}

// linkInPath reports whether a folder on the way to p, below dir, is a symbolic
// link (the final element is allowed to be one: it is removed, not followed).
func linkInPath(dir, p string) bool {
	parts := strings.Split(p, "/")
	cur := dir
	for _, part := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil {
			return false // missing: the removal reports it
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			return true
		}
	}
	return false
}
