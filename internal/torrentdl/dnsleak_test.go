package torrentdl

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// TestDNSLeakCheckFollowsThePath: the check judges the route the torrent path has now (and says
// path_down, looking at nothing, while the kill switch holds); direct mode is not applicable.
func TestDNSLeakCheckFollowsThePath(t *testing.T) {
	e := newEnv(t)
	path := newFakePath(torrentnet.Route{Mode: torrentnet.Direct})
	d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = time.Hour })
	asked := 0
	d.dnsInputs = torrentnet.DNSInputs{
		Nameservers: []netip.Addr{netip.MustParseAddr("192.0.2.53")},
		Lookup:      func(_, _ netip.Addr) (int, error) { asked++; return 2, nil },
		IfaceName:   func(i int) string { return map[int]string{2: "eth0", 3: "wg0"}[i] },
	}
	ctx := context.Background()

	if r := d.DNSLeakCheck(ctx); r.State != torrentnet.DNSNotApplicable || asked != 0 {
		t.Fatalf("direct: %+v (asked %d)", r, asked)
	}
	path.setRoute(torrentnet.Route{Mode: torrentnet.Interface, Iface: "wg0", IPv4: net.ParseIP("10.2.0.2").To4()})
	if r := d.DNSLeakCheck(ctx); r.State != torrentnet.DNSLeak || r.Interface != "wg0" {
		t.Fatalf("interface, resolver by eth0: %+v", r)
	}
	asked = 0
	path.setDown("the interface wg0 is down")
	if r := d.DNSLeakCheck(ctx); r.State != torrentnet.DNSUnknown || r.Reason != torrentnet.DNSPathDown || asked != 0 {
		t.Fatalf("down: %+v (asked %d)", r, asked)
	}
}
