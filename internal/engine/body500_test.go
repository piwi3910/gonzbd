package engine

import (
	"net"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func poolFor(t *testing.T, s *nntptest.Server) *nntp.Pool {
	t.Helper()
	host, port, err := net.SplitHostPort(s.Addr())
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(port)
	p := nntp.NewPool(nntp.Config{Host: host, Port: n, DialTimeout: 2 * time.Second, IOTimeout: 2 * time.Second},
		nntp.PoolOptions{MaxConns: 2, PipelineDepth: 2})
	t.Cleanup(func() { _ = p.Close() })
	return p
}

// run downloads rel from a (and b when given) and returns the usage counts.
func run500(t *testing.T, rel nntptest.Release, a, b *nntptest.Server) (*usage, *replySink) {
	t.Helper()
	v := newEnv(t)
	srv := []dl.Server{{ID: "a", Slots: 4, Fetcher: poolFor(t, a)}}
	if b != nil {
		srv = append(srv, dl.Server{ID: "b", Slots: 4, Priority: 1, Fetcher: poolFor(t, b)})
	}
	v.servers.set(srv...)
	sink := &replySink{}
	j := v.submit("body500", rel)
	v.start(v.engine(func(o *Options) { o.Usage = sink; o.MaxAttempts = 3 }))
	v.waitState(j.ID, wait, job.Completed, job.Failed)
	if got := v.state(j.ID).State; got != job.Completed {
		t.Fatalf("job ended %s", got)
	}
	return &sink.usage, sink
}

// A server that answers 500 to the first BODY of every article: each article
// succeeds on the same server, and nothing is counted as a failure (the tuner
// reads these counters).
// Fails if: a 500 kills the connection or fails the article on the server.
func TestRandom500IsNotAFailure(t *testing.T) {
	rel := smallRelease(4)
	var mu sync.Mutex
	hits := 0
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Error500: func(verb, id string, n int) bool {
		if verb == "BODY" && n == 0 {
			mu.Lock()
			hits++
			mu.Unlock()
			return true
		}
		return false
	}})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	u, sink := run500(t, rel, a, b)
	if hits == 0 {
		t.Fatal("no 500 was served")
	}
	if f := u.count(dl.Failed); f != 0 {
		t.Fatalf("%d failures counted", f)
	}
	if n := totalBodyRequests(b); n != 0 {
		t.Fatalf("second server was asked %d times", n)
	}
	sink.mu.Lock()
	defer sink.mu.Unlock()
	if len(sink.errs) != 0 {
		t.Logf("%d replies reached the sink", len(sink.errs))
	}
}

// A server that answers 500 to every BODY but serves ARTICLE.
// Fails if: the engine does not fall back to ARTICLE, or corrupts the output.
func TestBody500FallsBackToArticle(t *testing.T) {
	rel := smallRelease(4)
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Error500: func(verb, id string, n int) bool { return verb == "BODY" }})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	u, _ := run500(t, rel, a, b)
	if f := u.count(dl.Failed); f != 0 {
		t.Fatalf("%d failures counted", f)
	}
	if a.Stats().Commands["ARTICLE"] == 0 || totalBodyRequests(b) != 0 {
		t.Fatalf("commands %v, second server asked %d times", a.Stats().Commands, totalBodyRequests(b))
	}
}

// A server that answers 500 to BODY and ARTICLE for one article: it is retried
// on that server up to MaxAttempts, counted failed once the retries ran out,
// and the next server supplies it.
func TestBoth500FailsOverAfterMaxAttempts(t *testing.T) {
	rel := smallRelease(4)
	bad := sortedIDs(rel)[1]
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Error500: func(verb, id string, n int) bool { return id == bad }})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	u, _ := run500(t, rel, a, b)
	u.mu.Lock()
	failedA := u.got["a"][dl.Failed]
	u.mu.Unlock()
	if failedA != 1 {
		t.Fatalf("server a failures = %d, want 1 (one article, counted once its retries ran out)", failedA)
	}
	if n := a.Stats().BodyRequests[bad]; n < 3 {
		t.Fatalf("article asked %d times on a, want at least MaxAttempts", n)
	}
	if n := b.Stats().BodyRequests[bad]; n != 1 {
		t.Fatalf("second server asked %d times for the article, want 1", n)
	}
}
