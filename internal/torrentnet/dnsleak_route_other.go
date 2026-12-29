//go:build !linux

package torrentnet

import "net/netip"

// SystemRouteLookup cannot answer the routing question on this platform.
func SystemRouteLookup(_, _ netip.Addr) (int, error) { return 0, ErrRouteUnsupported }
