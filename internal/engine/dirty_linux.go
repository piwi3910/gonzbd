//go:build linux

package engine

import (
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// zfsSuperMagic is the statfs type of ZFS.
const zfsSuperMagic = 0x2fc12fc1

// probeDirty reads what the dirty bound depends on for the file system of dir.
func probeDirty(dir string) dirtyInputs {
	var in dirtyInputs
	in.dirtyRatio = readInt("/proc/sys/vm/dirty_ratio")
	var st unix.Statfs_t
	if unix.Statfs(dir, &st) == nil && int64(st.Type) == zfsSuperMagic { //nolint:unconvert // Type is int32 or int64 by architecture
		in.zfsDirtyMax = readInt("/sys/module/zfs/parameters/zfs_dirty_data_max")
	}
	return in
}

func readInt(path string) int64 {
	b, err := os.ReadFile(path) //nolint:gosec // fixed kernel path
	if err != nil {
		return 0
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}
