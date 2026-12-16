//go:build linux

package storage

import (
	"os"

	"golang.org/x/sys/unix"
)

// syncFilesystem makes every dirty page and inode of the file system that
// holds f durable with one syncfs(2).
func syncFilesystem(f *os.File) error {
	return unix.Syncfs(int(f.Fd())) //nolint:gosec // fd of an open file
}
