package nntp

import (
	"context"
	"testing"
	"time"
)

// deadPconn is a connection that died after a caller picked it but before the
// caller submitted on it, still listed in the pool: the pick and the death race
// in a burst of pipelined connections being reset.
func deadPconn(t *testing.T, p *Pool) *pconn {
	pc := &pconn{p: p, dead: true, exited: make(chan struct{})}
	pc.timer = time.AfterFunc(time.Hour, func() {})
	pc.timer.Stop()
	p.mu.Lock()
	p.conns = append(p.conns, pc)
	p.mu.Unlock()
	t.Cleanup(func() { p.remove(pc) }) // runs before the pool's Close, which would close its socket
	return pc
}

// TestRequestThatNeverReachedAConnectionIsNotAServerFailure fails if a request
// whose connection was already dead on each of its transparent re-issues comes
// back as a plain error. It never reached a server, so it is not a failed
// article: the caller requeues it like any request cut off by the pool, without
// a try used or an error counted for the tuner. It used to come back as "nntp:
// connection closed before the request was sent", which the engine took for a
// failure of the server and gave up on the article.
func TestRequestThatNeverReachedAConnectionIsNotAServerFailure(t *testing.T) {
	p := NewPool(Config{Host: "127.0.0.1", Port: 1}, PoolOptions{MaxConns: 1})
	t.Cleanup(func() { _ = p.Close() })
	deadPconn(t, p)

	_, err := p.Body(context.Background(), "a@b", nil)
	if err == nil {
		t.Fatal("a request on a dead connection succeeded")
	}
	if !IsOwnClose(err) {
		t.Fatalf("error %v is not an own close: the engine counts it as a failed article", err)
	}
	if IsTransient(err) && !IsOwnClose(err) {
		t.Fatalf("error %v would be retried as a server failure", err)
	}
	if st := p.Stats(); st.Errors != 0 {
		t.Fatalf("pool counted %d errors, want 0 (the tuner reads them)", st.Errors)
	}
}

// TestFailQueuedLeavesACallTheReaderStartedOn fails if a dying connection hands
// the caller its error while the reader has begun on that call: the reader
// then keeps writing into the caller's buffer or decoder after the caller has
// moved on to the next attempt with it.
func TestFailQueuedLeavesACallTheReaderStartedOn(t *testing.T) {
	p := NewPool(Config{Host: "127.0.0.1", Port: 1}, PoolOptions{MaxConns: 1})
	t.Cleanup(func() { _ = p.Close() })
	pc := deadPconn(t, p)

	for _, tc := range []struct {
		name    string
		state   int
		deliver bool
	}{{"queued", callPending, true}, {"being read", callReading, false}, {"done", callDone, false}} {
		c := &call{state: tc.state, done: make(chan result, 1)}
		p.mu.Lock()
		pc.inflight = 1
		p.mu.Unlock()
		pc.failQueued(c, result{err: errConnDead})
		select {
		case <-c.done:
			if !tc.deliver {
				t.Errorf("%s: the call got an error from the dying connection", tc.name)
			}
		default:
			if tc.deliver {
				t.Errorf("%s: the call was not failed", tc.name)
			}
		}
	}
}
