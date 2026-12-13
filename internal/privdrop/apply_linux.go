//go:build linux

package privdrop

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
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

// capChown is the bit of CAP_CHOWN in the capability sets.
const capChown = 1 << 0

// CanChown reports whether the process may change the owner of a file to an
// arbitrary user: it runs as root or holds CAP_CHOWN (docker run --cap-add
// CHOWN). The process never keeps root once Apply has run, so in a container
// this is true only with the capability.
func CanChown() bool {
	if os.Geteuid() == 0 {
		return true
	}
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return false
	}
	return effectiveCaps(string(b))&capChown != 0
}

// effectiveCaps reads the CapEff mask out of the text of /proc/<pid>/status.
func effectiveCaps(status string) uint64 {
	for _, line := range strings.Split(status, "\n") {
		if v, ok := strings.CutPrefix(line, "CapEff:"); ok {
			n, err := strconv.ParseUint(strings.TrimSpace(v), 16, 64)
			if err != nil {
				return 0
			}
			return n
		}
	}
	return 0
}
