package membudget

import "golang.org/x/sys/unix"

// Physical returns the machine's memory in bytes, 0 when unknown.
func Physical() int64 {
	n, err := unix.SysctlUint64("hw.memsize")
	if err != nil || n > 1<<62 {
		return 0
	}
	return int64(n) //nolint:gosec // bounded above
}
