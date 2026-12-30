package torrentdl

import (
	"time"
)

// MapCells is how many cells the piece map of a running torrent has at most.
const MapCells = 480

// LiveStats is what a torrent in the client shows at this moment: who it is connected to, how fast it moves
// and which pieces are verified. It is read by the API for the job detail and never stored.
type LiveStats struct {
	// Peers are the connections, Seeds the ones of them that have every piece.
	Peers, Seeds int
	// DownRate and UpRate are bytes per second over the last sampling window.
	DownRate, UpRate int64
	// Downloaded and Uploaded are the payload bytes moved since the torrent entered the client.
	Downloaded, Uploaded int64
	// Availability is the number of full copies the peers hold together (own pieces not counted); 0 without peers.
	Availability float64
	// Pieces and PiecesDone count the pieces the job wants and the ones of them that are verified.
	Pieces, PiecesDone int
	// Map has one cell per bucket of the wanted pieces: the percentage of them that is verified, -1 for a
	// bucket without wanted pieces. It is empty for a torrent that is not downloading.
	Map []int
}

// rateWindow is the shortest span a rate is measured over; a call sooner than that returns the last rate.
const rateWindow = time.Second

// sampler turns two counter readings into a rate.
type sampler struct {
	at       time.Time
	read, wr int64
	down, up int64
}

func (s *sampler) sample(now time.Time, read, wr int64) (down, up int64) {
	if s.at.IsZero() {
		s.at, s.read, s.wr = now, read, wr
		return 0, 0
	}
	if dt := now.Sub(s.at); dt >= rateWindow {
		sec := dt.Seconds()
		s.down = int64(float64(read-s.read) / sec)
		s.up = int64(float64(wr-s.wr) / sec)
		s.at, s.read, s.wr = now, read, wr
	}
	return s.down, s.up
}

// LiveStats reports the live numbers of the torrent of job id; false when it is not in the client.
func (d *Downloader) LiveStats(id string) (LiveStats, bool) {
	d.mu.Lock()
	lt, r := d.tors[id], d.live[id]
	d.mu.Unlock()
	if lt == nil {
		return LiveStats{}, false
	}
	st := lt.t.Stats()
	out := LiveStats{Peers: st.ActivePeers, Seeds: st.ConnectedSeeders,
		Downloaded: st.BytesReadUsefulData.Int64(), Uploaded: st.BytesWrittenData.Int64()}
	lt.mu.Lock()
	out.DownRate, out.UpRate = lt.rates.sample(time.Now(), out.Downloaded, out.Uploaded)
	lt.mu.Unlock()
	out.Availability = lt.availability()
	if r != nil {
		out.Pieces, out.PiecesDone, out.Map = r.pieceMap(MapCells)
	}
	return out, true
}

// UploadStats is the upload side of a torrent in the client: the cheap part of LiveStats.
type UploadStats struct {
	// Rate is bytes per second uploaded over the last sampling window.
	Rate int64
	// Uploaded and Downloaded are the payload bytes moved since the torrent entered the client.
	Uploaded, Downloaded int64
	// Peers are the connections, Seeds the ones of them that have every piece (GONZBD-310).
	Peers, Seeds int
}

// UploadStats reports the upload numbers of the torrent of job id; false when it is not in the client.
// It leaves out what makes LiveStats costly (availability, the piece map), so the queue rows can ask
// for it at every progress event.
func (d *Downloader) UploadStats(id string) (UploadStats, bool) {
	d.mu.Lock()
	lt := d.tors[id]
	d.mu.Unlock()
	if lt == nil {
		return UploadStats{}, false
	}
	st := lt.t.Stats()
	out := UploadStats{Downloaded: st.BytesReadUsefulData.Int64(), Uploaded: st.BytesWrittenData.Int64(),
		Peers: st.ActivePeers, Seeds: st.ConnectedSeeders}
	lt.mu.Lock()
	_, out.Rate = lt.rates.sample(time.Now(), out.Downloaded, out.Uploaded)
	lt.mu.Unlock()
	return out, true
}

// availability is the distributed copies of the torrent: the least number of peers that have a piece, plus
// the share of pieces that more peers have than that.
func (lt *liveTorrent) availability() float64 {
	n := lt.t.NumPieces()
	if n <= 0 || lt.t.Info() == nil {
		return 0
	}
	have := make([]int, n)
	for _, c := range lt.t.PeerConns() {
		pp := c.PeerPieces()
		if pp == nil {
			continue
		}
		it := pp.Iterator()
		for it.HasNext() {
			if i := int(it.Next()); i < n {
				have[i]++
			}
		}
	}
	least := have[0]
	for _, h := range have {
		least = min(least, h)
	}
	above := 0
	for _, h := range have {
		if h > least {
			above++
		}
	}
	return float64(least) + float64(above)/float64(n)
}

// pieceMap buckets the wanted pieces of the run into at most cells cells.
func (r *run) pieceMap(cells int) (total, done int, out []int) {
	r.mu.Lock()
	wanted := append([]int64(nil), r.wanted...)
	r.mu.Unlock()
	if len(wanted) == 0 {
		return 0, 0, nil
	}
	ok := r.comp.verifiedPieces()
	n := len(wanted)
	cells = min(cells, n)
	want, got := make([]int, cells), make([]int, cells)
	for p, w := range wanted {
		if w <= 0 {
			continue
		}
		c := p * cells / n
		want[c]++
		total++
		if p < len(ok) && ok[p] {
			got[c]++
			done++
		}
	}
	out = make([]int, cells)
	for c := range out {
		if want[c] == 0 {
			out[c] = -1
			continue
		}
		out[c] = got[c] * 100 / want[c]
	}
	return total, done, out
}

// Active is one torrent in the client with the counters the dashboard sums.
type Active struct {
	ID string
	// Peers are the connections; Uploaded and Downloaded are the payload bytes moved since the torrent
	// entered the client.
	Peers                int
	Uploaded, Downloaded int64
}

// Active lists every torrent in the client, downloading or seeding, so the totals of the dashboard cover
// torrents that still download as well as those that seed.
func (d *Downloader) Active() []Active {
	d.mu.Lock()
	tors := make([]*liveTorrent, 0, len(d.tors))
	for _, lt := range d.tors {
		tors = append(tors, lt)
	}
	d.mu.Unlock()
	out := make([]Active, 0, len(tors))
	for _, lt := range tors {
		st := lt.t.Stats()
		out = append(out, Active{ID: lt.id, Peers: st.ActivePeers,
			Uploaded: st.BytesWrittenData.Int64(), Downloaded: st.BytesReadUsefulData.Int64()})
	}
	return out
}
