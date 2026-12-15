//go:build unix

package worker

import (
	"errors"
	"os/exec"
	"syscall"
)

// processCPU is the CPU time of the reaped child as the kernel reports it
// (the child plus the descendants it waited for); zero when unavailable.
func processCPU(cmd *exec.Cmd) CPUTimes {
	if cmd.ProcessState == nil {
		return CPUTimes{}
	}
	ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok || ru == nil {
		return CPUTimes{}
	}
	tv := func(t syscall.Timeval) float64 { return float64(t.Sec) + float64(t.Usec)/1e6 }
	return CPUTimes{User: tv(ru.Utime), System: tv(ru.Stime)}
}

// prepare puts the child in its own process group so the supervisor can signal
// the whole tree (the child and everything it spawns) with kill(-pgid).
func prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	setPdeathsig(cmd.SysProcAttr)
}

// signalGroup sends sig to every process of the group led by pgid. ESRCH (the
// group is already gone) is not an error.
func signalGroup(pgid int, sig syscall.Signal) error {
	if pgid <= 1 {
		return errors.New("worker: refusing to signal an invalid process group")
	}
	if err := syscall.Kill(-pgid, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

// GroupAlive reports whether any process of the group led by pgid still
// exists (zombies included).
func GroupAlive(pgid int) bool {
	if pgid <= 1 {
		return false
	}
	return !errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH)
}

// setNice applies the nice value to pid right after start. The child runs at
// the inherited priority for the instant between fork and this call; its
// children inherit the new value.
func setNice(pid, nice int) error {
	return syscall.Setpriority(syscall.PRIO_PROCESS, pid, nice)
}

// Priority returns the nice value of pid (the calling process for 0).
func Priority(pid int) (int, error) {
	raw, err := syscall.Getpriority(syscall.PRIO_PROCESS, pid)
	if err != nil {
		return 0, err
	}
	return niceFromRaw(raw), nil
}
