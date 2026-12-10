//go:build unix

package worker

import "syscall"

// freeSpace is the default Options.FreeSpace: bytes available to an
// unprivileged user on the volume holding path.
func freeSpace(path string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil //nolint:gosec,unconvert // field types differ per OS
}
