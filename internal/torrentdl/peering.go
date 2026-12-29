package torrentdl

import "github.com/anacrolix/torrent"

// Peering is how the client finds and talks to peers (GONZBD-346).
type Peering struct {
	// MaxPeers is the most peers one torrent connects to; a torrent's own limit overrides it.
	MaxPeers int
	// Encryption is "prefer" (ask for encryption, accept plain peers), "require" (refuse a peer without
	// it) or "disable" (plain only).
	Encryption string
	// DHT and PEX allow the distributed hash table and peer exchange as sources of peers. A private
	// torrent (BEP 27) uses neither, whatever these say.
	DHT, PEX bool
}

// defaultPeering is how the client behaved before these settings existed.
func defaultPeering() Peering {
	return Peering{MaxPeers: torrent.NewDefaultClientConfig().EstablishedConnsPerTorrent, Encryption: "prefer", DHT: true, PEX: true}
}

func (d *Downloader) peering() Peering {
	if d.o.Peering == nil {
		return defaultPeering()
	}
	p := d.o.Peering()
	if p.MaxPeers <= 0 {
		p.MaxPeers = defaultPeering().MaxPeers
	}
	return p
}

// defaultPeers is the client's maximum of peers per torrent, read at every tick so that a change of the
// setting reaches the torrents that run.
func (d *Downloader) defaultPeers() int { return d.peering().MaxPeers }

func (p Peering) obfuscation() torrent.HeaderObfuscationPolicy {
	switch p.Encryption {
	case "require":
		return torrent.HeaderObfuscationPolicy{Preferred: true, RequirePreferred: true}
	case "disable":
		return torrent.HeaderObfuscationPolicy{Preferred: false, RequirePreferred: true}
	}
	return torrent.HeaderObfuscationPolicy{Preferred: true} // prefer: encryption on, plain peers still accepted
}

// RunningPeering returns the settings the running client was made with; false when no client runs. The
// maximum of peers is not part of what needs a restart: it applies to running torrents at once. A caller
// that compares it with the stored settings (RestartRequired) learns that a change waits for the client
// to start next, which is after the last torrent job has left it.
func (d *Downloader) RunningPeering() (Peering, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sess == nil {
		return Peering{}, false
	}
	return d.sess.peering, true
}

// RestartRequired says whether the running client differs from p in what only a new client applies:
// encryption, DHT and PEX.
func (d *Downloader) RestartRequired(p Peering) bool {
	run, ok := d.RunningPeering()
	return ok && (run.Encryption != p.Encryption || run.DHT != p.DHT || run.PEX != p.PEX)
}
