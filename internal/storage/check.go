package storage

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// CheckResult is what a folder check found. Nothing is created or written:
// writability comes from the access check of the file system, not from a
// probe file.
type CheckResult struct {
	// Path is the path as asked, Resolved the absolute, cleaned path that
	// was looked at.
	Path     string `json:"path"`
	Resolved string `json:"resolved"`
	Exists   bool   `json:"exists"`
	IsDir    bool   `json:"is_dir"`
	// Writable says the process can write into the folder; for a folder that
	// does not exist yet, whether it could create it below its closest
	// existing parent.
	Writable bool `json:"writable"`
	// Owner is "user:group" of the folder (of the parent when the folder is
	// missing), numeric ids where a name is unknown.
	Owner      string `json:"owner"`
	FreeBytes  uint64 `json:"free_bytes"`
	TotalBytes uint64 `json:"total_bytes"`
	// Error says why the check could not tell more.
	Error string `json:"error,omitempty"`

	// Anchor is the existing path the numbers above come from: Resolved, or
	// its closest existing parent. It is not part of the JSON.
	Anchor string `json:"-"`
}

// ValidateCheckPath rejects what a folder check must not follow: an empty
// path, a NUL byte, a path with a ".." segment, or an absurdly long one.
func ValidateCheckPath(p string) error {
	switch {
	case strings.TrimSpace(p) == "":
		return errors.New("enter a folder")
	case len(p) > 4096:
		return errors.New("the path is too long")
	case strings.ContainsRune(p, 0):
		return errors.New("the path contains a NUL byte")
	}
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return errors.New("the path must not contain \"..\"")
		}
	}
	return nil
}

// Check looks at path, which must have passed ValidateCheckPath. A relative
// path is taken relative to base.
func Check(path, base string) CheckResult {
	res := CheckResult{Path: path}
	p := path
	if !filepath.IsAbs(p) {
		p = filepath.Join(base, p)
	}
	p = filepath.Clean(p)
	res.Resolved = p
	anchor := p
	for {
		fi, err := os.Stat(anchor)
		if err == nil {
			if anchor == p {
				res.Exists, res.IsDir = true, fi.IsDir()
			}
			res.Anchor = anchor
			break
		}
		if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			res.Error = err.Error()
			return res
		}
		parent := filepath.Dir(anchor)
		if parent == anchor {
			res.Error = "no part of the path exists"
			return res
		}
		anchor = parent
	}
	fi, err := os.Stat(res.Anchor)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if res.Exists && !res.IsDir {
		res.Error = "the path is not a folder"
		return res
	}
	if !fi.IsDir() {
		res.Error = "a part of the path is not a folder"
		return res
	}
	res.Writable = syscall.Access(res.Anchor, 2) == nil
	res.Owner = ownerOf(fi)
	if free, err := FreeSpace(res.Anchor); err == nil {
		res.FreeBytes = free
	}
	if total, err := TotalSpace(res.Anchor); err == nil {
		res.TotalBytes = total
	}
	return res
}

func ownerOf(fi os.FileInfo) string {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	uid, gid := strconv.FormatUint(uint64(st.Uid), 10), strconv.FormatUint(uint64(st.Gid), 10)
	name, group := uid, gid
	if u, err := user.LookupId(uid); err == nil {
		name = u.Username
	}
	if g, err := user.LookupGroupId(gid); err == nil {
		group = g.Name
	}
	return fmt.Sprintf("%s:%s", name, group)
}
