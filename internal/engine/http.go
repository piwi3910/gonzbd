package engine

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
)

// Jobs of source kind http (GONZBD-224, GONZBD-ADR-19) run through the engine like the Usenet ones:
// the same queue order, priorities, categories, slots (MaxActiveJobs), pause, speed limits, state
// watch, cancel, shutdown and start-up reconciliation. Only the downloader differs: runJob hands
// the job to httpdl, and what comes out, a verified file in the job's folder, is handed to
// post-processing like the files of an NZB. The engine keeps the policy (which limits apply, what
// a failure is called) and httpdl the protocol.

// throttleHTTP is what every read of an http download waits for: a pause of downloads, then the
// job's own limit, the global limit, the direct limit, the limit of the protocol and the one of the
// category.
func (e *Engine) throttleHTTP(r *jobRun, forced *atomic.Bool) func(context.Context, int64) error {
	return e.throttleWith(r, forced, e.httpLim)
}

// throttleWith is throttleHTTP with the limiter of the job's own protocol; the direct limit, the
// ceiling over web files, remote files and debrid together, is taken as well.
func (e *Engine) throttleWith(r *jobRun, forced *atomic.Bool, proto *limiter) func(context.Context, int64) error {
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
		for _, l := range []*limiter{r.jobLim.Load(), e.lim, e.directLim, proto, r.catLim, r.scopeLimiter()} {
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

// runHTTP downloads an http job to a verified file and hands it on.
func (e *Engine) runHTTP(ctx, bg context.Context, j job.Job) {
	if e.o.HTTP == nil {
		e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, "HTTP downloads are not available in this build")
		return
	}
	src, err := e.o.Jobs.HTTPSource(ctx, j.ID)
	if err != nil {
		if ctx.Err() != nil {
			e.interrupted(ctx, bg, j.ID)
			return
		}
		e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, "cannot start download: "+err.Error())
		return
	}
	r, forced := e.newPlainRun(ctx, j)

	var speed float64
	var lastB int64
	lastT := time.Now()
	req := httpdl.Request{
		JobID: j.ID, Name: j.Name, Source: src, Dir: r.dir,
		Throttle:           e.throttleHTTP(r, forced),
		ProgressInterval:   e.o.ProgressInterval,
		CheckpointInterval: e.o.CheckpointInterval,
		Usage: func(n int64) {
			if e.o.OwnerUsage != nil {
				e.o.OwnerUsage(j.OwnerID, n)
			}
		},
		Progress: func(p httpdl.Progress) {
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
				Stage: "download", FilesTotal: 1,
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
	res, err := e.o.HTTP.Run(ctx, req)
	if err != nil {
		var fe *httpdl.FailError
		switch {
		case errors.As(err, &fe):
			e.log.Warn("engine: HTTP download failed", "job", j.ID, "err", fe)
			e.failJob(bg, j.ID, job.Reason{Code: fe.Reason}, fe.Msg)
		case ctx.Err() != nil:
			e.interrupted(ctx, bg, j.ID)
		default:
			e.log.Error("engine: HTTP download failed", "job", j.ID, "err", err)
			e.failJob(bg, j.ID, errReason(err, "download", job.CodeFailed), "download stopped: "+err.Error())
		}
		return
	}
	e.releaseSlot(j.ID)
	r.publish(Progress{JobID: j.ID, BytesDone: res.Size, BytesTotal: res.Size, Stage: "download", StageProgress: 1, FilesTotal: 1, FilesDone: 1})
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

// newPlainRun makes the run of a job that is not an NZB (an http or debrid job): its folder, limits
// and run handle, and whether it was forced to start.
func (e *Engine) newPlainRun(ctx context.Context, j job.Job) (*jobRun, *atomic.Bool) {
	r := &jobRun{e: e, j: j, dir: e.jobDir(j.ID), catKey: policyKey(j.Category), gone: make(chan struct{})}
	r.catLim = e.categoryLimiter(ctx, j.Category)
	r.setSpeedLimit(j.SpeedLimit)
	r.lastClaim.Store(time.Now().UnixNano())
	e.mu.Lock()
	if h := e.running[j.ID]; h != nil {
		h.run.Store(r)
	}
	e.mu.Unlock()
	forced := new(atomic.Bool)
	forced.Store(e.isForced(j.ID))
	return r, forced
}
