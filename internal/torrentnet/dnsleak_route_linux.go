//go:build linux

package torrentnet

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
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
	req, err := routeRequest(src, dst)
	if err != nil {
		return 0, err
	}
	if _, err := syscall.Write(fd, req); err != nil {
		return 0, fmt.Errorf("netlink: %w", err)
	}
	buf := make([]byte, 8192)
	n, _, err := syscall.Recvfrom(fd, buf, 0)
	if err != nil {
		return 0, fmt.Errorf("netlink: %w", err)
	}
	return parseRouteReply(buf[:n])
}

// addrBits is the prefix length of a whole address: 32 for IPv4, 128 for IPv6. A switch rather than a
// conversion of BitLen, so no int is narrowed to a byte.
func addrBits(a netip.Addr) byte {
	if a.Is4() {
		return 32
	}
	return 128
}

// routeRequest builds the RTM_GETROUTE message. Every length is checked against the field it is written
// into, so an out of range value is an error rather than a wrapped number.
func routeRequest(src, dst netip.Addr) ([]byte, error) {
	le := binary.NativeEndian
	attr := func(typ uint16, a netip.Addr) ([]byte, error) {
		b := a.AsSlice()
		n := 4 + len(b)
		if n > math.MaxUint16 {
			return nil, fmt.Errorf("netlink: attribute of %d bytes is too long", n)
		}
		out := make([]byte, 4, n)
		le.PutUint16(out[0:], uint16(n))
		le.PutUint16(out[2:], typ)
		return append(out, b...), nil // 4 and 16 byte addresses are already aligned
	}
	family := byte(syscall.AF_INET) // constant: AF_INET is 2
	if dst.Is6() {
		family = syscall.AF_INET6
	}
	rtm := make([]byte, syscall.SizeofRtMsg)
	rtm[0] = family
	rtm[1] = addrBits(dst)
	dstAttr, err := attr(syscall.RTA_DST, dst)
	if err != nil {
		return nil, err
	}
	body := append(rtm, dstAttr...)
	if src.IsValid() {
		rtm[2] = addrBits(src)
		srcAttr, err := attr(syscall.RTA_SRC, src)
		if err != nil {
			return nil, err
		}
		body = append(body, srcAttr...)
	}
	total := syscall.NLMSG_HDRLEN + len(body)
	if uint64(total) > math.MaxUint32 {
		return nil, fmt.Errorf("netlink: message of %d bytes is too long", total)
	}
	msg := make([]byte, syscall.NLMSG_HDRLEN, total)
	le.PutUint32(msg[0:], uint32(total))
	le.PutUint16(msg[4:], syscall.RTM_GETROUTE)
	le.PutUint16(msg[6:], syscall.NLM_F_REQUEST)
	le.PutUint32(msg[8:], 1) // sequence
	return append(msg, body...), nil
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
			// The error field is a negative errno (two's complement); 0 is an acknowledgement. Negating in
			// uint32 gives the errno without a signed conversion, and a value with the sign bit clear is
			// not a valid error.
			raw := binary.NativeEndian.Uint32(m.Data)
			if raw == 0 {
				continue
			}
			if raw&(1<<31) == 0 {
				return 0, fmt.Errorf("netlink: unexpected error code %d", raw)
			}
			errno := syscall.Errno(-raw)
			switch errno {
			case syscall.ENETUNREACH, syscall.EHOSTUNREACH, syscall.ESRCH:
				return 0, ErrNoRoute
			}
			return 0, fmt.Errorf("netlink: %w", errno)
		case syscall.RTM_NEWROUTE:
			attrs, err := syscall.ParseNetlinkRouteAttr(&m)
			if err != nil {
				return 0, fmt.Errorf("netlink: %w", err)
			}
			for _, a := range attrs {
				if a.Attr.Type == syscall.RTA_OIF && len(a.Value) >= 4 {
					idx := binary.NativeEndian.Uint32(a.Value)
					if idx > math.MaxInt32 {
						return 0, fmt.Errorf("netlink: interface index %d out of range", idx)
					}
					return int(idx), nil
				}
			}
			return 0, ErrNoRoute
		}
	}
	return 0, ErrNoRoute
}
