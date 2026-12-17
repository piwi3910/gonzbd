package engine

import (
	"context"
	"sync/atomic"
	"testing"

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
