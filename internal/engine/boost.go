package engine

// Streaming a file while it downloads (GONZBD-205).
//
// A reader of a running job's file (internal/stream) tells the run which bytes
// it needs next. The run answers in two ways: it records, per file, which byte
// ranges are written and verified (fileState.spans), so the reader never gets
// a byte that is not there, and it puts the articles that cover the reader's
// window at the front of its work (jobRun.hot), so those arrive before the rest
// of the file.
//
// What keeps a player from starving other jobs (the rule, also in the docs):
//
//   - A boost only reorders the articles of one job that is already
//     downloading. It never starts, resumes, forces or reorders a job, and it
//     adds no connection: the job's workers, the global and the category speed
//     limit and every server's connection ceiling apply as before.
//   - At most maxHotSegs articles of a job are hot at once, and at most
//     maxBoostsPerJob readers of one job boost; further readers wait for the
//     normal order.
//   - A boost lasts as long as its reader's response: Release (a finished or
//     abandoned request) drops it at once.

import (
	"path/filepath"
	"slices"
	"sort"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/stream"
)

const (
	// maxHotSegs bounds the articles of one job that are fetched ahead of the rest.
	maxHotSegs = 64
	// maxBoostsPerJob bounds the readers of one job whose window is boosted.
	maxBoostsPerJob = 4
)

// span is a byte range [b, e) of a file that is written and verified.
type span struct{ b, e int64 }

// addSpan merges [b, e) into the sorted spans.
func (fs *fileState) addSpan(b, e int64) {
	if e <= b {
		return
	}
	sp := fs.spans
	i := sort.Search(len(sp), func(i int) bool { return sp[i].e >= b })
	j := i
	for j < len(sp) && sp[j].b <= e {
		b, e = min(b, sp[j].b), max(e, sp[j].e)
		j++
	}
	if i == j {
		sp = slices.Insert(sp, i, span{b, e})
	} else {
		sp[i] = span{b, e}
		sp = slices.Delete(sp, i+1, j)
	}
	fs.spans = sp
}

// coveredFrom is how many bytes from off on are written (r.mu held).
func (fs *fileState) coveredFrom(off int64) int64 {
	sp := fs.spans
	i := sort.Search(len(sp), func(i int) bool { return sp[i].e > off })
	if i < len(sp) && sp[i].b <= off {
		return sp[i].e - off
	}
	return 0
}

// noteWritten records where a finished article lies (r.mu held).
func (r *jobRun) noteWritten(s *segState, off, n int64) {
	fs := s.file
	s.off, s.n = off, n
	fs.addSpan(off, off+n)
	if fs.absent > 0 || fs.irregular || s.idx == len(fs.segs)-1 {
		return
	}
	// A regular file's parts all have one size and part i starts at i times it.
	switch {
	case fs.geomPart == 0:
		fs.geomPart = n
	case n != fs.geomPart:
		fs.irregular = true
		return
	}
	if off != int64(s.idx)*fs.geomPart {
		fs.irregular = true
	}
}

// noteResumed gives an article that a checkpoint vouches for its place, when
// the file's part size was checkpointed.
func (r *jobRun) noteResumed(fs *fileState, s *segState) {
	p, size := fs.geomPart, fs.size.Load()
	if p <= 0 || size <= 0 {
		return
	}
	off := int64(s.idx) * p
	n := min(p, size-off)
	if n <= 0 || (s.idx < len(fs.segs)-1 && n != p) {
		return
	}
	s.off, s.n = off, n
	fs.addSpan(off, off+n)
}

// checkpointPartSize is the part size to checkpoint: 0 unless it is certain.
func (fs *fileState) checkpointPartSize() int64 {
	if fs.irregular || fs.absent > 0 {
		return 0
	}
	return fs.geomPart
}

// segRange is the articles of fs that cover bytes [from, to), widened by one
// on each side because their size is an estimate until a part has landed
// (r.mu held).
func (fs *fileState) segRange(from, to int64) (lo, hi int) {
	n := int64(len(fs.segs))
	size := fs.size.Load()
	p := fs.geomPart
	exact := p > 0 && !fs.irregular && fs.absent == 0
	if !exact {
		switch {
		case size > 0:
			p = (size + n - 1) / n
		case n > 0:
			p = fs.segs[0].seg.Bytes * 97 / 100
		}
	}
	if p <= 0 {
		return 0, 0
	}
	lo, hi = int(from/p), int((max(to, from+1)-1)/p)
	if !exact {
		lo, hi = lo-1, hi+1
	}
	return min(max(lo, 0), int(n)-1), min(max(hi, 0), int(n)-1)
}

// streamBoost is one reader's wish: the byte window of a file it needs next.
type streamBoost struct {
	fs       *fileState
	from, to int64
	on       bool // registered with the run
}

// refreshHotLocked rebuilds the hot list from the readers' windows: the queued
// articles that cover them, nearest to a reader's position first, at most
// maxHotSegs (r.mu held).
func (r *jobRun) refreshHotLocked() {
	type cand struct {
		s    *segState
		dist int
	}
	var c []cand
	for b := range r.boosts {
		fs := b.fs
		if fs.size.Load() == 0 {
			if len(fs.segs) > 0 && fs.segs[0].phase == phQueued {
				c = append(c, cand{fs.segs[0], 0}) // its first article tells the file's size
			}
			continue
		}
		lo, hi := fs.segRange(b.from, b.to)
		for i := lo; i <= hi; i++ {
			if s := fs.segs[i]; s.phase == phQueued {
				c = append(c, cand{s, i - lo})
			}
		}
	}
	sort.SliceStable(c, func(i, j int) bool { return c[i].dist < c[j].dist })
	r.hot = r.hot[:0]
	for _, x := range c {
		if len(r.hot) == maxHotSegs {
			break
		}
		if !slices.Contains(r.hot, x.s) {
			r.hot = append(r.hot, x.s)
		}
	}
}

// popHot takes the first hot article that server srv may fetch: one routed to
// a server of its rank, which the server has not already failed (accept).
func (r *jobRun) popHot(srv dl.Server, accept func(*segState) bool) *segState {
	for i := 0; i < len(r.hot); i++ {
		s := r.hot[i]
		if s.phase != phQueued {
			r.hot = slices.Delete(r.hot, i, i+1)
			i--
			continue
		}
		if s.qrank != rankOf(srv) || s.skips(&srv) || !accept(s) {
			continue
		}
		r.hot = slices.Delete(r.hot, i, i+1)
		return s
	}
	return nil
}

// streamFile is a reader's handle on one file of a running job.
type streamFile struct {
	r  *jobRun
	fs *fileState
	b  *streamBoost
}

func (e *Engine) runOf(jobID string) *jobRun {
	e.mu.Lock()
	defer e.mu.Unlock()
	for r := range e.runs {
		if r.j.ID == jobID {
			return r
		}
	}
	return nil
}

// StreamLookup opens file name of job jobID for reading while it downloads. It
// reports false when the job has no run or the NZB has no such data file.
func (e *Engine) StreamLookup(jobID, name string) (stream.LiveFile, bool) {
	r := e.runOf(jobID)
	if r == nil {
		return nil, false
	}
	for _, fs := range r.files {
		if fs.name == name && fs.kind == kindData {
			return &streamFile{r: r, fs: fs, b: &streamBoost{fs: fs}}, true
		}
	}
	return nil, false
}

// StreamList lists the data files of job jobID's run.
func (e *Engine) StreamList(jobID string) ([]stream.LiveInfo, bool) {
	r := e.runOf(jobID)
	if r == nil {
		return nil, false
	}
	out := make([]stream.LiveInfo, 0, len(r.files))
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, fs := range r.files {
		if fs.kind != kindData {
			continue
		}
		in := stream.LiveInfo{Name: fs.name, Size: fs.size.Load(), Complete: fs.nDone == len(fs.segs)}
		for _, sp := range fs.spans {
			in.Ready += sp.e - sp.b
		}
		if in.Complete {
			in.Ready = in.Size
		}
		out = append(out, in)
	}
	return out, true
}

func (f *streamFile) Path() string { return filepath.Join(f.r.dir, f.fs.name) }
func (f *streamFile) Size() int64  { return f.fs.size.Load() }

// Ready says how many of the n bytes from off on may be read now, or why none.
func (f *streamFile) Ready(off, n int64) (int64, stream.State) {
	r, fs := f.r, f.fs
	r.mu.Lock()
	defer r.mu.Unlock()
	size := fs.size.Load()
	if size == 0 {
		return 0, f.stateLocked(0)
	}
	if fs.nDone == len(fs.segs) {
		return max(min(n, size-off), 0), stream.StateOK // every article is written
	}
	if c := fs.coveredFrom(off); c > 0 {
		return min(n, c), stream.StateOK
	}
	lo, hi := fs.segRange(off, off+1)
	return 0, f.stateLocked(lo + (hi-lo)/2)
}

// stateLocked tells why article i has not arrived (r.mu held).
func (f *streamFile) stateLocked(i int) stream.State {
	select {
	case <-f.r.gone:
		return stream.StateGone
	default:
	}
	if i >= 0 && i < len(f.fs.segs) && f.fs.segs[i].phase == phDead {
		return stream.StateMissing
	}
	return stream.StateWaiting
}

// Want says which bytes the reader needs next.
func (f *streamFile) Want(from, to int64) {
	r := f.r
	r.mu.Lock()
	defer r.mu.Unlock()
	b := f.b
	b.from, b.to = from, max(to, from+1)
	if !b.on {
		if len(r.boosts) >= maxBoostsPerJob {
			return
		}
		if r.boosts == nil {
			r.boosts = map[*streamBoost]struct{}{}
		}
		r.boosts[b] = struct{}{}
		b.on = true
	}
	r.refreshHotLocked()
	r.wakeLocked()
}

// Release drops the reader's boost.
func (f *streamFile) Release() {
	r := f.r
	r.mu.Lock()
	defer r.mu.Unlock()
	if f.b.on {
		delete(r.boosts, f.b)
		f.b.on = false
		r.refreshHotLocked()
	}
}

// boostCount is how many readers are boosted and how many articles are hot, for tests.
func (r *jobRun) boostCount() (boosts, hot int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.boosts), len(r.hot)
}
