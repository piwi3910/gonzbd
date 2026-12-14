package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
)

// fileAPI is what a file-system like destination offers. A local folder,
// an SFTP session and an SMB share all fit it, so one implementation of
// "write under a temporary name, then rename" serves them all.
type fileAPI interface {
	MkdirAll(p string, perm os.FileMode) error
	Create(p string) (io.WriteCloser, error)
	Open(p string) (io.ReadCloser, error)
	// Rename moves a file over a missing target; fsBackend removes an
	// existing target first when the protocol does not replace it.
	Rename(oldp, newp string) error
	Remove(p string) error
	ReadDir(p string) ([]fs.FileInfo, error)
	Close() error
}

// fsBackend keeps files in one directory of a fileAPI.
type fsBackend struct {
	api fileAPI
	dir string // slash path, no trailing slash; "" or "." is the root
}

func (f *fsBackend) join(name string) (string, error) {
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." || strings.ContainsRune(name, 0) {
		return "", fmt.Errorf("%q is not a file name", name)
	}
	if f.dir == "" || f.dir == "." {
		return name, nil
	}
	return path.Join(f.dir, name), nil
}

func (f *fsBackend) Put(ctx context.Context, name string, r io.ReadSeeker) error {
	final, err := f.join(name)
	if err != nil {
		return err
	}
	tmp, _ := f.join(TempName(name))
	if f.dir != "" && f.dir != "." {
		if err := f.api.MkdirAll(f.dir, 0o700); err != nil {
			return fmt.Errorf("creating the directory: %w", err)
		}
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}
	w, err := f.api.Create(tmp)
	if err != nil {
		return fmt.Errorf("creating the file: %w", err)
	}
	if _, err := io.Copy(w, &ctxReader{ctx: ctx, r: r}); err != nil {
		_ = w.Close()
		_ = f.api.Remove(tmp)
		return fmt.Errorf("writing the file: %w", err)
	}
	if err := w.Close(); err != nil {
		_ = f.api.Remove(tmp)
		return fmt.Errorf("finishing the file: %w", err)
	}
	if err := f.api.Rename(tmp, final); err != nil {
		// Some servers refuse to rename over an existing file.
		_ = f.api.Remove(final)
		if err2 := f.api.Rename(tmp, final); err2 != nil {
			_ = f.api.Remove(tmp)
			return fmt.Errorf("renaming the finished file: %w", err2)
		}
	}
	return nil
}

func (f *fsBackend) List(ctx context.Context) ([]Entry, error) {
	d := f.dir
	if d == "" {
		d = "."
	}
	infos, err := f.api.ReadDir(d)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Entry
	for _, fi := range infos {
		if !fi.Mode().IsRegular() || strings.HasPrefix(fi.Name(), ".") {
			continue
		}
		out = append(out, Entry{Name: fi.Name(), Size: fi.Size(), ModTime: fi.ModTime()})
	}
	return out, ctx.Err()
}

func (f *fsBackend) Open(_ context.Context, name string) (io.ReadCloser, error) {
	p, err := f.join(name)
	if err != nil {
		return nil, err
	}
	return f.api.Open(p)
}

func (f *fsBackend) Remove(_ context.Context, name string) error {
	p, err := f.join(name)
	if err != nil {
		return err
	}
	return f.api.Remove(p)
}

func (f *fsBackend) Close() error { return f.api.Close() }

// ctxReader stops a copy when its context ends.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// osAPI is the local file system under a root directory.
type osAPI struct{}

func (osAPI) MkdirAll(p string, perm os.FileMode) error { return os.MkdirAll(p, perm) }
func (osAPI) Create(p string) (io.WriteCloser, error) {
	return os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //nolint:gosec // a destination chosen by the admin
}
func (osAPI) Open(p string) (io.ReadCloser, error) { return os.Open(p) } //nolint:gosec // a destination chosen by the admin
func (osAPI) Rename(a, b string) error             { return os.Rename(a, b) }
func (osAPI) Remove(p string) error                { return os.Remove(p) }
func (osAPI) ReadDir(p string) ([]fs.FileInfo, error) {
	es, err := os.ReadDir(p)
	if err != nil {
		return nil, err
	}
	out := make([]fs.FileInfo, 0, len(es))
	for _, e := range es {
		if fi, err := e.Info(); err == nil {
			out = append(out, fi)
		}
	}
	return out, nil
}
func (osAPI) Close() error { return nil }

// openFolder is the local or mounted folder destination: a plain directory,
// which is how an NFS export (or any other mount) is used.
func openFolder(c Config) (Backend, error) {
	return &fsBackend{api: osAPI{}, dir: path.Clean(c.Path)}, nil
}
