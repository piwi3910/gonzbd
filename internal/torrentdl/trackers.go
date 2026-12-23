package torrentdl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

// The trackers of a torrent (GONZBD-249).
//
// The list is kept with the job, tier by tier (job.TorrentSource.Trackers), and it is what the next run
// starts with; until the user changes it the job follows the trackers the torrent file or the magnet link
// names. A change is applied to the torrent that is in the client with the library's ModifyTrackers: the
// trackers that stay carry on, the removed ones are sent a stopped event and forgotten, new ones are
// started. A torrent that does not run only has its list recorded.
//
// The tracker requests go where every other request of the client goes: the address policy, the HTTP
// proxy, the interface binding or the SOCKS5 proxy of the network path (netroute.go). A tracker URL is a
// secret (a private tracker puts the account's passkey in it): the listing carries the redacted address
// and the id of the tracker, and an error message has every address in it redacted.
//
// What became of the announces to a tracker is read from what the library says about each one
// (announcelog.go): its state, the peers, seeders and leechers the tracker answered, or the error. A
// tracker that does not give the seeders and leechers in its answer shows 0 for both. The reading is tied
// to the pinned version of the library: TestTorrentTrackerEdit fails when an upgrade changes what it
// logs.

// TrackerStatus is what became of the last announce to a tracker.
type TrackerStatus string

// The states of a tracker.
const (
	TrackerWorking      TrackerStatus = "working"       // the last announce worked
	TrackerUpdating     TrackerStatus = "updating"      // an announce is under way or was asked for
	TrackerNotContacted TrackerStatus = "not_contacted" // no announce was made yet
	TrackerError        TrackerStatus = "error"         // the last announce failed
)

// Tracker is one entry of the listing.
type Tracker struct {
	// ID names the tracker for an edit: a short hash of its address, which is not shown.
	ID string
	// URL is the address with the passkey and the login replaced.
	URL    string
	Tier   int
	Status TrackerStatus
	// Message is the error of the last announce, redacted; empty otherwise.
	Message string
	// Peers is the number of peers the last announce returned, -1 when no announce worked yet.
	Peers int
	// Seeds and Leeches are what the tracker said it knows in its last answer that worked, -1 before one did.
	Seeds, Leeches int
}

// TrackerID is the id of a tracker address.
func TrackerID(url string) string {
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:6])
}

// trackerLine is what is known about a tracker from its announces.
type trackerLine struct {
	status  TrackerStatus
	message string
	// peers, seeds and leeches are what the last announce that worked returned; -1 when none did.
	peers, seeds, leeches int
}

// normaliseTracker puts the library's udp4 and udp6 announcers back under the address the user knows.
func normaliseTracker(u string) string {
	if p, err := url.Parse(u); err == nil && p.Host != "" {
		if p.Scheme == "udp4" || p.Scheme == "udp6" {
			p.Scheme = "udp"
		}
		return p.String()
	}
	return u
}

// currentTiers is the tracker list of a job: what the user made of it, or what the torrent names.
func (d *Downloader) currentTiers(src job.TorrentSource) (torrentmeta.Tiers, error) {
	if src.Trackers != nil {
		return torrentmeta.Tiers(src.Trackers), nil
	}
	spec, _, _, err := d.spec(src)
	if err != nil {
		return nil, err
	}
	return torrentmeta.Tiers(spec.Trackers).Clone(), nil
}

// Trackers lists the trackers of the torrent job id, tier by tier, with the state of each. A job that does
// not run has the list it keeps and no state.
func (d *Downloader) Trackers(ctx context.Context, id string) ([]Tracker, error) {
	src, err := d.o.Jobs.TorrentSource(ctx, id)
	if err != nil {
		return nil, err
	}
	tiers, err := d.currentTiers(src)
	if err != nil {
		return nil, err
	}
	hash := ""
	if lt := d.liveOf(id); lt != nil {
		hash = lt.t.InfoHash().HexString()
	}
	known := make([]string, 0, tiers.Count())
	for _, tier := range tiers {
		known = append(known, tier...)
	}
	var out []Tracker
	for i, tier := range tiers {
		for _, u := range tier {
			tk := Tracker{ID: TrackerID(u), URL: torrentmeta.Redact(u), Tier: i, Status: TrackerNotContacted, Peers: -1, Seeds: -1, Leeches: -1}
			if hash != "" {
				if ln, ok := d.ann.line(hash, u); ok {
					tk.Status, tk.Peers, tk.Seeds, tk.Leeches = ln.status, ln.peers, ln.seeds, ln.leeches
					tk.Message = torrentmeta.RedactText(ln.message, known...)
				}
			}
			out = append(out, tk)
		}
	}
	return out, nil
}

// EditTrackers changes the tracker list of the torrent job id: edit gets the current list and returns the
// new one (torrentmeta.Tiers has Add, Edit and Remove). The result is checked, recorded with the job and
// applied to the torrent when it is in the client. Edits are applied one at a time.
func (d *Downloader) EditTrackers(ctx context.Context, id string, edit func(torrentmeta.Tiers) (torrentmeta.Tiers, error)) error {
	d.trackMu.Lock()
	defer d.trackMu.Unlock()
	src, err := d.o.Jobs.TorrentSource(ctx, id)
	if err != nil {
		return err
	}
	cur, err := d.currentTiers(src)
	if err != nil {
		return err
	}
	next, err := edit(cur.Clone())
	if err != nil {
		return err
	}
	next, err = torrentmeta.Clean(next)
	if err != nil {
		return err
	}
	if err := d.o.Jobs.SetTorrentTrackers(ctx, id, next); err != nil {
		return err
	}
	if lt := d.liveOf(id); lt != nil {
		lt.t.ModifyTrackers(next)
	}
	return nil
}

// Live reports whether the torrent of job id is in the client, downloading or seeding: its trackers
// have a state then, and a re-announce is possible.
func (d *Downloader) Live(id string) bool { return d.liveOf(id) != nil }

// Reannounce asks every tracker of the running torrent job id for peers now. It reports false when the
// torrent is not in the client (the job does not run, or only waits).
func (d *Downloader) Reannounce(id string) bool {
	lt := d.liveOf(id)
	if lt == nil {
		return false
	}
	lt.t.Reannounce()
	return true
}
