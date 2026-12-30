package torrentdl

import (
	"context"
	"errors"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// DNSLeakCheck looks at the name lookups of the torrent client for a leak (GONZBD-348): which resolvers
// they ask and whether the packets to each leave by the torrent path. It is local only: it reads the
// resolver list of the machine and asks the kernel for a route, and opens no connection, so no outside
// service is contacted. While the path is down it says so and looks at nothing.
func (d *Downloader) DNSLeakCheck(ctx context.Context) torrentnet.DNSLeakResult {
	rt, err := d.resolve(ctx)
	if err != nil {
		var de *torrentnet.DownError
		mode := torrentnet.Mode("")
		if errors.As(err, &de) {
			mode = de.Mode
		}
		return torrentnet.PathDownDNS(mode)
	}
	return torrentnet.CheckDNS(rt, d.dnsInputs)
}
