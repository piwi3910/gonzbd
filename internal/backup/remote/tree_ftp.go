package remote

import (
	"context"
	"io"
	"path"
	"strings"

	"github.com/jlaffaye/ftp"
)

// ftpTree reads one FTP or FTPS server. A control connection serves one command at a time, so the
// tree holds it for each call, and for the whole of a read until the stream is closed; a download
// that wants several files at once opens several trees.
type ftpTree struct {
	busy chan struct{} // holds one token while a call or a read owns the connection
	conn *ftp.ServerConn
	dir  string
}

func (f *ftpTree) lock()   { f.busy <- struct{}{} }
func (f *ftpTree) unlock() { <-f.busy }

func openFTPTree(ctx context.Context, c Config, s Secrets, env Env) (Tree, error) {
	conn, err := dialFTP(ctx, c, s, env, true)
	if err != nil {
		return nil, err
	}
	return &ftpTree{busy: make(chan struct{}, 1), conn: conn, dir: cleanDir(c.Path)}, nil
}

func (f *ftpTree) full(p string) (string, error) {
	rel, err := CleanRel(p)
	if err != nil {
		return "", err
	}
	if f.dir == "" {
		if rel == "" {
			return "/", nil
		}
		return "/" + rel, nil
	}
	return path.Join(f.dir, rel), nil
}

func ftpMissing(err error) bool {
	return err != nil && (strings.HasPrefix(err.Error(), "550") || strings.HasPrefix(err.Error(), "450"))
}

func (f *ftpTree) list(full string) ([]TreeEntry, error) {
	es, err := f.conn.List(full)
	if err != nil {
		return nil, err
	}
	var out []TreeEntry
	for _, e := range es {
		if e.Name == "." || e.Name == ".." || strings.ContainsAny(e.Name, "/\\") {
			continue
		}
		switch e.Type {
		case ftp.EntryTypeFile:
			out = append(out, TreeEntry{Name: e.Name, Size: int64(e.Size), ModTime: e.Time}) //nolint:gosec // a file size
		case ftp.EntryTypeFolder:
			out = append(out, TreeEntry{Name: e.Name, Dir: true, ModTime: e.Time})
		}
	}
	return out, nil
}

func (f *ftpTree) List(ctx context.Context, dir string) ([]TreeEntry, error) {
	full, err := f.full(dir)
	if err != nil {
		return nil, err
	}
	f.lock()
	defer f.unlock()
	out, err := f.list(full)
	if ftpMissing(err) {
		return nil, notFound(dir)
	}
	if err == nil {
		err = ctx.Err()
	}
	return out, err
}

func (f *ftpTree) Stat(_ context.Context, p string) (TreeEntry, error) {
	rel, err := CleanRel(p)
	if err != nil {
		return TreeEntry{}, err
	}
	full, _ := f.full(p)
	f.lock()
	defer f.unlock()
	if rel == "" {
		if err := f.conn.ChangeDir(full); err != nil {
			return TreeEntry{}, notFound(p)
		}
		_ = f.conn.ChangeDir("/")
		return TreeEntry{Dir: true}, nil
	}
	es, err := f.list(path.Dir(full))
	if ftpMissing(err) {
		return TreeEntry{}, notFound(p)
	}
	if err != nil {
		return TreeEntry{}, err
	}
	for _, e := range es {
		if e.Name == path.Base(full) {
			return e, nil
		}
	}
	return TreeEntry{}, notFound(p)
}

func (f *ftpTree) OpenAt(_ context.Context, p string, off int64) (io.ReadCloser, error) {
	full, err := f.full(p)
	if err != nil {
		return nil, err
	}
	if off < 0 {
		off = 0
	}
	f.lock()
	r, err := f.conn.RetrFrom(full, uint64(off)) //nolint:gosec // off is not negative
	if err != nil {
		f.unlock()
		if ftpMissing(err) {
			return nil, notFound(p)
		}
		return nil, err
	}
	return &guardClose{Reader: r, closer: r.Close, after: f.unlock}, nil
}

func (f *ftpTree) Remove(_ context.Context, p string) error {
	rel, err := CleanRel(p)
	if err != nil {
		return err
	}
	if rel == "" {
		return bad("path", "the root of a source is not a file")
	}
	full, _ := f.full(p)
	f.lock()
	defer f.unlock()
	return f.conn.Delete(full)
}

func (f *ftpTree) Close() error {
	f.lock()
	defer f.unlock()
	return f.conn.Quit()
}
