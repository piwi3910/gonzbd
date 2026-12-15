package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// peakFetcher counts the requests in flight on a server.
type peakFetcher struct {
	inner     *connFetcher
	cur, peak atomic.Int64
}

func (f *peakFetcher) enter() func() {
	n := f.cur.Add(1)
	for {
		p := f.peak.Load()
		if n <= p || f.peak.CompareAndSwap(p, n) {
			break
		}
	}
	return func() { f.cur.Add(-1) }
}

func (f *peakFetcher) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	defer f.enter()()
	return f.inner.Body(ctx, id, dst)
}

func (f *peakFetcher) BodyStream(ctx context.Context, id string, d dl.BodyDecoder) error {
	defer f.enter()()
	return f.inner.BodyStream(ctx, id, d)
}

// TestUserJobsShareServerCeilings: GONZBD-242. The jobs of different users, started in turns with
// different weights, share a server's connection ceiling: together they never use more of it than
// its Slots.
// Fails if: each user's jobs get a ceiling of their own.
func TestUserJobsShareServerCeilings(t *testing.T) {
	v := newEnv(t)
	relA, relB := smallRelease(41), smallRelease(42)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: mergeArticles(relA, relB), Latency: 5 * time.Millisecond})
	pf := &peakFetcher{inner: newConnFetcher(t, srv.Addr(), 6)}
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: 3, Fetcher: pf})
	mk := func(name string, rel nntptest.Release, o int64) job.Job {
		j, err := v.repo.Create(owner.With(context.Background(), owner.Actor{ID: o}), job.NewJob{Name: name, NZB: rel.NZB})
		if err != nil {
			t.Fatal(err)
		}
		v.advance(j.ID, job.Queued)
		return j
	}
	a, b := mk("alice", relA, 1), mk("bob", relB, 2)
	v.start(v.engine(func(o *Options) {
		o.MaxActiveJobs = 2
		o.FairOrder = func() bool { return true }
		o.OwnerWeight = func(id int64) int { return map[int64]int{1: 3, 2: 1}[id] }
	}))
	for _, j := range []job.Job{a, b} {
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("%s: %s %q", j.Name, d.State, d.Explanation)
		}
	}
	if p := pf.peak.Load(); p > 3 || p < 1 {
		t.Errorf("peak of %d requests in flight on a server of 3 slots", p)
	}
}
