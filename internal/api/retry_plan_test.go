package api

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestRetryPlanResponse covers GONZBD-212.
// Fails if the answer of a download retry does not say how many articles are
// kept and how many will download, or that it falls back to a full download;
// if the plan is read after the job is queued (the engine may have started);
// or if a failing plan reader fails the retry.
func TestRetryPlanResponse(t *testing.T) {
	d := newDetailEnv(t)
	type answer struct {
		State job.State
		Retry *struct {
			Mode             string
			ArticlesTotal    int `json:"articles_total"`
			ArticlesKept     int `json:"articles_kept"`
			ArticlesDownload int `json:"articles_download"`
			Text             string
		}
	}
	retry := func(name string, plan func(job.Job) (job.RetryPlan, error)) answer {
		t.Helper()
		j := d.create(t, name, nzbOf(nzbSpec{"a.r00", 10}))
		d.to(t, j.ID, job.Downloading, job.Failed)
		d.plan = func(j job.Job) (job.RetryPlan, error) {
			if j.State != job.Failed {
				t.Errorf("the plan was read when the job was %s, want failed", j.State)
			}
			return plan(j)
		}
		var out answer
		d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{"mode":"download"}`, 202, &out)
		if out.State != job.Queued {
			t.Fatalf("state %s, want queued", out.State)
		}
		return out
	}

	got := retry("resume", func(job.Job) (job.RetryPlan, error) { return job.RetryPlan{Kept: 4120, Total: 4200}, nil })
	if r := got.Retry; r == nil || r.Mode != "resume" || r.ArticlesKept != 4120 || r.ArticlesDownload != 80 || r.ArticlesTotal != 4200 ||
		r.Text != "4120 of 4200 articles are kept; 80 will download." {
		t.Fatalf("resume: %+v", got.Retry)
	}

	got = retry("full", func(job.Job) (job.RetryPlan, error) { return job.RetryPlan{Total: 4200}, nil })
	if r := got.Retry; r == nil || r.Mode != "full" || r.ArticlesKept != 0 || r.ArticlesDownload != 4200 ||
		r.Text != "The earlier files are gone or unusable, so all 4200 articles download again." {
		t.Fatalf("full: %+v", got.Retry)
	}

	// A plan that cannot be read leaves it out; the job is queued all the same.
	d.plan = nil
	j := d.create(t, "noplan", nzbOf(nzbSpec{"a.r00", 10}))
	d.to(t, j.ID, job.Downloading, job.Failed)
	var out answer
	d.json(t, "POST", "/api/v1/jobs/"+j.ID+"/retry", `{"mode":"download"}`, 202, &out)
	if out.State != job.Queued || out.Retry != nil {
		t.Fatalf("no plan: %+v", out)
	}
}
