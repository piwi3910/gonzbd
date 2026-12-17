package engine

// Coalesced writes (GONZBD-ADR-10 keeps its order; this changes only how the
// bytes reach the file).
//
// Decoded chunks are about 127 KB and arrive in the order the connections
// finish them, which is scattered over the file. Written as they come they
// dirty every record of a copy-on-write file system several times and leave it
// no contiguous run to allocate. A coalescer copies each chunk into the
// window it belongs to (a WriteWindow-aligned stretch of the file, 1 MiB by
// default) and hands the window to a writer when every byte of it has
// arrived: one write, aligned, in file order within a window and, because the
// connections work through a file front to back, nearly in file order over the
// file.
//
// A window that cannot fill (an article that is missing or failed leaves a
// gap) is written in its covered runs when it is older than windowMaxAge, when
// the job has nothing in flight, when the job's window budget is used up, and
// when the run ends. The budget is a count of window buffers per job
// (WriteBuffer); a connection that needs a window while none is free writes
// the oldest open one out first and then waits for a buffer, which is the
// backpressure from the disk.
//
// A segment counts as written only after the bytes of every window it
// touches are in a completed write. The connection does not wait for that: it
// seals the segment's pend with the rest of the work (finish) and goes on with
// the next article; the writer that completes the last window runs finish.

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultWriteWindow = 1 << 20
	defaultWriteBuffer = 32 << 20
	windowMaxAge       = 2 * time.Second
	windowIdleAge      = 100 * time.Millisecond
)

// pend is one fetch attempt's claim on the writes of its bytes.
type pend struct {
	n   atomic.Int32 // windows holding bytes of the attempt that are not written, +1 until sealed
	err atomic.Pointer[writeErr]
	fin func(*writeErr)
}

func newPend() *pend {
	p := new(pend)
	p.n.Store(1)
	return p
}

// seal says the attempt has delivered everything: fin runs once the last
// window is written (at once when that has happened).
func (p *pend) seal(fin func(*writeErr)) {
	p.fin = fin
	p.release()
}

func (p *pend) release() {
	if p.n.Add(-1) == 0 {
		p.fin(p.err.Load())
	}
}

type winKey struct {
	file int
	idx  int64
}

type window struct {
	fs      *fileState
	key     winKey
	start   int64
	size    int // bytes the window can hold: the last one of a file is short
	buf     *[]byte
	runs    []span // covered ranges, relative to start, sorted and merged
	covered int
	added   int64 // bytes copied in, for the backlog gauge
	born    time.Time
	atts    []*pend
	closed  bool
}

func (w *window) cover(b, e int) {
	i := 0
	for i < len(w.runs) && w.runs[i].e < int64(b) {
		i++
	}
	nb, ne := int64(b), int64(e)
	j := i
	for j < len(w.runs) && w.runs[j].b <= ne {
		nb, ne = min(nb, w.runs[j].b), max(ne, w.runs[j].e)
		j++
	}
	w.runs = append(w.runs[:i], append([]span{{nb, ne}}, w.runs[j:]...)...)
	w.covered = 0
	for _, r := range w.runs {
		w.covered += int(r.e - r.b)
	}
}

type coalescer struct {
	r    *jobRun
	win  int64
	pool *sync.Pool
	sem  chan struct{} // one token per window buffer in use
	quit <-chan struct{}

	mu   sync.Mutex
	open map[winKey]*window
	list []*window // open windows, oldest first (closed ones are dropped lazily)
}

func newCoalescer(r *jobRun, ctx context.Context) *coalescer {
	o := r.e.o
	// The windows are decoded data waiting for the disk, which the memory
	// budget bounds: a small budget makes small windows and fewer of them.
	win := min(o.WriteWindow, max(o.MemoryBudget/8, 4096))
	n := max(min(o.WriteBuffer, o.MemoryBudget/2)/win, 2)
	return &coalescer{
		r: r, win: win, quit: ctx.Done(),
		pool: &sync.Pool{New: func() any { b := make([]byte, win); return &b }},
		sem:  make(chan struct{}, n),
		open: map[winKey]*window{},
	}
}

// put copies p, which lies at off in fs, into the windows it covers.
func (c *coalescer) put(fs *fileState, pe *pend, off int64, p []byte) error {
	for len(p) > 0 {
		idx := off / c.win
		n := min(int64(len(p)), (idx+1)*c.win-off)
		if err := c.putOne(fs, pe, idx, off, p[:n]); err != nil {
			return err
		}
		off += n
		p = p[n:]
	}
	return nil
}

func (c *coalescer) putOne(fs *fileState, pe *pend, idx, off int64, p []byte) error {
	key := winKey{fs.idx, idx}
	var tok bool
	for {
		c.mu.Lock()
		w := c.open[key]
		if w == nil && tok {
			w = c.newLocked(fs, key)
			tok = false
		}
		if w != nil {
			c.copyLocked(w, pe, off, p)
			c.mu.Unlock()
			if tok {
				<-c.sem
			}
			return nil
		}
		c.mu.Unlock()
		// No window yet: take a buffer, writing the oldest open window out
		// when none is free.
		select {
		case c.sem <- struct{}{}:
			tok = true
			continue
		default:
		}
		c.mu.Lock()
		if v := c.victimLocked(); v != nil {
			c.enqueueLocked(v)
		}
		c.mu.Unlock()
		select {
		case c.sem <- struct{}{}:
			tok = true
		case <-c.quit:
			return context.Canceled
		}
	}
}

func (c *coalescer) newLocked(fs *fileState, key winKey) *window {
	start := key.idx * c.win
	w := &window{
		fs: fs, key: key, start: start, size: int(min(c.win, fs.size.Load()-start)),
		buf: c.pool.Get().(*[]byte), born: time.Now(),
	}
	c.open[key] = w
	c.list = append(c.list, w)
	return w
}

func (c *coalescer) copyLocked(w *window, pe *pend, off int64, p []byte) {
	o := int(off - w.start)
	copy((*w.buf)[o:], p)
	w.cover(o, o+len(p))
	w.added += int64(len(p))
	c.r.e.addBuffered(int64(len(p)))
	if k := len(w.atts); k == 0 || w.atts[k-1] != pe {
		w.atts = append(w.atts, pe)
		pe.n.Add(1)
	}
	if w.covered >= w.size {
		c.enqueueLocked(w)
	}
}

// victimLocked removes and returns the oldest open window, if any.
func (c *coalescer) victimLocked() *window {
	for len(c.list) > 0 {
		w := c.list[0]
		c.list[0] = nil
		c.list = c.list[1:]
		if !w.closed {
			return w
		}
	}
	return nil
}

// enqueueLocked closes w and hands it to its file's writer. The send is under
// the lock so that windows of one range reach the writer in the order they
// were made; the writers never take it.
func (c *coalescer) enqueueLocked(w *window) {
	w.closed = true
	delete(c.open, w.key)
	if !c.r.e.st.off {
		c.r.e.st.writeQueued.Add(1)
	}
	c.r.chunkQ[w.fs.idx%writers] <- w
}

// flush writes out the open windows that are old enough, all of them when
// all is set.
func (c *coalescer) flush(all, idle bool) {
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	keep := c.list[:0]
	for _, w := range c.list {
		switch age := now.Sub(w.born); {
		case w.closed:
		case all || age >= windowMaxAge || (idle && age >= windowIdleAge):
			c.enqueueLocked(w)
		default:
			keep = append(keep, w)
		}
	}
	for i := len(keep); i < len(c.list); i++ {
		c.list[i] = nil
	}
	c.list = keep
}

// loop flushes aged windows until ctx ends.
func (c *coalescer) loop(ctx context.Context) {
	t := time.NewTicker(windowIdleAge)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.flush(false, c.r.idle())
		}
	}
}

// idle reports whether no worker holds a segment.
func (r *jobRun) idle() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, n := range r.busy {
		if n > 0 {
			return false
		}
	}
	return true
}

// writeWindow is the writers' work: it writes the covered runs of w, gives
// the buffer back and tells the segments that waited for it.
func (r *jobRun) writeWindow(w *window) {
	e := r.e
	var werr *writeErr
	for _, run := range w.runs {
		t0 := e.st.start()
		_, err := w.fs.w.WriteAt((*w.buf)[run.b:run.e], w.start+run.b)
		if !e.st.off {
			e.st.writeHist.Observe(time.Since(t0))
			if err == nil {
				e.st.writtenBytes.Add(run.e - run.b)
			}
		}
		if err != nil {
			werr = &writeErr{file: w.fs.name, err: err}
			break
		}
	}
	if !e.st.off {
		e.st.writeQueued.Add(-1)
	}
	e.addBuffered(-w.added)
	r.wc.pool.Put(w.buf)
	<-r.wc.sem
	for _, p := range w.atts {
		if werr != nil {
			p.err.CompareAndSwap(nil, werr)
		}
		p.release()
	}
}
