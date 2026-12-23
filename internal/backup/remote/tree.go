package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"
	"time"
	"unicode"
)

// A Tree is a remote file tree read the way a download needs it (GONZBD-226): list a folder, ask for
// one entry, read a file from an offset (so a download can resume) and remove a file. It is the read
// side of the clients above, over FTP, FTPS, SFTP, WebDAV and S3, and shares their dialling, TLS
// pinning, host-key pinning and proxy handling.
//
// Paths are slash-separated and relative to the root the source names (its path, its collection or
// its bucket prefix); "" is the root. A path that would leave the root is refused before anything is
// sent (CleanRel). A symbolic link is never listed, and never followed by anything that lists.
type Tree interface {
	// List returns the files and folders directly inside dir; symbolic links are left out.
	List(ctx context.Context, dir string) ([]TreeEntry, error)
	// Stat describes one entry, or fails with ErrNotFound.
	Stat(ctx context.Context, p string) (TreeEntry, error)
	// OpenAt reads the file p from byte off to its end. It resumes with REST (FTP), an offset read
	// (SFTP) or a Range request (WebDAV, S3). The caller closes it.
	OpenAt(ctx context.Context, p string, off int64) (io.ReadCloser, error)
	// Remove deletes the file p. It never removes a folder.
	Remove(ctx context.Context, p string) error
	Close() error
}

// TreeEntry is one file or folder of a Tree.
type TreeEntry struct {
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	Dir     bool      `json:"dir"`
	ModTime time.Time `json:"mod_time"`
}

// ErrNotFound means a path does not exist.
var ErrNotFound = errors.New("no such file or folder")

// TreeKinds are the kinds of source a Tree reads: the protocols of remote files.
var TreeKinds = []string{KindFTP, KindSFTP, KindWebDAV, KindS3}

// IsTreeKind reports whether kind can be opened as a Tree.
func IsTreeKind(kind string) bool {
	for _, k := range TreeKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// OpenTree connects to the source.
func OpenTree(ctx context.Context, kind string, c Config, s Secrets, env Env) (Tree, error) {
	if !IsTreeKind(kind) {
		return nil, bad("kind", "choose one of ftp, sftp, webdav or s3")
	}
	if err := Validate(kind, c, s); err != nil {
		return nil, err
	}
	switch kind {
	case KindFTP:
		return openFTPTree(ctx, c, s, env)
	case KindSFTP:
		return openSFTPTree(ctx, c, s, env)
	case KindWebDAV:
		return openWebDAVTree(c, s, env)
	}
	return openS3Tree(c, s, env)
}

// CleanRel returns p as a clean relative slash path ("" for the root), or refuses a path that is
// absolute, leaves the root with "..", holds a backslash, a NUL or another control character.
func CleanRel(p string) (string, error) {
	if strings.ContainsAny(p, `\`) || strings.ContainsFunc(p, unicode.IsControl) {
		return "", fmt.Errorf("the path %q holds a backslash or a control character", printable(p))
	}
	if strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("the path %q is absolute: use a path inside the source", printable(p))
	}
	c := path.Clean(p)
	if c == "." {
		return "", nil
	}
	if c == ".." || strings.HasPrefix(c, "../") {
		return "", fmt.Errorf("the path %q leaves the source's folder", printable(p))
	}
	return c, nil
}

func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, s)
}

// guardClose runs closer once, then after (which releases a lock held for the stream).
type guardClose struct {
	io.Reader
	once   sync.Once
	closer func() error
	after  func()
}

func (g *guardClose) Close() error {
	var err error
	g.once.Do(func() {
		err = g.closer()
		if g.after != nil {
			g.after()
		}
	})
	return err
}

func notFound(p string) error { return fmt.Errorf("%w: %s", ErrNotFound, p) }
