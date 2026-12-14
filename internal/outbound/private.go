package outbound

import "net/netip"

// Private reports whether ip is an address an outbound call made on behalf of
// untrusted code must not reach unless it was declared: loopback, private
// (RFC 1918, ULA), link-local (including the cloud metadata address),
// carrier-grade NAT, unspecified and multicast addresses.
func Private(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if ip.Is4() {
		b := ip.As4()
		// 100.64.0.0/10 shared address space, 0.0.0.0/8 "this network".
		return (b[0] == 100 && b[1]&0xc0 == 64) || b[0] == 0
	}
	return false
}
