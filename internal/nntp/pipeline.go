package nntp

import (
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
)

// Article request verbs: BODY, or ARTICLE for a server that does not answer BODY.
const (
	cmdBody    = "BODY"
	cmdArticle = "ARTICLE"
)

var (
	errConnDead   = errors.New("nntp: connection closed before the request was sent")
	errConnKilled = errors.New("nntp: connection closed after a cancelled request")
	errIdleClosed = errors.New("nntp: idle connection closed")
	// errUnsolicited marks data arriving with no request outstanding.
	errUnsolicited = fmt.Errorf("%w: data without a request", ErrProtocol)
)

// call states.
const (
	callPending = iota // queued, not yet reached by the reader
	callReading        // the reader is appending the body to dst
	callDone
)

// call is one BODY request on a pipelined connection.
type call struct {
	id   string
	cmd  string // "BODY", or "ARTICLE" for a server that answers 500 to BODY
	dst  []byte
	dec  dl.BodyDecoder // set: stream the body to it instead of appending to dst
	sent time.Time      // when it was queued; zero when stats are disabled
	done chan result    // receives exactly one result

	mu        sync.Mutex // guards state and abandoned
	state     int
	abandoned bool // the caller left; the reader must discard the reply
}

type result struct {
	body []byte
	n    int64 // body bytes received by a streamed request
	err  error
	// retry means the request never ran: its idle connection was already
	// dead. It may be re-issued on another connection.
	retry bool
}

// pconn is a connection that accepts several requests before the first reply
// arrives. Callers write under wmu, which also fixes queue order; one reader
// goroutine matches replies to the queue FIFO. The reader also notices a
// server closing an idle connection.
type pconn struct {
	p  *Pool
	nc net.Conn
	rd *reader

	wmu sync.Mutex // serialises enqueue + write
	cmd []byte

	qmu    sync.Mutex // guards the fields below
	queue  []*call
	dead   bool
	served int  // replies completed over the connection's life
	got    bool // a reply has started since the connection last went busy
	piped  bool // a request was sent while another was outstanding, since the connection last went idle

	dieOnce   sync.Once
	pipeBreak atomic.Bool   // lost with several requests outstanding (see ErrPipelineBreak)
	ours      atomic.Bool   // the pool closed the socket on purpose (see die)
	exited    chan struct{} // closed when the reader goroutine has returned

	lastEnd time.Time // when the previous reply ended; the reader goroutine only

	// Guarded by p.mu.
	inflight  int
	retire    bool // closes once idle: the tuner lowered the limit
	timer     *time.Timer
	idleSince time.Time
}

func newPconn(p *Pool, c *Conn) *pconn {
	_ = c.nc.SetDeadline(time.Time{})
	return &pconn{p: p, nc: c.nc, rd: c.rd, cmd: make([]byte, 0, 256), exited: make(chan struct{})}
}

// armReadLocked sets the reply deadline for the oldest outstanding request, or
// clears it when idle. qmu held.
func (pc *pconn) armReadLocked() {
	var dl time.Time
	if len(pc.queue) > 0 && pc.p.cfg.IOTimeout > 0 {
		dl = time.Now().Add(pc.p.cfg.IOTimeout)
	}
	_ = pc.nc.SetReadDeadline(dl)
}

// submit queues c and writes its command at once. The outcome, including
// failure, always arrives on c.done.
func (pc *pconn) submit(c *call) {
	pc.wmu.Lock()
	defer pc.wmu.Unlock()
	pc.qmu.Lock()
	if pc.dead {
		pc.qmu.Unlock()
		pc.finish(c, result{err: errConnDead, retry: true})
		return
	}
	if len(pc.queue) == 0 {
		pc.got = false
		pc.piped = false
	} else {
		pc.piped = true
	}
	if !pc.p.o.DisableStats {
		c.sent = time.Now()
	}
	pc.queue = append(pc.queue, c)
	if len(pc.queue) == 1 {
		pc.armReadLocked()
	}
	pc.qmu.Unlock()

	pc.cmd = append(append(append(append(append(pc.cmd[:0], c.cmd...), " <"...), c.id...), '>'), '\r', '\n')
	var wd time.Time
	if t := pc.p.cfg.IOTimeout; t > 0 {
		wd = time.Now().Add(t)
	}
	_ = pc.nc.SetWriteDeadline(wd)
	if _, err := pc.nc.Write(pc.cmd); err != nil {
		pc.die(err, true)
	}
}

// finish delivers c's result once and frees its pipeline slot.
func (pc *pconn) finish(c *call, r result) {
	c.mu.Lock()
	if c.state == callDone {
		c.mu.Unlock()
		return
	}
	c.state = callDone
	c.mu.Unlock()
	// Free the slot before delivering, so a caller that has its result never
	// observes the slot still held (done is buffered, so this cannot block).
	pc.p.release(pc)
	c.done <- r
}

// failQueued delivers r to c, a call that was still queued when the connection
// died, unless the reader has started on it. The reader owns dst (or the
// decoder) from the moment it sets callReading and fails the call itself once
// it stops feeding it, so the caller never gets its buffer or decoder back
// while the reader is still writing to it. The state is checked and changed
// under one lock: deciding first and delivering afterwards left a window in
// which the reader began on a reply that was already complete in the socket
// buffer, the caller received the error, retried the article with the same
// decoder and the reader fed the old reply into it.
func (pc *pconn) failQueued(c *call, r result) {
	c.mu.Lock()
	if c.state != callPending {
		c.mu.Unlock()
		return // being read (the reader fails it) or done
	}
	c.state = callDone
	c.mu.Unlock()
	pc.p.release(pc)
	c.done <- r
}

// die closes the connection and fails every request still queued. count says
// whether the failure may indicate broken pipelining (as opposed to an idle
// expiry, a pool close or a cancellation we caused).
func (pc *pconn) die(err error, count bool) {
	pc.dieOnce.Do(func() {
		// Out of the pool first, so retries never pick this connection again.
		pc.p.remove(pc)
		pc.qmu.Lock()
		pc.dead = true
		q := pc.queue
		pc.queue = nil
		retry := !pc.got && pc.served > 0 && isConnLoss(err)
		piped := pc.piped
		pc.qmu.Unlock()

		if errors.Is(err, ErrPoolClosed) {
			pc.ours.Store(true) // before the socket closes, so the reader sees it
		}
		if !count {
			// Best-effort goodbye; the connection goes away regardless.
			_ = pc.nc.SetWriteDeadline(time.Now().Add(200 * time.Millisecond))
			_, _ = pc.nc.Write([]byte("QUIT\r\n"))
		}
		pc.closeAndRelease(errors.Is(err, errIdleClosed))
		if count {
			// A connection that carried several requests at once and was lost
			// is a pipelining break even when the server answered all but one
			// before it hung up, and even when another connection already
			// switched the pool back to depth 1.
			outstanding := len(q)
			if piped && outstanding > 0 && outstanding < 2 {
				outstanding = 2
			}
			if outstanding > 1 && isConnLoss(err) {
				pc.pipeBreak.Store(true)
			}
			pc.p.noteBreak(outstanding, err)
		}
		for _, c := range q {
			pc.failQueued(c, result{err: err, retry: retry})
		}
	})
}

// closeAndRelease closes the socket and then returns the connection's slot of
// the shared allowance. A connection closed on purpose while the pool counts
// its connections against an allowance (graceful) waits, for a moment, for the
// server to hang up after QUIT, so the next connection another endpoint of the
// same server dials is never one beyond what the provider allows.
func (pc *pconn) closeAndRelease(graceful bool) {
	acc := pc.p.o.Account
	if acc != nil && graceful {
		_ = pc.nc.SetReadDeadline(time.Now().Add(drainWait))
		t := time.NewTimer(drainWait)
		select {
		case <-pc.exited:
		case <-t.C:
		}
		t.Stop()
	}
	_ = pc.nc.Close()
	if acc != nil {
		acc.noteClosed()
		acc.release()
	}
}

// hangUp reads until the server closes after our QUIT.
func (pc *pconn) hangUp() {
	for {
		if _, err := pc.rd.readLine(); err != nil {
			return
		}
	}
}

func (pc *pconn) isDead() bool {
	pc.qmu.Lock()
	defer pc.qmu.Unlock()
	return pc.dead
}

// drainWait bounds how long closing a connection waits for the server to hang
// up after QUIT.
const drainWait = 150 * time.Millisecond

// isConnLoss reports whether err says the peer went away, as opposed to a
// timeout or a protocol fault.
func isConnLoss(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, net.ErrClosed)
}

// pop removes c from the head of the queue after its reply was consumed.
func (pc *pconn) pop(c *call) {
	pc.qmu.Lock()
	more := false
	if !pc.dead && len(pc.queue) > 0 && pc.queue[0] == c {
		pc.queue[0] = nil
		pc.queue = pc.queue[1:]
		pc.served++
		more = len(pc.queue) > 0
		pc.armReadLocked()
	}
	pc.qmu.Unlock()
	if more {
		pc.p.pipeliningWorked()
	}
}

func (pc *pconn) head() *call {
	pc.qmu.Lock()
	defer pc.qmu.Unlock()
	if len(pc.queue) == 0 {
		return nil
	}
	return pc.queue[0]
}

// readLoop is the connection's only reader.
func (pc *pconn) readLoop() {
	defer close(pc.exited)
	for {
		// Blocks while idle, so a server-side close is noticed at once.
		if err := pc.rd.await(); err != nil {
			pc.die(err, true)
			return
		}
		var first time.Time
		if !pc.p.o.DisableStats {
			first = time.Now()
		}
		c := pc.head()
		if c == nil {
			if pc.isDead() {
				pc.hangUp() // the goodbye of a connection closed on purpose
				return
			}
			pc.die(errUnsolicited, true)
			return
		}
		code, msg, err := pc.rd.readStatus()
		if err != nil {
			pc.die(err, true)
			return
		}
		pc.qmu.Lock()
		pc.got = true
		pc.qmu.Unlock()

		ok := 222
		if c.cmd == cmdArticle {
			ok = 220
		}
		if code != ok {
			e := &Error{Code: code, Msg: msg, Cmd: c.cmd, ID: c.id}
			// A 500 is a complete status line: the connection stays in step
			// and is kept, like a "not found".
			if !IsNotFoundCode(code) && !e.isCmd500() {
				pc.die(e, false) // 400, 50x and the like: do not reuse
				pc.finish(c, result{err: e})
				return
			}
			pc.pop(c)
			pc.finish(c, result{err: e})
			continue
		}

		c.mu.Lock()
		skip := c.abandoned || c.state == callDone
		if !skip {
			c.state = callReading
		}
		c.mu.Unlock()
		if skip {
			if err := pc.rd.skipBody(); err != nil {
				pc.die(err, true)
				return
			}
			pc.pop(c)
			pc.finish(c, result{})
			continue
		}
		var body []byte
		var n int64
		if c.dec != nil {
			// The decoder runs on this goroutine: a slow consumer holds this
			// connection's socket and nothing else.
			n, err = pc.rd.readStream(c.dec)
		} else {
			body, err = pc.rd.readBody(c.dst)
		}
		if err != nil {
			pc.die(err, true)
			pc.finish(c, result{err: err})
			return
		}
		pc.pop(c)
		pc.timed(c, first)
		pc.finish(c, result{body: body, n: n})
	}
}

// timed records the wait and receive time of a reply whose first byte arrived
// at first. The wait counts from the later of the request being queued and the
// previous reply ending, so a request pipelined behind a long reply is not
// charged for that reply's transfer.
func (pc *pconn) timed(c *call, first time.Time) {
	if first.IsZero() || c.sent.IsZero() {
		return
	}
	end := time.Now()
	start := c.sent
	if pc.lastEnd.After(start) {
		start = pc.lastEnd
	}
	pc.lastEnd = end
	pc.p.replies.Add(1)
	pc.p.waitNs.Add(int64(max(first.Sub(start), 0)))
	pc.p.xferNs.Add(int64(end.Sub(first)))
}

// do runs one request on pc and waits for its reply or for the caller to give
// up.
func (pc *pconn) do(ctxDone <-chan struct{}, ctxErr func() error, cmd, id string, dst []byte, dec dl.BodyDecoder) result {
	c := &call{cmd: cmd, id: id, dst: dst, dec: dec, done: make(chan result, 1)}
	pc.submit(c)
	select {
	case r := <-c.done:
		return r
	case <-ctxDone:
	}
	c.mu.Lock()
	switch c.state {
	case callPending:
		// The reader will discard the reply; the slot frees when it does.
		c.abandoned = true
		c.mu.Unlock()
		return result{err: ctxErr()}
	case callReading:
		c.mu.Unlock()
		// dst (or the decoder) is being fed; the only way to stop is to drop
		// the connection.
		pc.die(errConnKilled, false)
		<-c.done
		return result{err: ctxErr()}
	default:
		c.mu.Unlock()
		return <-c.done
	}
}
