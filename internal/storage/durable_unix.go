//go:build unix

package storage

import (
	"io/fs"
	"syscall"
)

func stampOf(fi fs.FileInfo) (fileKey, fileStamp, bool) {
	s, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fileKey{}, fileStamp{}, false
	}
	return fileKey{dev: uint64(s.Dev), ino: uint64(s.Ino)}, //nolint:unconvert,gosec // widths differ per platform
		fileStamp{size: fi.Size(), mtime: fi.ModTime().UnixNano(), mode: uint32(s.Mode), uid: s.Uid, gid: s.Gid}, //nolint:unconvert,gosec // widths differ per platform
		true
}
