package sabapi

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestRetryPlanResponseSAB covers GONZBD-212 for mode=retry: the answer keeps
// status and nzo_id and adds a "retry" object saying how many articles are kept
// and how many download, or that the whole job downloads again.
func TestRetryPlanResponseSAB(t *testing.T) {
	h := newHarness(t)
	type reply struct {
		Status bool
		NzoID  string `json:"nzo_id"`
		Retry  *struct {
			Mode             string
			ArticlesKept     int    `json:"articles_kept"`
			ArticlesDownload int    `json:"articles_download"`
			ArticlesTotal    int    `json:"articles_total"`
			Text             string `json:"text"`
		}
	}
	h.plan = func(j job.Job) (job.RetryPlan, error) {
		if j.State != job.Failed {
			t.Errorf("the plan was read when the job was %s, want failed", j.State)
		}
		return job.RetryPlan{Kept: 90, Total: 100}, nil
	}
	a := h.mkJob("retry-plan", "tv", job.Failed)
	got := decode[reply](t, h.call(vals("mode", "retry", "value", nzoID(a.ID))))
	if !got.Status || got.NzoID != nzoID(a.ID) || got.Retry == nil || got.Retry.Mode != "resume" || got.Retry.ArticlesKept != 90 ||
		got.Retry.ArticlesDownload != 10 || got.Retry.ArticlesTotal != 100 || got.Retry.Text != "90 of 100 articles are kept; 10 will download." {
		t.Fatalf("resume: %+v", got)
	}

	h.plan = func(job.Job) (job.RetryPlan, error) { return job.RetryPlan{Total: 100}, nil }
	b := h.mkJob("retry-full", "tv", job.Failed)
	got = decode[reply](t, h.call(vals("mode", "retry", "value", nzoID(b.ID))))
	if got.Retry == nil || got.Retry.Mode != "full" || got.Retry.ArticlesDownload != 100 {
		t.Fatalf("full: %+v", got)
	}

	h.plan = nil
	c := h.mkJob("retry-noplan", "tv", job.Failed)
	got = decode[reply](t, h.call(vals("mode", "retry", "value", nzoID(c.ID))))
	if !got.Status || got.Retry != nil {
		t.Fatalf("no plan: %+v", got)
	}
}
