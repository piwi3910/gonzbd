//go:build linux

package bench

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// syncDir syncs the file system that holds dir (syncfs) and returns how long it took.
func syncDir(dir string) time.Duration {
	f, err := os.Open(dir) //nolint:gosec // the run's own directory
	if err != nil {
		return 0
	}
	defer func() { _ = f.Close() }()
	t := time.Now()
	if unix.Syncfs(int(f.Fd())) != nil { //nolint:gosec // fd of an open file
		return 0
	}
	return time.Since(t)
}
