package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// mergeArticles returns the articles of both releases.
func mergeArticles(a, b nntptest.Release) map[string][]byte {
	out := map[string][]byte{}
	for id, body := range a.Articles {
		out[id] = body
	}
	for id, body := range b.Articles {
		out[id] = body
	}
	return out
}

func idSet(rel nntptest.Release) map[string]bool {
	out := map[string]bool{}
	for id := range rel.Articles {
		out[id] = true
	}
	return out
}

// TestQueueNotBlockedByStalledJob: job A's articles are missing on the fast
// server and only the slow one has them, so A crawls and the fast server's
// connections sit idle. Job B, queued behind A, gets those connections and
// completes while A is still running, although only one job is allowed at a
// time (MaxActiveJobs 1).
// Fails if: the queue waits for the slow job, or B starts without the fast
// server having had idle connections, or the servers' slots are exceeded.
func TestQueueNotBlockedByStalledJob(t *testing.T) {
	v := newEnv(t)
	relA, relB := smallRelease(11), smallRelease(12)
	fast := nntptest.NewServer(t, nntptest.Options{Articles: mergeArticles(relA, relB), Missing: idSet(relA)})
	slow := nntptest.NewServer(t, nntptest.Options{Articles: relA.Articles, Latency: 500 * time.Millisecond})
	v.servers.set(
		dl.Server{ID: "fast", Name: "fast", Slots: 2, Fetcher: newConnFetcher(t, fast.Addr(), 2)},
		dl.Server{ID: "slow", Name: "slow", Slots: 2, Priority: 1, Fetcher: newConnFetcher(t, slow.Addr(), 2)},
	)
	a := v.submit("stalled", relA)
	b := v.submit("behind", relB)
	v.start(v.engine(func(o *Options) {
		o.FailHopeless = func() bool { return false }
		o.IdleSpillAfter = 300 * time.Millisecond
	}))
	d := v.waitState(b.ID, wait, job.Completed, job.Failed)
	if d.State != job.Completed {
		t.Fatalf("job B: %s %q", d.State, d.Explanation)
	}
	if got := v.state(a.ID).State; got != job.Downloading {
		t.Fatalf("job A is %s when B completed, want it still downloading", got)
	}
	if n := fast.Stats().MaxConcurrentConns; n > 2 {
		t.Fatalf("the fast server saw %d connections, ceiling 2", n)
	}
	if n := slow.Stats().MaxConcurrentConns; n > 2 {
		t.Fatalf("the slow server saw %d connections, ceiling 2", n)
	}
	v.waitState(a.ID, wait, job.Completed, job.Failed)
}

// TestHealthyJobKeepsQueueOrder: while a healthy job keeps every connection
// busy the job behind it does not start, and the two never run together.
// Fails if: idle-connection spill starts the next job although no connection
// is idle for long.
func TestHealthyJobKeepsQueueOrder(t *testing.T) {
	v := newEnv(t)
	relA, relB := smallRelease(13), smallRelease(14)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: mergeArticles(relA, relB), Latency: 40 * time.Millisecond})
	v.servers.set(dl.Server{ID: "s", Name: "s", Slots: 2, Fetcher: newConnFetcher(t, srv.Addr(), 2)})
	a := v.submit("first", relA)
	b := v.submit("second", relB)
	v.start(v.engine(func(o *Options) { o.IdleSpillAfter = 300 * time.Millisecond }))
	deadline := time.Now().Add(wait)
	for v.state(b.ID).State != job.Completed {
		if time.Now().After(deadline) {
			t.Fatalf("job B never completed: %s", v.state(b.ID).State)
		}
		// A job whose articles are all fetched leaves its slot while it flushes,
		// so "both downloading" is only wrong while A still has articles to ask for.
		if v.state(b.ID).State == job.Downloading && v.state(a.ID).State == job.Downloading {
			asked := 0
			for id := range relA.Articles {
				asked += srv.Stats().BodyRequests[id]
			}
			if left := len(relA.Articles) - asked; left > 4 {
				t.Fatalf("job B started with %d of A's articles still to fetch although A keeps all connections busy", left)
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestSingleJobKeepsAllConnectionsBusy: a lone job still has every
// connection of its server busy; the cross-job accounting (ranked slots,
// idle tracking) costs it no throughput.
// Fails if: the connection slots are no longer all in use during a download
// of one job, or its time exceeds what the slots allow by a wide margin.
func TestSingleJobKeepsAllConnectionsBusy(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(15)
	const slots, latency = 4, 40 * time.Millisecond
	srv := oneServer(v, t, rel, nntptest.Options{Latency: latency}, slots)
	j := v.submit("solo", rel)
	start := time.Now()
	v.start(v.engine(nil))
	if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
		t.Fatalf("state %s %q", d.State, d.Explanation)
	}
	took := time.Since(start)
	if n := srv.Stats().MaxConcurrentConns; n != slots {
		t.Fatalf("%d connections used, want all %d", n, slots)
	}
	articles := len(sortedIDs(rel))
	ideal := time.Duration((articles+slots-1)/slots) * latency
	if took > ideal+2*time.Second {
		t.Fatalf("took %v for %d articles at %d slots and %v latency (ideal %v)", took, articles, slots, latency, ideal)
	}
}

// TestRankedSlotsServeMostUrgentFirst: when connections are scarce the most
// urgent waiter (the job ahead in the queue) gets a freed unit before the
// ones behind it, and callers of equal rank do not hold each other back.
// Fails if: a freed unit goes to a less urgent waiter while a more urgent one
// waits, or equal ranks block each other.
func TestRankedSlotsServeMostUrgentFirst(t *testing.T) {
	s := newSem(1)
	ctx := context.Background()
	if _, err := s.acquireRank(ctx, 1, 5); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var order []int64
	var wg sync.WaitGroup
	start := func(rank int64) {
		wg.Go(func() {
			if _, err := s.acquireRank(ctx, 1, rank); err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			order = append(order, rank)
			mu.Unlock()
			time.Sleep(10 * time.Millisecond)
			s.release(1)
		})
	}
	start(9)
	time.Sleep(30 * time.Millisecond) // the less urgent waiter is queued first
	start(2)
	start(2)
	time.Sleep(30 * time.Millisecond)
	s.release(1)
	wg.Wait()
	if len(order) != 3 || order[0] != 2 || order[1] != 2 || order[2] != 9 {
		t.Fatalf("service order %v, want [2 2 9]", order)
	}
}
