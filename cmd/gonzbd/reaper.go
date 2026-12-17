package main

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// workerReapInterval is how often the supervisor's workers are checked
// against their jobs. A worker is killed when two checks in a row find that its
// job is gone or no longer in a state that wants it.
var workerReapInterval = 15 * time.Second

// jobStore is the part of the job repository the reaper reads.
type jobStore interface {
	Get(ctx context.Context, id string) (job.Job, error)
}

// jobWantsWorker reports whether the job still wants the worker: it exists and
// is in one of the states the worker's task named (any state but a finished one
// when it named none). A store error counts as yes: never kill on doubt.
func jobWantsWorker(ctx context.Context, jobs jobStore, w worker.LiveWorker) bool {
	j, err := jobs.Get(ctx, w.JobID)
	if errors.Is(err, job.ErrNotFound) {
		return false
	}
	if err != nil {
		return true
	}
	if len(w.JobStates) == 0 {
		return j.State != job.Completed && j.State != job.Failed && j.State != job.Cancelled
	}
	return slices.Contains(w.JobStates, string(j.State))
}

// reapWorkers is the safety net behind the cancel and delete paths, which stop
// a job's workers themselves: it kills the process group of any worker whose
// job no longer exists or is not in the stage the worker belongs to, with a
// warning in the log, until ctx ends. stop cancels the job's post-processing
// and direct unpack first, so the stage does not run the worker again.
func reapWorkers(ctx context.Context, sup *worker.Supervisor, jobs jobStore, stop func(jobID string), every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		sup.ReapOrphans(func(w worker.LiveWorker) bool { return jobWantsWorker(ctx, jobs, w) },
			func(w worker.LiveWorker) { stop(w.JobID) })
	}
}
