//go:build !unix

package storage

import "io/fs"

// Without a file identity nothing is provably the same file: every file is
// fsynced at publish.
func stampOf(fs.FileInfo) (fileKey, fileStamp, bool) { return fileKey{}, fileStamp{}, false }
