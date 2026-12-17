package engine

import (
	"context"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// closedOnce fails its first few fetches the way a replaced connection pool
// does, then serves from the real fetcher.
type closedOnce struct {
	dl.Fetcher
	left atomic.Int64
}

func (c *closedOnce) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	if c.left.Add(-1) >= 0 {
		return dst, nntp.ErrPoolClosed
	}
	return c.Fetcher.Body(ctx, id, dst)
}

type countSink struct{ failed atomic.Int64 }

func (c *countSink) Record(_ string, _ int64, o dl.Outcome) {
	if o == dl.Failed {
		c.failed.Add(1)
	}
}

// TestPoolClosedIsNotAFailedArticle fails if an article interrupted because
// the server's pool was replaced is counted as a failure of the server: that
// fed the tuner a 95 % error rate and backed the server off.
func TestPoolClosedIsNotAFailedArticle(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(5)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	f := &closedOnce{Fetcher: newConnFetcher(t, srv.Addr(), 2)}
	f.left.Store(40)
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: 2, Fetcher: f})
	sink := &countSink{}
	j := v.submit("Replaced Pool", rel)
	v.start(v.engine(func(o *Options) { o.Usage = sink }))

	if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	if n := sink.failed.Load(); n != 0 {
		t.Fatalf("%d articles counted failed after the pool was replaced, want 0", n)
	}
}

// TestPipelineResetsAreNotServerFailures fails if a server that resets the
// connection whenever it has more than one request outstanding gets counted as
// failing: the job must complete with no failed article, no server marked
// down (consecutive failures), and the pool must have fallen back to depth 1.
func TestPipelineResetsAreNotServerFailures(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(5)
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, NoPipelining: true})
	host, ps, _ := net.SplitHostPort(srv.Addr())
	port, _ := strconv.Atoi(ps)
	pool := nntp.NewPool(nntp.Config{Host: host, Port: port, DialTimeout: 2 * time.Second, IOTimeout: 5 * time.Second},
		nntp.PoolOptions{MaxConns: 2, PipelineDepth: 8})
	t.Cleanup(func() { _ = pool.Close() })
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: 16, Fetcher: pool})
	sink := &countSink{}
	j := v.submit("Resets", rel)
	eng := v.engine(func(o *Options) { o.Usage = sink })
	v.start(eng)

	if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	if n := sink.failed.Load(); n != 0 {
		t.Fatalf("%d articles counted failed, want 0", n)
	}
	if h := eng.ServerHealth(); len(h) != 0 {
		t.Fatalf("server health = %+v, want no server down or failing", h)
	}
	st := pool.Stats()
	if st.PipelineDepth != 1 || st.PipelineReason == "" || st.PipelineConfigured != 8 {
		t.Fatalf("pipeline: depth %d of %d, reason %q; want 1 of 8 with evidence", st.PipelineDepth, st.PipelineConfigured, st.PipelineReason)
	}
	if st.Errors != 0 {
		t.Fatalf("pool counted %d errors, want 0 (the tuner reads them)", st.Errors)
	}
}

// TestServerEditMidDownloadIsNoFailure fails if rebuilding a server's fetcher
// (what editing its pipeline depth does: a new endpoint set, the old one
// closed) while pipelined requests are in flight at depth 8 leaves a trace: an
// endpoint reported down, the server marked down or failing, a failed article,
// or an error counted for the tuner. The cut-off articles go back to the queue
// and the job completes.
func TestServerEditMidDownloadIsNoFailure(t *testing.T) {
	v := newEnv(t)
	rel := nntptest.GenerateRelease(9, nntptest.ReleaseSpec{
		Name: "big", ArticleSize: 20_000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 20_000 * 400}},
	})
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 3 * time.Millisecond})
	host, ps, _ := net.SplitHostPort(srv.Addr())
	port, _ := strconv.Atoi(ps)
	var downs atomic.Int32
	build := func() *nntp.EndpointSet {
		set := nntp.NewEndpointSet(nntp.EndpointOptions{
			Base:      nntp.Config{DialTimeout: 2 * time.Second, IOTimeout: 5 * time.Second},
			Endpoints: []nntp.Endpoint{{ID: "a", Host: host, Port: port}, {ID: "b", Host: host, Port: port}},
			MaxConns:  4, PipelineDepth: 8,
			OnEvent: func(ev nntp.EndpointEvent) {
				if ev.Down {
					downs.Add(1)
				}
			},
		})
		t.Cleanup(func() { _ = set.Close() })
		return set
	}
	old := build()
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: 32, Fetcher: old})
	sink := &countSink{}
	j := v.submit("Edited", rel)
	eng := v.engine(func(o *Options) { o.Usage = sink })
	v.start(eng)

	time.Sleep(150 * time.Millisecond)
	fresh := build()
	v.servers.set(dl.Server{ID: "s1", Name: "s1", Slots: 32, Fetcher: fresh})
	_ = old.Close() // the rebuild closes the sockets under the requests in flight

	if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	if downs.Load() != 0 {
		t.Fatalf("%d endpoint down events after the edit", downs.Load())
	}
	if h := eng.ServerHealth(); len(h) != 0 {
		t.Fatalf("server health = %+v, want none down or failing", h)
	}
	if n := sink.failed.Load(); n != 0 {
		t.Fatalf("%d articles counted failed", n)
	}
	for _, e := range []*nntp.EndpointSet{old, fresh} {
		if n := e.Stats().Errors; n != 0 {
			t.Fatalf("a pool counted %d errors for the tuner, want 0", n)
		}
	}
}
