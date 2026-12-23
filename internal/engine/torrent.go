package engine

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
)

// Jobs of source kind torrent (GONZBD-228, GONZBD-ADR-19) run through the engine like the others: the
// same queue order, priorities, categories, slots (MaxActiveJobs), pause, speed limits, state watch,
// cancel, shutdown and start-up reconciliation. Only the downloader differs: runTorrent hands the job
// to torrentdl, and what comes out, a folder of files whose pieces were all verified, goes to
// post-processing and is published like the files of an NZB. The engine keeps the policy (which
// limits apply, what a failure is called) and torrentdl the protocol.
//
// The torrent library moves the bytes itself, so the limits cannot be applied by a Throttle call per
// read as the other downloaders do. They are rates instead: every few hundred milliseconds the
// downloader asks which rates apply (torrentLimits) and gives them to the library's limiters.

// NetworkAdmitter holds the queued torrent jobs while the network path they are bound to (a VPN or a
// SOCKS5 proxy) is down (GONZBD-230), so they stay queued instead of taking a slot to wait in. down
// reads memory only. Other kinds of jobs are not held.
func NetworkAdmitter(down func() (reason string, down bool)) Admitter {
	return AdmitFunc{Name: "network", Fn: func(j job.Job, _ *AdmitSnapshot) (bool, string) {
		if j.Kind != job.KindTorrent {
			return true, ""
		}
		if why, isDown := down(); isDown {
			return false, why
		}
		return true, ""
	}}
}

// bps returns the rate of the limiter in bytes per second, 0 when it is nil or has none.
func (l *limiter) bps() int64 {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return int64(l.rate)
}

// lowest returns the smallest of the rates that are set (greater than 0), 0 when none is.
func lowest(rates ...int64) int64 {
	var out int64
	for _, r := range rates {
		if r > 0 && (out == 0 || r < out) {
			out = r
		}
	}
	return out
}

// shareState is how fast the downloads other than the torrents take from the global limiter,
// averaged over the samples a few hundred milliseconds apart.
type shareState struct {
	mu    sync.Mutex
	last  time.Time
	taken int64
	rate  float64 // bytes per second
}

// shareSampleStep is the shortest time between two samples of the others' rate.
const shareSampleStep = 250 * time.Millisecond

// shareAt returns the rate, in bytes per second, at which the Usenet, web file, remote file and
// debrid downloads take from the global limit: an average of the samples, each half the new
// measurement and half the old average.
func (e *Engine) shareAt(now time.Time) float64 {
	s := &e.share
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := e.lim.taken.Load()
	if s.last.IsZero() {
		s.last, s.taken = now, cur
		return s.rate
	}
	dt := now.Sub(s.last)
	if dt < shareSampleStep {
		return s.rate
	}
	s.rate += 0.5 * (float64(cur-s.taken)/dt.Seconds() - s.rate)
	s.last, s.taken = now, cur
	return s.rate
}

// chargeTorrent books bytes the torrents received on the global limit, so that the other protocols
// wait for them. With no global limit it does nothing.
func (e *Engine) chargeTorrent(n int64) { e.lim.charge(n) }

// torrentLimits is what the torrent downloader reads (GONZBD-251). This job's cap is the lowest of
// its own limit, its category's and the scope's. All torrents together are capped by the limit of
// the protocol, and by their share of the global limit: the library moves the bytes itself and
// cannot take from the shared limiter, so the share is what the others leave of it, never less than
// half of it, and what the torrents receive is charged to the same limiter (chargeTorrent), so the
// others wait for it. The upload has the limit of its own: the global limit is a download limit.
func (e *Engine) torrentLimits(r *jobRun) torrentdl.Limits { return e.torrentLimitsAt(r, time.Now()) }

func (e *Engine) torrentLimitsAt(r *jobRun, now time.Time) torrentdl.Limits {
	l := e.clientLimitsAt(now)
	l.Down = lowest(r.jobLim.Load().bps(), r.catLim.bps(), r.scopeLimiter().bps())
	return l
}

// TorrentClientLimits is the limit of all torrents together, which the seeding gives the client as
// well: it has one limiter for download and upload, whoever sets it.
func (e *Engine) TorrentClientLimits() torrentdl.Limits { return e.clientLimitsAt(time.Now()) }

func (e *Engine) clientLimitsAt(now time.Time) torrentdl.Limits {
	down := e.torrentDown.Load()
	if g := e.lim.bps(); g > 0 {
		down = lowest(down, max(g-int64(e.shareAt(now)), g/2))
	}
	return torrentdl.Limits{ClientDown: down, ClientUp: e.torrentUp.Load()}
}

// runTorrent downloads a torrent job to a folder of files and hands it on.
func (e *Engine) runTorrent(ctx, bg context.Context, j job.Job) {
	if e.o.Torrent == nil {
		e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, "torrent downloads are not available in this build")
		return
	}
	r, forced := e.newPlainRun(ctx, j)

	var speed float64
	var lastB int64
	lastT := time.Now()
	req := torrentdl.Request{
		JobID: j.ID, Name: j.Name, Dir: r.dir,
		KeepState:          e.o.OnDownloaded != nil && e.o.SeedKeeps != nil && e.o.SeedKeeps(ctx, j),
		Limits:             func() torrentdl.Limits { return e.torrentLimits(r) },
		Paused:             func() bool { return e.isPaused() && !forced.Load() },
		ProgressInterval:   e.o.ProgressInterval,
		CheckpointInterval: e.o.CheckpointInterval,
		Usage: func(n int64) {
			if e.o.OwnerUsage != nil {
				e.o.OwnerUsage(j.OwnerID, n)
			}
		},
		Progress: func(p torrentdl.Progress) {
			r.lastClaim.Store(time.Now().UnixNano()) // the job is waiting for peers or receiving: it is not stalled
			now := time.Now()
			e.chargeTorrent(p.Run - lastB)
			inst := float64(p.Run-lastB) / max(now.Sub(lastT).Seconds(), 1e-3)
			if speed == 0 {
				speed = inst
			} else {
				speed = 0.7*speed + 0.3*inst
			}
			lastT, lastB = now, p.Run
			pr := Progress{
				JobID: j.ID, BytesDone: p.BytesDone, BytesTotal: p.BytesTotal, DecodedBytes: p.Run, Speed: int64(speed),
				Stage: "download", FilesTotal: p.FilesTotal, FilesDone: p.FilesDone,
				Forced: forced.Load(),
			}
			if p.BytesTotal > 0 {
				pr.StageProgress = min(float64(p.BytesDone)/float64(p.BytesTotal), 1)
				if speed >= 1 {
					pr.ETA = time.Duration(float64(max(p.BytesTotal-p.BytesDone, 0)) / speed * float64(time.Second))
					pr.ETASeconds = int64(pr.ETA / time.Second)
				}
			}
			pr.Paused = e.isPaused() && !pr.Forced
			if why, held := e.DownloadHold(); held {
				pr.Paused, pr.PauseReason = true, why
			}
			if p.Held != "" { // the VPN or proxy the torrents are bound to is down (GONZBD-230)
				pr.Paused, pr.PauseReason, pr.Speed, pr.ETA, pr.ETASeconds = true, p.Held, 0, 0, 0
			}
			r.publish(pr)
		},
	}
	res, err := e.o.Torrent.Run(ctx, req)
	if err != nil {
		var fe *torrentdl.FailError
		switch {
		case errors.As(err, &fe):
			e.log.Warn("engine: torrent download failed", "job", j.ID, "err", fe)
			e.failJob(bg, j.ID, job.Reason{Code: fe.Reason}, fe.Msg)
		case ctx.Err() != nil:
			e.interrupted(ctx, bg, j.ID)
		default:
			e.log.Error("engine: torrent download failed", "job", j.ID, "err", err)
			e.failJob(bg, j.ID, errReason(err, "download", job.CodeFailed), "download stopped: "+err.Error())
		}
		return
	}
	e.releaseSlot(j.ID)
	r.publish(Progress{JobID: j.ID, BytesDone: res.Size, BytesTotal: res.Size, Stage: "download", StageProgress: 1, FilesTotal: res.Files, FilesDone: res.Files})
	if errors.Is(context.Cause(ctx), errCancelled) {
		return
	}
	if e.o.OnDownloaded != nil {
		e.releaseIdleMemory()
		e.o.OnDownloaded(ctx, j.ID)
		return
	}
	if err := e.publish(bg, ctx, j); err != nil {
		if errors.Is(err, errPublishInterrupted) {
			return
		}
		e.log.Error("engine: publish failed", "job", j.ID, "err", err)
		e.failJob(bg, j.ID, errReason(err, "publish", job.CodePublishFailed), "publishing output failed: "+err.Error())
	}
}
