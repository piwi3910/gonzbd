package api

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// countingProber answers STAT like fakeProber and counts the articles asked.
type countingProber struct {
	fakeProber
	mu    sync.Mutex
	asked atomic.Int64
}

func (p *countingProber) set(has func(string) bool) {
	p.mu.Lock()
	p.has = has
	p.mu.Unlock()
	p.asked.Store(0)
}

func (p *countingProber) Probe(ctx context.Context, ids []string) ([]bool, error) {
	p.asked.Add(int64(len(ids)))
	p.mu.Lock()
	has := p.has
	p.mu.Unlock()
	f := fakeProber{has: has}
	return f.Probe(ctx, ids)
}

// TestHealthCheckOnIntake: GONZBD-137. With the setting on, a new job is
// checked with the sample rate of the setting using the health check of
// POST /jobs/{id}/healthcheck; a job likely to fail and below the threshold
// is failed early, paused or left alone as the setting says, and nothing runs
// with the setting off.
// Fails if the check runs while the setting is off, the sample rate is
// ignored, a healthy or above-threshold job is touched, or the action is not
// the configured one.
func TestHealthCheckOnIntake(t *testing.T) {
	ctx := context.Background()
	d := newDetailEnv(t)
	// 200 data articles, no recovery blocks: whatever is missing is not repairable.
	nzb := nzbOf(nzbSpec{"a.r00", 200})
	prober := &countingProber{}
	setHas := func(has func(string) bool) {
		prober.set(has)
		d.srv.elig = []dl.Server{{ID: "s0", Name: "Srv", Fetcher: prober}}
		d.srv.snaps = []servers.Snapshot{{ID: "s0", Name: "Srv"}}
	}
	missingUpTo := func(k int) func(string) bool {
		return func(id string) bool {
			var f, n int
			_, _ = fmt.Sscanf(id, "%d-%d@t", &f, &n)
			return n > k
		}
	}
	newJob := func(name string) job.Job {
		t.Helper()
		return d.create(t, name, nzb)
	}
	settle := func(id string, want job.State) job.Job {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			cur, err := d.jobs.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if cur.State == want || time.Now().After(deadline) {
				return cur
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	quiet := func(j job.Job) {
		t.Helper()
		// Wait until the check has run (it probes) or had its chance not to.
		time.Sleep(300 * time.Millisecond)
		if cur, _ := d.jobs.Get(ctx, j.ID); cur.State != job.Queued {
			t.Fatalf("job %s moved to %s: %s", j.Name, cur.State, cur.Explanation)
		}
	}

	setHas(func(string) bool { return false }) // nothing is there
	// Off: the setting's default.
	j := newJob("off")
	d.api.CheckOnIntake(j)
	quiet(j)
	if prober.asked.Load() != 0 {
		t.Fatalf("a check ran with the setting off (%d probes)", prober.asked.Load())
	}

	// On, fail early.
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"health_check_on_intake":true,"incomplete_action":"fail","sample_rate":0.5,"fail_early_threshold":0.9}`, 200, nil)
	j = newJob("fail")
	d.api.CheckOnIntake(j)
	cur := settle(j.ID, job.Failed)
	if cur.State != job.Failed || cur.Explanation == "" || prober.asked.Load() != 100 {
		t.Fatalf("job %s: %s (%d probes, want 100 for 50%% of 200 articles)", cur.State, cur.Explanation, prober.asked.Load())
	}

	// The minimum sample applies to a small rate: 2% of 200 is 4, at least 50.
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"sample_rate":0.02,"incomplete_action":"pause"}`, 200, nil)
	prober.asked.Store(0)
	j = newJob("pause")
	d.api.CheckOnIntake(j)
	if cur = settle(j.ID, job.Paused); cur.State != job.Paused || prober.asked.Load() != 50 {
		t.Fatalf("pause: %s (%d probes, want 50)", cur.State, prober.asked.Load())
	}

	// Download anyway: nothing changes.
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"incomplete_action":"download"}`, 200, nil)
	j = newJob("download")
	d.api.CheckOnIntake(j)
	quiet(j)

	// Above the threshold: 5% missing is not enough to fail a 90% threshold,
	// but is for a 99% one.
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"incomplete_action":"fail","fail_early_threshold":0.9,"sample_rate":1}`, 200, nil)
	setHas(missingUpTo(10))
	j = newJob("mostly there")
	d.api.CheckOnIntake(j)
	quiet(j)
	d.json(t, "PUT", "/api/v1/settings/postprocess", `{"fail_early_threshold":0.99}`, 200, nil)
	j = newJob("mostly there 2")
	d.api.CheckOnIntake(j)
	settle(j.ID, job.Failed)
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.State != job.Failed {
		t.Fatalf("a job below a 99%% threshold stayed %s", cur.State)
	}

	// Healthy: untouched.
	setHas(func(string) bool { return true })
	j = newJob("healthy")
	d.api.CheckOnIntake(j)
	quiet(j)
}
