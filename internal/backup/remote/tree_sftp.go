package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// sftpTree reads one SFTP server. An SFTP session serves several reads at once, so a download may share
// one tree between its transfers.
type sftpTree struct {
	c   *sftp.Client
	ssh *ssh.Client
	dir string // "." is the login directory
}

func openSFTPTree(ctx context.Context, c Config, s Secrets, env Env) (Tree, error) {
	sf, cl, err := dialSFTP(ctx, c, s, env)
	if err != nil {
		return nil, err
	}
	dir := cleanDir(c.Path)
	if dir == "" {
		dir = "."
	}
	return &sftpTree{c: sf, ssh: cl, dir: dir}, nil
}

func (s *sftpTree) full(p string) (string, error) {
	rel, err := CleanRel(p)
	if err != nil {
		return "", err
	}
	if rel == "" {
		return s.dir, nil
	}
	return path.Join(s.dir, rel), nil
}

func (s *sftpTree) List(ctx context.Context, dir string) ([]TreeEntry, error) {
	full, err := s.full(dir)
	if err != nil {
		return nil, err
	}
	infos, err := s.c.ReadDir(full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, notFound(dir)
		}
		return nil, err
	}
	var out []TreeEntry
	for _, fi := range infos {
		switch {
		case fi.Mode()&fs.ModeSymlink != 0:
			continue // never followed: it may lead out of the folder
		case fi.IsDir():
			out = append(out, TreeEntry{Name: fi.Name(), Dir: true, ModTime: fi.ModTime()})
		case fi.Mode().IsRegular():
			out = append(out, TreeEntry{Name: fi.Name(), Size: fi.Size(), ModTime: fi.ModTime()})
		}
	}
	return out, ctx.Err()
}

func (s *sftpTree) Stat(_ context.Context, p string) (TreeEntry, error) {
	rel, err := CleanRel(p)
	if err != nil {
		return TreeEntry{}, err
	}
	full, _ := s.full(p)
	var fi fs.FileInfo
	if rel == "" {
		fi, err = s.c.Stat(full) // the root may itself be a link the administrator set up
	} else {
		fi, err = s.c.Lstat(full)
	}
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return TreeEntry{}, notFound(p)
		}
		return TreeEntry{}, err
	}
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return TreeEntry{}, fmt.Errorf("%s is a symbolic link, which is not followed", p)
	case fi.IsDir():
		return TreeEntry{Name: fi.Name(), Dir: true, ModTime: fi.ModTime()}, nil
	case fi.Mode().IsRegular():
		return TreeEntry{Name: fi.Name(), Size: fi.Size(), ModTime: fi.ModTime()}, nil
	}
	return TreeEntry{}, fmt.Errorf("%s is not a regular file", p)
}

func (s *sftpTree) OpenAt(_ context.Context, p string, off int64) (io.ReadCloser, error) {
	full, err := s.full(p)
	if err != nil {
		return nil, err
	}
	f, err := s.c.Open(full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, notFound(p)
		}
		return nil, err
	}
	if off > 0 {
		if _, err := f.Seek(off, io.SeekStart); err != nil {
			_ = f.Close()
			return nil, err
		}
	}
	return f, nil
}

func (s *sftpTree) Remove(_ context.Context, p string) error {
	rel, err := CleanRel(p)
	if err != nil {
		return err
	}
	if rel == "" {
		return bad("path", "the root of a source is not a file")
	}
	full, _ := s.full(p)
	fi, err := s.c.Lstat(full)
	if err != nil {
		return err
	}
	if fi.IsDir() {
		return fmt.Errorf("%s is a folder: folders are never removed", p)
	}
	return s.c.Remove(full)
}

func (s *sftpTree) Close() error {
	err := s.c.Close()
	_ = s.ssh.Close()
	return err
}
