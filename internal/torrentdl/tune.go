package torrentdl

import (
	"context"
	"errors"
	"sync"

	"github.com/anacrolix/torrent"
	"golang.org/x/time/rate"
)

// The settings of one torrent (GONZBD-249): its own upload limit and its maximum of peers. They sit
// under the limits of the client, never above them: the rate that applies to the torrent is the lowest
// of the limits it is under, and the client's own limiters (the protocol's limit, which the global limit
// is part of) still apply to all torrents together. The download limit of a job is the job's speed limit
// (GONZBD-252): the engine puts it, the category's and the schedule's into Limits.Down.

// MaxPeersLimit bounds the maximum of peers a torrent can be given.
const MaxPeersLimit = 2000

// ErrBadLimit is a limit that is not a limit.
var ErrBadLimit = errors.New("torrentdl: invalid limit")

// Applied is what holds for a running torrent right now.
type Applied struct {
	// Down and Up are the rates in bytes per second the torrent is held to (0 = none): the lowest of its
	// own limit and the limits it is under.
	Down, Up int64
	// Peers is the most peers it connects to.
	Peers int
}

// lowest returns the smallest of the values that are set (greater than 0), 0 when none is.
func lowest(vals ...int64) int64 {
	var out int64
	for _, v := range vals {
		if v > 0 && (out == 0 || v < out) {
			out = v
		}
	}
	return out
}

// effectiveLimits is the lowest of the limits a torrent is under. jobUp and jobPeers are the torrent's
// own; a jobPeers of 0 is the client's default.
func effectiveLimits(l Limits, jobUp int64, jobPeers, defPeers int) Applied {
	a := Applied{Down: lowest(l.Down, l.ClientDown), Up: lowest(jobUp, l.ClientUp), Peers: defPeers}
	if jobPeers > 0 {
		a.Peers = jobPeers
	}
	return a
}

// liveTorrent is a torrent that is in the client, downloading or seeding: what the settings of a job
// act on while it runs.
type liveTorrent struct {
	id       string
	t        *torrent.Torrent
	cl       *torrent.Client
	defPeers func() int // the client's maximum of peers per torrent, read at every tick

	limDown, limUp *rate.Limiter

	mu       sync.Mutex
	jobUp    int64
	jobPeers int
	applied  Applied
	upOff    bool    // uploading to peers is switched off for this torrent
	rates    sampler // the rates of the live numbers (live.go)
}

// register makes t known as the torrent of job id, with the limits the job keeps.
func (d *Downloader) register(id string, t *torrent.Torrent, s *session, up int64, peers int) *liveTorrent {
	d.mu.Lock()
	lt := &liveTorrent{
		id: id, t: t, cl: s.cl, defPeers: d.defaultPeers, jobUp: up, jobPeers: peers,
		limDown: rate.NewLimiter(rate.Inf, 1<<20), limUp: rate.NewLimiter(rate.Inf, 1<<20),
	}
	if d.tors == nil {
		d.tors = map[string]*liveTorrent{}
	}
	d.tors[id] = lt
	d.mu.Unlock()
	t.SetRateLimiters(lt.limDown, lt.limUp)
	return lt
}

func (d *Downloader) unregister(lt *liveTorrent) {
	d.mu.Lock()
	if d.tors[lt.id] == lt {
		delete(d.tors, lt.id)
	}
	d.mu.Unlock()
}

func (d *Downloader) liveOf(id string) *liveTorrent {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tors[id]
}

// apply gives the torrent the limits that hold now. It is called every tick: a change of a limit, the
// job's own or the client's, takes effect at once.
func (lt *liveTorrent) apply(l Limits) {
	lt.mu.Lock()
	a := effectiveLimits(l, lt.jobUp, lt.jobPeers, lt.defPeers())
	changed := a.Peers != lt.applied.Peers
	lt.applied = a
	lt.mu.Unlock()
	setLimit(lt.limDown, a.Down)
	setLimit(lt.limUp, a.Up)
	if changed {
		lt.t.SetMaxEstablishedConns(a.Peers)
	}
}

// applyUploadPause switches the torrent's uploading to the pause flag of the downloader (GONZBD-312).
// The torrent keeps its peers and goes on receiving; only the data it would send is refused.
func (lt *liveTorrent) applyUploadPause(paused bool) {
	lt.mu.Lock()
	changed := lt.upOff != paused
	lt.upOff = paused
	lt.mu.Unlock()
	if !changed {
		return
	}
	if paused {
		lt.t.DisallowDataUpload()
	} else {
		lt.t.AllowDataUpload()
	}
}

func (d *Downloader) uploadPaused() bool { return d.o.UploadPaused != nil && d.o.UploadPaused() }

// Applied returns what holds for the running torrent of job id; false when it is not in the client.
func (d *Downloader) Applied(id string) (Applied, bool) {
	lt := d.liveOf(id)
	if lt == nil {
		return Applied{}, false
	}
	lt.mu.Lock()
	defer lt.mu.Unlock()
	return lt.applied, true
}

// SetJobLimits records the torrent's own upload limit (bytes per second) and maximum of peers (0 is none
// of them: the client's apply) and applies them to the running torrent at the next tick.
func (d *Downloader) SetJobLimits(ctx context.Context, id string, up int64, maxPeers int) error {
	if up < 0 || up > 1<<40 || maxPeers < 0 || maxPeers > MaxPeersLimit {
		return ErrBadLimit
	}
	if err := d.o.Jobs.SetTorrentLimits(ctx, id, up, maxPeers); err != nil {
		return err
	}
	if lt := d.liveOf(id); lt != nil {
		lt.mu.Lock()
		lt.jobUp, lt.jobPeers = up, maxPeers
		lt.mu.Unlock()
	}
	return nil
}
