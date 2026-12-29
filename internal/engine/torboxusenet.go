package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
)

// The TorBox Usenet route (GONZBD-296). A category can hand an NZB to TorBox's Usenet downloader
// instead of, or after, the user's own servers. The job stays one job of kind nzb with one queue
// entry and one history entry; what changes is where its files come from.
//
//   - always: the job's first run sends the NZB to TorBox. The own servers are never asked.
//   - fallback: the job runs on the own servers as always. When it would fail with articles missing on
//     every own server (the reasons in torboxFallbackReason), failJob does not fail it: it records the
//     route and puts the job back in the queue in one transaction, so the job is never failed in
//     between and a client polling the SABnzbd API sees one job that keeps downloading. The same
//     happens at the start of a job when no Usenet server is available at all.
//
// The second run follows the debrid job's discipline (see debrid.go): the item's id is recorded
// durably before the first poll, so a restart resumes polling instead of adding the NZB again; the
// files come over HTTPS through httpdl into the job's own incomplete folder, one after the other, the
// number done recorded durably; an address is asked for right before its file; and when all are in
// place the normal pipeline (verify, repair, extract, publish) takes over. The item at TorBox is
// deleted when the job is published or cancelled (debrid.UsenetCleaner), never before.
//
// The files of the failed own attempt are removed from the job's folder before the NZB is sent: they
// are the job's own, they cannot be completed, and TorBox's files must not land on top of them. The
// record of what the own servers lacked stays on the job.

// TorboxPolicy is how a job's category uses TorBox Usenet.
type TorboxPolicy struct {
	// Mode is job.TorboxOff, TorboxFallback or TorboxAlways ("" is off).
	Mode string
	// AccountID is the TorBox account that fetches the NZB; "" when there is none.
	AccountID string
}

// torboxFallbackReason says whether a failure is "articles missing on every own server".
func torboxFallbackReason(c job.ReasonCode) bool {
	switch c {
	case job.ReasonArticlesMissing, job.ReasonCannotComplete, job.ReasonPastRetention:
		return true
	}
	return false
}

// torboxFallback takes over a job that is about to fail because the own servers lack articles, when
// its category's route is fallback. It reports whether it did; false leaves the failure to the caller.
func (e *Engine) torboxFallback(ctx context.Context, id string, reason job.Reason, why string) bool {
	if e.o.TorboxUsenet == nil || e.o.Debrid == nil || e.o.HTTP == nil || !torboxFallbackReason(reason.Code) {
		return false
	}
	j, err := e.o.Jobs.Get(ctx, id)
	if err != nil || !j.Kind.OrNZB().Usenet() {
		return false
	}
	if _, err := e.o.Jobs.TorboxRoute(ctx, id); !errors.Is(err, job.ErrNoTorboxRoute) {
		return false // TorBox was tried already (or the record cannot be read): fail as before
	}
	pol := e.o.TorboxUsenet(ctx, j)
	if pol.Mode != job.TorboxFallback || pol.AccountID == "" {
		return false
	}
	started, err := e.o.Jobs.StartTorbox(ctx, id, pol.AccountID, job.TorboxFallback, why, reason.Code, true)
	if err != nil || !started {
		if err != nil {
			e.log.Warn("engine: cannot hand the job to TorBox Usenet", "job", id, "err", err)
		}
		return false
	}
	e.log.Info("engine: own servers cannot complete the job, TorBox Usenet takes over", "job", id, "reason", string(reason.Code))
	if e.o.OnTorboxFallback != nil {
		e.o.OnTorboxFallback(id)
	}
	e.Wake()
	return true
}

// torboxRun runs the job through TorBox when its route says so, and reports whether it did (the job
// is then done as far as the caller is concerned). Without a route yet it decides: always, or fallback
// with no Usenet server available, starts one.
func (e *Engine) torboxRun(ctx, bg context.Context, j job.Job) bool {
	if e.o.Debrid == nil || e.o.HTTP == nil || e.o.TorboxUsenet == nil {
		return false
	}
	tr, err := e.o.Jobs.TorboxRoute(ctx, j.ID)
	switch {
	case err == nil:
	case errors.Is(err, job.ErrNoTorboxRoute):
		pol := e.o.TorboxUsenet(ctx, j)
		ownFailure := ""
		switch {
		case pol.Mode == job.TorboxAlways:
		case pol.Mode == job.TorboxFallback && len(e.eligible()) == 0:
			ownFailure = "no Usenet server is available"
		default:
			return false
		}
		if pol.AccountID == "" {
			if pol.Mode == job.TorboxAlways {
				e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, "the category sends NZBs to TorBox Usenet but has no TorBox account; add one under Settings, Debrid accounts")
				return true
			}
			return false
		}
		if _, err := e.o.Jobs.StartTorbox(bg, j.ID, pol.AccountID, pol.Mode, ownFailure, "", false); err != nil {
			if ctx.Err() == nil {
				e.log.Warn("engine: cannot record the TorBox Usenet route", "job", j.ID, "err", err)
			}
			return false
		}
		if tr, err = e.o.Jobs.TorboxRoute(ctx, j.ID); err != nil {
			return false
		}
	default:
		if ctx.Err() == nil {
			e.log.Warn("engine: cannot read the TorBox Usenet route", "job", j.ID, "err", err)
		}
		return false
	}
	e.runTorbox(ctx, bg, j, tr)
	return true
}

func torboxFailMsg(tr job.TorboxRoute, err error) string {
	var msg string
	switch {
	case errors.Is(err, debrid.ErrAuth):
		msg = "TorBox refused the API token; check the account under Settings, Debrid accounts"
	case errors.Is(err, debrid.ErrNotFound):
		msg = "TorBox does not know the NZB any more"
	default:
		msg = "TorBox Usenet: " + err.Error()
	}
	if tr.OwnFailure != "" {
		msg += " (own servers: " + tr.OwnFailure + ")"
	}
	return msg
}

// runTorbox sends the job's NZB to TorBox, waits for it and downloads its files.
func (e *Engine) runTorbox(ctx, bg context.Context, j job.Job, tr job.TorboxRoute) {
	fail := func(err error, msg string) {
		switch {
		case ctx.Err() != nil:
			e.interrupted(ctx, bg, j.ID)
		default:
			e.log.Warn("engine: TorBox Usenet attempt failed", "job", j.ID, "err", err)
			e.failJob(bg, j.ID, job.Reason{Code: job.ReasonDownloadFailed}, msg)
		}
	}
	cl, err := e.o.Debrid.Usenet(ctx, tr.AccountID)
	if err != nil {
		switch {
		case errors.Is(err, debrid.ErrAccountNotFound):
			fail(err, "the TorBox account of this job was removed; add it again and retry the job")
		case errors.Is(err, debrid.ErrNoUsenet):
			fail(err, "the account of this job is not a TorBox account; TorBox is the only service with a Usenet downloader")
		default:
			fail(err, "cannot start download: "+err.Error())
		}
		return
	}
	r, forced := e.newPlainRun(ctx, j)
	wait := newDebridWait(e.o.DebridPoll)

	if len(tr.Files) == 0 {
		if err := e.torboxAwait(ctx, bg, j, cl, &tr, wait, r); err != nil {
			fail(err, torboxFailMsg(tr, err))
			return
		}
	}
	files := tr.Files

	var total, before int64
	for i, f := range files {
		total += f.Size
		if i < tr.FileIdx {
			before += f.Size
		}
	}
	var speed float64
	var lastB int64
	lastT := time.Now()
	for idx := tr.FileIdx; idx < len(files); idx++ {
		f := files[idx]
		var addr string
		err := e.debridCall(ctx, wait, "address", func() (err error) {
			addr, err = cl.UsenetResolve(ctx, tr.RemoteID, f)
			return err
		})
		if err != nil {
			fail(err, torboxFailMsg(tr, err))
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
				e.log.Warn("engine: TorBox file download failed", "job", j.ID, "err", fe)
				e.failJob(bg, j.ID, job.Reason{Code: fe.Reason}, fe.Msg)
			case ctx.Err() != nil:
				e.interrupted(ctx, bg, j.ID)
			default:
				e.log.Error("engine: TorBox file download failed", "job", j.ID, "err", err)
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
		if err := e.o.Jobs.SetTorboxFileIdx(bg, j.ID, idx+1); err != nil {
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

// discardOwnAttempt removes what the failed own-server attempt left in the job's folder: the partial
// files and their checkpoints. They belong to this job alone. Nothing else is touched.
func (e *Engine) discardOwnAttempt(ctx context.Context, id string) error {
	if err := e.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM download_files WHERE job_id = ?`, id)
		return err
	}); err != nil {
		return err
	}
	return e.removeJobDir(id)
}

// torboxAwait adds the NZB at TorBox when it is not there yet and polls the item until its files are
// ready, recording each step. A failure at TorBox forgets the item (a retry adds it again) and
// returns the reason as an error.
func (e *Engine) torboxAwait(ctx, bg context.Context, j job.Job, cl debrid.UsenetClient, tr *job.TorboxRoute, wait *debridWait, r *jobRun) error {
	show := func(remote string, pct float64) {
		r.lastClaim.Store(time.Now().UnixNano())
		r.publish(Progress{JobID: j.ID, Stage: "download", BytesTotal: j.Bytes, Remote: remote, RemotePercent: pct})
		if err := e.o.Jobs.SetTorboxProgress(bg, j.ID, remote, pct); err != nil {
			e.log.Warn("engine: cannot record TorBox's progress", "job", j.ID, "err", err)
		}
	}
	if tr.RemoteID == "" {
		show("queued", 0)
		nzb, err := e.o.Jobs.NZB(ctx, j.ID)
		if err != nil {
			return fmt.Errorf("cannot read the NZB: %w", err)
		}
		if len(nzb) == 0 {
			return errors.New("the job has no NZB")
		}
		if err := e.discardOwnAttempt(bg, j.ID); err != nil {
			return fmt.Errorf("cannot clear the files of the earlier attempt: %w", err)
		}
		var id string
		err = e.debridCall(ctx, wait, "add", func() (err error) {
			id, err = cl.UsenetAdd(ctx, nzb, j.Name)
			return err
		})
		if err != nil {
			return err
		}
		if err := e.o.Jobs.SetTorboxRemote(bg, j.ID, id); err != nil {
			return fmt.Errorf("cannot record the item: %w", err)
		}
		tr.RemoteID = id
		e.log.Info("engine: NZB added at TorBox Usenet", "job", j.ID)
	}
	var lastState debrid.State
	var lastPct float64 = -1
	for {
		var st debrid.Status
		err := e.debridCall(ctx, wait, "status", func() (err error) {
			st, err = cl.UsenetStatus(ctx, tr.RemoteID)
			return err
		})
		if errors.Is(err, debrid.ErrNotFound) {
			_ = e.o.Jobs.SetTorboxRemote(bg, j.ID, "") // gone at TorBox: a retry adds it anew
			tr.RemoteID = ""
		}
		if err != nil {
			return err
		}
		switch st.State {
		case debrid.StateReady:
			if len(st.Files) == 0 {
				return errors.New("TorBox returned no files")
			}
			show("ready", 100)
			if err := e.o.Jobs.SetTorboxFiles(bg, j.ID, st.Files); err != nil {
				return fmt.Errorf("cannot record the files: %w", err)
			}
			tr.Files = st.Files
			return nil
		case debrid.StateFailed:
			e.forgetTorbox(bg, j.ID, cl, tr.RemoteID)
			tr.RemoteID = ""
			msg := st.Message
			if msg == "" {
				msg = "the item failed"
			}
			return errors.New(msg)
		}
		show(string(st.State), st.Percent)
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

// forgetTorbox deletes an item that failed at TorBox and clears its id.
func (e *Engine) forgetTorbox(bg context.Context, id string, cl debrid.UsenetClient, remoteID string) {
	dctx, cancel := context.WithTimeout(bg, 30*time.Second)
	defer cancel()
	if err := cl.UsenetDelete(dctx, remoteID); err != nil {
		e.log.Warn("engine: cannot delete the failed item at TorBox", "job", id, "err", err)
	}
	if err := e.o.Jobs.SetTorboxRemote(bg, id, ""); err != nil {
		e.log.Warn("engine: cannot forget the failed item", "job", id, "err", err)
	}
}
