package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Jobs of source kind debrid (GONZBD-227, GONZBD-ADR-19) run through the engine like the others: the
// same queue order, priorities, slots, pause, speed limits, cancel, shutdown and start-up
// reconciliation. Three things differ.
//
//  1. The item is added at the service once. Its id is recorded durably before the first poll, so a
//     restart resumes polling instead of adding the torrent again; a retry of a job that failed at the
//     service forgets the id and adds it anew.
//  2. The service's own progress (queued, downloading with its percent, ready) is published as
//     Progress.Remote and Progress.RemotePercent, at most once per poll, never per request.
//  3. When the service is ready, the files are downloaded one after the other by httpdl, the same
//     downloader as the web files, into the job's folder; an address is asked for right before its
//     file (service addresses expire), the number of files done is recorded durably, and the file in
//     progress resumes from httpdl's checkpoints. The item at the service is deleted when the job is
//     published or cancelled (see debrid.Cleaner), never before.

const (
	debridMaxPoll      = time.Minute
	debridMaxTransient = 8 // consecutive failed calls that fail the job
)

// debridWait is the pause between polls, with backoff while nothing changes.
type debridWait struct {
	base, cur time.Duration
}

func newDebridWait(base time.Duration) *debridWait {
	if base <= 0 {
		base = 5 * time.Second
	}
	return &debridWait{base: base, cur: base}
}

func (w *debridWait) changed()   { w.cur = w.base }
func (w *debridWait) unchanged() { w.cur = min(w.cur*2, w.base*12, max(debridMaxPoll, w.base)) }

// sleep waits for the pause (or the service's Retry-After, when longer); false when ctx ended.
func (w *debridWait) sleep(ctx context.Context, extra time.Duration) bool {
	d := max(w.cur, extra)
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// debridCall runs one call of a service, trying again after a pause while the service answers with
// something temporary (a rate limit, a failing server).
func (e *Engine) debridCall(ctx context.Context, w *debridWait, what string, fn func() error) error {
	for attempt := 1; ; attempt++ {
		err := fn()
		if err == nil || ctx.Err() != nil {
			return err
		}
		var ae *debrid.APIError
		if !errors.As(err, &ae) || !ae.Temporary || attempt >= debridMaxTransient {
			return err
		}
		e.log.Warn("engine: debrid service busy", "what", what, "attempt", attempt, "err", ae)
		w.unchanged()
		if !w.sleep(ctx, ae.RetryAfter) {
			return ctx.Err()
		}
	}
}

func (e *Engine) debridFailMsg(err error) string {
	switch {
	case errors.Is(err, debrid.ErrAuth):
		return "the debrid service refused the API token; check the account under Settings, Debrid accounts"
	case errors.Is(err, debrid.ErrNotFound):
		return "the debrid service does not know the item any more"
	}
	return "the debrid service: " + err.Error()
}

// runDebrid sends a debrid job's item to its service, waits for it and downloads its files.
func (e *Engine) runDebrid(ctx, bg context.Context, j job.Job) {
	if e.o.HTTP == nil || e.o.Debrid == nil {
		e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, "debrid downloads are not available in this build")
		return
	}
	fail := func(err error, msg string) {
		switch {
		case ctx.Err() != nil:
			e.interrupted(ctx, bg, j.ID)
		default:
			e.log.Warn("engine: debrid job failed", "job", j.ID, "err", err)
			e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, msg)
		}
	}
	src, err := e.o.Jobs.DebridSource(ctx, j.ID)
	if err != nil {
		fail(err, "cannot start download: "+err.Error())
		return
	}
	cl, err := e.o.Debrid.Client(ctx, src.AccountID)
	if err != nil {
		if e.debridFailover(ctx, bg, j, src, nil, err) {
			e.runDebrid(ctx, bg, j)
			return
		}
		if errors.Is(err, debrid.ErrAccountNotFound) {
			fail(err, "the debrid account of this job was removed; add it again and retry the job")
		} else {
			fail(err, "cannot start download: "+err.Error())
		}
		return
	}
	r, forced := e.newPlainRun(ctx, j)
	link := src.Input == job.DebridLink
	wait := newDebridWait(e.o.DebridPoll)

	// The service works: add the item once, then poll it until its files are ready.
	if len(src.Files) == 0 {
		if err := e.debridAwait(ctx, bg, j, cl, &src, link, wait, r); err != nil {
			var late *uncachedWaitError
			if errors.As(err, &late) && ctx.Err() == nil {
				e.debridMoveOn(ctx, bg, j, cl, src, late)
				return
			}
			if ctx.Err() == nil && e.debridFailover(ctx, bg, j, src, cl, err) {
				e.runDebrid(ctx, bg, j)
				return
			}
			fail(err, e.debridFailMsg(err))
			return
		}
	}
	files := src.Files

	var total, before int64
	for i, f := range files {
		total += f.Size
		if i < src.FileIdx {
			before += f.Size
		}
	}
	var speed float64
	var lastB int64
	lastT := time.Now()
	for idx := src.FileIdx; idx < len(files); idx++ {
		f := files[idx]
		var addr string
		err := e.debridCall(ctx, wait, "address", func() (err error) {
			addr, err = cl.Resolve(ctx, src.RemoteID, link, f)
			return err
		})
		if err != nil {
			if ctx.Err() == nil && e.debridFailover(ctx, bg, j, src, cl, err) {
				e.runDebrid(ctx, bg, j)
				return
			}
			fail(err, e.debridFailMsg(err))
			return
		}
		if err := e.o.Jobs.SetDebridFileURL(bg, j.ID, addr); err != nil {
			fail(err, "cannot record the download address: "+err.Error())
			return
		}
		lastB, lastT = 0, time.Now()
		req := httpdl.Request{
			JobID: j.ID, Name: f.Name, Source: job.HTTPSource{URL: addr}, Dir: r.dir,
			Throttle:           e.throttleWith(r, forced, e.debridLim),
			ProgressInterval:   e.o.ProgressInterval,
			CheckpointInterval: e.o.CheckpointInterval,
			Counter:            &e.debridBytes,
			KeepJobSize:        true,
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
				done, tot := before+p.BytesDone, total
				if tot < done {
					tot = done
				}
				pr := Progress{
					JobID: j.ID, BytesDone: done, BytesTotal: tot, DecodedBytes: p.Run, Speed: int64(speed),
					Stage: "download", FilesTotal: len(files), FilesDone: idx, Forced: forced.Load(),
				}
				if tot > 0 {
					pr.StageProgress = min(float64(done)/float64(tot), 1)
					if speed >= 1 {
						pr.ETA = time.Duration(float64(max(tot-done, 0)) / speed * float64(time.Second))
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
				e.log.Warn("engine: debrid file download failed", "job", j.ID, "err", fe)
				e.failJob(bg, j.ID, job.Reason{Code: fe.Reason}, fe.Msg)
			case ctx.Err() != nil:
				e.interrupted(ctx, bg, j.ID)
			default:
				e.log.Error("engine: debrid file download failed", "job", j.ID, "err", err)
				e.failJob(bg, j.ID, errReason(err, "download", job.CodeFailed), "download stopped: "+err.Error())
			}
			return
		}
		before += max(f.Size, res.Size)
		// The next file starts from nothing: forget this file's chunks first, then count it. A crash
		// between the two downloads this file again, never the next one on top of stale chunks.
		if err := httpdl.ClearProgress(bg, e.o.Store, j.ID); err != nil {
			fail(err, "cannot record progress: "+err.Error())
			return
		}
		if err := e.o.Jobs.SetDebridFileIdx(bg, j.ID, idx+1); err != nil {
			fail(err, "cannot record progress: "+err.Error())
			return
		}
	}
	e.releaseSlot(j.ID)
	r.publish(Progress{JobID: j.ID, BytesDone: before, BytesTotal: before, Stage: "download", StageProgress: 1, FilesTotal: len(files), FilesDone: len(files)})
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

// debridFailover moves a job whose account failed before its transfer started to the next account of
// its group (GONZBD-295): once for each failure, never back to an account it already left, never after
// the first file's address went to the downloader (then the usual retry and resume rules apply). The
// item at the failed account is deleted, the move and its reason go to the activity log, and the
// caller runs the job again on the new account. cl is nil when the client of the account could not be
// built. It reports whether the job moved.
func (e *Engine) debridFailover(ctx, bg context.Context, j job.Job, src job.DebridSource, cl debrid.Client, cause error) bool {
	if src.Started || len(src.Group) < 2 || e.o.Debrid == nil {
		return false
	}
	tried := append(slices.Clone(src.Tried), src.AccountID)
	next, _, err := e.o.Debrid.PickAccount(ctx, src.Group, tried...)
	if err != nil {
		e.log.Info("engine: no other debrid account to move to", "job", j.ID, "err", err)
		return false
	}
	if cl != nil && src.RemoteID != "" {
		e.forgetRemote(bg, j.ID, cl, src.RemoteID, src.Input == job.DebridLink)
	}
	if err := e.o.Jobs.SetDebridAccount(bg, j.ID, next.ID, tried); err != nil {
		e.log.Warn("engine: cannot move the job to the next debrid account", "job", j.ID, "err", err)
		return false
	}
	from := "a removed account"
	if a, err := e.o.Debrid.Accounts().Get(ctx, src.AccountID); err == nil {
		from = a.Name
	}
	reason := e.debridFailMsg(cause)
	e.log.Info("engine: debrid job moved to the next account", "job", j.ID, "from", from, "to", next.Name)
	if e.o.OnDebridFailover != nil {
		e.o.OnDebridFailover(j, from, next.Name, reason)
	}
	return true
}

// debridAwait adds the item at the service when it is not there yet and polls it until its files are
// ready, recording each step. A failure at the service forgets the item (so a retry adds it again) and
// returns the reason as an error.
func (e *Engine) debridAwait(ctx, bg context.Context, j job.Job, cl debrid.Client, src *job.DebridSource, link bool, wait *debridWait, r *jobRun) error {
	show := func(remote string, pct float64) {
		r.lastClaim.Store(time.Now().UnixNano())
		r.publish(Progress{JobID: j.ID, Stage: "download", BytesTotal: j.Bytes, Remote: remote, RemotePercent: pct})
		if err := e.o.Jobs.SetDebridProgress(bg, j.ID, remote, pct); err != nil {
			e.log.Warn("engine: cannot record the service's progress", "job", j.ID, "err", err)
		}
	}
	ready := func(files []debrid.File) error {
		if len(files) == 0 {
			return errors.New("the service returned no files")
		}
		show("ready", 100)
		if err := e.o.Jobs.SetDebridFiles(bg, j.ID, files); err != nil {
			return fmt.Errorf("cannot record the files: %w", err)
		}
		src.Files = files
		return nil
	}
	if src.RemoteID == "" {
		show("queued", 0)
		in := debrid.Input{Kind: src.Input, Magnet: src.Magnet, Link: src.Magnet, Torrent: src.Torrent, Name: j.Name}
		var added debrid.Added
		err := e.debridCall(ctx, wait, "add", func() (err error) {
			added, err = cl.Add(ctx, in)
			return err
		})
		if err != nil {
			return err
		}
		if added.Ready != nil {
			return ready(added.Ready)
		}
		if err := e.o.Jobs.SetDebridRemote(bg, j.ID, added.RemoteID); err != nil {
			return fmt.Errorf("cannot record the item: %w", err)
		}
		src.RemoteID, src.AddedAt = added.RemoteID, time.Now()
		e.log.Info("engine: item added at the debrid service", "job", j.ID, "service", cl.Service())
	}
	var lastState debrid.State
	var lastPct float64 = -1
	for {
		var st debrid.Status
		err := e.debridCall(ctx, wait, "status", func() (err error) {
			st, err = cl.Status(ctx, src.RemoteID, link)
			return err
		})
		if errors.Is(err, debrid.ErrNotFound) {
			_ = e.o.Jobs.SetDebridRemote(bg, j.ID, "") // gone at the service: a retry adds it anew
			src.RemoteID = ""
		}
		if err != nil {
			return err
		}
		switch st.State {
		case debrid.StateReady:
			return ready(st.Files)
		case debrid.StateFailed:
			// Forget the item: a retry of the job adds it anew.
			e.forgetRemote(bg, j.ID, cl, src.RemoteID, link)
			src.RemoteID = ""
			msg := st.Message
			if msg == "" {
				msg = "the item failed"
			}
			return errors.New(msg)
		}
		show(string(st.State), st.Percent)
		if limit := time.Duration(src.UncachedWait) * time.Second; limit > 0 && !src.AddedAt.IsZero() && time.Since(src.AddedAt) >= limit {
			return &uncachedWaitError{limit: limit, service: cl.Service()}
		}
		if st.State == lastState && st.Percent == lastPct {
			wait.unchanged()
		} else {
			wait.changed()
		}
		lastState, lastPct = st.State, st.Percent
		if !wait.sleep(ctx, 0) {
			return ctx.Err()
		}
	}
}

// forgetRemote deletes an item that failed at the service and clears its id.
func (e *Engine) forgetRemote(bg context.Context, id string, cl debrid.Client, remoteID string, link bool) {
	dctx, cancel := context.WithTimeout(bg, 30*time.Second)
	defer cancel()
	if err := cl.Delete(dctx, remoteID, link); err != nil {
		e.log.Warn("engine: cannot delete the failed item at the debrid service", "job", id, "err", err)
	}
	if err := e.o.Jobs.SetDebridRemote(bg, id, ""); err != nil {
		e.log.Warn("engine: cannot forget the failed item", "job", id, "err", err)
	}
}

// uncachedWaitError is the end of the wait a job was allowed at the service for an item that was not
// cached (GONZBD-294).
type uncachedWaitError struct {
	limit   time.Duration
	service debrid.Service
}

func (u *uncachedWaitError) Error() string {
	return fmt.Sprintf("the item was not ready at %s after %s", u.service.Label(), u.limit)
}

// debridMoveOn is what a job does when the item it waits for at the service, which was not cached, is
// still not ready after the limit of its rule or of the default (GONZBD-294): the item is deleted at the
// service and the job takes the next step of the route list behind the debrid_uncached step, which is
// the BitTorrent client, or it fails with the reason when the list has no step that takes it (the
// refuse step, a list that is used up, or a build or an item the client cannot take).
func (e *Engine) debridMoveOn(ctx, bg context.Context, j job.Job, cl debrid.Client, src job.DebridSource, late *uncachedWaitError) {
	e.forgetRemote(bg, j.ID, cl, src.RemoteID, src.Input == job.DebridLink)
	why := late.Error()
	fail := func(detail string) {
		msg := why + ", and " + detail
		e.log.Warn("engine: debrid job waited too long for an uncached item", "job", j.ID, "after", late.limit)
		e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, msg)
	}
	next := ""
	for _, st := range src.After {
		if st == string(debrid.StepTorrent) || st == string(debrid.StepRefuse) {
			next = st
			break
		}
	}
	if next != string(debrid.StepTorrent) {
		fail("no further step of the route list takes it")
		return
	}
	if e.o.Torrent == nil || src.Input == job.DebridLink {
		fail("it cannot be downloaded with the BitTorrent client here")
		return
	}
	ts := job.TorrentSource{Input: job.TorrentMagnet, Magnet: src.Magnet, InfoHash: job.MagnetHash(src.Magnet)}
	var bytes int64
	if src.Input == job.DebridTorrent {
		_, sum, err := torrentmeta.ParseTorrent(src.Torrent, torrentmeta.Limits{})
		if err != nil {
			fail("the torrent file cannot be read: " + err.Error())
			return
		}
		ts = job.TorrentSource{Input: job.TorrentFile, Torrent: src.Torrent, InfoHash: sum.InfoHash}
		for _, f := range sum.Files {
			ts.Files = append(ts.Files, job.TorrentFileInfo{Index: f.Index, Path: f.Path, Size: f.Size})
		}
		bytes = sum.Total
	}
	rt := job.Route{Route: job.RouteTorrent, Cache: string(debrid.CacheNotCached), Code: debrid.ReasonUncachedWaitExpired, Service: late.service.Label(),
		Reason: why + ": downloading it with the BitTorrent client"}
	if old, ok, err := e.o.Jobs.Route(bg, j.ID); err == nil && ok {
		rt.RuleID, rt.RuleName = old.RuleID, old.RuleName
	}
	if err := e.o.Jobs.ConvertDebridToTorrent(bg, j.ID, ts, bytes, rt); err != nil {
		e.log.Error("engine: cannot move the debrid job to the BitTorrent client", "job", j.ID, "err", err)
		fail("it could not be moved to the BitTorrent client: " + err.Error())
		return
	}
	e.log.Info("engine: debrid job moved to the BitTorrent client after the wait limit", "job", j.ID, "after", late.limit)
	if err := e.o.Jobs.Transition(bg, j.ID, job.Queued, ""); err != nil {
		e.log.Warn("engine: cannot requeue the job moved to the BitTorrent client", "job", j.ID, "err", err)
	}
}
