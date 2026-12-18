//go:build !(linux || darwin || freebsd)

package dscp

import (
	"errors"
	"syscall"
)

// markRaw reports that this platform has no DSCP marking.
func markRaw(syscall.RawConn, int, bool) error {
	return errors.New("DSCP marking is not supported on this platform")
}
