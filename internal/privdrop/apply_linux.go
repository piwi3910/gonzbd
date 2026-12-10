//go:build linux

package privdrop

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Apply enforces the PUID/PGID policy for the current process. It returns a
// warning for the operator, if any. Call it before opening any file or socket.
func Apply(environ []string) (string, error) {
	plan, err := Decide(os.Getuid(), os.Getgid(), environ)
	if err != nil {
		return "", err
	}
	if plan.Action == Drop {
		if err := drop(plan.UID, plan.GID); err != nil {
			return "", err
		}
	}
	return plan.Warning, nil
}

// drop clears the supplementary groups, then sets gid and uid (in that
// order, as the gid cannot be changed after giving up root). Go applies each
// call to every thread.
func drop(uid, gid int) error {
	if err := syscall.Setgroups([]int{}); err != nil {
		return fmt.Errorf("drop privileges: setgroups: %w", err)
	}
	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("drop privileges: setgid %d: %w", gid, err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("drop privileges: setuid %d: %w", uid, err)
	}
	if os.Getuid() != uid || os.Geteuid() != uid || os.Getgid() != gid || os.Getegid() != gid {
		return fmt.Errorf("drop privileges: now %d:%d, want %d:%d", os.Getuid(), os.Getgid(), uid, gid)
	}
	if syscall.Setuid(0) == nil {
		return errors.New("drop privileges: root can be regained")
	}
	return nil
}
