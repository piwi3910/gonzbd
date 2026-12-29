package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nzb"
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

// routePasses is how many passes routeLocked makes; a held server is routable
// only from heldPass on.
const (
	routePasses = 4
	heldPass    = 3
)

type triedKind uint8

const (
	triedMissing triedKind = iota + 1 // the server answered 430, 423, 451 or 411
	triedFailed                       // errors after retries, or a corrupt article
	triedGroup                        // another entry of the server's provider group answered 430, 423, 451 or 411
)

// writers is how many goroutines write a job's chunks, and chunkQueueDepth
// how many decoded chunks (each a read buffer) wait for each of them: the
// bounded handoff between the connections and the disk (GONZBD-121). A file's
// chunks always go to the same writer, so two writers never contend for one
// file's lock.
const (
	writers         = 2
	chunkQueueDepth = 2
)

type segState struct {
	file *fileState
	// doneAt and lagN are set while the segment waits for its bytes to become
	// committable (FsyncLag); guarded by jobRun.mu.
	doneAt time.Time
	lagN   int64
	idx    int
	seg    nzb.Segment
	phase  segPhase
	tried  map[string]triedKind // servers that cannot supply it; guarded by jobRun.mu
	// missedElsewhere is set (under jobRun.mu) when a server answered
	// missing. Whoever claims the segment next reads it without the lock: the
	// claim itself is made under the lock, which orders the write before it.
	missedElsewhere bool

	// off and n are where the written article lies in its file (decoded
	// bytes), valid once the segment is done in this run or its file's geometry
	// is known (see fileState.spans). Guarded by jobRun.mu.
	off, n int64
	// qrank and qsrv name the queue routeLocked put the segment in: the server
	// when automatic ranking sent it to one server alone, else the rank. A
	// boosted segment (see boost.go) is taken only by a server of that rank.
	qrank int64
	qsrv  string
}

// beyondRetention reports whether srv keeps articles for fewer days than s
// has existed, so it is asked after the servers that reach s. It reads a few
// integers and allocates nothing; a server without retention or a file
// without a date is never put behind another (GONZBD-152).
func (s *segState) beyondRetention(srv *dl.Server) bool {
	return datedBeyond(s.file.date, srv)
}

// datedBeyond is beyondRetention for an article posted at date, unix seconds.
func datedBeyond(date int64, srv *dl.Server) bool {
	if srv.RetentionDays <= 0 || date <= 0 {
		return false
	}
	return time.Now().Unix()-date > int64(srv.RetentionDays)*86400
}

// skips reports whether srv is never asked for s: its SkipPastRetention
// option is on and the article is older than its retention (GONZBD-180).
func (s *segState) skips(srv *dl.Server) bool {
	return srv.SkipPastRetention && s.beyondRetention(srv)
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
		if s.phase != phQueued {
			// A boosted segment (boost.go) leaves its queue entry behind when a
			// worker takes it from the hot list: drop that copy.
			copy(q.items[q.head+1:i+1], q.items[q.head:i])
			q.items[q.head] = nil
			q.head++
			continue
		}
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

type jobRun struct {
	e *Engine
	j job.Job
	// catLim is the speed cap of the job's category; nil without category settings.
	catLim *limiter
	// jobLim is the job's own speed limit (GONZBD-252); nil while it has none, so
	// a job without a limit pays one atomic load per article and no lock.
	jobLim atomic.Pointer[limiter]
	// catKey is the PolicyKey of the job's category; scopeCache is the cap a
	// schedule rule scoped to it puts on the run (see scope.go).
	catKey     string
	scopeCache atomic.Pointer[scopeCache]
	dir        string
	files      []*fileState
	segs       []*segState
	total      int

	mu     sync.Mutex
	gone   chan struct{} // closed when the run ends (trackRun)
	snap   []dl.Server
	hgen   uint64 // health generation the queues were routed under
	queues map[int64]*queue
	// hot lists the queued segments streaming boosts (boost.go) want first, and
	// boosts the readers that asked; both are guarded by mu.
	hot    []*segState
	boosts map[*streamBoost]struct{}
	// pq holds, per server, the segments automatic ranking sent to that server
	// alone (see preferred); empty while ranking is off.
	pq map[string]*queue
	// busy counts, per server, the workers of this job that hold a segment.
	busy      map[string]int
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
	// lagQ holds the segments done but not yet committable, oldest first,
	// from lagHead on; dirtyBytes is their decoded size (FsyncLag).
	lagQ       []*segState
	lagHead    int
	dirtyBytes int64
	// syncingBytes is the part of the lagged bytes a running flush has taken
	// over and not yet fsynced: still unsynced, so still counted by the dirty
	// bound.
	syncingBytes int64
	prioSkip     atomic.Uint64 // flush epoch whose wait already ran out
	// dirtyBound is where writers wait for a flush when the lag is on (see
	// Engine.dirtyBound); fixed when the run is prepared.
	dirtyBound int64
	ckpt       sync.WaitGroup // the checkpoint loop of the current run
	flushMu    sync.Mutex     // one flush at a time
	counted    int64          // decoded bytes already told to Options.OwnerUsage; flushMu
	drained    chan struct{}
	err        error

	spaceLow atomic.Bool // the job is in (or entering) waiting_for_space
	enospc   atomic.Bool // a write failed with no space left
	enospcAt atomic.Int64

	decoded         atomic.Int64
	missing, failed atomic.Int64

	// forced is set by Engine.Force: the run ignores the global pause and
	// only honours the hard free-space floor. forceCh is closed with it.
	forced    atomic.Bool
	forceCh   chan struct{}
	forceOnce sync.Once
	// srvBytes counts decoded bytes by server id (*atomic.Int64), for the
	// per-job server split in progress events.
	srvBytes sync.Map
	// srvCnt counts what each server did for this run (*srvCounter), and
	// series samples the bytes over time, for the job detail view.
	srvCnt sync.Map
	series seriesRec
	// p2avail is the recovery blocks the NZB's PAR2 files offer, as far as
	// known; progress reads it from another goroutine than par2 writes it.
	p2avail atomic.Int64

	chunkQ   [writers]chan chunk
	kick     chan struct{}
	ckptKick chan struct{}

	// hopeDirty is set when a segment became dead (missing on every server);
	// hopeAt is when hopelessStep last counted. See hopeless.go.
	// rank is the urgency of the job when jobs share connections: lower first
	// (priority, then the order the jobs started in).
	rank int64
	// lastClaim is when a worker last took an article (unix nanoseconds): a job
	// that has not for IdleSpillAfter is stalled and leaves the setting's count.
	lastClaim atomic.Int64
	hopeDirty atomic.Bool
	hopeAt    time.Time

	p2         *par2Job   // inline PAR2 verification; nil when the job has none
	failReason job.Reason // the reason that goes with failWhy
	failWhy    string     // why the job failed, when the engine decided that itself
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
//
// Retention orders servers, it never forbids one: a server whose retention is
// shorter than the article's age is tried after the servers that reach it, but
// still tried when none does, since providers often keep articles longer than
// they advertise. The one exception is a server with its SkipPastRetention
// option on (GONZBD-180): it is never asked for such an article, and when
// every server skips it the article counts as missing.
//
// A server the provider-hours tuner holds (GONZBD-243, dl.Server.Held) comes
// last: it is routable only in the final pass, so it gets the articles every
// other server has failed to supply and nothing else.
func (r *jobRun) routeLocked(s *segState) {
	for pass := range routePasses {
		for i := range r.snap {
			if !r.routable(s, i, pass) {
				continue
			}
			j, ranked := r.preferred(s, i, pass)
			srv := r.snap[j]
			r.setPhase(s, phQueued)
			s.qrank, s.qsrv = rankOf(srv), ""
			if ranked {
				s.qsrv = srv.ID
				// Automatic ranking (GONZBD-204): the segment waits for the
				// server measured best for its age, not for any server of the tier.
				q := r.pq[srv.ID]
				if q == nil {
					q = &queue{}
					r.pq[srv.ID] = q
				}
				q.push(s)
				return
			}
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

// routable reports whether server i of the snapshot may be asked for s in the
// given routing pass (see routeLocked).
func (r *jobRun) routable(s *segState, i, pass int) bool {
	srv := r.snap[i]
	if _, tried := s.tried[srv.ID]; tried {
		return false
	}
	if s.skips(&r.snap[i]) {
		return false // the server is set to not be asked for articles this old
	}
	if r.e.health.optSkipped(srv.ID, r.snap) {
		return false // an optional server in its back-off: nothing waits for it
	}
	if pass == 0 && s.beyondRetention(&r.snap[i]) {
		return false // ask the servers that reach it first
	}
	if pass < 2 && r.e.health.isDown(srv.ID) {
		return false
	}
	if pass < heldPass && srv.Held {
		return false // held in a bad hour: only the articles nobody else has
	}
	return true
}

// rebuildLocked re-routes every waiting segment. clearFailed also forgets
// non-definitive errors: a changed server set is a reason to try again.
func (r *jobRun) rebuildLocked(clearFailed bool) {
	r.hgen = r.e.health.gen.Load()
	r.queues = map[int64]*queue{}
	r.pq = map[string]*queue{}
	r.hot = r.hot[:0]
	defer r.refreshHotLocked()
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
	r.e.health.expire()
	srvs := r.e.eligible()
	r.mu.Lock()
	defer r.mu.Unlock()
	same := len(srvs) == len(r.snap)
	for i := 0; same && i < len(srvs); i++ {
		same = srvs[i].ID == r.snap[i].ID && rankOf(srvs[i]) == rankOf(r.snap[i]) && srvs[i].Held == r.snap[i].Held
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
	if why, down := r.e.health.requiredDown(); why != "" && !down[id] {
		return srv, nil, r.wake, true // a required server is down: downloads wait for it
	}
	if r.e.health.optSkipped(id, r.snap) {
		return srv, nil, r.wake, true // in its back-off
	}
	if h := r.e.health; h.gated(id, r.snap) {
		if !h.admit(id) {
			return srv, nil, r.wake, true // down: wait for the cool-off
		}
		probe = true
	}
	accept := func(s *segState) bool {
		_, t := s.tried[id]
		return !t && r.claimOKLocked(s)
	}
	s = r.popFor(srv, accept)
	if s == nil {
		s = r.stealFor(srv, accept)
	}
	if s == nil && probe {
		// Everything was routed to the other servers: the probe takes an
		// article they have not fetched yet.
		for _, o := range r.snap {
			if o.ID != id {
				if s = r.popFor(o, accept); s != nil {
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
		if r.busy == nil {
			r.busy = map[string]int{}
		}
		r.busy[id]++
		r.lastClaim.Store(time.Now().UnixNano())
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
		s.missedElsewhere = s.missedElsewhere || kind == triedMissing
		if kind == triedMissing {
			r.spareGroupLocked(s, id)
		}
	}
	r.routeLocked(s)
	if s.phase == phDead {
		r.hopeDirty.Store(true)
	}
	if len(r.boosts) > 0 {
		r.refreshHotLocked()
	}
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

// spareGroupLocked marks s as not to be asked of the other entries of the
// provider group of server id, which hold the same articles (r.mu held).
func (r *jobRun) spareGroupLocked(s *segState, id string) {
	g := ""
	for i := range r.snap {
		if r.snap[i].ID == id {
			g = r.snap[i].Group
			break
		}
	}
	if g == "" {
		return
	}
	for i := range r.snap {
		o := &r.snap[i]
		if o.Group != g || o.ID == id {
			continue
		}
		if _, ok := s.tried[o.ID]; !ok {
			s.tried[o.ID] = triedGroup
		}
	}
}

func (r *jobRun) markDone(s *segState, off, n int64) {
	r.mu.Lock()
	r.setPhase(s, phDone)
	r.noteWritten(s, off, n)
	setBit(s.file.bitmap, s.idx)
	r.bytesDone += s.seg.Bytes
	r.unflushed++
	r.unflushedBytes += n
	if r.lag() > 0 {
		s.doneAt, s.lagN = time.Now(), n
		r.lagQ = append(r.lagQ, s)
		r.dirtyBytes += n
	} else {
		setBit(s.file.committed, s.idx)
		s.file.ckptDirty = true
	}
	s.file.nDone++
	fileDone := s.file.nDone == len(s.file.segs)
	kick := r.unflushed >= r.e.o.CheckpointBatch || r.unflushedBytes >= r.e.o.CheckpointBytes
	if r.lag() > 0 {
		// Nothing newer than the lag is committable, so the checkpoint
		// loop's own cadence serves; only a backlog beyond the bound kicks.
		kick = r.dirtyBytes >= r.e.o.FsyncLagBytes+r.e.o.CheckpointBytes
	}
	fin := r.finishedLocked()
	r.mu.Unlock()
	if fileDone {
		r.fileComplete(s.file)
	}
	r.decoded.Add(n)
	if !r.e.st.off {
		r.e.st.decodedBytes.Add(n)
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
	low, _ := r.e.lowSpace(r.e.o.Folders.Incomplete(), r.floor())
	return low
}

// checkSpace moves the job to waiting_for_space when IncompleteDir is short
// of room (or a write ran out of it) and back to downloading when space
// returns. Nothing is deleted either way.
func (r *jobRun) checkSpace(ctx context.Context) {
	e := r.e
	low, why := e.lowSpace(e.o.Folders.Incomplete(), r.floor())
	if r.enospc.Load() {
		if since := time.Since(time.Unix(0, r.enospcAt.Load())); !low && since >= e.spaceInterval() {
			r.enospc.Store(false) // try again; a new ENOSPC re-arms it
		} else {
			low = true
			if why == "" {
				why = fmt.Sprintf("no space left on %s (a write failed); waiting", e.o.Folders.Incomplete())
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

// throttleDirty holds a writer while twice CheckpointBytes are written but
// not fsynced (with the lag: while the uncommitted data reaches the dirty
// bound, which is derived from the memory the file system may hold dirty),
// until the checkpoint loop takes them over. It keeps the
// job's share of the disk's write backlog bounded, so another job's fsync
// is not queued behind a gigabyte of this job's data. The wait is capped at
// one checkpoint interval so a stopped checkpoint loop cannot hold writers.
func (r *jobRun) throttleDirty() {
	r.mu.Lock()
	over, ch := r.unflushedBytes >= 2*r.e.o.CheckpointBytes, r.drained
	if r.lag() > 0 {
		over = r.dirtyBytes+r.syncingBytes >= r.dirtyBound
	}
	r.mu.Unlock()
	if !over {
		return
	}
	t0 := r.e.st.start()
	t := time.NewTimer(r.e.o.CheckpointInterval)
	start := time.Now()
	defer func() { r.e.stallNs.Add(int64(time.Since(start))) }()
	defer t.Stop()
	defer func() {
		if !t0.IsZero() {
			r.e.st.throttleNs.Add(int64(time.Since(t0)))
		}
	}()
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
	w := newSegWriter(r)
	for {
		if r.e.waitResumedFor(ctx, r) != nil {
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
		r.process(ctx, srv, s, w)
		r.mu.Lock()
		r.busy[id]--
		r.mu.Unlock()
		if ctx.Err() != nil {
			return
		}
	}
}

// recovered tells the usage sink that serverID delivered an article another
// server had reported missing.
func (r *jobRun) recovered(serverID string) {
	if rs, ok := r.e.o.Usage.(dl.RecoverySink); ok {
		rs.Recovered(serverID)
	}
}

// pushed counts, for the servers that could not supply s, that a fallback
// server did: the lookups a primary's failure or gap sent to the block. It
// runs only when a fallback server delivered, takes the lock once and does not
// allocate (GONZBD-152).
func (r *jobRun) pushed(s *segState) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, k := range s.tried {
		if k == triedGroup {
			continue
		}
		if k == triedFailed {
			r.counter(id).pushedFailed.Add(1)
		} else {
			r.counter(id).pushedMissing.Add(1)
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
	switch o {
	case dl.OK:
		c := r.counter(serverID)
		c.articles.Add(1)
		c.bytes.Add(max(n, 0))
	case dl.Missing:
		r.counter(serverID).missing.Add(1)
	}
	if o == dl.OK && n > 0 {
		c, ok := r.srvBytes.Load(serverID)
		if !ok {
			c, _ = r.srvBytes.LoadOrStore(serverID, new(atomic.Int64))
		}
		c.(*atomic.Int64).Add(n)
	}
	if u := r.e.o.Usage; u != nil {
		u.Record(serverID, n, o)
	}
}

// gated reports whether server id is down with another server up.
func (r *jobRun) gated(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.e.health.gated(id, r.snap) || r.e.health.optSkipped(id, r.snap)
}

func (e *Engine) backoff(attempt int) time.Duration {
	d := e.o.Backoff << min(attempt-1, 6)
	return min(d, 10*time.Second)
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

	var wg, wr, aux sync.WaitGroup
	for i := range writers {
		r.chunkQ[i] = make(chan chunk, chunkQueueDepth)
		wr.Go(func() { r.writerLoop(r.chunkQ[i]) })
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
		r.hopelessStep()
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
	for _, q := range r.chunkQ {
		close(q)
	}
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
		Stage: "download", FilesTotal: len(r.files),
		Health: ProgressHealth{OK: r.nDone, Missing: r.nDead},
	}
	for _, fs := range r.files {
		if fs.nDone == len(fs.segs) {
			p.FilesDone++
		}
	}
	r.mu.Unlock()
	if p.BytesTotal > 0 {
		p.StageProgress = min(float64(p.BytesDone)/float64(p.BytesTotal), 1)
	}
	if p.Health.Missing > 0 {
		p.Health.Recoverable = int(min(int64(p.Health.Missing), r.p2avail.Load()))
	}
	p.ArticlesMissing = int(r.missing.Load())
	p.ArticlesFailed = int(r.failed.Load())
	p.DecodedBytes = r.decoded.Load()
	p.Forced = r.forced.Load()
	p.Paused = (r.e.isPaused() && !p.Forced) || r.e.heldByCategory(r.catKey, p.Forced)
	if why, held := r.e.DownloadHold(); held {
		p.Paused, p.PauseReason = true, why
	}
	r.srvBytes.Range(func(k, v any) bool {
		if p.ServerBytes == nil {
			p.ServerBytes = map[string]int64{}
		}
		p.ServerBytes[k.(string)] = v.(*atomic.Int64).Load()
		return true
	})
	if r.spaceLow.Load() || r.enospc.Load() {
		p.NeedsSpaceBytes = r.needsSpace(p.BytesTotal - p.BytesDone)
	}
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
			r.sampleSeries(now)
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
	docs, err := nzb.OpenBytes(j.Name+".nzb", data)
	if err != nil {
		return nil, fmt.Errorf("parse NZB: %w", err)
	}
	r := &jobRun{
		e: e, j: j, dir: e.jobDir(j.ID),
		queues: map[int64]*queue{}, pq: map[string]*queue{}, wake: make(chan struct{}), active: map[string]bool{},
		forceCh: make(chan struct{}), gone: make(chan struct{}), catKey: policyKey(j.Category),
		kick: make(chan struct{}, 1), ckptKick: make(chan struct{}, 1), drained: make(chan struct{}),
		dirtyBound: e.dirtyBound(e.o.Folders.Incomplete()),
	}
	if e.isForced(j.ID) {
		r.force()
	}
	r.rank = e.runRank(j)
	r.catLim = e.categoryLimiter(ctx, j.Category)
	r.setSpeedLimit(j.SpeedLimit)
	layout := Layout(docs)
	if e.o.ArchiveLastFirst != nil && e.o.ArchiveLastFirst(j) {
		layout = archiveLastFirst(layout)
	}
	for _, lf := range layout {
		f := lf.File
		fs := newFileState(len(r.files), lf.Name, f)
		fs.absent = absentSegments(f.Segments)
		fs.kind, fs.blocks = classify(lf.Name)
		for i, sg := range f.Segments {
			fs.bytes += sg.Bytes
			s := &segState{file: fs, idx: i, seg: sg}
			fs.segs = append(fs.segs, s)
			r.segs = append(r.segs, s)
			r.bytesAll += sg.Bytes
		}
		r.files = append(r.files, fs)
	}
	r.total = len(r.segs)
	if r.total == 0 {
		return nil, errors.New("NZB contains no files")
	}
	if err := e.checkRetention(r.files); err != nil {
		return nil, err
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
	r.noteRetry(ctx)
	r.loadServerTotals(ctx)
	r.initPar2()
	return r, nil
}

// errReason is the reason an error ends a job with: the one it was tagged
// with, a full disk, or the default of fallback in stage.
func errReason(err error, stage string, fallback job.FailureCode) job.Reason {
	if r, ok := job.ReasonOf(err, stage); ok {
		return r
	}
	return job.DefaultReason(stage, job.CodeOf(err, fallback), err.Error())
}

func (e *Engine) failJob(ctx context.Context, id string, reason job.Reason, why string) {
	if e.torboxFallback(ctx, id, reason, why) {
		return // TorBox Usenet takes over: the job is back in the queue, not failed (GONZBD-296)
	}
	if err := e.o.Jobs.FailReason(ctx, id, reason, why); err != nil {
		e.log.Error("engine: cannot fail job", "job", id, "err", err)
	}
}

// runJob drives one job from downloading to a terminal state (or back to the
// queue on shutdown). Cancel handles the cancelled transition itself.
func (e *Engine) runJob(ctx context.Context, j job.Job) {
	bg := context.WithoutCancel(ctx)
	defer func() {
		e.mu.Lock()
		delete(e.forced, j.ID)
		e.mu.Unlock()
		e.Wake() // a failed or interrupted start frees its place for the next job
	}()
	if e.o.BeforeStart != nil {
		var ok bool
		if j, ok = e.o.BeforeStart(ctx, j); !ok {
			return
		}
	}
	if j.Kind == job.KindHTTP {
		e.runHTTP(ctx, bg, j)
		return
	}
	if j.Kind == job.KindDebrid {
		e.runDebrid(ctx, bg, j)
		return
	}
	if j.Kind == job.KindRemote {
		e.runRemote(ctx, bg, j)
		return
	}
	if j.Kind == job.KindTorrent {
		e.runTorrent(ctx, bg, j)
		return
	}
	if e.torboxRun(ctx, bg, j) {
		return
	}
	r, err := e.prepare(ctx, j)
	if err != nil {
		if ctx.Err() == nil {
			if job.CodeOf(err, "") == job.CodePastRetention {
				e.log.Warn("engine: job is past every server's retention", "job", j.ID)
				e.failJob(bg, j.ID, job.Reason{Code: job.ReasonPastRetention}, err.Error())
				return
			}
			e.log.Error("engine: cannot prepare job", "job", j.ID, "err", err)
			e.failJob(bg, j.ID, errReason(err, "download", job.CodeFailed), "cannot start download: "+err.Error())
			return
		}
		e.interrupted(ctx, bg, j.ID)
		return
	}
	r.lastClaim.Store(time.Now().UnixNano())
	e.mu.Lock()
	if h := e.running[j.ID]; h != nil {
		h.run.Store(r)
	}
	e.mu.Unlock()
	e.trackRun(r, true)
	defer e.trackRun(r, false)
	res := r.run(ctx)
	for res == outDone && r.p2 != nil {
		again, why, reason := r.par2Next(bg)
		if why != "" {
			r.failWhy, r.failReason, res = why, reason, outFail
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
	// Post-processing starts while the final checkpoint still fsyncs the files
	// (the overlap): the hand-off comes first, the gate opens when the commit
	// that records the files returned. The pipeline writes nothing about the
	// job before then (postproc.Options.DurablePending).
	handedOff := false
	if res == outDone && graceful && e.o.OnDownloaded != nil && !errors.Is(context.Cause(ctx), errCancelled) {
		if why, _ := r.failureReason(); why == "" {
			g := e.openGate(j.ID)
			defer e.closeGate(j.ID, g)
			if e.o.OnMissing != nil {
				if by := r.missingByServer(); len(by) > 0 {
					e.o.OnMissing(bg, j.ID, r.total, by)
				}
			}
			e.releaseIdleMemory()
			e.o.OnDownloaded(ctx, j.ID)
			handedOff = true
		}
	}
	if graceful && !errors.Is(context.Cause(ctx), errCancelled) {
		e.prio.begin()
		err := r.flush(bg, true)
		e.prio.end()
		if err != nil {
			e.log.Warn("engine: final checkpoint failed", "job", j.ID, "err", err)
		}
	}
	r.ckpt.Wait()
	r.flushMu.Lock()
	r.countUsage() // a cancelled run skips the final flush; its bytes were downloaded all the same
	r.flushMu.Unlock()
	for _, fs := range r.files {
		if err := fs.closeFile(r.dir); err != nil {
			e.log.Warn("engine: closing file", "job", j.ID, "file", fs.name, "err", err)
		}
	}
	if handedOff {
		e.openedGate(j.ID)
		r.publish(r.progress())
		return
	}
	if res != outInterrupted && e.o.OnMissing != nil {
		if by := r.missingByServer(); len(by) > 0 {
			e.o.OnMissing(bg, j.ID, r.total, by)
		}
	}
	switch res {
	case outInterrupted:
		e.interrupted(ctx, bg, j.ID)
	case outFail:
		e.failJob(bg, j.ID, r.failReason, r.failWhy)
	case outError:
		if r.failWhy != "" {
			if r.p2 != nil && r.failReason.Code == job.ReasonRepairShort {
				r.p2.saveEarly(bg)
			}
			e.failJob(bg, j.ID, r.failReason, r.failWhy)
			break
		}
		e.failJob(bg, j.ID, errReason(r.err, "download", job.CodeFailed), "download stopped: "+r.err.Error())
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
	if why, reason := r.failureReason(); why != "" {
		e.failJob(ctx, r.j.ID, reason, why)
		return
	}
	if e.o.OnDownloaded != nil {
		e.releaseIdleMemory()
		e.o.OnDownloaded(ctx, r.j.ID)
		return
	}
	if err := e.publish(ctx, runCtx, r.j); err != nil {
		if errors.Is(err, errPublishInterrupted) {
			return // stays waiting_for_space; the next start requeues it
		}
		e.log.Error("engine: publish failed", "job", r.j.ID, "err", err)
		e.failJob(ctx, r.j.ID, errReason(err, "publish", job.CodePublishFailed), "publishing output failed: "+err.Error())
	}
}

// missingByServer counts, per server id, the articles that server reported
// missing.
func (r *jobRun) missingByServer() map[string]int {
	out := map[string]int{}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.segs {
		for id, k := range s.tried {
			if k == triedMissing {
				out[id]++
			}
		}
	}
	return out
}

// failureWhy explains why a finished download phase cannot be published:
// articles missing everywhere, or holes in the NZB's coverage. Files that
// PAR2 can rebuild are left to the repair stage.
func (r *jobRun) failureWhy() string {
	why, _ := r.failureReason()
	return why
}

// failureReason is failureWhy with the reason the job fails with.
func (r *jobRun) failureReason() (string, job.Reason) {
	skip := r.par2Covers
	var missing, failed int
	r.mu.Lock()
	for _, s := range r.segs {
		if s.phase != phDead || skip(s.file) {
			continue
		}
		all := true
		for _, k := range s.tried {
			all = all && (k == triedMissing || k == triedGroup)
		}
		if all {
			missing++
		} else {
			failed++
		}
	}
	r.mu.Unlock()
	if gaps := r.gaps(skip); gaps != "" {
		return gaps, job.Reason{Code: job.ReasonNZBGaps}
	}
	if missing+failed > 0 {
		why := fmt.Sprintf("%d of %d articles missing on all servers", missing, r.total)
		if failed > 0 {
			why = fmt.Sprintf("%d of %d articles missing on all servers; %d could not be fetched (errors after retries)", missing, r.total, failed)
			if missing == 0 {
				why = fmt.Sprintf("%d of %d articles could not be fetched (errors after retries)", failed, r.total)
			}
		}
		reason := job.NewReason(job.ReasonArticlesMissing, "missing", missing, "failed", failed, "total", r.total)
		if o, auth := r.e.health.outageKind(); o != "" {
			why += " (" + o + ")"
			if failed > 0 {
				reason = job.NewReason(job.ReasonServersDown, "servers", o, "failed", failed, "total", r.total)
				if auth {
					reason.Code = job.ReasonServerAuth
				}
			}
		}
		return why, reason
	}
	return "", job.Reason{}
}
