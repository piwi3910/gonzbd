package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/seeding"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// cachedInt64 returns f, read at most once every ttl: the web file downloads ask for their limits
// per request and per progress tick, and a setting need not be read from the database for each.
func cachedInt64(ttl time.Duration, f func() int64) func() int64 {
	var mu sync.Mutex
	var at time.Time
	var v int64
	return func() int64 {
		mu.Lock()
		defer mu.Unlock()
		if at.IsZero() || time.Since(at) >= ttl {
			v, at = f(), time.Now()
		}
		return v
	}
}

// cachedPeering is the same for the peer settings of the torrent client, which the running torrents read at
// every tick.
func cachedPeering(ttl time.Duration, f func() torrentdl.Peering) func() torrentdl.Peering {
	var mu sync.Mutex
	var at time.Time
	var v torrentdl.Peering
	return func() torrentdl.Peering {
		mu.Lock()
		defer mu.Unlock()
		if at.IsZero() || time.Since(at) >= ttl {
			v, at = f(), time.Now()
		}
		return v
	}
}

func cachedInt(ttl time.Duration, f func() int) func() int {
	g := cachedInt64(ttl, func() int64 { return int64(f()) })
	return func() int { return int(g()) }
}

// protocolBytes is what the downloaders other than Usenet have received, by the kind of their jobs
// (the hook of the statistics, GONZBD-223).
func (a *app) protocolBytes() map[job.Kind]int64 {
	if a.httpDL == nil || a.remoteDL == nil {
		return nil
	}
	out := map[job.Kind]int64{job.KindHTTP: a.httpDL.Bytes()}
	if a.engine != nil {
		out[job.KindDebrid] = a.engine.DebridBytes() // GONZBD-227
	}
	if a.remoteDL != nil {
		out[job.KindRemote] = a.remoteDL.Bytes() // GONZBD-226
	}
	if a.torrentDL != nil {
		out[job.KindTorrent] = a.torrentDL.Bytes() // GONZBD-228
	}
	return out
}

// protocolUploads is what the downloaders have uploaded, by the kind of their jobs: BitTorrent is
// the only protocol that uploads (the hook of the statistics, GONZBD-323).
func (a *app) protocolUploads() map[job.Kind]int64 {
	if a.torrentDL == nil {
		return nil
	}
	return map[job.Kind]int64{job.KindTorrent: a.torrentDL.Uploaded()}
}

// seedProxy hands the post-processing stages the seeding manager, which is built after them (it needs
// the torrent downloader). Until it exists no job seeds.
type seedProxy struct {
	p *atomic.Pointer[seeding.Manager]
}

func (s seedProxy) Keeps(ctx context.Context, j job.Job) bool { return s.p.Load().Keeps(ctx, j) }

func (s seedProxy) Begin(ctx context.Context, j job.Job, dir string, size int64) error {
	m := s.p.Load()
	if m == nil {
		return errors.New("seeding is not available")
	}
	return m.Begin(ctx, j, dir, size)
}
