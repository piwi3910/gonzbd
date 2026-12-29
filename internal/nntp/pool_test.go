package nntp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
)

// testArticles returns n distinct articles and their ids in a stable order.
func testArticles(n int) (map[string][]byte, []string) {
	rel := nntptest.GenerateRelease(7, nntptest.ReleaseSpec{
		Name: "pool", ArticleSize: 3000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 3000 * n}},
	})
	ids := make([]string, 0, len(rel.Articles))
	for id := range rel.Articles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return rel.Articles, ids
}

// fetchAll fetches total articles (ids cycled) with the given concurrency,
// retrying transient errors as the engine would, and verifies each body.
func fetchAll(t testing.TB, p *Pool, arts map[string][]byte, ids []string, total, workers int) {
	t.Helper()
	jobs := make(chan string)
	var wg sync.WaitGroup
	errs := make(chan error, total)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				var body []byte
				var err error
				for range 50 {
					body, err = p.Body(context.Background(), id, nil)
					if err == nil || !IsTransient(err) {
						break
					}
				}
				switch {
				case err != nil:
					errs <- fmt.Errorf("%s: %w", id, err)
				case !bytes.Equal(body, unstuff(arts[id])):
					errs <- fmt.Errorf("%s: body belongs to another request", id)
				}
			}
		}()
	}
	for i := range total {
		jobs <- ids[i%len(ids)]
	}
	close(jobs)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func newTestPool(t testing.TB, s *nntptest.Server, o PoolOptions) *Pool {
	t.Helper()
	p := NewPool(cfgFor(t, s), o)
	t.Cleanup(func() { _ = p.Close() })
	return p
}

// fetchNoRetry runs n concurrent requests and fails on any error.
func fetchNoRetry(t *testing.T, p *Pool, arts map[string][]byte, ids []string, n int) {
	t.Helper()
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := ids[i%len(ids)]
			body, err := p.Body(context.Background(), id, nil)
			if err != nil {
				t.Errorf("%s: %v", id, err)
			} else if !bytes.Equal(body, unstuff(arts[id])) {
				t.Errorf("%s: wrong body", id)
			}
		}()
	}
	wg.Wait()
}

// TestPoolCeiling fails if the pool dials past MaxConns under load, for
// example by dropping the in-progress dials from the ceiling check.
func TestPoolCeiling(t *testing.T) {
	arts, ids := testArticles(50)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 2 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 5, PipelineDepth: 1})
	fetchAll(t, p, arts, ids, 200, 200)
	if got := s.Stats().MaxConcurrentConns; got > 5 || got == 0 {
		t.Fatalf("server saw %d concurrent connections, ceiling is 5", got)
	}
	if st := p.Stats(); st.InFlight != 0 || st.Active != 0 {
		t.Fatalf("slots leaked: %+v", st)
	}
}

// TestSharedAccountAllowance fails if pools sharing an AccountLimiter stop
// counting against one allowance, or a starved pool cannot reclaim the idle
// connections of its sibling (it would then wait for the idle timeout).
func TestSharedAccountAllowance(t *testing.T) {
	arts, ids := testArticles(50)
	s1 := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 3 * time.Millisecond})
	s2 := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 3 * time.Millisecond})
	lim := NewAccountLimiter(3)
	p1 := newTestPool(t, s1, PoolOptions{MaxConns: 5, PipelineDepth: 1, Account: lim})
	p2 := newTestPool(t, s2, PoolOptions{MaxConns: 5, PipelineDepth: 1, Account: lim})

	stop := make(chan struct{})
	var peak int
	var sw sync.WaitGroup
	sw.Add(1)
	go func() {
		defer sw.Done()
		for {
			select {
			case <-stop:
				return
			case <-time.After(200 * time.Microsecond):
			}
			// Snapshot both pools at one instant, or a connection moving
			// between them would be counted twice.
			p1.mu.Lock()
			p2.mu.Lock()
			n := len(p1.conns) + p1.dialing + len(p2.conns) + p2.dialing
			p2.mu.Unlock()
			p1.mu.Unlock()
			peak = max(peak, n)
			if n > 3 {
				t.Errorf("combined connections %d exceed the account allowance 3", n)
			}
		}
	}()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); fetchAll(t, p1, arts, ids, 100, 30) }()
	go func() { defer wg.Done(); fetchAll(t, p2, arts, ids, 100, 30) }()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("pools starved each other: idle connections were not reclaimed")
	}
	close(stop)
	sw.Wait()
	if peak < 3 {
		t.Fatalf("peak combined connections %d; the allowance of 3 was never used", peak)
	}
	if c1, c2 := s1.Stats().Connections, s2.Stats().Connections; c1 == 0 || c2 == 0 {
		t.Fatalf("both servers should be used, saw %d and %d connections", c1, c2)
	}
}

// TestPoolRedialsDroppedIdle fails if a connection the server closed while
// idle is reused without being noticed, or if the replacement skips
// authentication.
func TestPoolRedialsDroppedIdle(t *testing.T) {
	for _, settle := range []time.Duration{100 * time.Millisecond, 0} {
		t.Run(fmt.Sprintf("settle=%v", settle), func(t *testing.T) {
			arts, ids := testArticles(20)
			s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Username: "u", Password: "p"})
			cfg := cfgFor(t, s)
			cfg.Username, cfg.Password = "u", "p"
			p := NewPool(cfg, PoolOptions{MaxConns: 3, PipelineDepth: 2})
			defer func() { _ = p.Close() }()
			// Warm the pool, then let the connections go idle.
			for range 3 {
				fetchNoRetry(t, p, arts, ids, 12)
			}
			before := p.Stats()
			if before.Idle == 0 {
				t.Fatalf("expected idle connections, got %+v", before)
			}
			auths := s.Stats().Commands["AUTHINFO"]
			s.DropConns()
			time.Sleep(settle)
			// No retries here: the pool itself must hide the dead connections.
			fetchNoRetry(t, p, arts, ids, 12)
			after := p.Stats()
			if after.Dials <= before.Dials {
				t.Fatalf("no redial happened: %+v -> %+v", before, after)
			}
			if got := s.Stats().Commands["AUTHINFO"]; got <= auths {
				t.Fatalf("redialled connections were not authenticated (%d -> %d AUTHINFO)", auths, got)
			}
		})
	}
}

// deadWriter is a connection whose peer has gone away without the reader
// knowing yet: every write fails with a broken pipe.
type deadWriter struct{ net.Conn }

func (deadWriter) Write([]byte) (int, error) {
	return 0, &net.OpError{Op: "write", Net: "tcp", Err: os.NewSyscallError("write", syscall.EPIPE)}
}

// TestPoolRedialsMoreDeadIdleThanAttempts fails if a request gives up on a
// pool whose idle connections are all dead because their number reaches the
// re-issue bound: every attempt met a dead connection that was only found out
// by writing, and the request failed with a broken pipe although a fresh
// connection would have served it. The server drops idle connections all
// together (a restart, a firewall idle timeout), so a pool of 50 holds far more
// dead connections than the three attempts.
func TestPoolRedialsMoreDeadIdleThanAttempts(t *testing.T) {
	arts, ids := testArticles(20)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 10 * time.Millisecond})
	const conns = maxAttempts + 3
	p := newTestPool(t, s, PoolOptions{MaxConns: conns, PipelineDepth: 1})
	fetchNoRetry(t, p, arts, ids, 4*conns) // dials every connection
	p.mu.Lock()
	dead := append([]*pconn(nil), p.conns...)
	p.mu.Unlock()
	if len(dead) < maxAttempts+1 {
		t.Fatalf("only %d connections open, need more than %d", len(dead), maxAttempts)
	}
	for _, pc := range dead {
		pc.wmu.Lock()
		pc.qmu.Lock()
		pc.nc = deadWriter{pc.nc}
		pc.qmu.Unlock()
		pc.wmu.Unlock()
	}
	fetchNoRetry(t, p, arts, ids, 1) // one request meets the dead connections one after the other
	if n := p.Stats().Reissues; n < int64(len(dead)) {
		t.Fatalf("%d re-issues for %d dead connections", n, len(dead))
	}
}

// TestPipelineDepthBound fails if the pool lets more than PipelineDepth
// requests be outstanding on one connection, or hands a response to the wrong
// caller (bodies differ per id, so a mismatch is caught).
func TestPipelineDepthBound(t *testing.T) {
	arts, ids := testArticles(40)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 5 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 2, PipelineDepth: 3})
	fetchAll(t, p, arts, ids, 160, 40)
	st := s.Stats()
	if st.MaxOutstanding > 3 {
		t.Fatalf("server saw %d outstanding commands on a connection, bound is 3", st.MaxOutstanding)
	}
	if st.MaxOutstanding < 2 {
		t.Fatalf("no pipelining happened (max outstanding %d)", st.MaxOutstanding)
	}
	if st.MaxConcurrentConns > 2 {
		t.Fatalf("%d connections, ceiling 2", st.MaxConcurrentConns)
	}
}

type lockedWriter struct {
	mu *sync.Mutex
	b  *bytes.Buffer
}

func (w lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

// TestPipelineFallbackOnBrokenServer fails if the pool keeps pipelining
// against a server that drops pipelined connections, logs the decision more
// or less than once, or leaves callers unable to finish.
func TestPipelineFallbackOnBrokenServer(t *testing.T) {
	arts, ids := testArticles(30)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, NoPipelining: true, Latency: 10 * time.Millisecond})
	var mu sync.Mutex
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(lockedWriter{&mu, &logs}, nil))
	p := newTestPool(t, s, PoolOptions{MaxConns: 2, PipelineDepth: 4, Logger: log})
	fetchAll(t, p, arts, ids, 60, 12)
	if d := p.Stats().PipelineDepth; d != 1 {
		t.Fatalf("effective depth %d, want 1", d)
	}
	mu.Lock()
	defer mu.Unlock()
	if n := strings.Count(logs.String(), "pipelining disabled for 127.0.0.1"); n != 1 {
		t.Fatalf("decision logged %d times:\n%s", n, logs.String())
	}
	if !strings.Contains(logs.String(), "level=WARN") {
		t.Fatalf("not logged at Warn:\n%s", logs.String())
	}
}

// TestPool430CompletesOnlyThatRequest fails if a 430 breaks the connection or
// fails the requests pipelined next to it.
func TestPool430CompletesOnlyThatRequest(t *testing.T) {
	arts, ids := testArticles(8)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Missing: map[string]bool{ids[1]: true}, Latency: 5 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1, PipelineDepth: 4})
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, err := p.Body(context.Background(), ids[i], nil)
			switch {
			case i == 1 && !errors.Is(err, ErrArticleNotFound):
				t.Errorf("missing article: %v", err)
			case i != 1 && (err != nil || !bytes.Equal(body, unstuff(arts[ids[i]]))):
				t.Errorf("article %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	if d := p.Stats().Dials; d != 1 {
		t.Fatalf("connection was replaced after a 430 (%d dials)", d)
	}
}

// TestPoolCancelDoesNotCorruptNeighbours fails if a cancelled request's reply
// is delivered to, or desynchronises, the requests queued behind it.
func TestPoolCancelDoesNotCorruptNeighbours(t *testing.T) {
	arts, ids := testArticles(8)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 30 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1, PipelineDepth: 4})
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := p.Body(ctx, ids[0], nil); !errors.Is(err, context.Canceled) {
			t.Errorf("cancelled request: %v", err)
		}
	}()
	time.Sleep(5 * time.Millisecond)
	for i := 1; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, err := p.Body(context.Background(), ids[i], nil)
			if err != nil || !bytes.Equal(body, unstuff(arts[ids[i]])) {
				t.Errorf("neighbour %d: %v", i, err)
			}
		}()
	}
	time.Sleep(5 * time.Millisecond)
	cancel()
	wg.Wait()
	if d := p.Stats().Dials; d != 1 {
		t.Fatalf("%d dials; cancelling a queued request must not drop the connection", d)
	}
}

// TestPoolCloseUnblocksWaiters fails if Close leaves callers blocked on a full
// pool.
func TestPoolCloseUnblocksWaiters(t *testing.T) {
	arts, ids := testArticles(4)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 300 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1, PipelineDepth: 1})
	errc := make(chan error, 2)
	for i := range 2 {
		go func() { _, err := p.Body(context.Background(), ids[i], nil); errc <- err }()
	}
	time.Sleep(50 * time.Millisecond)
	_ = p.Close()
	for range 2 {
		select {
		case err := <-errc:
			if err == nil {
				t.Fatal("request succeeded after Close")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("Body still blocked after Close")
		}
	}
}

// batchTime fetches a fixed batch from a 20ms-latency server and returns how
// long it took.
func batchTime(t testing.TB, depth int) time.Duration {
	arts, ids := testArticles(64)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 20 * time.Millisecond, MaxConns: 4})
	p := newTestPool(t, s, PoolOptions{MaxConns: 2, PipelineDepth: depth})
	start := time.Now()
	fetchAll(t, p, arts, ids, 64, 32)
	return time.Since(start)
}

// TestPipeliningImprovesHighLatencyThroughput fails if depth 4 stops
// overlapping requests on a 20ms-latency link (the batch would take as long
// as with depth 1).
func TestPipeliningImprovesHighLatencyThroughput(t *testing.T) {
	if testing.Short() {
		t.Skip("timing based")
	}
	d1, d4 := batchTime(t, 1), batchTime(t, 4)
	t.Logf("depth1 %v, depth4 %v (%.1fx)", d1, d4, float64(d1)/float64(d4))
	if float64(d1) < 1.5*float64(d4) {
		t.Fatalf("depth4 %v is not at least 1.5x faster than depth1 %v", d4, d1)
	}
}

// BenchmarkPipelineDepth compares pipeline depths against a 20ms-latency
// server with a pool of two connections.
func BenchmarkPipelineDepth(b *testing.B) {
	for _, depth := range []int{1, 4} {
		b.Run(fmt.Sprintf("depth%d", depth), func(b *testing.B) {
			arts, ids := testArticles(64)
			s := nntptest.NewServer(b, nntptest.Options{Articles: arts, Latency: 20 * time.Millisecond, MaxConns: 4})
			p := newTestPool(b, s, PoolOptions{MaxConns: 2, PipelineDepth: depth})
			var batch int64
			for _, id := range ids {
				batch += int64(len(arts[id]))
			}
			b.SetBytes(batch)
			b.ResetTimer()
			for range b.N {
				fetchAll(b, p, arts, ids, len(ids), 32)
			}
		})
	}
}

// TestPoolLearnsServerConnectionCap fails if a server's "too many
// connections" refusal (502 at greeting) while other connections are open
// fails requests instead of lowering the pool's ceiling to what the server
// accepts.
func TestPoolLearnsServerConnectionCap(t *testing.T) {
	arts, ids := testArticles(50)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 3 * time.Millisecond, MaxConns: 3})
	p := newTestPool(t, s, PoolOptions{MaxConns: 8, PipelineDepth: 1})
	fetchAll(t, p, arts, ids, 300, 64) // fails the test on any request error
	if got := s.Stats().MaxConcurrentConns; got > 3 {
		t.Fatalf("server accepted %d concurrent connections, its cap is 3", got)
	}
	// A connection the server is still closing can make the pool learn a
	// slightly lower count; what matters is it never exceeds the real cap.
	if c := p.Stats().Ceiling; c < 1 || c > 3 {
		t.Fatalf("learned ceiling %d, want 1..3", c)
	}
}

// TestPoolSetLimit fails if the effective limit is exceeded, if raising it
// does not let the pool dial more, or if lowering it under load fails
// requests or leaves more connections than the new limit once work ends.
func TestPoolSetLimit(t *testing.T) {
	arts, ids := testArticles(50)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 3 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 8, PipelineDepth: 1})

	p.SetLimit(3)
	fetchAll(t, p, arts, ids, 200, 32)
	if got := s.Stats().MaxConcurrentConns; got > 3 || got == 0 {
		t.Fatalf("server saw %d concurrent connections, limit is 3", got)
	}
	if st := p.Stats(); st.Limit != 3 || st.Ceiling != 8 {
		t.Fatalf("stats %+v, want limit 3 under ceiling 8", st)
	}

	p.SetLimit(8)
	fetchAll(t, p, arts, ids, 300, 64)
	if got := s.Stats().MaxConcurrentConns; got <= 3 || got > 8 {
		t.Fatalf("after raising the limit the server saw %d connections, want 4..8", got)
	}

	// Lower it while requests are in flight: none may fail.
	done := make(chan struct{})
	go func() {
		defer close(done)
		fetchAll(t, p, arts, ids, 600, 64)
	}()
	time.Sleep(30 * time.Millisecond)
	p.SetLimit(2)
	<-done
	deadline := time.Now().Add(3 * time.Second)
	for p.ActiveConns() > 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if n := p.ActiveConns(); n > 2 {
		t.Fatalf("%d connections remain after lowering the limit to 2", n)
	}

	p.SetLimit(0)
	if st := p.Stats(); st.Limit != 0 {
		t.Fatalf("limit not removed: %+v", st)
	}
	p.SetLimit(100) // never above the ceiling
	fetchAll(t, p, arts, ids, 200, 64)
	if got := s.Stats().MaxConcurrentConns; got > 8 {
		t.Fatalf("server saw %d connections, above the ceiling 8", got)
	}
}

// TestPoolTiming fails if the reply timing the tuner reads stops separating
// the wait for a reply to start (the server's 40 ms delay) from the time its
// body takes to arrive, or stops counting replies.
func TestPoolTiming(t *testing.T) {
	arts, ids := testArticles(12)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 40 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1, PipelineDepth: 1})
	for _, id := range ids {
		if _, err := p.Body(context.Background(), id, nil); err != nil {
			t.Fatal(err)
		}
	}
	n, wait, xfer := p.Timing()
	if n != int64(len(ids)) {
		t.Fatalf("timed %d replies, want %d", n, len(ids))
	}
	if mean := wait / time.Duration(n); mean < 35*time.Millisecond || mean > 200*time.Millisecond {
		t.Fatalf("mean wait %v, want about the 40 ms the server delays each reply", mean)
	}
	if xfer >= wait/4 {
		t.Fatalf("receiving took %v against %v waiting for 3 KB bodies on a local connection", xfer, wait)
	}
}

// TestPoolShrinkWithPipelinedRequestsFailsNone fails if repeatedly lowering
// the limit of a pool whose connections hold pipelined requests (depth 8)
// fails any of them: a failed in-flight request counts as a server error, and
// the resulting back-off lowered the limit again (the 40, 30, 22, 16 spiral).
func TestPoolShrinkWithPipelinedRequestsFailsNone(t *testing.T) {
	arts, ids := testArticles(50)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 3 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 16, PipelineDepth: 8})
	done := make(chan struct{})
	go func() {
		defer close(done)
		fetchAll(t, p, arts, ids, 1500, 128) // fails the test on any request error
	}()
	for _, n := range []int{12, 9, 6, 4, 3} {
		time.Sleep(25 * time.Millisecond)
		p.SetLimit(n)
	}
	<-done
}

// TestPoolCloseMidDownloadReportsOwnClose: a pool closed while pipelined
// requests are in flight (a server edit rebuilds it) reports every cut-off
// request as ErrPoolClosed, never as "use of closed network connection", and
// counts none as an error of the server, so neither endpoint health nor the
// tuner sees a failure.
// Fails if: a request meets net.ErrClosed, or Stats().Errors is above 0.
func TestPoolCloseMidDownloadReportsOwnClose(t *testing.T) {
	arts, ids := testArticles(50)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 3 * time.Millisecond})
	p := newTestPool(t, s, PoolOptions{MaxConns: 8, PipelineDepth: 8})
	var wg sync.WaitGroup
	var bad, closed atomic.Int32
	for w := range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				_, err := p.Body(context.Background(), ids[(w+i)%len(ids)], nil)
				switch {
				case err == nil:
				case errors.Is(err, ErrPoolClosed) && !errors.Is(err, net.ErrClosed):
					closed.Add(1)
					return
				default:
					bad.Add(1)
					t.Errorf("request met %v after the pool was closed", err)
					return
				}
			}
		}()
	}
	time.Sleep(40 * time.Millisecond)
	_ = p.Close()
	wg.Wait()
	if closed.Load() == 0 {
		t.Fatal("nothing was in flight when the pool closed; the test proved nothing")
	}
	if n := p.Stats().Errors; n != 0 || bad.Load() != 0 {
		t.Fatalf("errors counted = %d, bad = %d, want 0", n, bad.Load())
	}
}

// TestPipeliningFallbackOnScatteredResets: a server that resets pipelined
// connections now and then, with good replies in between, still gets
// pipelining switched off; one reset, or resets at the same instant, do not.
// Fails if: scattered resets never reach the fallback, or a burst counts as
// several.
func TestPipeliningFallbackOnScatteredResets(t *testing.T) {
	p := &Pool{}
	t0 := time.Unix(1_700_000_000, 0)
	if p.windowBreak(t0) || p.windowBreak(t0.Add(100*time.Millisecond)) || p.windowBreak(t0.Add(200*time.Millisecond)) {
		t.Fatal("a burst of resets in one moment counted as several")
	}
	if p.windowBreak(t0.Add(time.Minute)) {
		t.Fatal("two moments are not enough")
	}
	if !p.windowBreak(t0.Add(2 * time.Minute)) {
		t.Fatal("three resets within the window did not switch pipelining off")
	}
	q := &Pool{}
	q.windowBreak(t0)
	q.windowBreak(t0.Add(time.Minute))
	if q.windowBreak(t0.Add(resetBreakWindow + 2*time.Minute)) {
		t.Fatal("resets outside the window added up")
	}
}

// TestPipeliningFallbackKeepsEndpointUp: a server that resets pipelined
// connections lowers that endpoint to depth 1 with the evidence, without any
// failure counted, endpoint down event or error; a server that takes pipelining
// keeps its depth; after the retest time the configured depth is tried again.
// Fails if: a reset counts as a failure, the endpoint goes down, or the depth
// stays lowered for good.
func TestPipeliningFallbackKeepsEndpointUp(t *testing.T) {
	arts, ids := testArticles(40)
	bad := nntptest.NewServer(t, nntptest.Options{Articles: arts, NoPipelining: true})
	good := nntptest.NewServer(t, nntptest.Options{Articles: arts, Latency: 2 * time.Millisecond})
	var evs atomic.Int32
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 2, PipelineDepth: 8, Mode: ModeBalance,
		Endpoints: []Endpoint{serverEndpoint(bad, "us", "US"), serverEndpoint(good, "eu", "EU")},
		OnEvent:   func(EndpointEvent) { evs.Add(1) },
	})
	defer func() { _ = set.Close() }()
	var wg sync.WaitGroup
	var failed atomic.Int32
	for w := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 60 {
				for try := 0; ; try++ {
					_, err := set.Body(context.Background(), ids[(w+i)%len(ids)], nil)
					if err == nil {
						break
					}
					if !IsOwnClose(err) || try > 20 {
						failed.Add(1)
						t.Errorf("request failed: %v", err)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	st := set.Endpoints()
	if failed.Load() != 0 || evs.Load() != 0 || !st[0].Healthy || st[0].Failed != 0 || st[1].Failed != 0 {
		t.Fatalf("failed %d, events %d, endpoints %+v", failed.Load(), evs.Load(), st)
	}
	if st[0].PipelineConfigured != 8 || st[0].PipelineDepth != 1 || st[0].PipelineReason == "" {
		t.Fatalf("resetting endpoint: depth %d of %d, reason %q", st[0].PipelineDepth, st[0].PipelineConfigured, st[0].PipelineReason)
	}
	if st[1].PipelineDepth != 8 || st[1].PipelineReason != "" {
		t.Fatalf("good endpoint: depth %d, reason %q, want 8 and none", st[1].PipelineDepth, st[1].PipelineReason)
	}
	if n := set.Stats().Errors; n != 0 {
		t.Fatalf("pool errors = %d, want 0", n)
	}

	// The retest: past the retest time the configured depth is back.
	p := set.eps[0].pool
	p.retestAt.Store(time.Now().Add(-time.Second).UnixNano())
	p.retestPipelining()
	if s := p.Stats(); s.PipelineDepth != 8 || s.PipelineReason != "" {
		t.Fatalf("after the retest time: depth %d, reason %q", s.PipelineDepth, s.PipelineReason)
	}
}
