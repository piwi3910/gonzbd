package par2

import (
	"bytes"
	"crypto/md5" //nolint:gosec // PAR2 mandates MD5.
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// SliceState classifies one input slice.
type SliceState uint8

const (
	// SliceGood: the slice data matches its checksums.
	SliceGood SliceState = iota
	// SliceDamaged: data is present but does not match.
	SliceDamaged
	// SliceMissing: the data is absent (file missing or ends before the slice).
	SliceMissing
	// SliceIncomplete: inline verification has not yet seen all of the slice.
	SliceIncomplete
)

func (s SliceState) String() string {
	return [...]string{"good", "damaged", "missing", "incomplete"}[min(int(s), 3)]
}

// FileReport is the verification result for one file of the recovery set.
type FileReport struct {
	ID           FileID
	Name         string // expected name
	Path         string // where the content was found; empty when missing
	Length       int64  // expected length
	ActualLength int64
	Found        bool
	Renamed      bool // found under a different name
	Intact       bool // whole-file MD5 and length match
	Slices       []SliceState
	Good         int
	Damaged      int
	Missing      int
}

// Report is the result of Verify.
type Report struct {
	Files []FileReport
	// Renames maps the on-disk base name of a renamed file to its expected name.
	Renames map[string]string
	Good    int // block totals over all files
	Damaged int
	Missing int
	// Complete is true when every file is intact (possibly under another name).
	Complete bool
}

// BadBlocks is the number of blocks that need recovery data: damaged + missing.
func (r *Report) BadBlocks() int { return r.Damaged + r.Missing }

const verifyChunk = 1 << 20

var zeroBuf [64 << 10]byte

func writeZeros(w io.Writer, n int64) {
	for n > 0 {
		k := min(n, int64(len(zeroBuf)))
		_, _ = w.Write(zeroBuf[:k])
		n -= k
	}
}

// checkFile classifies every slice of f and decides whether the file is
// intact. Every byte is MD5-hashed at most once:
//
//  1. One streaming pass computes the CRC32 of every slice (hardware speed).
//     A slice whose CRC differs is damaged for certain, and a file with such a
//     slice or the wrong length cannot match its whole-file MD5.
//  2. If every CRC matches, the whole-file MD5 decides: a match proves every
//     slice good at the cost of one MD5 pass.
//  3. Otherwise the slices whose CRC matched are confirmed by their PAR2 MD5
//     (a CRC alone is never taken as proof), re-reading only those slices.
//
// The result is the one a full per-slice-MD5-plus-whole-MD5 pass gives; the
// whole-file MD5 stays the only way a file is reported intact.
func checkFile(path string, f *File, ss int64, pr *tracker) (states []SliceState, intact bool, actual int64, err error) {
	fh, err := os.Open(path) //nolint:gosec // path built from the job directory
	if err != nil {
		return nil, false, 0, err
	}
	defer func() { _ = fh.Close() }()
	st, err := fh.Stat()
	if err != nil {
		return nil, false, 0, err
	}
	actual = st.Size()
	n := f.NumSlices(ss)
	states = make([]SliceState, n)
	buf := make([]byte, min(ss, verifyChunk))
	crcOK := make([]bool, n)
	allCRC := actual == f.Length && (f.Slices != nil || n == 0)
	for i := 0; i < n; i++ {
		start := int64(i) * ss
		want := min(ss, f.Length-start)
		var crc uint32
		var got int64
		for got < want {
			k, rerr := io.ReadFull(fh, buf[:min(int64(len(buf)), want-got)])
			if k > 0 {
				crc = crc32.Update(crc, crc32.IEEETable, buf[:k])
				got += int64(k)
			}
			if rerr != nil {
				break
			}
		}
		if got == 0 {
			states[i] = SliceMissing
			allCRC = false
			continue
		}
		pr.add(got)
		crc = crc32PadZeros(crc, ss-got)
		if f.Slices != nil && crc == f.Slices[i].CRC32 {
			crcOK[i] = true
		} else {
			states[i] = SliceDamaged
			allCRC = false
		}
	}
	if allCRC {
		ok, err := fileMD5Matches(path, f)
		if err != nil {
			return nil, false, 0, err
		}
		if ok {
			return states, true, actual, nil // zero value is SliceGood
		}
	}
	for i := 0; i < n; i++ {
		if !crcOK[i] {
			continue
		}
		start := int64(i) * ss
		good, err := sliceMD5Matches(fh, buf, start, min(ss, f.Length-start), ss, f.Slices[i].MD5)
		if err != nil {
			return nil, false, 0, err
		}
		if !good {
			states[i] = SliceDamaged
		}
	}
	return states, false, actual, nil
}

// sliceMD5Matches hashes the slice of want bytes at start, zero-padded to ss,
// and compares it with sum. A file that ends early is padded further.
func sliceMD5Matches(fh *os.File, buf []byte, start, want, ss int64, sum [16]byte) (bool, error) {
	h := md5.New() //nolint:gosec // see import
	var got int64
	for got < want {
		k, rerr := fh.ReadAt(buf[:min(int64(len(buf)), want-got)], start+got)
		if k > 0 {
			_, _ = h.Write(buf[:k])
			got += int64(k)
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return false, rerr
		}
	}
	writeZeros(h, ss-got)
	return bytes.Equal(h.Sum(nil), sum[:]), nil
}

func hash16k(path string) ([16]byte, int64, error) {
	fh, err := os.Open(path) //nolint:gosec // path built from the job directory
	if err != nil {
		return [16]byte{}, 0, err
	}
	defer func() { _ = fh.Close() }()
	st, err := fh.Stat()
	if err != nil {
		return [16]byte{}, 0, err
	}
	h := md5.New() //nolint:gosec // see import
	if _, err := io.CopyN(h, fh, min(st.Size(), 16384)); err != nil {
		return [16]byte{}, 0, err
	}
	var out [16]byte
	copy(out[:], h.Sum(nil))
	return out, st.Size(), nil
}

// Verify checks every file of the recovery set in dir. Files are located by
// name; missing ones are searched among the other files by 16 KiB MD5 and
// length (obfuscated names), and reported in Report.Renames. Per-slice MD5 and
// CRC32 are computed with streaming reads (memory is O(1 MiB)). Slices are only
// matched at their aligned offsets: shifted data counts as damaged.
func Verify(set *Set, dir string) (*Report, error) { return VerifyProgress(set, dir, nil) }

// VerifyProgress is Verify that reports how many bytes of the set's files it
// has read (done) of the bytes it expects to read (total, which grows when
// files with obfuscated names have to be read too). fn may be nil, is called
// from several goroutines and once per slice, so it must be cheap: a worker
// passes an emitter that coalesces. done never exceeds total.
func VerifyProgress(set *Set, dir string, fn func(done, total int64)) (*Report, error) {
	if err := set.Validate(); err != nil {
		return nil, err
	}
	files := set.RecoveryFiles()
	setNames := map[string]bool{}
	for _, f := range set.Files {
		setNames[f.Name] = true
	}
	for _, f := range files {
		if !safeName(f.Name) {
			return nil, fmt.Errorf("par2: unsafe file name %q in recovery set", f.Name)
		}
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	onDisk := map[string]bool{}
	for _, e := range ents {
		if e.Type().IsRegular() {
			onDisk[e.Name()] = true
		}
	}

	rep := &Report{Files: make([]FileReport, len(files)), Renames: map[string]string{}}
	var missing, present []int
	for i, f := range files {
		fr := &rep.Files[i]
		fr.ID, fr.Name, fr.Length = f.ID, f.Name, f.Length
		if !onDisk[f.Name] {
			missing = append(missing, i)
			continue
		}
		present = append(present, i)
	}
	pr := newTracker(fn)
	for _, i := range present {
		pr.grow(files[i].Length)
	}
	// Hashing is the cost of verification and files are independent: check
	// them concurrently, bounded by the CPU quota.
	if err := parallelDo(len(present), runtime.GOMAXPROCS(0), func(n int) error {
		i := present[n]
		return fill(&rep.Files[i], filepath.Join(dir, files[i].Name), files[i], set.SliceSize, pr)
	}); err != nil {
		return nil, err
	}

	if len(missing) > 0 {
		type cand struct {
			name string
			h16  [16]byte
			size int64
			used bool
		}
		var cands []*cand
		for name := range onDisk {
			if setNames[name] || strings.EqualFold(filepath.Ext(name), ".par2") {
				continue
			}
			h, size, err := hash16k(filepath.Join(dir, name))
			if err != nil {
				continue
			}
			cands = append(cands, &cand{name: name, h16: h, size: size})
		}
		for _, i := range missing {
			f := files[i]
			var best *cand
			var bestFR FileReport
			for _, c := range cands {
				if c.used || c.size != f.Length || c.h16 != f.MD5_16k {
					continue
				}
				fr := FileReport{ID: f.ID, Name: f.Name, Length: f.Length}
				pr.grow(f.Length)
				if err := fill(&fr, filepath.Join(dir, c.name), f, set.SliceSize, pr); err != nil {
					continue
				}
				if best == nil || fr.Intact && !bestFR.Intact || !bestFR.Intact && fr.Good > bestFR.Good {
					best, bestFR = c, fr
				}
				if fr.Intact {
					break
				}
			}
			if best == nil {
				fr := &rep.Files[i]
				fr.Slices = make([]SliceState, f.NumSlices(set.SliceSize))
				for k := range fr.Slices {
					fr.Slices[k] = SliceMissing
				}
				continue
			}
			best.used = true
			bestFR.Renamed = true
			rep.Files[i] = bestFR
			rep.Renames[best.name] = f.Name
		}
	}

	rep.Complete = true
	for i := range rep.Files {
		fr := &rep.Files[i]
		fr.Good, fr.Damaged, fr.Missing = 0, 0, 0
		for _, s := range fr.Slices {
			switch s {
			case SliceGood:
				fr.Good++
			case SliceDamaged:
				fr.Damaged++
			default:
				fr.Missing++
			}
		}
		rep.Good += fr.Good
		rep.Damaged += fr.Damaged
		rep.Missing += fr.Missing
		if !fr.Intact {
			rep.Complete = false
		}
	}
	return rep, nil
}

func fill(fr *FileReport, path string, f *File, ss int64, pr *tracker) error {
	states, intact, actual, err := checkFile(path, f, ss, pr)
	if err != nil {
		return err
	}
	fr.Path, fr.Found, fr.Intact, fr.ActualLength, fr.Slices = path, true, intact, actual, states
	fr.Renamed = filepath.Base(path) != f.Name
	return nil
}

// ErrNotEnoughRecovery is returned (wrapped) when fewer recovery blocks exist
// than blocks to rebuild.
var ErrNotEnoughRecovery = errors.New("par2: not enough recovery blocks")

// parallelDo runs fn(0..n-1) on up to workers goroutines and returns the error
// of the lowest index that failed, so the outcome does not depend on timing.
// Once a call fails, indices not yet started are skipped.
func parallelDo(n, workers int, fn func(i int) error) error {
	workers = max(1, min(workers, n))
	errs := make([]error, n)
	var next int
	var mu sync.Mutex
	var failed bool
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				i := next
				next++
				stop := failed || i >= n
				mu.Unlock()
				if stop {
					return
				}
				if err := fn(i); err != nil {
					errs[i] = err
					mu.Lock()
					failed = true
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// fileMD5Matches reports whether the file at path has f's length and
// whole-file MD5. It is the cheap final check after a repair: one read and one
// hash, without the per-slice checksums Verify computes.
func fileMD5Matches(path string, f *File) (bool, error) {
	fh, err := os.Open(path) //nolint:gosec // path built from the job directory
	if err != nil {
		return false, err
	}
	defer func() { _ = fh.Close() }()
	h := md5.New() //nolint:gosec // see import
	n, err := io.CopyBuffer(h, fh, make([]byte, verifyChunk))
	if err != nil {
		return false, err
	}
	return n == f.Length && bytes.Equal(h.Sum(nil), f.MD5[:]), nil
}
