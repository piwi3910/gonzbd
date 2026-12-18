//go:build linux || darwin || freebsd

package dscp

import (
	"errors"
	"fmt"
	"syscall"

	"golang.org/x/sys/unix"
)

// markRaw sets the DSCP value in the upper six bits of IP_TOS (IPv4) or
// IPV6_TCLASS (IPv6) and leaves the two ECN bits as they are, then reads the
// option back to see that it took effect.
func markRaw(rc syscall.RawConn, v int, v6 bool) error {
	var serr error
	if err := rc.Control(func(fd uintptr) {
		serr = setTOS(int(fd), v, v6)
	}); err != nil {
		return err
	}
	return serr
}

func setTOS(fd, v int, v6 bool) error {
	level, opt := unix.IPPROTO_IP, unix.IP_TOS
	if v6 {
		level, opt = unix.IPPROTO_IPV6, unix.IPV6_TCLASS
	}
	cur, err := unix.GetsockoptInt(fd, level, opt)
	if err != nil {
		cur = 0 // not readable: nothing to keep
	}
	want := v<<2 | cur&0x3
	if err := unix.SetsockoptInt(fd, level, opt, want); err != nil {
		return err
	}
	got, err := unix.GetsockoptInt(fd, level, opt)
	if err != nil {
		return fmt.Errorf("the value could not be read back: %w", err)
	}
	if got>>2 != v {
		return errors.New("the system accepted the option but did not keep the value")
	}
	return nil
}
