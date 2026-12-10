//go:build unix && !linux

package worker

import "syscall"

// No parent-death signal outside Linux; the supervisor's group kill on
// cancel and shutdown is the only cleanup there.
func setPdeathsig(*syscall.SysProcAttr) {}

// setIOPriority is a no-op outside Linux.
func setIOPriority(pid, class, level int) error { return nil }

const pinThread = false
