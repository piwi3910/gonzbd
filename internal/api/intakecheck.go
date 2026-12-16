package api

import (
	"context"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/jobview"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// Bounds of the health check on intake: how many checks run at once and how
// many may wait. Beyond that a job is simply not checked (it downloads as
// before); an indexer that adds hundreds of jobs at once must not pile up
// probes against the servers.
const (
	intakeChecksAtOnce  = 2
	intakeChecksWaiting = 64
)

// CheckOnIntake is called for every job recorded with its NZB. When the
// "health check on intake" setting is on it runs the health check of
// POST /jobs/{id}/healthcheck in the background with the sample rate of the
// setting, and acts on a job that looks incomplete as the setting says:
// fail it early (so the tool that added them can pick another release), pause it,
// or leave it. It returns at once.
//
// The job is queued while the check runs and may already download; the
// outcome applies to it wherever it is by then.
func (a *API) CheckOnIntake(j job.Job) {
	a.checkUnwantedOnIntake(j) // GONZBD-176: the NZB's file names against the extension list
	if a.detail == nil || (a.settings == nil && a.forecasts == nil) {
		return
	}
	if a.checkWaiting.Add(1) > intakeChecksWaiting {
		a.checkWaiting.Add(-1)
		a.log.Warn("api: health check on intake skipped, too many waiting", "job", j.ID)
		return
	}
	go func() {
		defer a.checkWaiting.Add(-1)
		a.checkSlots <- struct{}{}
		defer func() { <-a.checkSlots }()
		ctx, cancel := context.WithTimeout(context.Background(), 2*jobview.HealthDeadline)
		defer cancel()
		a.runIntakeCheck(ctx, j)
	}()
}

func (a *API) runIntakeCheck(ctx context.Context, j job.Job) {
	var p settings.PostProcess
	var err error
	if a.settings != nil {
		p, err = a.settings.PostProcess(ctx, a.directUnpackDefault)
	}
	acting := err == nil && a.settings != nil && p.HealthCheckOnIntake
	if !acting && a.forecasts == nil {
		return
	}
	// A forecast is made for every job (GONZBD-203). With the health check on
	// intake on, the forecast uses the check's own sample, taken once. With it
	// off, no server is asked: the forecast rests on the NZB's age, its PAR2
	// blocks and the measured rates of the servers.
	spec := jobview.SampleSpec{NoProbe: true}
	if acting {
		spec = jobview.SampleSpec{Rate: p.SampleRate, Min: p.SampleMin}
	}
	hc, err := a.detail.HealthcheckSample(ctx, j, spec)
	if err != nil {
		if acting {
			a.log.Warn("api: health check on intake failed", "job", j.ID, "err", err)
		}
		return
	}
	a.recordForecast(ctx, j.ID, hc, !acting)
	if !acting || !looksIncomplete(hc, p) {
		return
	}
	why := fmt.Sprintf("health check before download: %s about %.0f%% of the articles exist on the servers",
		hc.Detail, 100*complete(hc))
	switch p.IncompleteAction {
	case settings.ActionFail:
		a.moveJob(ctx, j.ID, job.Failed, why, job.NewReason(job.ReasonHealthCheck, "percent", int(100*complete(hc)+0.5)))
	case settings.ActionPause:
		a.holdJob(ctx, j.ID, why)
	}
}

// looksIncomplete says the check found the job below what its PAR2 blocks
// can repair and under the fail early threshold.
func looksIncomplete(hc jobview.Healthcheck, p settings.PostProcess) bool {
	return hc.Verdict == jobview.VerdictLikelyFail && hc.PredictedCompleteness != nil && *hc.PredictedCompleteness < p.FailEarlyThreshold
}

func complete(hc jobview.Healthcheck) float64 {
	if hc.PredictedCompleteness == nil {
		return 0
	}
	return *hc.PredictedCompleteness
}

// holdJob holds a job the health check found incomplete, so the user sees why and is told
// (GONZBD-256); a job that has moved on is left alone.
func (a *API) holdJob(ctx context.Context, id, why string) {
	cur, err := a.jobs.Get(ctx, id)
	if err != nil || (cur.State != job.Queued && cur.State != job.Downloading) {
		return
	}
	if err := a.jobs.Hold(ctx, id, job.HoldHealth, why); err != nil {
		a.log.Warn("api: holding a job after its health check", "job", id, "err", err)
		return
	}
	a.publish(ctx, id)
	a.log.Info("health check on intake", "job", id, "action", string(job.Paused), "reason", why, "at", time.Now().UTC().Format(time.RFC3339))
}

// moveJob moves a job that is still waiting or downloading; one that has
// moved on is left alone.
func (a *API) moveJob(ctx context.Context, id string, to job.State, why string, reason job.Reason) {
	cur, err := a.jobs.Get(ctx, id)
	if err != nil || (cur.State != job.Queued && cur.State != job.Downloading) {
		return
	}
	if to == job.Failed {
		err = a.jobs.FailReason(ctx, id, reason, why)
	} else {
		err = a.jobs.Transition(ctx, id, to, why)
	}
	if err != nil {
		a.log.Warn("api: acting on the health check of a job", "job", id, "to", to, "err", err)
		return
	}
	a.publish(ctx, id)
	a.log.Info("health check on intake", "job", id, "action", string(to), "reason", why, "at", time.Now().UTC().Format(time.RFC3339))
}
