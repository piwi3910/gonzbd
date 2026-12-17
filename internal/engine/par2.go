package engine

// Inline PAR2 verification, selective recovery download and early stop
// (GONZBD-ADR-4; GONZBD-98, GONZBD-47, GONZBD-46).
//
// When the NZB carries a PAR2 set and Options.OnDownloaded is set (a
// post-processing pipeline will take over), the job runs in three steps:
//
//  1. Gate. Only the PAR2 index file(s) are fetched at first; recovery
//     volumes are held back (phHeld) and data segments wait. The index is
//     parsed as soon as it is on disk. This costs one article round trip and
//     is what lets every decoded part be checked with the right slice size
//     without buffering data.
//  2. Inline verification. After a part is written, the writer feeds the
//     decoded bytes to par2.Inline (CRC32 per slice piece, merged with CRC
//     combine); nothing is re-read from disk. Slices found damaged, plus the
//     slices of articles that are missing on every server, count as bad
//     blocks. If bad blocks exceed the recovery blocks the NZB offers, the
//     job is stopped at once.
//  3. Recovery. When the data files are done and blocks are bad, the cheapest
//     set of volumes (fewest bytes) that covers them is released and
//     downloaded in a second run of the same scheduler. A healthy job never
//     fetches a volume.
//
// The result is recorded through Options.Par2State before the hand-off.
//
// Degraded mode: a resumed job (segments restored from a checkpoint were not
// fed), a data file that cannot be tied to a PAR2 file, or an index that does
// not parse leave InlineComplete false, so the pipeline does a full verify.
// Inline state is not persisted.

import (
	"cmp"
	"context"
	"crypto/md5" //nolint:gosec // PAR2 identifies files by MD5
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/par2"
	"github.com/piwi3910/gonzbd/internal/par2state"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

// Par2Names is told what the job's PAR2 set says about the names of its data
// files. Both calls come from the job's own goroutines and must not block.
type Par2Names interface {
	// Names is called once when the set is known, with the names of the files
	// it protects.
	Names(jobID string, names []string)
	// Covered is called when the download ended, before the job is handed on:
	// all is true when every data file of the NZB was tied to the set (or is a
	// kind of file that cannot hold an archive), so the set's names account for
	// everything the job downloaded.
	Covered(jobID string, all bool)
}

// Par2Recorder stores a job's PAR2 state (par2state.Repo implements it).
type Par2Recorder interface {
	Save(ctx context.Context, jobID string, s par2state.State) error
}

type fileKind uint8

const (
	kindData   fileKind = iota
	kindIndex           // name.par2
	kindVolume          // name.volNN+MM.par2
)

func classify(name string) (fileKind, int) {
	if _, n, ok := par2.ParseVolumeName(name); ok {
		return kindVolume, n
	}
	if strings.HasSuffix(strings.ToLower(name), ".par2") {
		return kindIndex, 0
	}
	return kindData, 0
}

const (
	md5PrefixLen   = 16 << 10
	earlyEvalEvery = 100 * time.Millisecond
)

// par2Ctx is the parsed set and its inline verifier.
type par2Ctx struct {
	set *par2.Set
	inl *par2.Inline

	mu      sync.RWMutex
	byName  map[string]*par2.File
	claimed map[string]bool        // set file names tied to an NZB file
	match   map[*fileState]string  // decided NZB file -> set file name ("" none)
	sizes   map[int64][]*par2.File // set files by length
}

type par2Job struct {
	r                *jobRun
	index, vols      []*fileState
	data             []*fileState
	namesBlocks      int // recovery blocks in the NZB's volume names
	indexBlocks      int // recovery slices inside the parsed index files
	gateOpen         atomic.Bool
	off              atomic.Bool // PAR2 handling gave up; the job runs as without it
	lost             atomic.Bool // inline state is incomplete: the pipeline must verify
	dirty            atomic.Bool
	ctx              atomic.Pointer[par2Ctx]
	fallback         *fileState // volume fetched as the index, when there is none
	lastEval         time.Time
	released         map[*fileState]bool
	earlyBad, earlyN int
	saver            Par2Recorder
}

func (r *jobRun) initPar2() {
	if r.e.o.OnDownloaded == nil || r.e.noInline {
		return
	}
	p := &par2Job{r: r, released: map[*fileState]bool{}, saver: r.e.o.Par2State}
	var names []string
	for _, fs := range r.files {
		switch fs.kind {
		case kindIndex:
			p.index = append(p.index, fs)
		case kindVolume:
			p.vols = append(p.vols, fs)
			names = append(names, fs.name)
		default:
			p.data = append(p.data, fs)
		}
	}
	if len(p.index)+len(p.vols) == 0 {
		return
	}
	p.namesBlocks = par2.RecoveryBlocksFromNames(names)
	r.p2avail.Store(int64(p.available()))
	r.p2 = p
	// Recovery volumes stay held until needed, data segments until the set is
	// known (queued segments are never skipped over, so order is kept).
	for _, fs := range slices.Concat(p.vols, p.data) {
		for _, s := range fs.segs {
			if s.phase == phNew {
				r.setPhase(s, phHeld)
				r.bytesAll -= s.seg.Bytes
			}
		}
	}
}

// verifiedName returns the name a complete data file has in the output when
// the file is verified: all its slices matched the PAR2 set, or, without
// usable PAR2 data, every article matched its size and CRC (an article is
// written only after it did) and the decoded bytes add up to the file's size.
// A job with PAR2 data reports only the files it could tie to the set.
func (r *jobRun) verifiedName(fs *fileState) (string, bool) {
	if fs.kind != kindData {
		return "", false
	}
	p := r.p2
	if p == nil || p.off.Load() {
		size := fs.size.Load()
		if size <= 0 || (!fs.resumed && fs.covered.Load() != size) {
			return "", false
		}
		return fs.name, true
	}
	c := p.ctx.Load()
	if c == nil {
		return "", false
	}
	name := c.matched(fs)
	if name == "" || !c.inl.FileGood(name) {
		return "", false
	}
	return name, true
}

// fileComplete reports a file whose every segment is written.
func (r *jobRun) fileComplete(fs *fileState) {
	path := filepath.Join(r.dir, fs.name)
	if r.e.o.OnFileComplete != nil {
		name := fs.name
		if p := r.p2; p != nil && !p.off.Load() {
			if c := p.ctx.Load(); c != nil {
				if m := c.matched(fs); m != "" {
					name = m // an obfuscated file is known by the name the set gives it
				}
			}
		}
		r.e.o.OnFileComplete(r.j.ID, name, path)
	}
	if r.e.o.OnFileVerified != nil {
		if name, ok := r.verifiedName(fs); ok {
			r.e.o.OnFileVerified(r.j, path, name)
		}
	}
}

// par2Covers reports whether a file's missing articles are PAR2's business:
// PAR2 files themselves and data files tied to the set.
func (r *jobRun) par2Covers(fs *fileState) bool {
	p := r.p2
	if p == nil || p.off.Load() {
		return false
	}
	if fs.kind != kindData {
		return true
	}
	c := p.ctx.Load()
	if c == nil {
		return false
	}
	return c.matched(fs) != ""
}

// claimOKLocked is the scheduler's filter (r.mu held): a file whose set name
// is not yet known fetches its first part first, so obfuscated names can be
// matched on its head.
func (r *jobRun) claimOKLocked(s *segState) bool {
	p := r.p2
	if p == nil || p.off.Load() {
		return true
	}
	if s.file.kind != kindData || s.idx == 0 {
		return true
	}
	if c := p.ctx.Load(); c != nil && !c.decided(s.file) {
		f := s.file.segs[0].phase
		return f == phDone || f == phDead
	}
	return true
}

func (c *par2Ctx) decided(fs *fileState) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.match[fs]
	return ok
}

func (c *par2Ctx) matched(fs *fileState) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.match[fs]
}

// nameFor ties an NZB file to a set file: by name, else by decoded size and
// the MD5 of the first 16 KiB, seen on the file's first part (head holds the
// start of the file when the part begins it).
func (c *par2Ctx) nameFor(fs *fileState, begin int64, head []byte, fileSize int64) string {
	c.mu.RLock()
	n, ok := c.match[fs]
	c.mu.RUnlock()
	if ok {
		return n
	}
	if begin != 0 {
		return "" // the head has not been seen; undecided
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if n, ok := c.match[fs]; ok {
		return n
	}
	var found *par2.File
	if int64(len(head)) >= min(fileSize, md5PrefixLen) {
		sum := md5.Sum(head[:min(len(head), md5PrefixLen)]) //nolint:gosec // PAR2 identifies files by MD5
		for _, f := range c.sizes[fileSize] {
			if c.claimed[f.Name] || f.MD5_16k != sum {
				continue
			}
			if found != nil {
				found = nil // ambiguous: identical heads and sizes
				break
			}
			found = f
		}
	}
	if found == nil {
		c.match[fs] = ""
		return ""
	}
	c.claimed[found.Name] = true
	c.match[fs] = found.Name
	return found.Name
}

// inlineFeed hands a verified article to the inline verifier. Only the CRC32
// of each piece is passed on, never the bytes: the article was written chunk
// by chunk as it arrived, and its pieces count only now that the whole
// article matched its size and CRC.
func (r *jobRun) inlineFeed(s *segState, info yenc.PartInfo, n int64, head []byte, pieces []piece) {
	p := r.p2
	if p == nil {
		return
	}
	fs := s.file
	if fs.kind != kindData {
		return
	}
	c := p.ctx.Load()
	if c == nil {
		return
	}
	if info.Part > 0 && info.Part < info.Total {
		fs.partSize.CompareAndSwap(0, n)
	}
	name := c.nameFor(fs, info.Begin-1, head, info.FileSize)
	if name == "" {
		return
	}
	for _, pc := range pieces {
		_ = c.inl.FeedCRCByName(name, pc.off, int64(pc.n), pc.crc)
	}
	if !p.dirty.Load() {
		p.dirty.Store(true)
	}
}

// par2Step runs once per scheduler iteration: it opens the gate when the set
// is known and stops the job early when it cannot be recovered.
func (r *jobRun) par2Step() {
	p := r.p2
	if p == nil || p.off.Load() {
		return
	}
	if !p.gateOpen.Load() {
		p.resolveGate()
		return
	}
	if !p.dirty.Load() || time.Since(p.lastEval) < earlyEvalEvery {
		return
	}
	p.dirty.Store(false)
	p.lastEval = time.Now()
	bad, _ := p.badBlocks(false)
	if avail := p.available(); bad > avail {
		p.earlyBad, p.earlyN = bad, avail
		why := fmt.Sprintf("%d blocks are damaged or missing but only %d recovery blocks exist in this NZB; stopping early to save bandwidth", bad, avail)
		r.failWhy, r.failReason = why, job.NewReason(job.ReasonRepairShort, "bad", bad, "available", avail, "short", bad-avail)
		r.fail(fmt.Errorf("%s", why))
	}
}

func (p *par2Job) available() int { return p.namesBlocks + p.indexBlocks }

// resolved reports, under r.mu, whether every segment of fs is done or dead
// and whether all of them are done.
func (p *par2Job) resolvedLocked(fs *fileState) (resolved, done bool) {
	done = true
	for _, s := range fs.segs {
		switch s.phase {
		case phDone:
		case phDead:
			done = false
		default:
			return false, false
		}
	}
	return true, done
}

func (p *par2Job) resolveGate() {
	r := p.r
	r.mu.Lock()
	var paths []string
	all := true
	for _, fs := range p.index {
		res, done := p.resolvedLocked(fs)
		all = all && res
		if done {
			paths = append(paths, filepath.Join(r.dir, fs.name))
		}
	}
	var fb []string
	fbResolved := false
	if p.fallback != nil {
		var done bool
		fbResolved, done = p.resolvedLocked(p.fallback)
		if done {
			fb = []string{filepath.Join(r.dir, p.fallback.name)}
		}
	}
	r.mu.Unlock()

	switch {
	case p.fallback != nil:
		if !fbResolved {
			return
		}
		if len(fb) == 0 || !p.activate(fb, false) {
			p.giveUp()
		}
	case !all:
		return
	case len(paths) > 0 && p.activate(paths, true):
	case len(p.vols) > 0:
		// No usable index: take the smallest volume and read the set from it.
		fb := slices.MinFunc(p.vols, func(a, b *fileState) int { return cmp.Compare(a.bytes, b.bytes) })
		r.mu.Lock()
		p.fallback = fb
		r.mu.Unlock()
		p.release(fb)
	default:
		p.giveUp()
	}
}

// giveUp makes the job run as if it had no PAR2 handling: everything is
// downloaded, missing articles fail it, and the pipeline verifies.
func (p *par2Job) giveUp() {
	p.off.Store(true)
	p.lost.Store(true)
	p.gateOpen.Store(true)
	for _, fs := range slices.Concat(p.vols, p.data) {
		p.release(fs)
	}
	p.r.mu.Lock()
	p.r.wakeLocked()
	p.r.mu.Unlock()
	p.r.poke()
}

// release makes a held volume fetchable.
func (p *par2Job) release(fs *fileState) {
	if p.released[fs] {
		return
	}
	p.released[fs] = true
	r := p.r
	r.mu.Lock()
	for _, s := range fs.segs {
		if s.phase == phHeld {
			r.setPhase(s, phNew)
			r.bytesAll += s.seg.Bytes
			r.routeLocked(s)
		}
	}
	r.wakeLocked()
	r.mu.Unlock()
	r.poke()
}

func (p *par2Job) activate(paths []string, fromIndex bool) bool {
	parse := p.r.e.par2Parse
	if parse == nil {
		parse = par2.ParseFiles
	}
	set, err := parse(paths...)
	if err != nil || set.SliceSize <= 0 || len(set.RecoveryFiles()) == 0 || set.Validate() != nil {
		p.r.e.log.Warn("engine: PAR2 set unusable, verifying after download", "job", p.r.j.ID, "err", err)
		return false
	}
	c := &par2Ctx{
		set: set, inl: par2.NewInline(set),
		byName: map[string]*par2.File{}, claimed: map[string]bool{},
		match: map[*fileState]string{}, sizes: map[int64][]*par2.File{},
	}
	for _, f := range set.RecoveryFiles() {
		c.byName[f.Name] = f
		c.sizes[f.Length] = append(c.sizes[f.Length], f)
	}
	r := p.r
	r.mu.Lock()
	for _, fs := range p.data {
		if f := c.byName[fs.name]; f != nil && !c.claimed[f.Name] {
			c.claimed[f.Name] = true
			c.match[fs] = f.Name
		}
		if fs.nDone > 0 {
			p.lost.Store(true) // resumed segments were never fed
		}
	}
	r.mu.Unlock()
	if fromIndex {
		p.indexBlocks = len(set.Recovery)
		r.p2avail.Store(int64(p.available()))
	}
	p.ctx.Store(c)
	if o := r.e.o.Par2Names; o != nil {
		files := set.RecoveryFiles()
		names := make([]string, len(files))
		for i, f := range files {
			names[i] = f.Name
		}
		o.Names(r.j.ID, names)
	}
	p.gateOpen.Store(true)
	p.dirty.Store(true)
	for _, fs := range p.data {
		p.release(fs)
	}
	r.mu.Lock()
	r.wakeLocked()
	r.mu.Unlock()
	r.poke()
	return true
}

// segSlices maps the bytes a segment would have carried to set slices. ok is
// false when the segment's range cannot be told (live evaluation needs the
// file's part size); approx marks an estimate from NZB segment sizes.
func (p *par2Job) segSlices(fs *fileState, s *segState, f *par2.File, ss int64, final bool) (lo, hi int, ok, approx bool) {
	var off, n int64
	if ps := fs.partSize.Load(); ps > 0 {
		off = int64(s.seg.Number-1) * ps
		n = min(ps, f.Length-off)
	} else if final && fs.bytes > 0 {
		var before int64
		for _, o := range fs.segs[:s.idx] {
			before += o.seg.Bytes
		}
		off = f.Length * before / fs.bytes
		n = f.Length*(before+s.seg.Bytes)/fs.bytes - off
		approx = true
	} else {
		return 0, 0, false, false
	}
	if off < 0 || n <= 0 || off >= f.Length {
		return 0, 0, false, false
	}
	return int(off / ss), int((off + n - 1) / ss), true, approx
}

// badBlocks counts set slices that are damaged or missing. Live, only
// damaged slices and articles definitively missing on every server count.
// Final (all data fetched), anything not proven good counts, unless the inline
// state is degraded, in which case damaged slices and dead articles do.
func (p *par2Job) badBlocks(final bool) (bad int, approx bool) {
	c := p.ctx.Load()
	if c == nil {
		return 0, false
	}
	rep := c.inl.Result()
	if final && !p.lost.Load() {
		p.r.mu.Lock()
		for _, fs := range p.data {
			if c.matched(fs) == "" && fs.size.Load() > 0 && len(c.sizes[fs.size.Load()]) > 0 {
				for _, f := range c.sizes[fs.size.Load()] {
					if !c.claimed[f.Name] {
						p.lost.Store(true) // a file may be a set file under another name
					}
				}
			}
		}
		p.r.mu.Unlock()
	}
	countIncomplete := final && !p.lost.Load()
	badSl := make(map[string][]bool, len(rep.Files))
	for _, fr := range rep.Files {
		b := make([]bool, len(fr.Slices))
		for i, st := range fr.Slices {
			if st == par2.SliceDamaged || (countIncomplete && st != par2.SliceGood) {
				b[i] = true
			}
		}
		badSl[fr.Name] = b
	}
	if !countIncomplete {
		ss := c.set.SliceSize
		r := p.r
		r.mu.Lock()
		for _, fs := range p.data {
			name := c.matched(fs)
			f := c.byName[name]
			if f == nil {
				continue
			}
			whole := true
			for _, s := range fs.segs {
				whole = whole && s.phase == phDead && (final || allMissing(s))
			}
			if whole && fs.absent == 0 {
				// Every article of the file is gone: no part size is needed.
				for i := range badSl[name] {
					badSl[name][i] = true
				}
				continue
			}
			for _, s := range fs.segs {
				if s.phase != phDead || (!final && !allMissing(s)) {
					continue
				}
				lo, hi, ok, ap := p.segSlices(fs, s, f, ss, final)
				if !ok {
					continue
				}
				approx = approx || ap
				for i := lo; i <= hi && i < len(badSl[name]); i++ {
					badSl[name][i] = true
				}
			}
		}
		r.mu.Unlock()
	}
	for _, b := range badSl {
		for _, x := range b {
			if x {
				bad++
			}
		}
	}
	return bad, approx
}

func allMissing(s *segState) bool {
	for _, k := range s.tried {
		if k != triedMissing && k != triedGroup {
			return false
		}
	}
	return true
}

// fetchedBlocks is the recovery blocks of volumes downloaded completely.
func (p *par2Job) fetchedBlocks() int {
	var names []string
	p.r.mu.Lock()
	for _, fs := range p.vols {
		if fs.nDone == len(fs.segs) {
			names = append(names, fs.name)
		}
	}
	p.r.mu.Unlock()
	return par2.RecoveryBlocksFromNames(names)
}

// par2Next runs when a download phase ended with everything fetched. It
// either asks for another run (recovery volumes were released), fails the job
// with a reason, or records the final state and lets the hand-off proceed.
func (r *jobRun) par2Next(ctx context.Context) (again bool, fail string, reason job.Reason) {
	p := r.p2
	if p.off.Load() || p.ctx.Load() == nil {
		p.covered(false)
		p.save(ctx, par2state.State{HasPar2: true, RecoveryAvailable: p.available(), RecoveryFetched: p.fetchedBlocks()})
		return false, "", job.Reason{}
	}
	if r.failureWhy() != "" {
		return false, "", job.Reason{} // finish reports it; no recovery volume can help
	}
	bad, approx := p.badBlocks(true)
	if approx {
		bad++ // an estimated range may touch one more slice
	}
	fetched := p.fetchedBlocks()
	if need := bad - fetched; need > 0 {
		var cands []volCand
		for _, fs := range p.vols {
			if !p.released[fs] {
				cands = append(cands, volCand{fs, fs.blocks, fs.bytes})
			}
		}
		pick := pickVolumes(cands, need)
		if pick == nil {
			p.save(ctx, p.state(bad, fetched))
			avail := fetched + sumBlocks(cands)
			return false, fmt.Sprintf("%d blocks are damaged or missing but only %d recovery blocks could be downloaded from this NZB", bad, avail),
				job.NewReason(job.ReasonRepairShort, "bad", bad, "available", avail, "short", bad-avail)
		}
		for _, i := range pick {
			p.release(cands[i].fs)
		}
		return true, "", job.Reason{}
	}
	p.covered(!p.lost.Load() && p.allTied())
	p.save(ctx, p.state(bad, fetched))
	return false, "", job.Reason{}
}

// covered tells the Par2Names observer whether the set accounts for every
// data file of the job.
func (p *par2Job) covered(all bool) {
	if o := p.r.e.o.Par2Names; o != nil {
		o.Covered(p.r.j.ID, all)
	}
}

// harmlessExt are the extensions of files that are no archive: an NZB file with
// one of them that the set does not know changes nothing for extraction.
var harmlessExt = map[string]bool{".nfo": true, ".sfv": true, ".txt": true, ".jpg": true, ".jpeg": true, ".png": true,
	".srt": true, ".sub": true, ".idx": true, ".md5": true, ".diz": true, ".url": true}

// allTied reports whether every data file is tied to a file of the set, or has
// a name that says it is no archive.
func (p *par2Job) allTied() bool {
	c := p.ctx.Load()
	if c == nil {
		return false
	}
	p.r.mu.Lock()
	defer p.r.mu.Unlock()
	for _, fs := range p.data {
		if c.matched(fs) == "" && !harmlessExt[strings.ToLower(filepath.Ext(fs.name))] {
			return false
		}
	}
	return true
}

func (p *par2Job) state(bad, fetched int) par2state.State {
	st := par2state.State{
		HasPar2: true, InlineComplete: !p.lost.Load(), BadBlocks: bad,
		RecoveryAvailable: p.available(), RecoveryFetched: fetched,
	}
	if c := p.ctx.Load(); c != nil {
		st.TotalBlocks = c.set.BlockCount()
		if st.InlineComplete && bad > 0 {
			// The repair starts from what the download decided per slice, so a
			// damaged set is not read in full once more to find the bad blocks.
			rep := c.inl.Result()
			p.r.mu.Lock()
			for _, fs := range p.data {
				name := c.matched(fs)
				for i := range rep.Files {
					if f := &rep.Files[i]; name != "" && f.Name == name {
						f.Disk = fs.name // the file the bytes came from, which may be named otherwise
						f.Size = -1
						if fi, err := os.Stat(filepath.Join(p.r.dir, fs.name)); err == nil {
							f.Size = fi.Size()
						}
					}
				}
			}
			p.r.mu.Unlock()
			st.Inline = &rep
		}
	}
	return st
}

func (p *par2Job) save(ctx context.Context, st par2state.State) {
	if p.saver == nil {
		return
	}
	if err := p.saver.Save(ctx, p.r.j.ID, st); err != nil {
		p.r.e.log.Error("engine: cannot record PAR2 state", "job", p.r.j.ID, "err", err)
	}
}

// saveEarly records the state of a job stopped as unrecoverable.
func (p *par2Job) saveEarly(ctx context.Context) {
	st := p.state(p.earlyBad, 0)
	st.InlineComplete = false
	st.RecoveryAvailable = p.earlyN
	p.save(ctx, st)
}

type volCand struct {
	fs     *fileState
	blocks int
	bytes  int64
}

func sumBlocks(c []volCand) int {
	n := 0
	for _, v := range c {
		n += v.blocks
	}
	return n
}

// pickVolumes returns the indexes of the candidates with the fewest total
// bytes whose blocks add up to at least need, or nil when they cannot.
func pickVolumes(c []volCand, need int) []int {
	if need <= 0 || sumBlocks(c) < need {
		return nil
	}
	const inf = int64(1) << 62
	n := len(c)
	cost := make([][]int64, n+1)
	from := make([][]int, n+1) // previous capped sum, or -1 when the item was skipped
	for i := range cost {
		cost[i] = make([]int64, need+1)
		from[i] = make([]int, need+1)
		for j := range cost[i] {
			cost[i][j] = inf
		}
	}
	cost[0][0] = 0
	for i := 1; i <= n; i++ {
		for j := 0; j <= need; j++ {
			if cost[i-1][j] >= inf {
				continue
			}
			if cost[i-1][j] < cost[i][j] {
				cost[i][j], from[i][j] = cost[i-1][j], -1
			}
			t := min(need, j+c[i-1].blocks)
			if v := cost[i-1][j] + c[i-1].bytes; v < cost[i][t] {
				cost[i][t], from[i][t] = v, j
			}
		}
	}
	var pick []int
	j := need
	for i := n; i >= 1; i-- {
		if from[i][j] >= 0 {
			pick = append(pick, i-1)
			j = from[i][j]
		}
	}
	return pick
}
