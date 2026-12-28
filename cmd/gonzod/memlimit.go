package main

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
)

// cgroupMemoryMax returns the cgroup v2 memory limit in bytes, or 0 when
// there is none ("max", no cgroup v2, unreadable).
func cgroupMemoryMax(root string) int64 {
	b, err := os.ReadFile(filepath.Join(root, "memory.max")) //nolint:gosec // fixed cgroup path
	if err != nil {
		return 0
	}
	v := strings.TrimSpace(string(b))
	if v == "" || v == "max" {
		return 0
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// applyMemoryLimit sets the Go runtime's soft memory limit to 90% of the
// container's memory limit, so the garbage collector works harder before the
// kernel's OOM killer is reached. An explicit GOMEMLIMIT always wins, and
// without a container limit nothing changes. It returns the limit it set (0
// when none).
func applyMemoryLimit(environ []string, cgroupRoot string) int64 {
	for _, kv := range environ {
		if strings.HasPrefix(kv, "GOMEMLIMIT=") {
			return 0
		}
	}
	max := cgroupMemoryMax(cgroupRoot)
	if max == 0 {
		return 0
	}
	limit := max / 10 * 9
	debug.SetMemoryLimit(limit)
	return limit
}
