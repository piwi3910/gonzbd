//go:build linux

package worker

import (
	"syscall"
)

// setPdeathsig makes the kernel SIGKILL the worker if the supervisor process
// dies without cleaning up. Supervisor.Run pins its goroutine to one OS thread
// while the child runs because the signal is tied to the creating thread.
func setPdeathsig(a *syscall.SysProcAttr) { a.Pdeathsig = syscall.SIGKILL }

const (
	ioprioWhoProcess = 1
	ioprioClassShift = 13
)

// setIOPriority applies an I/O scheduling class (1 realtime, 2 best-effort,
// 3 idle) and level (0-7) to pid with ioprio_set(2). Class 0 does nothing.
func setIOPriority(pid, class, level int) error {
	if class == 0 {
		return nil
	}
	_, _, e := syscall.Syscall(sysIoprioSet, ioprioWhoProcess, uintptr(pid), uintptr(class<<ioprioClassShift|level))
	if e != 0 {
		return e
	}
	return nil
}

// pinThread reports whether Run must lock its OS thread (Pdeathsig).
const pinThread = true
