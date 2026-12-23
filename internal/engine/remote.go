package engine

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/remotedl"
)

// Jobs of source kind remote (GONZBD-226, GONZBD-ADR-19) run through the engine like the others: the
// same queue order, priorities, categories, slots (MaxActiveJobs), pause, speed limits, state watch,
// cancel, shutdown and start-up reconciliation. Only the downloader differs: runRemote hands the job to
// remotedl, and what comes out, a folder of files whose sizes were checked, is handed to
// post-processing and published like the files of an NZB. The engine keeps the policy (which limits
// apply, what a failure is called) and remotedl the protocols.

// throttleRemote is what every read of a remote download waits for: a pause of downloads, then the
// job's own limit, the global limit, the limit of the protocol and the one of the category.
func (e *Engine) throttleRemote(r *jobRun, forced *atomic.Bool) func(context.Context, int64) error {
	return func(ctx context.Context, n int64) error {
		r.lastClaim.Store(time.Now().UnixNano()) // the job is using its connections: it is not stalled
		for e.isPaused() && !forced.Load() {
			e.pauseMu.Lock()
			ch := e.resume
			e.pauseMu.Unlock()
			select {
			case <-ch:
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
			r.lastClaim.Store(time.Now().UnixNano())
		}
		for _, l := range []*limiter{r.jobLim.Load(), e.lim, e.remoteLim, r.catLim, r.scopeLimiter()} {
			if l == nil {
				continue
			}
			if err := l.take(ctx, n); err != nil {
				return err
			}
		}
		return nil
	}
}

// runRemote downloads a remote job to a folder of files and hands it on.
func (e *Engine) runRemote(ctx, bg context.Context, j job.Job) {
	if e.o.Remote == nil {
		e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, "remote file downloads are not available in this build")
		return
	}
	r := &jobRun{e: e, j: j, dir: e.jobDir(j.ID), catKey: policyKey(j.Category), gone: make(chan struct{})}
	r.catLim = e.categoryLimiter(ctx, j.Category)
	r.setSpeedLimit(j.SpeedLimit)
	r.lastClaim.Store(time.Now().UnixNano())
	e.mu.Lock()
	if h := e.running[j.ID]; h != nil {
		h.run.Store(r)
	}
	e.mu.Unlock()
	var forced atomic.Bool
	forced.Store(e.isForced(j.ID))
	if e.o.RemoteLimit != nil {
		e.remoteLim.setRate(e.o.RemoteLimit())
	}

	var speed float64
	var lastB int64
	lastT := time.Now()
	req := remotedl.Request{
		JobID: j.ID, Name: j.Name, Dir: r.dir,
		Throttle:           e.throttleRemote(r, &forced),
		ProgressInterval:   e.o.ProgressInterval,
		CheckpointInterval: e.o.CheckpointInterval,
		Usage: func(n int64) {
			if e.o.OwnerUsage != nil {
				e.o.OwnerUsage(j.OwnerID, n)
			}
		},
		Progress: func(p remotedl.Progress) {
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
			r.publish(pr)
		},
	}
	res, err := e.o.Remote.Run(ctx, req)
	if err != nil {
		var fe *remotedl.FailError
		switch {
		case errors.As(err, &fe):
			e.log.Warn("engine: remote download failed", "job", j.ID, "err", fe)
			e.failJob(bg, j.ID, job.Reason{Code: fe.Reason}, fe.Msg)
		case ctx.Err() != nil:
			e.interrupted(ctx, bg, j.ID)
		default:
			e.log.Error("engine: remote download failed", "job", j.ID, "err", err)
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
