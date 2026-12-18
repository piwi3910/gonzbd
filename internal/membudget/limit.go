package membudget

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultCgroupRoot is where a container sees its own cgroup.
const DefaultCgroupRoot = "/sys/fs/cgroup"

// Memory limit sources.
const (
	SourceCgroupV2 = "cgroup v2"
	SourceCgroupV1 = "cgroup v1"
	SourcePhysical = "physical"
)

// Limit returns the memory gonzbd may use and where that figure came from: the
// container's cgroup limit (v2 memory.max, else v1 memory.limit_in_bytes),
// unless the physical memory is smaller, else the physical memory. It returns
// 0 and "" when neither is known. root is the cgroup mount ("/sys/fs/cgroup"
// in a container); physical is the machine's memory, 0 when unknown.
func Limit(root string, physical int64) (int64, string) {
	lim, src := cgroupLimit(root)
	if lim > 0 && (physical <= 0 || lim <= physical) {
		return lim, src
	}
	if physical > 0 {
		return physical, SourcePhysical
	}
	return 0, ""
}

func cgroupLimit(root string) (int64, string) {
	if n := readLimit(filepath.Join(root, "memory.max")); n > 0 {
		return n, SourceCgroupV2
	}
	// cgroup v1 mounts the memory controller in its own directory.
	for _, p := range []string{
		filepath.Join(root, "memory", "memory.limit_in_bytes"),
		filepath.Join(root, "memory.limit_in_bytes"),
	} {
		if n := readLimit(p); n > 0 {
			return n, SourceCgroupV1
		}
	}
	return 0, ""
}

// readLimit reads a cgroup limit file: 0 when it is missing, "max", or so
// large that it means unlimited (cgroup v1 reports a page-rounded 2^63).
func readLimit(path string) int64 {
	b, err := os.ReadFile(path) //nolint:gosec // fixed cgroup path
	if err != nil {
		return 0
	}
	v := strings.TrimSpace(string(b))
	if v == "" || v == "max" {
		return 0
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 || n >= 1<<60 {
		return 0
	}
	return n
}
