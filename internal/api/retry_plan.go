package api

import (
	"context"

	"github.com/piwi3910/gonzbd/internal/job"
)

// RetryPlanFunc says what a retry of a failed job would do (see
// engine.Engine.RetryPlan).
type RetryPlanFunc func(ctx context.Context, j job.Job) (job.RetryPlan, error)

// retryPlanDTO is what a retry will do (GONZBD-212): how many of the job's
// articles the earlier run's files keep and how many are fetched again, or
// that the whole job downloads again because nothing can be kept.
type retryPlanDTO struct {
	// Mode is "resume" (some articles are kept) or "full" (the whole job
	// downloads again: the earlier files are gone or do not match their
	// checkpoints).
	Mode string `json:"mode"`
	// ArticlesTotal is every article of the NZB; ArticlesKept are backed by
	// the earlier run and are not fetched; ArticlesDownload are fetched.
	ArticlesTotal    int `json:"articles_total"`
	ArticlesKept     int `json:"articles_kept"`
	ArticlesDownload int `json:"articles_download"`
	// Text says it in a sentence, for a toast.
	Text string `json:"text"`
}

func toRetryPlanDTO(p job.RetryPlan) *retryPlanDTO {
	d := &retryPlanDTO{Mode: "resume", ArticlesTotal: p.Total, ArticlesKept: p.Kept, ArticlesDownload: p.Download(), Text: p.Text()}
	if p.Full() {
		d.Mode = "full"
	}
	return d
}

// retryResponse is the answer of POST /api/v1/jobs/{id}/retry with mode
// download: the job, and what the retry does. Retry is absent when the plan
// could not be read; the job is queued all the same.
type retryResponse struct {
	jobDTO
	Retry *retryPlanDTO `json:"retry,omitempty"`
}

// planRetry reads the plan of a retry of j, before the job is queued; nil when
// there is no planner or it fails (a retry never waits on its own report).
func (a *API) planRetry(ctx context.Context, j job.Job) *retryPlanDTO {
	if a.retryPlan == nil {
		return nil
	}
	p, err := a.retryPlan(ctx, j)
	if err != nil {
		a.log.Warn("api: reading the retry plan", "job", j.ID, "err", err)
		return nil
	}
	return toRetryPlanDTO(p)
}
