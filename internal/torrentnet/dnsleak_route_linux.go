//go:build linux

package torrentnet

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"syscall"
)

// SystemRouteLookup asks the kernel (RTM_GETROUTE over a netlink socket, as "ip route get dst from src"
// does) which interface a packet from src to dst would leave by, with every routing rule and table taken
// into account. It sends nothing on the network.
func SystemRouteLookup(src, dst netip.Addr) (int, error) {
	if !dst.IsValid() {
		return 0, ErrNoRoute
	}
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.NETLINK_ROUTE)
	if err != nil {
		return 0, fmt.Errorf("netlink: %w", err)
	}
	defer func() { _ = syscall.Close(fd) }()
	tv := syscall.NsecToTimeval(2e9)
	_ = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)
	if err := syscall.Bind(fd, &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK}); err != nil {
		return 0, fmt.Errorf("netlink: %w", err)
	}
	if _, err := syscall.Write(fd, routeRequest(src, dst)); err != nil {
		return 0, fmt.Errorf("netlink: %w", err)
	}
	buf := make([]byte, 8192)
	n, _, err := syscall.Recvfrom(fd, buf, 0)
	if err != nil {
		return 0, fmt.Errorf("netlink: %w", err)
	}
	return parseRouteReply(buf[:n])
}

func routeRequest(src, dst netip.Addr) []byte {
	le := binary.NativeEndian
	attr := func(typ uint16, a netip.Addr) []byte {
		b := a.AsSlice()
		out := make([]byte, 4, 4+len(b))
		le.PutUint16(out[0:], uint16(4+len(b)))
		le.PutUint16(out[2:], typ)
		return append(out, b...) // 4 and 16 byte addresses are already aligned
	}
	family := byte(syscall.AF_INET)
	if dst.Is6() {
		family = syscall.AF_INET6
	}
	rtm := make([]byte, syscall.SizeofRtMsg)
	rtm[0] = family
	rtm[1] = byte(dst.BitLen())
	body := append(rtm, attr(syscall.RTA_DST, dst)...)
	if src.IsValid() {
		rtm[2] = byte(src.BitLen())
		body = append(body, attr(syscall.RTA_SRC, src)...)
	}
	msg := make([]byte, syscall.NLMSG_HDRLEN, syscall.NLMSG_HDRLEN+len(body))
	le.PutUint32(msg[0:], uint32(syscall.NLMSG_HDRLEN+len(body)))
	le.PutUint16(msg[4:], syscall.RTM_GETROUTE)
	le.PutUint16(msg[6:], syscall.NLM_F_REQUEST)
	le.PutUint32(msg[8:], 1) // sequence
	return append(msg, body...)
}

func parseRouteReply(b []byte) (int, error) {
	msgs, err := syscall.ParseNetlinkMessage(b)
	if err != nil {
		return 0, fmt.Errorf("netlink: %w", err)
	}
	for _, m := range msgs {
		switch m.Header.Type {
		case syscall.NLMSG_ERROR:
			if len(m.Data) < 4 {
				return 0, errors.New("netlink: short error")
			}
			if code := -int32(binary.NativeEndian.Uint32(m.Data)); code != 0 {
				switch syscall.Errno(code) {
				case syscall.ENETUNREACH, syscall.EHOSTUNREACH, syscall.ESRCH:
					return 0, ErrNoRoute
				}
				return 0, fmt.Errorf("netlink: %w", syscall.Errno(code))
			}
		case syscall.RTM_NEWROUTE:
			attrs, err := syscall.ParseNetlinkRouteAttr(&m)
			if err != nil {
				return 0, fmt.Errorf("netlink: %w", err)
			}
			for _, a := range attrs {
				if a.Attr.Type == syscall.RTA_OIF && len(a.Value) >= 4 {
					return int(binary.NativeEndian.Uint32(a.Value)), nil
				}
			}
			return 0, ErrNoRoute
		}
	}
	return 0, ErrNoRoute
}
