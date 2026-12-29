//go:build linux

package torrentnet

import (
	"net"
	"net/netip"
	"testing"
)

// The kernel answers the routing question for the loopback address with the loopback interface, without
// sending anything.
func TestSystemRouteLookupLoopback(t *testing.T) {
	idx, err := SystemRouteLookup(netip.Addr{}, netip.MustParseAddr("127.0.0.1"))
	if err != nil {
		t.Skipf("netlink is not usable here: %v", err)
	}
	ifc, err := net.InterfaceByIndex(idx)
	if err != nil || ifc.Flags&net.FlagLoopback == 0 {
		t.Errorf("index %d: %v %v", idx, ifc, err)
	}
	idx, err = SystemRouteLookup(netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("127.0.0.1"))
	if err != nil || idx != ifc.Index {
		t.Errorf("with source: %d %v", idx, err)
	}
}
