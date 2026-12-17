package engine

// Streaming articles (GONZBD-121).
//
// An article is not held whole. The connection's reader reads the raw body
// into a pooled chunk buffer (dl.Chunk), yenc.Stream decodes it in place there,
// and the buffer itself, not a copy, goes to one of the job's writers, which
// writes the decoded bytes at their offset and returns it to the pool; the
// reader carries on in a fresh buffer. A file's chunks always go to the same
// writer, and the queues are short, so a slow disk stalls the connections
// after a few chunks: that is the backpressure.
//
// Writing before the article is verified means the bytes of a bad article
// are in the file until something overwrites them. What keeps that from
// mattering:
//
//   - A segment is marked done, counted as covered, fed to the inline PAR2
//     verifier and checkpointed only after the whole article matched its
//     =yend size and CRC32 (process). Resume and publish look at the bitmap,
//     never at the file contents.
//   - A bad article is re-fetched from another server or left for PAR2; its
//     range is then overwritten or stays damaged, which PAR2 and the post
//     processing's full verify see as a damaged block.
//   - A segment writes only inside a range it claimed from its own header, and
//     a range overlaps no other segment's, so a corrupt =ypart line cannot
//     overwrite another article's verified data.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

// streamHold is what an article in flight holds of the memory budget: the
// connection's read buffer its chunks are decoded in (nntp's readerBufSize),
// not the article, which is never in memory whole.
const streamHold = dl.ChunkSize

// claim is a byte range [b, e) of a file that segment seg writes.
type claim struct {
	b, e int64
	seg  *segState
}

var errRangeClaimed = errors.New("part range overlaps another part of the file")

// claim reserves [b, e) for s, or fails when another segment holds any of it.
func (fs *fileState) claim(s *segState, b, e int64) error {
	fs.cmu.Lock()
	defer fs.cmu.Unlock()
	i := sort.Search(len(fs.claims), func(i int) bool { return fs.claims[i].b >= b })
	if i > 0 && fs.claims[i-1].e > b {
		return errRangeClaimed
	}
	if i < len(fs.claims) && fs.claims[i].b < e {
		return errRangeClaimed
	}
	fs.claims = append(fs.claims, claim{})
	copy(fs.claims[i+1:], fs.claims[i:])
	fs.claims[i] = claim{b: b, e: e, seg: s}
	return nil
}

// unclaim frees the range s holds, if any.
func (fs *fileState) unclaim(s *segState, b int64) {
	fs.cmu.Lock()
	defer fs.cmu.Unlock()
	i := sort.Search(len(fs.claims), func(i int) bool { return fs.claims[i].b >= b })
	if i < len(fs.claims) && fs.claims[i].seg == s {
		fs.claims = append(fs.claims[:i], fs.claims[i+1:]...)
	}
}

// piece is a decoded range of the article and its CRC32, for the inline PAR2
// verifier, which gets them once the article is verified.
type piece struct {
	off int64
	n   int
	crc uint32
}

// writeErr marks a failed file write, as opposed to a bad article.
type writeErr struct {
	file string
	err  error
}

func (e *writeErr) Error() string { return fmt.Sprintf("write %s: %v", e.file, e.err) }
func (e *writeErr) Unwrap() error { return e.err }

// segWriter is a worker's article sink: a yenc.Handler that writes decoded
// chunks to the file, and the dl.BodyDecoder the connection feeds. One per
// worker, reused for every article it fetches.
type segWriter struct {
	r      *jobRun
	s      *segState
	stream *yenc.Stream

	info    yenc.PartInfo
	off     int64 // file offset of the next chunk
	claimed bool
	claimB  int64
	ss      int64 // inline slice size when the pieces can be split, else 0

	pieces   []piece
	head     []byte // the start of the file, kept to match it to a PAR2 file
	wantHead int
	decodeNs int64

	// pe is the current attempt's claim on the writes of its bytes: Data
	// copies into the job's windows (coalesce.go) and the segment is done
	// once the writers have written every window it touches.
	pe *pend
}

func newSegWriter(r *jobRun) *segWriter {
	w := &segWriter{r: r, pe: newPend()}
	w.stream = yenc.NewStream(w)
	return w
}

// reset makes w ready for a fresh attempt at s, dropping whatever an earlier
// attempt claimed.
func (w *segWriter) reset(s *segState) {
	w.abandon()
	w.s = s
	w.pe = newPend()
	w.info = yenc.PartInfo{}
	w.off = 0
	w.pieces = w.pieces[:0]
	w.head = w.head[:0]
	w.wantHead, w.ss = 0, 0
	w.decodeNs = 0
	w.stream.Reset(w)
}

// abandon releases the range w claimed; a verified article keeps its claim.
func (w *segWriter) abandon() {
	if w.claimed {
		w.s.file.unclaim(w.s, w.claimB)
		w.claimed = false
	}
}

// Feed implements dl.BodyDecoder.
func (w *segWriter) Feed(raw []byte) (int, bool) {
	t0 := w.r.e.st.start()
	n, done := w.stream.Feed(raw)
	if !t0.IsZero() {
		w.decodeNs += int64(time.Since(t0))
	}
	return n, done
}

// Begin implements yenc.Handler: it checks where the part goes, opens the file
// and claims the range.
func (w *segWriter) Begin(info yenc.PartInfo) error {
	r, s := w.r, w.s
	if info.Begin < 1 || info.End > info.FileSize || info.End < info.Begin {
		return fmt.Errorf("part range %d-%d outside file size %d", info.Begin, info.End, info.FileSize)
	}
	if err := s.file.open(r.dir, info.FileSize, r.e.wrapWriter); err != nil {
		return err
	}
	if err := s.file.claim(s, info.Begin-1, info.End); err != nil {
		return fmt.Errorf("%w: %d-%d of %s", err, info.Begin, info.End, s.file.name)
	}
	w.claimed, w.claimB = true, info.Begin-1
	w.info = info
	w.off = info.Begin - 1
	if p := r.p2; p != nil && s.file.kind == kindData {
		if c := p.ctx.Load(); c != nil {
			w.ss = c.inl.SliceSize()
			if info.Begin == 1 && !c.decided(s.file) {
				w.wantHead = int(min(info.FileSize, md5PrefixLen))
			}
		}
	}
	return nil
}

// Data implements yenc.Handler: it copies one decoded chunk into the job's
// write windows. A window buffer is taken from a bounded budget, so a slow
// disk stalls the connections (backpressure) once the budget is used.
func (w *segWriter) Data(p []byte, crc uint32) error {
	if err := w.pe.err.Load(); err != nil {
		return err // an earlier window failed to write: stop delivering
	}
	if err := w.r.wc.put(w.s.file, w.pe, w.off, p); err != nil {
		return err
	}
	w.note(p, crc)
	w.off += int64(len(p))
	return nil
}

// writerLoop writes the job's windows.
func (r *jobRun) writerLoop(q <-chan *window) {
	for win := range q {
		// Another job's final fsync gets the disk first (GONZBD-112).
		r.prioSkip.Store(r.e.prio.wait(r.prioSkip.Load(), r.e.o.CheckpointInterval))
		r.writeWindow(win)
	}
}

// note records what the inline verifier will need once the article verifies.
func (w *segWriter) note(p []byte, crc uint32) {
	if w.r.p2 == nil {
		return
	}
	if room := w.wantHead - len(w.head); room > 0 {
		w.head = append(w.head, p[:min(room, len(p))]...)
	}
	off := w.off
	n := int64(len(p))
	if ss := w.ss; ss > 0 && off/ss != (off+n-1)/ss {
		// A CRC cannot be cut at a slice boundary afterwards, so the chunk is
		// cut here, where the bytes are.
		for pos := int64(0); pos < n; {
			end := min(n, pos+ss-(off+pos)%ss)
			w.pieces = append(w.pieces, piece{off: off + pos, n: int(end - pos), crc: yenc.CRC32(p[pos:end])})
			pos = end
		}
		return
	}
	w.pieces = append(w.pieces, piece{off: off, n: len(p), crc: crc})
}

// fetch runs one attempt: the article's raw body goes through w's stream.
func (r *jobRun) fetch(ctx context.Context, srv dl.Server, s *segState, w *segWriter) error {
	if sf, ok := srv.Fetcher.(dl.StreamFetcher); ok {
		return sf.BodyStream(ctx, s.seg.MessageID, w)
	}
	return r.e.feedBuffered(ctx, srv.Fetcher, s.seg.MessageID, s.seg.Bytes, w)
}

// feedBuffered serves a fetcher that only has Body (test doubles and wrappers
// that predate BodyStream) to a decoder: it fetches the whole article into a
// pooled buffer, puts the dots back that Body took out and feeds the result
// in read-sized pieces, exactly as the connection would.
func (e *Engine) feedBuffered(ctx context.Context, f dl.Fetcher, id string, declared int64, d dl.BodyDecoder) error {
	bp := e.getBuf(declared)
	defer e.putBuf(bp)
	body, err := f.Body(ctx, id, (*bp)[:0])
	*bp = body
	if err != nil {
		return err
	}
	rp := e.getBuf(int64(len(body)) + int64(len(body))/64)
	defer e.putBuf(rp)
	raw := (*rp)[:0]
	for pos := 0; pos < len(body); {
		line := body[pos:]
		if i := indexLF(line); i >= 0 {
			line = line[:i+1]
		}
		if line[0] == '.' {
			raw = append(raw, '.')
		}
		raw = append(raw, line...)
		pos += len(line)
	}
	raw = append(raw, '.', '\r', '\n')
	*rp = raw
	for pos := 0; pos < len(raw); {
		n := min(streamHold, len(raw)-pos)
		used, done := d.Feed(raw[pos : pos+n])
		if done {
			return nil
		}
		pos += used
	}
	return io.ErrUnexpectedEOF
}

func indexLF(b []byte) int {
	for i, c := range b {
		if c == '\n' {
			return i
		}
	}
	return -1
}

// process fetches, decodes and writes one segment, streaming: no buffer holds
// the article (see the comment at the top of this file). The segment's share
// of the memory budget is held from before the fetch until it ends.
func (r *jobRun) process(ctx context.Context, srv dl.Server, s *segState, w *segWriter) {
	e := r.e
	est := max(s.seg.Bytes, 1)
	// The job's own limit waits before the memory budget is taken: a job held
	// back by it must not sit on buffers the other jobs could use, and it holds
	// no connection yet either, so both go to the next job (spill.go).
	jobLim := r.jobLim.Load()
	if jobLim != nil {
		if err := jobLim.take(ctx, est); err != nil {
			r.settle(s, "", 0)
			return
		}
	}
	held, err := e.mem.acquire(ctx, min(est, streamHold))
	if err != nil {
		if jobLim != nil {
			jobLim.credit(est)
		}
		r.settle(s, "", 0)
		return
	}
	defer e.mem.release(held)
	defer w.abandon() // a claim survives only for a verified article
	if err := e.lim.take(ctx, est); err != nil {
		r.settle(s, "", 0)
		return
	}
	if r.catLim != nil {
		if err := r.catLim.take(ctx, est); err != nil {
			r.settle(s, "", 0)
			return
		}
	}
	// A schedule rule scoped to the job's category caps its jobs together.
	scopeLim := r.scopeLimiter()
	if scopeLim != nil {
		if err := scopeLim.take(ctx, est); err != nil {
			r.settle(s, "", 0)
			return
		}
	}

	slot := e.slotSem(srv)
	for attempt := 1; ; attempt++ {
		if _, err := slot.acquireRank(ctx, 1, r.rank); err != nil {
			r.settle(s, "", 0)
			return
		}
		// A new attempt starts the article over: what an earlier one wrote is
		// overwritten, and nothing of it was counted.
		w.reset(s)
		err = r.fetch(ctx, srv, s, w)
		slot.release(1)
		if err == nil {
			e.health.ok(srv.ID, srv.Name)
			break
		}
		if ctx.Err() != nil {
			r.settle(s, "", 0)
			return
		}
		if errors.Is(err, nntp.ErrPoolClosed) {
			// The server's connections were replaced under this request (a
			// server edit closed the pool): our own doing, not the server's.
			// Nothing is counted, no try is used, and the article goes back
			// to the queue so a worker takes it with the new pool (the
			// snapshot is refreshed before every assignment).
			t := time.NewTimer(10 * time.Millisecond)
			select {
			case <-t.C:
			case <-ctx.Done():
				t.Stop()
			}
			r.settle(s, "", 0)
			return
		}
		if errors.Is(err, nntp.ErrArticleNotFound) {
			e.health.ok(srv.ID, srv.Name)
			r.record(srv.ID, 0, dl.Missing)
			r.reply(srv.ID, err)
			r.article(srv.ID, s, dl.Missing)
			r.missing.Add(1)
			r.settle(s, srv.ID, triedMissing)
			return
		}
		retrying := nntp.IsTransient(err) && attempt < e.o.MaxAttempts
		if retrying && nntp.IsCommand500(err) {
			// A random 500 to BODY or ARTICLE: the server stays healthy and the
			// next request usually works, so nothing counts against it (nor the
			// tuner) unless the retries on this server run out.
			r.reply(srv.ID, err)
		} else {
			r.record(srv.ID, 0, dl.Failed)
			r.reply(srv.ID, err)
			r.article(srv.ID, s, dl.Failed)
			r.failed.Add(1)
		}
		if nntp.IsConnectionError(err) {
			e.health.failedAs(srv.ID, srv.Name, err, roleOf(srv))
			if r.gated(srv.ID) {
				// The server is down and another one can serve: no retry
				// here; the segment is routed to the others.
				r.settle(s, "", 0)
				return
			}
		}
		if !retrying {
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

	if !e.st.off {
		e.st.decodeNs.Add(w.decodeNs)
	}
	_, derr := w.stream.Result()
	if we := w.pe.err.Load(); we != nil {
		derr = we
	}
	if derr != nil {
		r.badArticle(srv, s, derr)
		return
	}
	// The article decoded and matched. Whether it counts is decided when the
	// writers have put its bytes in the file (finishSeg): the worker goes on
	// with the next article meanwhile. It hands over what the next attempt
	// would overwrite and keeps the claim until then.
	n := w.stream.Offset()
	f := finish{
		r: r, srv: srv, s: s, n: n, est: est, info: w.info, head: w.head, pieces: w.pieces,
		claimB: w.claimB, jobLim: jobLim, scopeLim: scopeLim,
	}
	w.head, w.pieces = nil, nil
	w.claimed = false
	w.pe.seal(f.run)
	r.throttleDirty()
}

// finish is what is left of a segment once its bytes are written.
type finish struct {
	r      *jobRun
	srv    dl.Server
	s      *segState
	n, est int64
	info   yenc.PartInfo
	head   []byte
	pieces []piece
	claimB int64

	jobLim, scopeLim *limiter
}

func (f *finish) run(werr *writeErr) {
	r, s, srv, n := f.r, f.s, f.srv, f.n
	e := r.e
	if werr != nil {
		s.file.unclaim(s, f.claimB)
		r.badArticle(srv, s, werr)
		return
	}
	r.record(srv.ID, n, dl.OK)
	r.article(srv.ID, s, dl.OK)
	if s.missedElsewhere {
		r.recovered(srv.ID)
	}
	if srv.Fallback && len(s.tried) > 0 {
		r.pushed(s)
	}
	if f.jobLim != nil {
		f.jobLim.credit(f.est - n)
	}
	e.lim.credit(f.est - n)
	if r.catLim != nil {
		r.catLim.credit(f.est - n)
	}
	if f.scopeLim != nil {
		f.scopeLim.credit(f.est - n)
	}
	s.file.covered.Add(n)
	r.inlineFeed(s, f.info, n, f.head, f.pieces)
	r.markDone(s, f.info.Begin-1, n)
}

// badArticle handles an article that did not decode and verify: a write that
// ran out of space puts the segment back, a failed write fails the job, and
// anything else (CRC, size, format, a header that does not fit the file or
// the other parts) counts against the server.
func (r *jobRun) badArticle(srv dl.Server, s *segState, err error) {
	e := r.e
	var we *writeErr
	switch {
	case errors.Is(err, syscall.ENOSPC):
		// The segment is not done: put it back, stop fetching and let the run
		// loop move the job to waiting_for_space.
		r.enospc.Store(true)
		r.enospcAt.Store(time.Now().UnixNano())
		e.space.invalidate()
		r.settle(s, "", 0)
		r.poke()
	case errors.As(err, &we):
		r.fail(we)
		r.settle(s, "", 0)
	default:
		e.log.Debug("engine: bad article", "job", r.j.ID, "server", srv.ID, "id", s.seg.MessageID, "err", err)
		r.record(srv.ID, 0, dl.Failed)
		r.article(srv.ID, s, dl.Failed)
		r.failed.Add(1)
		r.settle(s, srv.ID, triedFailed)
	}
}
