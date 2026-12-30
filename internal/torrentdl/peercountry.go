package torrentdl

import (
	"net/netip"
	"sort"
	"strings"

	"github.com/piwi3910/gonzo/internal/geo"
)

// PeerCountry is the live peers of the client in one country (GONZBD-333): how many, and how fast the
// torrents move data with them right now. It is an aggregate only. The address of a peer is looked up
// and dropped in the same step; no record per peer, and no address, is kept, returned or logged.
type PeerCountry struct {
	// Country is the upper-case ISO 3166-1 alpha-2 code, or geo.Unknown ("") for a peer that cannot be placed.
	Country string
	// Peers are the connections with a peer in the country.
	Peers int
	// UpBps and DownBps are bytes per second sent to and received from them.
	UpBps, DownBps int64
}

// peerSample is what one connection contributes before it is folded into its country. It lives on the
// stack of one pass and is never stored.
type peerSample struct {
	addr     string // "ip:port" as the connection reports it
	up, down float64
}

// tallyPeers folds samples into per-country counts, most peers first (ties by code, so the order is
// stable). Memory is bounded by the number of country codes: a lookup answer that is not a two-letter
// code counts as unknown, so a lookup cannot grow the result with anything else.
func tallyPeers(samples []peerSample, lookup func(netip.Addr) string) []PeerCountry {
	by := map[string]*PeerCountry{}
	for _, s := range samples {
		code := geo.Unknown
		if ap, err := netip.ParseAddrPort(s.addr); err == nil && lookup != nil {
			code = validCode(lookup(ap.Addr()))
		}
		pc := by[code]
		if pc == nil {
			pc = &PeerCountry{Country: code}
			by[code] = pc
		}
		pc.Peers++
		pc.UpBps += int64(s.up)
		pc.DownBps += int64(s.down)
	}
	out := make([]PeerCountry, 0, len(by))
	for _, pc := range by {
		out = append(out, *pc)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Peers != out[j].Peers {
			return out[i].Peers > out[j].Peers
		}
		return out[i].Country < out[j].Country
	})
	return out
}

// validCode is c when it is two upper-case ASCII letters, else unknown.
func validCode(c string) string {
	if len(c) != 2 {
		return geo.Unknown
	}
	c = strings.ToUpper(c)
	for i := 0; i < 2; i++ {
		if c[i] < 'A' || c[i] > 'Z' {
			return geo.Unknown
		}
	}
	return c
}

// PeerCountries counts the live peers of every torrent in the client by country, with the rates of the
// connections (the library's own rate per connection: nothing is kept between calls). lookup places an
// address; nil places none. It is empty when no torrent runs, and while the configured network path is
// down (the client does not run then, and a leftover connection must not be reported as live).
func (d *Downloader) PeerCountries(lookup func(netip.Addr) string) []PeerCountry {
	if _, down := d.PathDown(); down {
		return []PeerCountry{}
	}
	d.mu.Lock()
	tors := make([]*liveTorrent, 0, len(d.tors))
	for _, lt := range d.tors {
		tors = append(tors, lt)
	}
	d.mu.Unlock()
	var samples []peerSample
	for _, lt := range tors {
		for _, c := range lt.t.PeerConns() {
			if c.RemoteAddr == nil {
				continue
			}
			st := c.Stats()
			samples = append(samples, peerSample{addr: c.RemoteAddr.String(), up: st.LastWriteUploadRate, down: st.DownloadRate})
		}
	}
	return tallyPeers(samples, lookup)
}
