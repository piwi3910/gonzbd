package storage

import (
	"fmt"
	"os"
	"syscall"
)

// devID returns the device id of the filesystem holding path.
func devID(path string) (uint64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("storage: no device id for %s on this platform", path)
	}
	return uint64(st.Dev), nil //nolint:gosec,unconvert // device ids are opaque; the conversion only normalizes the width
}

// SameFilesystem reports whether a and b are on one filesystem, i.e. whether
// os.Rename between them is atomic and copies nothing.
func SameFilesystem(a, b string) (bool, error) {
	return sameFS(devID, a, b)
}

func sameFS(dev func(string) (uint64, error), a, b string) (bool, error) {
	da, err := dev(a)
	if err != nil {
		return false, err
	}
	db, err := dev(b)
	if err != nil {
		return false, err
	}
	return da == db, nil
}

// FreeSpace returns the bytes an unprivileged process can still write on the
// filesystem holding path.
func FreeSpace(path string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, fmt.Errorf("storage: statfs %s: %w", path, err)
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil //nolint:gosec,unconvert // both are non-negative
}

// TotalSpace returns the size in bytes of the filesystem holding path, as an
// unprivileged process sees it (free space plus what is in use).
func TotalSpace(path string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, fmt.Errorf("storage: statfs %s: %w", path, err)
	}
	return uint64(st.Blocks) * uint64(st.Bsize), nil //nolint:gosec,unconvert // both are non-negative
}

// FormatBytes renders n with a binary unit, for explanations shown to users.
func FormatBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
