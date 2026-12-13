package engine

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// Reasons of a ForceRefusal.
const (
	ForceJobFailed    = "job_failed"
	ForceJobFinished  = "job_finished"
	ForceJobPaused    = "job_paused"
	ForceNotReady     = "not_ready"
	ForcePastDownload = "past_download"
	ForceHardFloor    = "disk_hard_floor"
)

// ForceRefusal is why a job cannot be forced to start: Reason is a stable
// machine code, Message the sentence to show.
type ForceRefusal struct {
	Reason  string
	Message string
}

func (e *ForceRefusal) Error() string { return e.Message }

// hardFloor is the free space on the incomplete directory that even a forced
// job leaves alone: a quarter of the configured floor. It is 0 when the floor
// is disabled.
func hardFloor(soft int64) int64 { return soft / 4 }

// IsForced reports whether the job was forced to start and has not finished.
func (e *Engine) IsForced(id string) bool { return e.isForced(id) }

func (e *Engine) isForced(id string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.forced[id]
}

// Force makes the job start downloading now: past the global pause (a
// schedule or a manual pause), past the active-job limit and, for a job
// waiting for space, past the free-space floor down to the hard floor. It
// returns a *ForceRefusal when it cannot: the job failed or finished, is
// paused itself, is not ready or beyond its download, or the disk would
// cross the hard floor. Forcing a job that is already forced succeeds.
func (e *Engine) Force(ctx context.Context, id string) error {
	j, err := e.o.Jobs.Get(ctx, id)
	if err != nil {
		return err
	}
	refuse := func(reason, format string, a ...any) error {
		return &ForceRefusal{Reason: reason, Message: fmt.Sprintf(format, a...)}
	}
	switch j.State {
	case job.Queued, job.Downloading, job.WaitingForSpace:
	case job.Failed:
		return refuse(ForceJobFailed, "the job failed (%s); retry it instead", j.Explanation)
	case job.Completed, job.Cancelled:
		return refuse(ForceJobFinished, "the job is %s", j.State)
	case job.Paused:
		return refuse(ForceJobPaused, "the job is paused; resume it first")
	case job.Submitted, job.FetchingNZB:
		return refuse(ForceNotReady, "the job is still %s", j.State)
	default:
		return refuse(ForcePastDownload, "the job is already %s; downloading is over", j.State)
	}
	e.mu.Lock()
	var live []*jobRun
	for r := range e.runs {
		if r.j.ID == id {
			live = append(live, r)
		}
	}
	e.mu.Unlock()
	if floor := hardFloor(e.o.MinFreeIncomplete); floor > 0 {
		remaining := j.Bytes
		for _, r := range live {
			r.mu.Lock()
			remaining = max(r.bytesAll-r.bytesDone, 0)
			r.mu.Unlock()
		}
		dir := e.o.IncompleteDir
		if free, err := e.space.free(dir); err == nil && free < uint64(floor)+uint64(max(remaining, 0)) {
			return refuse(ForceHardFloor,
				"only %s free on %s; the job needs %s more and %s must stay free",
				storage.FormatBytes(free), dir, storage.FormatBytes(uint64(max(remaining, 0))), storage.FormatBytes(uint64(floor)))
		}
	}
	e.mu.Lock()
	e.forced[id] = true
	e.mu.Unlock()
	for _, r := range live {
		r.force()
	}
	if len(live) == 0 && j.State == job.WaitingForSpace {
		// Nothing runs the job: queue it so the next start takes it.
		if err := e.o.Jobs.Transition(ctx, id, job.Queued, ""); err != nil {
			return err
		}
	}
	return nil
}

// force marks the run forced and wakes workers held by the global pause.
func (r *jobRun) force() {
	r.forced.Store(true)
	r.forceOnce.Do(func() { close(r.forceCh) })
	r.poke()
}

// floor is the free-space floor of IncompleteDir this run honours.
func (r *jobRun) floor() int64 {
	if r.forced.Load() {
		return hardFloor(r.e.o.MinFreeIncomplete)
	}
	return r.e.o.MinFreeIncomplete
}

// needsSpace is how many bytes must be freed on the incomplete directory for
// the run to resume: the shortfall to its floor, or, when a write ran out of
// space or the free space is unknown, what the run still has to download.
func (r *jobRun) needsSpace(remaining int64) int64 {
	floor := r.floor()
	free, err := r.e.space.free(r.e.o.IncompleteDir)
	if err == nil && floor > 0 && free < uint64(floor) {
		return floor - int64(free) //nolint:gosec // free < floor, which is an int64
	}
	if err != nil || r.enospc.Load() {
		return max(remaining, 0)
	}
	return 0
}

// waitResumedFor is waitResumed that a forced run does not wait in. It also
// waits while a schedule rule scoped to the run's category holds it; a forced
// run passes that only when the rule lets Force-priority jobs ignore it.
func (e *Engine) waitResumedFor(ctx context.Context, r *jobRun) error {
	for {
		forced := r.forced.Load()
		e.pauseMu.Lock()
		held := e.paused && !forced
		ch := e.resume
		e.pauseMu.Unlock()
		if !held {
			held = e.heldByCategory(r.catKey, forced)
		}
		if !held {
			return ctx.Err()
		}
		fc := r.forceCh
		if forced {
			fc = nil // already forced: only the category rule holds it
		}
		select {
		case <-ch:
		case <-fc:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Discard stops the job's run and removes its checkpoints, and its incomplete
// directory when deleteData is set, without changing the job's state. It is
// the clean-up half of Cancel, for callers that moved the job to cancelled
// themselves (a bulk cancel does it for many jobs in one transaction).
func (e *Engine) Discard(ctx context.Context, jobID string, deleteData bool) error {
	if jobID == "" || filepath.Base(jobID) != jobID || jobID == "." || jobID == ".." {
		return fmt.Errorf("engine: discard: invalid job id %q", jobID)
	}
	e.mu.Lock()
	h := e.running[jobID]
	delete(e.forced, jobID)
	e.mu.Unlock()
	if h != nil {
		h.cancel(errCancelled)
		select {
		case <-h.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := e.deleteCheckpoints(ctx, jobID); err != nil {
		return err
	}
	if deleteData {
		if err := storage.RemoveJobDir(e.o.IncompleteDir, jobID); err != nil {
			return fmt.Errorf("engine: delete data of %s: %w", jobID, err)
		}
	}
	return nil
}
