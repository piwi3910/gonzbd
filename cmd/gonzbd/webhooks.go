package main

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/integrations"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// jobInfo describes j for a webhook payload. details adds what a finished
// job has: where its output is, how long it took and whether PAR2 repaired it.
func jobInfo(ctx context.Context, jobs *job.Repo, completeDir string, j job.Job, details bool) notify.JobInfo {
	info := notify.JobInfo{ID: j.ID, Name: j.Name, Category: j.Category, State: string(j.State), Bytes: j.Bytes}
	if !details {
		return info
	}
	if j.State == job.Completed {
		info.OutputPath = filepath.Join(completeDir, j.OutputDir, storage.SafeName(j.Name, j.ID))
	}
	if d, err := jobs.HistoryDetails(ctx, map[string]job.State{j.ID: j.State}); err == nil {
		info.Repaired = d[j.ID].Repaired
		info.TookSeconds = d[j.ID].DownloadSeconds + d[j.ID].PostprocessSeconds
	}
	return info
}

// jobLookup is notify.Options.Job: the job an event is about.
func jobLookup(jobs *job.Repo, completeDir string) func(context.Context, string) (notify.JobInfo, bool) {
	return func(ctx context.Context, id string) (notify.JobInfo, bool) {
		j, err := jobs.Get(ctx, id)
		if err != nil {
			return notify.JobInfo{}, false
		}
		return jobInfo(ctx, jobs, completeDir, j, true), true
	}
}

// newJobAge is how recent a job must be for its first sighting to count as
// "added"; it keeps a restart from announcing the whole queue.
const newJobAge = 30 * time.Second

// seenCap bounds the ids remembered for job.added.
const seenCap = 4096

// jobAddedObserver is a job.Repo.OnChange listener that tells the channels and
// the integrations about each new job once. It does no I/O of its own.
func jobAddedObserver(d *notify.Dispatcher, ints *integrations.Runner) func(job.Job) {
	var mu sync.Mutex
	seen := map[string]struct{}{}
	return func(j job.Job) {
		mu.Lock()
		_, dup := seen[j.ID]
		if len(seen) >= seenCap {
			clear(seen)
		}
		seen[j.ID] = struct{}{}
		mu.Unlock()
		if dup || time.Since(j.CreatedAt) > newJobAge {
			return
		}
		info := notify.JobInfo{ID: j.ID, Name: j.Name, Category: j.Category, State: string(j.State), Bytes: j.Bytes}
		d.JobAdded(info)
		ints.JobAdded(info)
	}
}
