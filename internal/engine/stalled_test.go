package engine

import (
	"context"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// hangAll is a fetcher whose articles never arrive: the request hangs until the
// run is cancelled, as a server that stopped answering would.
type hangAll struct{ dl.Fetcher }

func (hangAll) Body(ctx context.Context, _ string, dst []byte) ([]byte, error) {
	<-ctx.Done()
	return dst, ctx.Err()
}

// TestStalledJobsDoNotCountAgainstSetting: with one job at a time, three jobs
// whose articles never arrive stall (no connection used for IdleSpillAfter) and
// stop counting, so a fourth, healthy job still starts and completes while the
// stalled ones are running.
// Fails if: stalled jobs keep occupying the setting's slot and the queue waits.
func TestStalledJobsDoNotCountAgainstSetting(t *testing.T) {
	v := newEnv(t)
	rels := []nntptest.Release{smallRelease(21), smallRelease(22), smallRelease(23)}
	healthy := smallRelease(24)
	// The healthy server has only the healthy job's articles; the stalled jobs'
	// articles are answered "missing" there and then hang on the other server,
	// which holds that server's connections but nothing of the healthy one.
	good := nntptest.NewServer(t, nntptest.Options{Articles: healthy.Articles})
	hung := nntptest.NewServer(t, nntptest.Options{})
	v.servers.set(
		dl.Server{ID: "good", Name: "good", Slots: 2, Fetcher: newConnFetcher(t, good.Addr(), 2)},
		dl.Server{ID: "hung", Name: "hung", Slots: 2, Priority: 1, Fetcher: hangAll{newConnFetcher(t, hung.Addr(), 2)}},
	)
	var stalled []job.Job
	for i, r := range rels {
		stalled = append(stalled, v.submit("stalled"+string(rune('a'+i)), r))
	}
	d := v.submit("healthy", healthy)
	eng := v.engine(func(o *Options) {
		o.MaxJobs = func() int { return 1 }
		o.IdleSpillAfter = 300 * time.Millisecond
	})
	eng.noSpill = true // only the stalled-job count may start the healthy job
	v.start(eng)
	if got := v.waitState(d.ID, wait, job.Completed, job.Failed); got.State != job.Completed {
		t.Fatalf("healthy job: %s %q", got.State, got.Explanation)
	}
	for _, j := range stalled {
		if s := v.state(j.ID).State; s != job.Downloading {
			t.Fatalf("stalled job %s is %s, want downloading", j.Name, s)
		}
	}
}

// TestSettingTwoKeepsTwoProductiveJobs: with two jobs at once and healthy jobs
// that keep every connection busy, two run together and a third waits for one
// of them to finish.
// Fails if: fewer than two run together, or a third starts while both are busy.
func TestSettingTwoKeepsTwoProductiveJobs(t *testing.T) {
	v := newEnv(t)
	rels := []nntptest.Release{smallRelease(31), smallRelease(32), smallRelease(33)}
	arts := map[string][]byte{}
	for _, r := range rels {
		for id, b := range r.Articles {
			arts[id] = b
		}
	}
	srv := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 40 * time.Millisecond})
	v.servers.set(dl.Server{ID: "s", Name: "s", Slots: 4, Fetcher: newConnFetcher(t, srv.Addr(), 4)})
	var js []job.Job
	for i, r := range rels {
		js = append(js, v.submit("j"+string(rune('a'+i)), r))
	}
	e := v.engine(func(o *Options) {
		o.MaxJobs = func() int { return 2 }
		o.IdleSpillAfter = 300 * time.Millisecond
	})
	v.start(e)
	maxTogether, deadline := 0, time.Now().Add(wait)
	for v.state(js[2].ID).State != job.Completed {
		if time.Now().After(deadline) {
			t.Fatal("jobs did not finish")
		}
		// A job whose fetching is over has released its place (it only
		// flushes and hands off) and may still be downloading by state.
		n := 0
		e.mu.Lock()
		for _, h := range e.running {
			if !h.released.Load() {
				n++
			}
		}
		e.mu.Unlock()
		maxTogether = max(maxTogether, n)
		if n > 2 {
			t.Fatalf("%d jobs fetching with a setting of 2", n)
		}
		time.Sleep(5 * time.Millisecond)
	}
	if maxTogether != 2 {
		t.Fatalf("at most %d jobs ran together, want 2", maxTogether)
	}
}
