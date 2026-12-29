package api

import (
	"context"
	"net/http"
	"net/netip"
	"reflect"
	"time"
)

// peerCountriesTopic is the event topic of the peers by country (GONZBD-334): one item, key "global",
// holding the same body as GET /api/v1/torrents/peers/countries.
const peerCountriesTopic = "torrents.peer_countries"

// peerCountriesEvery is how often the peers are counted for the stream, and only while a client listens.
const peerCountriesEvery = 2 * time.Second

// maxPeerCountries bounds the answer: the codes of ISO 3166-1 are 249, so this holds every country and
// the unknown entry with room to spare, and no input can make the answer longer.
const maxPeerCountries = 300

func (a *API) peerCountryRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/torrents/peers/countries", a.getPeerCountries)
}

// peerCountryDTO is the live peers in one country. There is no address in it: only counts.
type peerCountryDTO struct {
	// Country is the ISO 3166-1 alpha-2 code, upper case; empty for peers that could not be placed (a
	// private address, or an address the data does not know). The web app names it in the user's language.
	Country string `json:"country"`
	Peers   int    `json:"peers"`
	// UpBps and DownBps are bytes per second sent to and received from the peers there.
	UpBps   int64 `json:"up_bps"`
	DownBps int64 `json:"down_bps"`
}

// peerCountriesDTO is the body of the endpoint and the data of the event.
type peerCountriesDTO struct {
	// Countries are sorted by peers, the most first, and empty while no torrent runs.
	Countries []peerCountryDTO `json:"countries"`
	// Attribution names the data the countries come from, as its licence (CC BY 4.0) asks.
	Attribution geoDTO `json:"attribution"`
}

// peerCountries counts the live peers by country. It never fails: without torrents, without the data or
// with the network path down the list is empty or all unknown.
func (a *API) peerCountries() peerCountriesDTO {
	out := peerCountriesDTO{Countries: []peerCountryDTO{}, Attribution: geoCredit(a.geo)}
	if a.torrent == nil {
		return out
	}
	lookup := func(ip netip.Addr) string { return a.geo.Lookup(ip) }
	for _, c := range a.torrent.PeerCountries(lookup) {
		if len(out.Countries) == maxPeerCountries {
			break
		}
		out.Countries = append(out.Countries, peerCountryDTO{Country: c.Country, Peers: c.Peers, UpBps: c.UpBps, DownBps: c.DownBps})
	}
	return out
}

// getPeerCountries serves GET /api/v1/torrents/peers/countries.
func (a *API) getPeerCountries(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.peerCountries())
}

// publishPeerCountries counts the peers and publishes them when they changed since the last publication.
// It does nothing while no client listens on the stream, and forgets what it sent then, so the first
// count after a client arrives is sent. It reports whether it published.
func (a *API) publishPeerCountries(last *peerCountriesDTO) bool {
	if a.bus == nil || a.torrent == nil {
		return false
	}
	if a.bus.Stats().Clients == 0 {
		*last = peerCountriesDTO{}
		return false
	}
	cur := a.peerCountries()
	if last.Countries != nil && reflect.DeepEqual(*last, cur) {
		return false
	}
	a.bus.Publish(peerCountriesTopic, "global", cur)
	*last = cur
	return true
}

// RunPeerCountries publishes the peers by country on the event stream every few seconds, one batched
// item for all of them (never one per peer), until ctx is done. It counts nothing while nobody listens.
func (a *API) RunPeerCountries(ctx context.Context) error {
	t := time.NewTicker(peerCountriesEvery)
	defer t.Stop()
	var last peerCountriesDTO
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			a.publishPeerCountries(&last)
		}
	}
}
