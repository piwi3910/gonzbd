package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

type segPhase uint8

const (
	phNew      segPhase = iota // not routed: no server was eligible yet
	phQueued                   // waiting in the queue of a server rank
	phInflight                 // owned by one worker (fetching, or fetched and waiting to be written)
	phDone                     // written to its file
	phDead                     // every eligible server was tried without success
	phHeld                     // not fetched unless needed (PAR2 recovery volumes)
)

type triedKind uint8

const (
	triedMissing triedKind = iota + 1 // the server answered 430/423
	triedFailed                       // errors after retries, or a corrupt article
)

const writers = 2

// writeQueueDepth bounds the decoded articles waiting for a writer. Workers
// that find it full block holding their article buffers, so the buffers in
// flight are at most the workers plus this plus the writers, and every
// article buffer is a full article (GONZBD-118): a deep queue is memory, not
// throughput, because the writers' speed sets the rate once it is full.
const writeQueueDepth = 8

type segState struct {
	file  *fileState
	idx   int
	seg   nzb.Segment
	phase segPhase
	tried map[string]triedKind // servers that cannot supply it; guarded by jobRun.mu
}

type queue struct {
	items []*segState
	head  int
}

func (q *queue) push(s *segState) { q.items = append(q.items, s) }

// pop removes and returns the first segment accept allows, or nil.
func (q *queue) pop(accept func(*segState) bool) *segState {
	for i := q.head; i < len(q.items); i++ {
		s := q.items[i]
		if !accept(s) {
			continue
		}
		// Keep the order of the segments that were skipped over.
		copy(q.items[q.head+1:i+1], q.items[q.head:i])
		q.items[q.head] = nil
		q.head++
		if q.head > 1024 && q.head*2 > len(q.items) {
			q.items = append(q.items[:0], q.items[q.head:]...)
			q.head = 0
		}
		return s
	}
	return nil
}

type writeItem struct {
	seg  *segState
	bp   *[]byte
	data []byte
	off  int64
	held int64

	// What the inline PAR2 verification needs to place the part.
	fileSize    int64
	part, total int
}

type jobRun struct {
	e     *Engine
	j     job.Job
	dir   string
	files []*fileState
	segs  []*segState
	total int

	mu        sync.Mutex
	snap      []dl.Server
	hgen      uint64 // health generation the queues were routed under
	queues    map[int64]*queue
	wake      chan struct{}
	active    map[string]bool
	nDone     int
	nDead     int
	nHeld     int
	nInflight int
	bytesDone int64
	bytesAll  int64
	unflushed int
	// unflushedBytes counts decoded bytes completed since the last flush;
	// drained is closed (and replaced) when a flush takes them over.
	unflushedBytes int64
	prioSkip       atomic.Uint64  // flush epoch whose wait already ran out
	ckpt           sync.WaitGroup // the checkpoint loop of the current run
	flushMu        sync.Mutex     // one flush at a time
	drained        chan struct{}
	err            error

	spaceLow atomic.Bool // the job is in (or entering) waiting_for_space
	enospc   atomic.Bool // a write failed with no space left
	enospcAt atomic.Int64

	decoded         atomic.Int64
	missing, failed atomic.Int64

	writeQ   chan writeItem
	kick     chan struct{}
	ckptKick chan struct{}

	p2      *par2Job // inline PAR2 verification; nil when the job has none
	failWhy string   // why the job failed, when the engine decided that itself
}

func (r *jobRun) setPhase(s *segState, p segPhase) {
	switch s.phase {
	case phDone:
		r.nDone--
	case phDead:
		r.nDead--
	case phInflight:
		r.nInflight--
	case phHeld:
		r.nHeld--
	}
	s.phase = p
	switch p {
	case phDone:
		r.nDone++
	case phDead:
		r.nDead++
	case phInflight:
		r.nInflight++
	case phHeld:
		r.nHeld++
	}
}

func (r *jobRun) wakeLocked() {
	close(r.wake)
	r.wake = make(chan struct{})
}

func (r *jobRun) poke() {
	select {
	case r.kick <- struct{}{}:
	default:
	}
}

func (r *jobRun) fail(err error) {
	r.mu.Lock()
	if r.err == nil {
		r.err = err
	}
	r.mu.Unlock()
	r.poke()
}

// routeLocked puts a segment in the queue of the best server rank that has
// not yet failed it, or declares it dead when every eligible server has.
//
// A server marked down (health.go) is passed over while another server that
// has not failed the segment is up. When none is, the segment queues for the
// down server anyway and waits there for its probe.
func (r *jobRun) routeLocked(s *segState) {
	for pass := range 2 {
		for _, srv := range r.snap {
			if _, tried := s.tried[srv.ID]; tried {
				continue
			}
			if pass == 0 && r.e.health.isDown(srv.ID) {
				continue
			}
			r.setPhase(s, phQueued)
			rk := rankOf(srv)
			q := r.queues[rk]
			if q == nil {
				q = &queue{}
				r.queues[rk] = q
			}
			q.push(s)
			return
		}
	}
	if len(r.snap) == 0 {
		r.setPhase(s, phNew)
		return
	}
	r.setPhase(s, phDead)
}

// rebuildLocked re-routes every waiting segment. clearFailed also forgets
// non-definitive errors: a changed server set is a reason to try again.
func (r *jobRun) rebuildLocked(clearFailed bool) {
	r.hgen = r.e.health.gen.Load()
	r.queues = map[int64]*queue{}
	for _, s := range r.segs {
		if s.phase == phDone || s.phase == phInflight || s.phase == phHeld {
			continue
		}
		for id, k := range s.tried {
			if clearFailed && k == triedFailed {
				delete(s.tried, id)
			}
		}
		r.routeLocked(s)
	}
	r.wakeLocked()
}

// refresh re-reads the eligible servers. Workers call it before every
// assignment, so a disabled or over-quota server stops getting work at once.
func (r *jobRun) refresh() {
	srvs := r.e.eligible()
	r.mu.Lock()
	defer r.mu.Unlock()
	same := len(srvs) == len(r.snap)
	for i := 0; same && i < len(srvs); i++ {
		same = srvs[i].ID == r.snap[i].ID && rankOf(srvs[i]) == rankOf(r.snap[i])
	}
	r.snap = srvs
	if !same {
		r.rebuildLocked(true)
		r.poke()
	} else if r.hgen != r.e.health.gen.Load() {
		r.rebuildLocked(false) // a server went down or came back
		r.poke()
	}
}

func (r *jobRun) finishedLocked() bool {
	if p := r.p2; p != nil && !p.gateOpen.Load() {
		return false // the PAR2 set is not known yet; held segments are not 'done'
	}
	if r.nDone+r.nHeld == r.total {
		return true
	}
	return r.nInflight == 0 && r.nDone+r.nDead+r.nHeld == r.total && len(r.snap) > 0
}

// claim hands the worker of server id its next segment. ok is false when the
// server is gone or the worker's slot index exceeds its Slots: the worker
// must exit.
func (r *jobRun) claim(id string, slot int) (srv dl.Server, s *segState, wake <-chan struct{}, ok bool) {
	r.refresh()
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.snap, func(x dl.Server) bool { return x.ID == id })
	if i < 0 || slot >= max(r.snap[i].Slots, 1) {
		return srv, nil, nil, false
	}
	srv = r.snap[i]
	probe := false
	if h := r.e.health; h.gated(id, r.snap) {
		if !h.admit(id) {
			return srv, nil, r.wake, true // down: wait for the cool-off
		}
		probe = true
	}
	accept := func(s *segState) bool { _, t := s.tried[id]; return !t && r.claimOKLocked(s) }
	if q := r.queues[rankOf(srv)]; q != nil {
		s = q.pop(accept)
	}
	if s == nil && probe {
		// Everything was routed to the other servers: the probe takes an
		// article they have not fetched yet.
		for _, o := range r.snap {
			if q := r.queues[rankOf(o)]; q != nil && o.ID != id {
				if s = q.pop(accept); s != nil {
					break
				}
			}
		}
	}
	if probe {
		if s == nil {
			r.e.health.endProbe(id)
		} else {
			r.e.health.setProbe(id, s)
		}
	}
	if s != nil {
		r.setPhase(s, phInflight)
	}
	return srv, s, r.wake, true
}

// settle ends a worker's claim on s without a result from server id: it
// records kind (if non-zero) and routes the segment onward.
func (r *jobRun) settle(s *segState, id string, kind triedKind) {
	r.e.health.release(s)
	r.mu.Lock()
	if kind != 0 {
		if s.tried == nil {
			s.tried = map[string]triedKind{}
		}
		s.tried[id] = kind
	}
	r.routeLocked(s)
	r.wakeLocked()
	fin := r.finishedLocked()
	r.mu.Unlock()
	if fin {
		r.poke()
	}
	if kind == triedMissing && r.p2 != nil {
		r.p2.dirty.Store(true)
		r.poke()
	}
}

func (r *jobRun) markDone(it writeItem) {
	s := it.seg
	r.mu.Lock()
	r.setPhase(s, phDone)
	setBit(s.file.bitmap, s.idx)
	s.file.ckptDirty = true
	r.bytesDone += s.seg.Bytes
	r.unflushed++
	r.unflushedBytes += int64(len(it.data))
	s.file.nDone++
	fileDone := s.file.nDone == len(s.file.segs)
	kick := r.unflushed >= r.e.o.CheckpointBatch || r.unflushedBytes >= r.e.o.CheckpointBytes
	fin := r.finishedLocked()
	r.mu.Unlock()
	if fileDone && r.e.o.OnFileComplete != nil {
		r.e.o.OnFileComplete(r.j.ID, s.file.name, filepath.Join(r.dir, s.file.name))
	}
	r.decoded.Add(int64(len(it.data)))
	if !r.e.st.off {
		r.e.st.decodedBytes.Add(int64(len(it.data)))
	}
	if kick {
		select {
		case r.ckptKick <- struct{}{}:
		default:
		}
	}
	if fin || (fileDone && s.file.kind == kindIndex) {
		r.poke()
	}
}

// spaceHeld reports whether fetching must stop for lack of space: a write
// failed for it, the job is waiting, or IncompleteDir is below its floor.
func (r *jobRun) spaceHeld() bool {
	if r.spaceLow.Load() || r.enospc.Load() {
		return true
	}
	low, _ := r.e.lowSpace(r.e.o.IncompleteDir, r.e.o.MinFreeIncomplete)
	return low
}

// checkSpace moves the job to waiting_for_space when IncompleteDir is short
// of room (or a write ran out of it) and back to downloading when space
// returns. Nothing is deleted either way.
func (r *jobRun) checkSpace(ctx context.Context) {
	e := r.e
	low, why := e.lowSpace(e.o.IncompleteDir, e.o.MinFreeIncomplete)
	if r.enospc.Load() {
		if since := time.Since(time.Unix(0, r.enospcAt.Load())); !low && since >= e.spaceInterval() {
			r.enospc.Store(false) // try again; a new ENOSPC re-arms it
		} else {
			low = true
			if why == "" {
				why = fmt.Sprintf("no space left on %s (a write failed); waiting", e.o.IncompleteDir)
			}
		}
	}
	waiting := r.spaceLow.Load()
	switch {
	case low && !waiting:
		r.spaceLow.Store(true)
		if err := e.o.Jobs.Transition(ctx, r.j.ID, job.WaitingForSpace, why); err != nil {
			r.spaceLow.Store(false)
			e.log.Debug("engine: cannot wait for space", "job", r.j.ID, "err", err)
			return
		}
		e.log.Warn("engine: low disk space, job waiting", "job", r.j.ID, "reason", why)
	case !low && waiting:
		if err := e.o.Jobs.Transition(ctx, r.j.ID, job.Downloading, ""); err != nil {
			e.log.Debug("engine: cannot resume after waiting for space", "job", r.j.ID, "err", err)
			return
		}
		r.spaceLow.Store(false)
		e.log.Info("engine: space available again, job resumed", "job", r.j.ID)
	}
}

func (r *jobRun) writerLoop() {
	e := r.e
	for it := range r.writeQ {
		// Another job's final fsync gets the disk first (GONZBD-112).
		r.prioSkip.Store(e.prio.wait(r.prioSkip.Load(), e.o.CheckpointInterval))
		t0 := e.st.start()
		_, err := it.seg.file.w.WriteAt(it.data, it.off)
		if !e.st.off {
			e.st.writeHist.Observe(time.Since(t0))
			e.st.writeQueued.Add(-1)
		}
		if err == nil {
			r.inlineFeed(it)
		}
		e.addBuffered(-int64(len(it.data)))
		e.putBuf(it.bp)
		e.mem.release(it.held)
		if errors.Is(err, syscall.ENOSPC) {
			// The segment is not done: put it back, stop fetching and let
			// the run loop move the job to waiting_for_space.
			it.seg.file.covered.Add(-int64(len(it.data)))
			r.enospc.Store(true)
			r.enospcAt.Store(time.Now().UnixNano())
			e.space.invalidate()
			r.settle(it.seg, "", 0)
			r.poke()
			continue
		}
		if err != nil {
			r.fail(fmt.Errorf("write %s: %w", it.seg.file.name, err))
			continue
		}
		r.markDone(it)
		r.throttleDirty()
	}
}

// throttleDirty holds a writer while twice CheckpointBytes are written but
// not fsynced, until the checkpoint loop takes them over. It keeps the
// job's share of the disk's write backlog bounded, so another job's fsync
// is not queued behind a gigabyte of this job's data. The wait is capped at
// one checkpoint interval so a stopped checkpoint loop cannot hold writers.
func (r *jobRun) throttleDirty() {
	r.mu.Lock()
	over, ch := r.unflushedBytes >= 2*r.e.o.CheckpointBytes, r.drained
	r.mu.Unlock()
	if !over {
		return
	}
	t := time.NewTimer(r.e.o.CheckpointInterval)
	defer t.Stop()
	select {
	case <-ch:
	case <-t.C:
	}
}

func (r *jobRun) ensureWorkers(ctx context.Context, wg *sync.WaitGroup) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, srv := range r.snap {
		for slot := range max(srv.Slots, 1) {
			key := fmt.Sprintf("%s#%d", srv.ID, slot)
			if r.active[key] {
				continue
			}
			r.active[key] = true
			wg.Go(func() {
				defer func() {
					r.mu.Lock()
					delete(r.active, key)
					r.mu.Unlock()
				}()
				r.worker(ctx, srv.ID, slot)
			})
		}
	}
}

func (r *jobRun) worker(ctx context.Context, id string, slot int) {
	for {
		if r.e.waitResumed(ctx) != nil {
			return
		}
		if r.spaceHeld() {
			t := time.NewTimer(50 * time.Millisecond)
			select {
			case <-t.C:
			case <-ctx.Done():
			}
			t.Stop()
			if ctx.Err() != nil {
				return
			}
			continue
		}
		srv, s, wake, ok := r.claim(id, slot)
		if !ok {
			return
		}
		if s == nil {
			t := time.NewTimer(100 * time.Millisecond)
			select {
			case <-wake:
			case <-t.C:
			case <-ctx.Done():
			}
			t.Stop()
			if ctx.Err() != nil {
				return
			}
			continue
		}
		r.process(ctx, srv, s)
		if ctx.Err() != nil {
			return
		}
	}
}

func (r *jobRun) record(serverID string, n int64, o dl.Outcome) {
	if st := r.e.st; !st.off {
		switch o {
		case dl.OK:
			st.articlesOK.Add(1)
		case dl.Missing:
			st.articlesMissing.Add(1)
		default:
			st.articlesFailed.Add(1)
		}
	}
	if u := r.e.o.Usage; u != nil {
		u.Record(serverID, n, o)
	}
}

// gated reports whether server id is down with another server up.
func (r *jobRun) gated(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.e.health.gated(id, r.snap)
}

func (e *Engine) backoff(attempt int) time.Duration {
	d := e.o.Backoff << min(attempt-1, 6)
	return min(d, 10*time.Second)
}

// process fetches, decodes and queues the write of one segment. One pooled
// buffer, presized from the segment's declared size, carries the article from
// the socket through the in-place yEnc decode to the disk write (GONZBD-118);
// it goes back to the pool wherever the segment ends. The segment's memory is
// held from before the fetch until its write completes.
func (r *jobRun) process(ctx context.Context, srv dl.Server, s *segState) {
	e := r.e
	est := max(s.seg.Bytes, 1)
	held, err := e.mem.acquire(ctx, est)
	if err != nil {
		r.settle(s, "", 0)
		return
	}
	handedOff := false
	var bp *[]byte // the article buffer; owned here until handed to the writer
	defer func() {
		if !handedOff {
			e.mem.release(held)
			if bp != nil {
				e.putBuf(bp)
			}
		}
	}()
	if err := e.lim.take(ctx, est); err != nil {
		r.settle(s, "", 0)
		return
	}

	slot := e.slotSem(srv)
	for attempt := 1; ; attempt++ {
		if _, err := slot.acquire(ctx, 1); err != nil {
			r.settle(s, "", 0)
			return
		}
		if bp == nil {
			bp = e.getBuf(s.seg.Bytes)
		}
		// On error Body returns its dst, so a buffer that grew keeps the
		// capacity it had; after success *bp is the grown slice.
		*bp, err = srv.Fetcher.Body(ctx, s.seg.MessageID, (*bp)[:0])
		slot.release(1)
		if err == nil {
			e.health.ok(srv.ID, srv.Name)
			break
		}
		if ctx.Err() != nil {
			r.settle(s, "", 0)
			return
		}
		if errors.Is(err, nntp.ErrArticleNotFound) {
			e.health.ok(srv.ID, srv.Name)
			r.record(srv.ID, 0, dl.Missing)
			r.missing.Add(1)
			r.settle(s, srv.ID, triedMissing)
			return
		}
		r.record(srv.ID, 0, dl.Failed)
		r.failed.Add(1)
		if nntp.IsConnectionError(err) {
			e.health.failed(srv.ID, srv.Name, err)
			if r.gated(srv.ID) {
				// The server is down and another one can serve: no retry
				// here; the segment is routed to the others.
				r.settle(s, "", 0)
				return
			}
		}
		if !nntp.IsTransient(err) || attempt >= e.o.MaxAttempts {
			r.settle(s, srv.ID, triedFailed)
			return
		}
		if !e.st.off {
			e.st.retries.Add(1)
		}
		t := time.NewTimer(e.backoff(attempt))
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			r.settle(s, "", 0)
			return
		}
		if r.gated(srv.ID) { // it went down while this article was backing off
			r.settle(s, "", 0)
			return
		}
	}

	td := e.st.start()
	info, out, derr := yenc.DecodeArticleInPlace(*bp)
	if !e.st.off {
		e.st.decodeNs.Add(int64(time.Since(td)))
	}
	if derr == nil {
		derr = r.place(s, info, len(out))
	}
	if derr != nil {
		e.log.Debug("engine: bad article", "job", r.j.ID, "server", srv.ID, "id", s.seg.MessageID, "err", derr)
		r.record(srv.ID, 0, dl.Failed)
		r.failed.Add(1)
		r.settle(s, srv.ID, triedFailed)
		return
	}
	r.record(srv.ID, int64(len(out)), dl.OK)
	e.lim.credit(est - int64(len(out)))
	e.addBuffered(int64(len(out)))
	it := writeItem{seg: s, bp: bp, data: out, off: info.Begin - 1, held: held,
		fileSize: info.FileSize, part: info.Part, total: info.Total}
	select {
	case r.writeQ <- it:
		if !e.st.off {
			e.st.writeQueued.Add(1)
		}
		handedOff = true
		s.file.covered.Add(int64(len(out)))
	case <-ctx.Done():
		e.addBuffered(-int64(len(out)))
		r.settle(s, "", 0)
	}
}

// absentSegments counts the segment numbers an NZB file skips between 1 and
// its highest number. Such articles were never posted (or were dropped from
// the NZB), so the file would otherwise be published with a zero-filled hole.
func absentSegments(segs []nzb.Segment) int {
	seen := make(map[int]bool, len(segs))
	hi := 0
	for _, s := range segs {
		if s.Number < 1 {
			continue
		}
		seen[s.Number] = true
		hi = max(hi, s.Number)
	}
	return hi - len(seen)
}

// gaps explains files the NZB does not fully cover: skipped segment numbers,
// or (when nothing was resumed from a checkpoint) decoded bytes that fall
// short of the size the yEnc headers declare. Empty when every file is whole.
func (r *jobRun) gaps(skip func(*fileState) bool) string {
	var absent, short int
	for _, fs := range r.files {
		if skip != nil && skip(fs) {
			continue
		}
		absent += fs.absent
		if fs.absent > 0 || fs.resumed || fs.anyDead() {
			continue // dead segments are reported as missing articles
		}
		if size := fs.size.Load(); size > 0 && fs.covered.Load() != size {
			short++
		}
	}
	switch {
	case absent > 0 && short > 0:
		return fmt.Sprintf("the NZB lacks %d segment(s) and %d file(s) are shorter than their declared size; the output would have holes", absent, short)
	case absent > 0:
		return fmt.Sprintf("the NZB lacks %d segment(s) (gaps in segment numbering); the output would have holes", absent)
	case short > 0:
		return fmt.Sprintf("%d file(s) are not fully covered by the NZB's articles; the output would have holes", short)
	}
	return ""
}

func (fs *fileState) anyDead() bool {
	for _, s := range fs.segs {
		if s.phase == phDead {
			return true
		}
	}
	return false
}

// place validates where a decoded part goes and makes sure its file exists.
func (r *jobRun) place(s *segState, info yenc.PartInfo, n int) error {
	if info.Begin < 1 || info.Begin-1+int64(n) > info.FileSize {
		return fmt.Errorf("part range %d-%d outside file size %d", info.Begin, info.End, info.FileSize)
	}
	return s.file.open(r.dir, info.FileSize, r.e.wrapWriter)
}

// outcome of running a job's download phase.
type outcome int

const (
	outDone outcome = iota
	outInterrupted
	outError
	outFail // the engine decided the job cannot succeed; r.failWhy says why
)

// run downloads until every segment is done or dead, ctx ends or a write fails.
func (r *jobRun) run(ctx context.Context) outcome {
	wctx, stopWorkers := context.WithCancel(ctx)
	defer stopWorkers()

	r.writeQ = make(chan writeItem, writeQueueDepth)
	var wg, wr, aux sync.WaitGroup
	for range writers {
		wr.Go(r.writerLoop)
	}
	actx, stopAux := context.WithCancel(context.WithoutCancel(ctx))
	// The checkpoint loop is not joined here: it may sit in an fsync, and
	// the job's slot must not wait for that. runJob joins it (r.ckpt) before
	// the next run and before closing the files.
	r.ckpt.Go(func() { r.checkpointLoop(actx) })
	aux.Go(func() { r.progressLoop(actx) })

	out := outDone
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		r.refresh()
		r.checkSpace(ctx)
		r.par2Step()
		r.ensureWorkers(wctx, &wg)
		r.mu.Lock()
		fin, err := r.finishedLocked(), r.err
		r.mu.Unlock()
		if err != nil {
			out = outError
			break
		}
		if fin {
			break
		}
		select {
		case <-ctx.Done():
			out = outInterrupted
		case <-t.C:
		case <-r.kick:
		}
		if out == outInterrupted {
			break
		}
	}
	stopWorkers()
	wg.Wait()
	close(r.writeQ)
	wr.Wait() // every fetched segment is written (or failed) before the final checkpoint
	stopAux()
	aux.Wait()
	return out
}

func (r *jobRun) progress() Progress {
	r.mu.Lock()
	p := Progress{
		JobID: r.j.ID, BytesDone: r.bytesDone, BytesTotal: r.bytesAll,
		ArticlesTotal: r.total - r.nHeld, ArticlesOK: r.nDone, Waiting: len(r.snap) == 0,
	}
	r.mu.Unlock()
	p.ArticlesMissing = int(r.missing.Load())
	p.ArticlesFailed = int(r.failed.Load())
	p.DecodedBytes = r.decoded.Load()
	p.Paused = r.e.isPaused()
	return p
}

func (r *jobRun) publish(p Progress) {
	if ev := r.e.o.Events; ev != nil {
		ev.Publish("job", r.j.ID, p)
	}
}

func (r *jobRun) progressLoop(ctx context.Context) {
	t := time.NewTicker(r.e.o.ProgressInterval)
	defer t.Stop()
	lastT, lastB := time.Now(), r.decoded.Load()
	var speed float64
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			b := r.decoded.Load()
			inst := float64(b-lastB) / max(now.Sub(lastT).Seconds(), 1e-3)
			if speed == 0 {
				speed = inst
			} else {
				speed = 0.7*speed + 0.3*inst
			}
			lastT, lastB = now, b
			p := r.progress()
			p.Speed = int64(speed)
			if speed >= 1 {
				p.ETA = time.Duration(float64(max(p.BytesTotal-p.BytesDone, 0)) / speed * float64(time.Second))
				p.ETASeconds = int64(p.ETA / time.Second)
			}
			r.publish(p)
		}
	}
}

// prepare reads the job's NZB and builds its files and segments.
func (e *Engine) prepare(ctx context.Context, j job.Job) (*jobRun, error) {
	data, err := e.o.Jobs.NZB(ctx, j.ID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("job has no NZB")
	}
	docs, err := nzb.Open(j.Name+".nzb", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse NZB: %w", err)
	}
	r := &jobRun{
		e: e, j: j, dir: filepath.Join(e.o.IncompleteDir, j.ID),
		queues: map[int64]*queue{}, wake: make(chan struct{}), active: map[string]bool{},
		kick: make(chan struct{}, 1), ckptKick: make(chan struct{}, 1), drained: make(chan struct{}),
	}
	seen := map[string]int{}
	for _, d := range docs {
		for _, f := range d.Files {
			if len(f.Segments) == 0 {
				continue
			}
			name := f.Filename
			if name == "" {
				name = "unnamed"
			}
			if n := seen[name]; n > 0 {
				seen[name]++
				name = fmt.Sprintf("%d.%s", n+1, name)
			} else {
				seen[name] = 1
			}
			fs := newFileState(len(r.files), name, f)
			fs.absent = absentSegments(f.Segments)
			fs.kind, fs.blocks = classify(name)
			for i, sg := range f.Segments {
				fs.bytes += sg.Bytes
				s := &segState{file: fs, idx: i, seg: sg}
				fs.segs = append(fs.segs, s)
				r.segs = append(r.segs, s)
				r.bytesAll += sg.Bytes
			}
			r.files = append(r.files, fs)
		}
	}
	r.total = len(r.segs)
	if r.total == 0 {
		return nil, errors.New("NZB contains no files")
	}
	if err := os.MkdirAll(r.dir, 0o755); err != nil { //nolint:gosec // downloads are meant to be readable
		return nil, fmt.Errorf("create %s: %w", r.dir, err)
	}
	if e.o.OnJobStart != nil {
		names := make([]string, len(r.files))
		for i, f := range r.files {
			names[i] = f.name
		}
		e.o.OnJobStart(j, names)
	}
	if err := r.loadCheckpoints(ctx); err != nil {
		return nil, err
	}
	r.initPar2()
	return r, nil
}

func (e *Engine) failJob(ctx context.Context, id, why string) {
	if err := e.o.Jobs.Transition(ctx, id, job.Failed, why); err != nil {
		e.log.Error("engine: cannot fail job", "job", id, "err", err)
	}
}

// runJob drives one job from downloading to a terminal state (or back to the
// queue on shutdown). Cancel handles the cancelled transition itself.
func (e *Engine) runJob(ctx context.Context, j job.Job) {
	bg := context.WithoutCancel(ctx)
	r, err := e.prepare(ctx, j)
	if err != nil {
		if ctx.Err() == nil {
			e.log.Error("engine: cannot prepare job", "job", j.ID, "err", err)
			e.failJob(bg, j.ID, "cannot start download: "+err.Error())
			return
		}
		e.interrupted(ctx, bg, j.ID)
		return
	}
	e.trackRun(r, true)
	defer e.trackRun(r, false)
	res := r.run(ctx)
	for res == outDone && r.p2 != nil {
		again, why := r.par2Next(bg)
		if why != "" {
			r.failWhy, res = why, outFail
			break
		}
		if !again {
			break
		}
		r.ckpt.Wait()
		res = r.run(ctx)
	}
	// Every article is fetched and written. The final checkpoint below fsyncs
	// the files, which on a busy disk takes seconds; the next job must not
	// wait for it (GONZBD-106).
	e.releaseSlot(j.ID)
	graceful := res != outInterrupted || !e.crash
	if graceful && !errors.Is(context.Cause(ctx), errCancelled) {
		e.prio.begin()
		err := r.flush(bg)
		e.prio.end()
		if err != nil {
			e.log.Warn("engine: final checkpoint failed", "job", j.ID, "err", err)
		}
	}
	r.ckpt.Wait()
	for _, fs := range r.files {
		if err := fs.closeFile(r.dir); err != nil {
			e.log.Warn("engine: closing file", "job", j.ID, "file", fs.name, "err", err)
		}
	}
	switch res {
	case outInterrupted:
		e.interrupted(ctx, bg, j.ID)
	case outFail:
		e.failJob(bg, j.ID, r.failWhy)
	case outError:
		if r.failWhy != "" {
			r.p2.saveEarly(bg)
			e.failJob(bg, j.ID, r.failWhy)
			break
		}
		e.failJob(bg, j.ID, "download stopped: "+r.err.Error())
	default:
		e.finish(bg, ctx, r)
	}
	r.publish(r.progress())
}

func (e *Engine) interrupted(ctx, bg context.Context, id string) {
	if c := context.Cause(ctx); errors.Is(c, errCancelled) || errors.Is(c, errLeftDownloading) || e.crash {
		return
	}
	if err := e.o.Jobs.Transition(bg, id, job.Queued, ""); err != nil {
		e.log.Warn("engine: cannot requeue job on shutdown", "job", id, "err", err)
	}
}

// finish decides a completed download phase: fail with counts when articles
// are missing everywhere and PAR2 cannot rebuild them, otherwise hand off or publish.
func (e *Engine) finish(ctx, runCtx context.Context, r *jobRun) {
	if why := r.failureWhy(); why != "" {
		e.failJob(ctx, r.j.ID, why)
		return
	}
	if e.o.OnDownloaded != nil {
		e.o.OnDownloaded(ctx, r.j.ID)
		return
	}
	if err := e.publish(ctx, runCtx, r.j); err != nil {
		if errors.Is(err, errPublishInterrupted) {
			return // stays waiting_for_space; the next start requeues it
		}
		e.log.Error("engine: publish failed", "job", r.j.ID, "err", err)
		e.failJob(ctx, r.j.ID, "publishing output failed: "+err.Error())
	}
}

// failureWhy explains why a finished download phase cannot be published:
// articles missing everywhere, or holes in the NZB's coverage. Files that
// PAR2 can rebuild are left to the repair stage.
func (r *jobRun) failureWhy() string {
	skip := r.par2Covers
	var missing, failed int
	r.mu.Lock()
	for _, s := range r.segs {
		if s.phase != phDead || skip(s.file) {
			continue
		}
		all := true
		for _, k := range s.tried {
			all = all && k == triedMissing
		}
		if all {
			missing++
		} else {
			failed++
		}
	}
	r.mu.Unlock()
	if gaps := r.gaps(skip); gaps != "" {
		return gaps
	}
	if missing+failed > 0 {
		why := fmt.Sprintf("%d of %d articles missing on all servers", missing, r.total)
		if failed > 0 {
			why = fmt.Sprintf("%d of %d articles missing on all servers; %d could not be fetched (errors after retries)", missing, r.total, failed)
			if missing == 0 {
				why = fmt.Sprintf("%d of %d articles could not be fetched (errors after retries)", failed, r.total)
			}
		}
		if o := r.e.health.outage(); o != "" {
			why += " (" + o + ")"
		}
		return why
	}
	return ""
}
