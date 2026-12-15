package api

import (
	"bytes"
	"context"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// checkUnwantedOnIntake checks the file names of a new job's NZB against the
// unwanted extension list (GONZBD-176) in the background. The names are read
// from the stored NZB, nothing is downloaded. The same list is checked again
// after extraction (internal/stages).
func (a *API) checkUnwantedOnIntake(j job.Job) {
	if a.settings == nil || a.jobs == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		a.runUnwantedCheck(ctx, j)
	}()
}

// nzbFileNames lists the file names of a stored NZB.
func nzbFileNames(data []byte) []string {
	docs, err := nzb.Open("", bytes.NewReader(data))
	if err != nil {
		return nil
	}
	var names []string
	for _, d := range docs {
		for _, f := range d.Files {
			n := f.Filename
			if n == "" {
				n = f.Subject
			}
			names = append(names, n)
		}
	}
	return names
}

func (a *API) runUnwantedCheck(ctx context.Context, j job.Job) {
	rules, err := a.settings.Unwanted(ctx)
	if err != nil || !rules.Active() {
		return
	}
	data, err := a.jobs.NZB(ctx, j.ID)
	if err != nil || len(data) == 0 {
		return
	}
	name, bad := rules.FirstInNZB(nzbFileNames(data))
	if !bad {
		return
	}
	cur, err := a.jobs.Get(ctx, j.ID)
	if err != nil || (cur.State != job.Queued && cur.State != job.Downloading) {
		return
	}
	why := "unwanted file in the NZB: " + rules.Describe(name)
	if rules.Action == unwanted.ActionFail {
		err = a.jobs.FailReason(ctx, j.ID, job.NewReason(job.ReasonUnwanted).WithDetail(rules.Describe(name)), why)
	} else {
		err = a.jobs.Hold(ctx, j.ID, job.HoldUnwanted, why+"; resume the job to download it anyway")
	}
	if err != nil {
		a.log.Warn("api: acting on an unwanted file in a new job", "job", j.ID, "err", err)
		return
	}
	a.qs.Invalidate()
	a.publish(ctx, j.ID)
	a.log.Info("unwanted extension at intake", "job", j.ID, "action", rules.Action, "reason", why)
}
