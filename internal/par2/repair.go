package par2

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/gf16"
)

// RepairOptions tunes Repair.
type RepairOptions struct {
	// OutDir receives repaired and renamed files. Empty (or equal to the
	// directory passed to Repair) repairs in place: rebuilt files replace the
	// damaged ones atomically, renamed files get their original names back and
	// a renamed source that was rebuilt is removed. With a different OutDir only
	// repaired or renamed files are written there; the source files stay.
	OutDir string
	// MemoryLimit bounds the working buffers in bytes (default DefaultMemoryLimit). The
	// slice data is processed in chunks so that (missing+3) chunks fit.
	MemoryLimit int64
	// Threads is the number of goroutines that split the recovery
	// computation. Zero means runtime.GOMAXPROCS(0), which follows the CPU
	// quota of the container; 1 runs the computation on the calling goroutine.
	Threads int
	// Progress, when set, receives the bytes of source data processed so far
	// of the bytes to process. It is called from several goroutines, once per
	// input slice and chunk range, so it must be cheap (a worker's emitter
	// coalesces); done never exceeds total. It does not cover the final
	// check and publication of the rebuilt files.
	Progress func(done, total int64)
	// Phase, when set, receives how long each phase of the repair took
	// ("solve", "rebuild", "check", "publish"), for the stage log.
	Phase func(name string, d time.Duration)
}

const (
	// DefaultMemoryLimit is the working memory of a repair that sets no limit.
	DefaultMemoryLimit = 16 << 20
	minChunk           = 4096
	minSub             = 8192 // smallest byte range worth a goroutine of its own
	tmpSuffix          = ".par2repair.tmp"
)

type input struct {
	fi    int   // index into the recovery files
	start int64 // file offset of the slice
	real  int64 // bytes of real data in the slice (rest is zero padding)
	c     uint16
	bad   bool
}

// Repair rebuilds the bad blocks listed in report (from Verify) using the
// recovery slices of set, writes the repaired files, verifies them against the
// whole-file MD5 and publishes them under their original names.
func Repair(set *Set, dir string, report *Report, gf GF16, o RepairOptions) (err error) {
	if gf == nil {
		gf = ReferenceGF16
	}
	if err := set.Validate(); err != nil {
		return err
	}
	files := set.RecoveryFiles()
	if report == nil || len(report.Files) != len(files) {
		return errors.New("par2: report does not match the set")
	}
	for i, f := range files {
		if report.Files[i].ID != f.ID || !safeName(f.Name) {
			return errors.New("par2: report does not match the set or has unsafe names")
		}
	}
	outDir := o.OutDir
	if outDir == "" {
		outDir = dir
	}
	inPlace := filepath.Clean(outDir) == filepath.Clean(dir)
	ss := set.SliceSize

	var inputs []input
	var bad []int // indices into inputs
	rebuild := make([]bool, len(files))
	anyWork := false
	for fi, f := range files {
		fr := &report.Files[fi]
		rebuild[fi] = !fr.Intact
		if !fr.Intact || fr.Renamed {
			anyWork = true
		}
		for s := 0; s < f.NumSlices(ss); s++ {
			in := input{fi: fi, start: int64(s) * ss, c: inputConstant(len(inputs))}
			in.real = min(ss, f.Length-in.start)
			if !fr.Found || s >= len(fr.Slices) || fr.Slices[s] != SliceGood {
				in.bad = true
				rebuild[fi] = true
				bad = append(bad, len(inputs))
			}
			inputs = append(inputs, in)
		}
	}
	if !anyWork {
		return nil
	}
	k := len(bad)
	exps := set.Exponents()
	if k > len(exps) {
		return fmt.Errorf("%w: %d blocks to rebuild, %d recovery blocks available", ErrNotEnoughRecovery, k, len(exps))
	}

	phase := func(name string, since time.Time) time.Time {
		if o.Phase != nil {
			o.Phase(name, time.Since(since))
		}
		return time.Now()
	}
	t0 := time.Now()
	var chosen []uint32
	var inv [][]uint16
	if k > 0 {
		chosen, inv, err = solve(inputs, bad, exps)
		if err != nil {
			return err
		}
	}

	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return err
	}
	rd := newReaders()
	defer rd.closeAll()
	outs := make([]*os.File, len(files))
	tmps := make([]string, len(files))
	published := false
	defer func() {
		for i, f := range outs {
			if f != nil {
				_ = f.Close()
			}
			if !published && tmps[i] != "" {
				_ = os.Remove(tmps[i])
			}
		}
	}()
	// A damaged file that sits under its own name in the directory being repaired
	// is mended in place: only the rebuilt slices are written, and each is read
	// back and checked against the set's MD5 and CRC32 before the repair counts
	// as done. Anything else (a renamed file, a missing one, another output
	// directory) is rebuilt in full in a temporary file and checked by its MD5.
	patch := make([]bool, len(files))
	for fi, f := range files {
		if !rebuild[fi] {
			continue
		}
		fr := &report.Files[fi]
		if inPlace && fr.Found && !fr.Renamed && fr.Path == filepath.Join(outDir, f.Name) && f.Slices != nil &&
			noSliceChecksGood(fr.Path, f, ss, inputs, fi) {
			if out := openMend(fr.Path); out != nil {
				if err := out.Truncate(f.Length); err != nil {
					_ = out.Close()
					return err
				}
				outs[fi], patch[fi] = out, true
				continue
			}
		}
		tmps[fi] = filepath.Join(outDir, f.Name+tmpSuffix)
		_ = os.Remove(tmps[fi])
		out, err := os.OpenFile(tmps[fi], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640) //nolint:gosec // name validated by safeName
		if err != nil {
			return err
		}
		outs[fi] = out
		if err := out.Truncate(f.Length); err != nil {
			return err
		}
	}

	limit := o.MemoryLimit
	if limit <= 0 {
		limit = DefaultMemoryLimit
	}
	cs := chunkSize(ss, limit, k)
	threads := o.Threads
	if threads <= 0 {
		threads = runtime.GOMAXPROCS(0)
	}
	threads = max(1, min(threads, int(cs/minSub)))
	// A kernel that works on prepared buffers transforms every source once per
	// range and keeps the recovery buffers in its own layout (worker-local, see
	// runRangePrepared); any other GF16 accumulates into plain recovery buffers.
	pk, prepared := gf.(PreparedGF16)
	var rbuf [][]byte
	if !prepared {
		rbuf = make([][]byte, k)
		for j := range rbuf {
			rbuf[j] = make([]byte, cs)
		}
	}
	rc := &repairCtx{
		set: set, report: report, gf: gf, pk: pk, rd: rd, inputs: inputs, bad: bad,
		chosen: chosen, inv: inv, rebuild: rebuild, patch: patch, outs: outs, rbuf: rbuf, k: k,
	}
	if o.Progress != nil {
		rc.prog = newTracker(o.Progress)
		for idx := range inputs {
			if in := &inputs[idx]; !in.bad && (k != 0 || rebuild[in.fi]) {
				rc.prog.grow(ss)
			}
		}
	}
	// Every worker owns one byte range of each chunk, in all slices, and so
	// writes only its own part of rbuf and of the output files: no locks.
	subSize := (cs/int64(threads) + 63) &^ 63
	scratch := make([]workerBuf, threads)
	batch := batchFor(subSize)
	defer func() {
		for w := range scratch {
			scratch[w].release()
		}
	}()
	for w := range scratch {
		wb := workerBuf{acc: make([]byte, subSize), coefs: make([]uint16, batch)}
		if prepared {
			wb.plain = make([]byte, subSize)
			wb.batch = batch
		} else {
			wb.srcs = make([][]byte, batch)
			wb.views = make([][]byte, batch)
			for i := range wb.srcs {
				wb.srcs[i] = make([]byte, subSize)
			}
		}
		scratch[w] = wb
	}
	t0 = phase("solve", t0)
	for off := int64(0); off < ss; off += cs {
		n := min(cs, ss-off)
		if err := rc.runChunk(off, n, subSize, scratch); err != nil {
			return err
		}
	}

	t0 = phase("rebuild", t0)
	var written []int
	for fi := range files {
		if outs[fi] == nil {
			continue
		}
		if err := outs[fi].Sync(); err != nil { // before the stage is recorded done
			return err
		}
		if err := outs[fi].Close(); err != nil {
			return err
		}
		outs[fi] = nil
		if !patch[fi] {
			written = append(written, fi)
		}
	}
	// The rebuilt files are independent: hash them concurrently.
	if err := parallelDo(len(written), threads, func(n int) error {
		fi := written[n]
		ok, err := fileMD5Matches(tmps[fi], files[fi])
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("par2: repaired %q does not match its MD5", files[fi].Name)
		}
		return nil
	}); err != nil {
		return err
	}
	// The slices written into mended files are read back from disk and checked
	// against the set's MD5 and CRC32 (the other slices were verified before).
	var mended []int // indices into inputs
	hasBad := make([]bool, len(files))
	for _, bi := range bad {
		if patch[inputs[bi].fi] {
			mended = append(mended, bi)
			hasBad[inputs[bi].fi] = true
		}
	}
	// A mended file with no rebuilt slice only had its length put right: that
	// has no slice to check, so the whole file is.
	var lengthOnly []int
	for fi := range files {
		if patch[fi] && !hasBad[fi] {
			lengthOnly = append(lengthOnly, fi)
		}
	}
	if err := parallelDo(len(lengthOnly), threads, func(n int) error {
		fi := lengthOnly[n]
		ok, err := fileMD5Matches(filepath.Join(outDir, files[fi].Name), files[fi])
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("par2: %q does not match its MD5 after its length was put right", files[fi].Name)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := parallelDo(len(mended), threads, func(n int) error {
		in := &inputs[mended[n]]
		f := files[in.fi]
		fh, err := os.Open(filepath.Join(outDir, f.Name)) //nolint:gosec // name validated by safeName
		if err != nil {
			return err
		}
		defer func() { _ = fh.Close() }()
		buf := make([]byte, min(ss, verifyChunk))
		st, err := checkSlice(fh, buf, in.start, in.real, ss, f.Slices[in.start/ss])
		if err != nil {
			return err
		}
		if st != SliceGood {
			return fmt.Errorf("par2: repaired slice %d of %q does not match its checksums", in.start/ss, f.Name)
		}
		return nil
	}); err != nil {
		return err
	}

	t0 = phase("check", t0)
	published = true
	defer phase("publish", t0)
	for fi, f := range files {
		fr := &report.Files[fi]
		final := filepath.Join(outDir, f.Name)
		switch {
		case patch[fi]:
			// mended in place
		case rebuild[fi]:
			if err := os.Rename(tmps[fi], final); err != nil {
				return err
			}
			if inPlace && fr.Found && fr.Path != final {
				_ = os.Remove(fr.Path)
			}
		case fr.Renamed:
			if _, err := os.Lstat(final); err == nil {
				return fmt.Errorf("par2: cannot restore name %q: already exists", f.Name)
			}
			if inPlace {
				if err := os.Rename(fr.Path, final); err != nil {
					return err
				}
			} else if err := copyFile(fr.Path, final); err != nil {
				return err
			}
		}
	}
	return nil
}

// chunkSize is the number of bytes of every slice that one pass handles, so
// that the k recovery buffers and the workers' scratch space (k+3 chunks in all)
// fit limit. The slice is spread evenly over the passes it needs: 384000 bytes
// at a 284000 byte chunk would otherwise be one big pass and one tiny one, and
// the big one is what the limit has to cover.
func chunkSize(ss, limit int64, k int) int64 {
	cs := min(ss, max(limit/int64(k+3), minChunk))
	passes := (ss + cs - 1) / cs
	return min(ss, ((ss+passes-1)/passes+3)&^3)
}

// solve picks len(bad) linearly independent recovery exponents and returns them
// with the inverse of their coefficient matrix. Row j of the matrix holds
// c_m^e_j for the missing inputs m.
func solve(inputs []input, bad []int, exps []uint32) ([]uint32, [][]uint16, error) {
	k := len(bad)
	type basisRow struct {
		pivot int
		row   []uint16
	}
	var basis []basisRow
	var chosen []uint32
	var rows [][]uint16
	for _, e := range exps {
		if len(chosen) == k {
			break
		}
		row := make([]uint16, k)
		for m, bi := range bad {
			row[m] = gfPow(inputs[bi].c, e)
		}
		red := append([]uint16(nil), row...)
		for _, b := range basis {
			if f := red[b.pivot]; f != 0 {
				for c := range red {
					red[c] ^= gfMul(f, b.row[c])
				}
			}
		}
		p := -1
		for c, v := range red {
			if v != 0 {
				p = c
				break
			}
		}
		if p < 0 {
			continue // dependent on rows already chosen
		}
		iv := gfInv(red[p])
		for c := range red {
			red[c] = gfMul(red[c], iv)
		}
		// Keep earlier basis rows reduced w.r.t. the new pivot so the
		// elimination above stays consistent regardless of order.
		for i := range basis {
			if f := basis[i].row[p]; f != 0 {
				for c := range red {
					basis[i].row[c] ^= gfMul(f, red[c])
				}
			}
		}
		basis = append(basis, basisRow{p, red})
		chosen = append(chosen, e)
		rows = append(rows, row)
	}
	if len(chosen) < k {
		return nil, nil, fmt.Errorf("%w: the available recovery blocks cannot rebuild %d blocks (linearly dependent)", ErrNotEnoughRecovery, k)
	}
	inv, err := invert(rows)
	if err != nil {
		return nil, nil, err
	}
	return chosen, inv, nil
}

// invert returns the inverse of a square matrix over GF(2^16) (Gauss-Jordan).
func invert(a [][]uint16) ([][]uint16, error) {
	k := len(a)
	m := make([][]uint16, k)
	for i := range m {
		m[i] = make([]uint16, 2*k)
		copy(m[i], a[i])
		m[i][k+i] = 1
	}
	for col := 0; col < k; col++ {
		p := -1
		for r := col; r < k; r++ {
			if m[r][col] != 0 {
				p = r
				break
			}
		}
		if p < 0 {
			return nil, errors.New("par2: singular recovery matrix")
		}
		m[col], m[p] = m[p], m[col]
		iv := gfInv(m[col][col])
		for c := range m[col] {
			m[col][c] = gfMul(m[col][c], iv)
		}
		for r := 0; r < k; r++ {
			if r == col || m[r][col] == 0 {
				continue
			}
			f := m[r][col]
			for c := range m[r] {
				m[r][c] ^= gfMul(f, m[col][c])
			}
		}
	}
	out := make([][]uint16, k)
	for i := range out {
		out[i] = m[i][k:]
	}
	return out, nil
}

// readers caches open files so recovery volumes and sources are not reopened
// for every chunk, while bounding the number of open descriptors. It is safe
// for concurrent use: files beyond the cache bound are opened for one read.
type readers struct {
	mu   sync.Mutex
	open map[string]*os.File
}

const maxOpenReaders = 128

func newReaders() *readers { return &readers{open: map[string]*os.File{}} }

func (r *readers) closeAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for p, f := range r.open {
		_ = f.Close()
		delete(r.open, p)
	}
}

func (r *readers) readAt(path string, p []byte, off int64) error {
	r.mu.Lock()
	f := r.open[path]
	cached := f != nil
	if !cached {
		var err error
		if f, err = os.Open(path); err != nil { //nolint:gosec // job-owned paths
			r.mu.Unlock()
			return err
		}
		if cached = len(r.open) < maxOpenReaders; cached {
			r.open[path] = f
		}
	}
	r.mu.Unlock()
	if !cached {
		defer func() { _ = f.Close() }()
	}
	_, err := f.ReadAt(p, off)
	if errors.Is(err, io.EOF) && len(p) == 0 {
		return nil
	}
	return err
}

func (r *readers) readRecovery(rs RecoverySlice, p []byte, off int64) error {
	if rs.ra != nil {
		_, err := rs.ra.ReadAt(p, rs.Offset+off)
		return err
	}
	return r.readAt(rs.Path, p, rs.Offset+off)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src) //nolint:gosec // job-owned
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640) //nolint:gosec // name validated
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}

// workerBuf is one worker's private buffers: a batch of source ranges and the
// accumulator.
type workerBuf struct {
	srcs  [][]byte // up to maxBatch source ranges, each subSize bytes
	acc   []byte
	coefs []uint16
	views [][]byte // srcs cut to the current range

	// Prepared path (runRangePrepared): plain is the one read buffer, batch
	// the number of prepared sources, prep the prepared buffers sized for the
	// current range.
	plain []byte
	batch int
	prep  *preparedBufs
}

// preparedBufs are a worker's buffers in a kernel's layout, all n bytes long.
type preparedBufs struct {
	n     int
	recov []*gf16.Prepared // one accumulator per chosen recovery block
	srcs  []*gf16.Prepared // the batch of prepared sources
	acc   *gf16.Prepared   // a missing slice under construction
}

func (pb *preparedBufs) free() {
	for _, p := range pb.recov {
		p.Free()
	}
	for _, p := range pb.srcs {
		p.Free()
	}
	pb.acc.Free()
}

// prepared returns the worker's prepared buffers for ranges of n bytes. Every
// range of a repair has the same length except the last ones of a chunk, so
// this reallocates a handful of times at most.
func (wb *workerBuf) prepared(pk PreparedGF16, n, k int) *preparedBufs {
	if wb.prep != nil && wb.prep.n == n {
		return wb.prep
	}
	wb.release()
	pb := &preparedBufs{n: n, acc: pk.NewPrepared(n)}
	for range k {
		pb.recov = append(pb.recov, pk.NewPrepared(n))
	}
	for range wb.batch {
		pb.srcs = append(pb.srcs, pk.NewPrepared(n))
	}
	wb.prep = pb
	return pb
}

// release frees the prepared buffers (C memory, outside the Go heap).
func (wb *workerBuf) release() {
	if wb.prep != nil {
		wb.prep.free()
		wb.prep = nil
	}
}

// PreparedGF16 is the optional fast path of a GF16 for repair: a kernel whose
// sources are transformed into its own layout once and then multiplied into
// every recovery buffer, instead of once per recovery buffer. gf16.PreparedKernel
// (what gf16.Best returns) satisfies it.
type PreparedGF16 interface {
	GF16
	NewPrepared(n int) *gf16.Prepared
	Prepare(p *gf16.Prepared, src []byte)
	Finish(dst []byte, p *gf16.Prepared)
	MulAddMultiPrepared(dst *gf16.Prepared, srcs []*gf16.Prepared, coefs []uint16)
}

// MultiGF16 is the optional fast path of a GF16: one pass over dst for several
// sources, so each recovery buffer is loaded and stored once per batch of
// inputs instead of once per input.
type MultiGF16 interface {
	MulAddMulti(dst []byte, srcs [][]byte, coefs []uint16)
}

const (
	maxBatch      = 16      // inputs multiplied into a recovery buffer per pass
	batchBytesCap = 2 << 20 // source bytes buffered per worker
)

// batchFor returns how many source ranges of sub bytes a worker buffers.
func batchFor(sub int64) int {
	return int(max(1, min(maxBatch, batchBytesCap/max(sub, 1))))
}

// repairCtx is the state shared by the workers of one repair.
type repairCtx struct {
	set     *Set
	report  *Report
	gf      GF16
	pk      PreparedGF16 // gf, when it has the prepared fast path
	rd      *readers
	inputs  []input
	bad     []int
	chosen  []uint32
	inv     [][]uint16
	rebuild []bool
	patch   []bool // files mended in place: only rebuilt slices are written
	outs    []*os.File
	rbuf    [][]byte
	k       int
	prog    *tracker // nil: no progress reporting
}

// runChunk processes bytes [off, off+n) of every slice, split into one
// contiguous range per worker.
func (rc *repairCtx) runChunk(off, n, subSize int64, bufs []workerBuf) error {
	if len(bufs) == 1 {
		return rc.runRange(off, 0, n, &bufs[0])
	}
	errs := make([]error, len(bufs))
	var wg sync.WaitGroup
	for w := range bufs {
		a, b := int64(w)*subSize, min(int64(w+1)*subSize, n)
		if a >= b {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[w] = rc.runRange(off, a, b, &bufs[w])
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

// runRange handles chunk bytes [a, b) (relative to the chunk start off): it
// loads the recovery data, multiplies every input slice into it, then
// computes and writes the missing slices.
func (rc *repairCtx) runRange(off, a, b int64, wb *workerBuf) error {
	if rc.pk != nil {
		return rc.runRangePrepared(off, a, b, wb)
	}
	l := b - a
	pos := off + a // offset within the slice
	for j, e := range rc.chosen {
		if err := rc.rd.readRecovery(rc.set.Recovery[e], rc.rbuf[j][a:b], pos); err != nil {
			return err
		}
	}
	multi, _ := rc.gf.(MultiGF16)
	batch := len(wb.srcs)
	if multi == nil {
		batch = 1
	}
	var pending []int // input indices whose range sits in wb.srcs[0:len(pending)]
	flush := func() {
		if len(pending) == 0 {
			return
		}
		srcs := wb.views[:len(pending)]
		coefs := wb.coefs[:len(pending)]
		for j, e := range rc.chosen {
			for i, idx := range pending {
				coefs[i] = gfPow(rc.inputs[idx].c, e)
			}
			if multi != nil {
				multi.MulAddMulti(rc.rbuf[j][a:b], srcs, coefs)
			} else {
				rc.gf.MulAdd(rc.rbuf[j][a:b], srcs[0], coefs[0])
			}
		}
		pending = pending[:0]
	}
	for idx := range rc.inputs {
		in := &rc.inputs[idx]
		if in.bad || (rc.k == 0 && !rc.rebuild[in.fi]) {
			continue
		}
		src := wb.srcs[len(pending)][:l]
		wb.views[len(pending)] = src
		have := max(0, min(l, in.real-pos))
		if have > 0 {
			if err := rc.rd.readAt(rc.report.Files[in.fi].Path, src[:have], in.start+pos); err != nil {
				return fmt.Errorf("par2: reading %s: %w", rc.report.Files[in.fi].Name, err)
			}
		}
		clear(src[have:])
		rc.prog.add(l)
		if rc.outs[in.fi] != nil && !rc.patch[in.fi] && have > 0 {
			if _, err := rc.outs[in.fi].WriteAt(src[:have], in.start+pos); err != nil {
				return err
			}
		}
		if len(rc.chosen) == 0 {
			continue
		}
		pending = append(pending, idx)
		if len(pending) == batch {
			flush()
		}
	}
	flush()
	acc := wb.acc[:l]
	for m, bi := range rc.bad {
		in := &rc.inputs[bi]
		have := max(0, min(l, in.real-pos))
		if have == 0 {
			continue
		}
		clear(acc)
		for j := range rc.chosen {
			rc.gf.MulAdd(acc, rc.rbuf[j][a:b], rc.inv[m][j])
		}
		if _, err := rc.outs[in.fi].WriteAt(acc[:have], in.start+pos); err != nil {
			return err
		}
	}
	return nil
}

// runRangePrepared is runRange on a kernel with prepared buffers. Each source
// range is read once, written to the rebuilt files, transformed once and
// multiplied into all recovery accumulators, which stay in the kernel's layout
// until the missing slices are computed from them (also in that layout) and
// transformed back for writing.
func (rc *repairCtx) runRangePrepared(off, a, b int64, wb *workerBuf) error {
	l := b - a
	pos := off + a // offset within the slice
	pk := rc.pk
	pb := wb.prepared(pk, int(l), len(rc.chosen))
	plain := wb.plain[:l]
	for j, e := range rc.chosen {
		if err := rc.rd.readRecovery(rc.set.Recovery[e], plain, pos); err != nil {
			return err
		}
		pk.Prepare(pb.recov[j], plain)
	}
	var pending []int // input indices whose range is prepared in pb.srcs[0:len(pending)]
	flush := func() {
		if len(pending) == 0 {
			return
		}
		coefs := wb.coefs[:len(pending)]
		for j, e := range rc.chosen {
			for i, idx := range pending {
				coefs[i] = gfPow(rc.inputs[idx].c, e)
			}
			pk.MulAddMultiPrepared(pb.recov[j], pb.srcs[:len(pending)], coefs)
		}
		pending = pending[:0]
	}
	for idx := range rc.inputs {
		in := &rc.inputs[idx]
		if in.bad || (rc.k == 0 && !rc.rebuild[in.fi]) {
			continue
		}
		have := max(0, min(l, in.real-pos))
		if have > 0 {
			if err := rc.rd.readAt(rc.report.Files[in.fi].Path, plain[:have], in.start+pos); err != nil {
				return fmt.Errorf("par2: reading %s: %w", rc.report.Files[in.fi].Name, err)
			}
		}
		clear(plain[have:])
		rc.prog.add(l)
		if rc.outs[in.fi] != nil && !rc.patch[in.fi] && have > 0 {
			if _, err := rc.outs[in.fi].WriteAt(plain[:have], in.start+pos); err != nil {
				return err
			}
		}
		if len(rc.chosen) == 0 {
			continue
		}
		pk.Prepare(pb.srcs[len(pending)], plain)
		pending = append(pending, idx)
		if len(pending) == wb.batch {
			flush()
		}
	}
	flush()
	acc := wb.acc[:l]
	for m, bi := range rc.bad {
		in := &rc.inputs[bi]
		have := max(0, min(l, in.real-pos))
		if have == 0 {
			continue
		}
		pb.acc.Clear()
		pk.MulAddMultiPrepared(pb.acc, pb.recov, rc.inv[m])
		pk.Finish(acc, pb.acc)
		if _, err := rc.outs[in.fi].WriteAt(acc[:have], in.start+pos); err != nil {
			return err
		}
	}
	return nil
}

// noSliceChecksGood reports whether no slice of the file that is to be rebuilt
// currently matches its checksums: a file whose slice is in fact good (the
// report was about other bytes) is not written in place.
func noSliceChecksGood(path string, f *File, ss int64, inputs []input, fi int) bool {
	fh, err := os.Open(path) //nolint:gosec // name validated by safeName
	if err != nil {
		return false
	}
	defer func() { _ = fh.Close() }()
	buf := make([]byte, min(ss, verifyChunk))
	for i := range inputs {
		in := &inputs[i]
		if in.fi != fi || !in.bad {
			continue
		}
		st, err := checkSlice(fh, buf, in.start, in.real, ss, f.Slices[in.start/ss])
		if err != nil || st == SliceGood {
			return false
		}
	}
	return true
}
