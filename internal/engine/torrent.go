package engine

import (
	"context"
	"errors"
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

// torrentLimits is what the torrent downloader reads: this job's cap is the lowest of its own limit,
// its category's, the scope's and the global limit; the cap of all torrents together is
// bandwidth_limit.torrent, which holds for both directions.
func (e *Engine) torrentLimits(r *jobRun) torrentdl.Limits {
	if e.o.TorrentLimit != nil {
		e.torrentLim.setRate(e.o.TorrentLimit())
	}
	proto := e.torrentLim.bps()
	return torrentdl.Limits{
		Down:       lowest(r.jobLim.Load().bps(), e.lim.bps(), r.catLim.bps(), r.scopeLimiter().bps()),
		ClientDown: proto, ClientUp: proto,
	}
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
