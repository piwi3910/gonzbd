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
)

// VerifyHint is Verify for a job whose download already checked the slices
// inline (see Inline): the hint says per slice whether its CRC32 matched.
// Slices the hint calls good are taken as good, slices it calls damaged are
// damaged for certain (a CRC mismatch is conclusive), and only the slices the
// download could not decide (SliceIncomplete: a part that straddled a slice
// boundary, or one that never arrived) are read back and checked against both
// the CRC32 and the MD5 of the PAR2 set. A file is intact when every slice is
// good and its length is right. Where the hint does not fit the set (a file it
// does not know, a different slice count) or a file is not present under its
// expected name, the file goes through the same check as Verify, which also
// finds files that carry another name.
//
// The cost is a read of the undecided slices instead of a read of every file,
// and the result trusts a matching CRC32 of an inline-verified slice as the
// inline status of a healthy job always does.
func VerifyHint(set *Set, dir string, hint *InlineReport, fn func(done, total int64)) (*Report, error) {
	if hint == nil {
		return VerifyProgress(set, dir, fn)
	}
	if err := set.Validate(); err != nil {
		return nil, err
	}
	if hint.SetID != set.ID || hint.SliceSize != set.SliceSize {
		return VerifyProgress(set, dir, fn) // the report is about another set
	}
	files := set.RecoveryFiles()
	byID := map[FileID]*InlineFileReport{}
	for i := range hint.Files {
		byID[hint.Files[i].ID] = &hint.Files[i]
	}
	ss := set.SliceSize
	hinted := true
	for _, f := range files {
		if !safeName(f.Name) {
			return nil, fmt.Errorf("par2: unsafe file name %q in recovery set", f.Name)
		}
		h := byID[f.ID]
		if h == nil || len(h.Slices) != f.NumSlices(ss) || f.Slices == nil && len(h.Slices) > 0 ||
			h.Name != f.Name || h.Length != f.Length || h.Disk != f.Name {
			hinted = false
			continue
		}
		fi, err := os.Lstat(filepath.Join(dir, f.Name))
		if err != nil || !fi.Mode().IsRegular() || h.Size >= 0 && fi.Size() != h.Size {
			hinted = false // missing, renamed or not the file the report is about: Verify searches for it
		}
	}
	if !hinted {
		return VerifyProgress(set, dir, fn)
	}

	rep := &Report{Files: make([]FileReport, len(files)), Renames: map[string]string{}}
	pr := newTracker(fn)
	for _, f := range files {
		for i, st := range byID[f.ID].Slices {
			if st == SliceIncomplete {
				pr.grow(min(ss, f.Length-int64(i)*ss))
			}
		}
	}
	err := parallelDo(len(files), runtime.GOMAXPROCS(0), func(n int) error {
		f := files[n]
		fr := &rep.Files[n]
		fr.ID, fr.Name, fr.Length = f.ID, f.Name, f.Length
		return hintFile(fr, filepath.Join(dir, f.Name), f, ss, byID[f.ID].Slices, pr)
	})
	if err != nil {
		return nil, err
	}
	rep.Complete = true
	for i := range rep.Files {
		fr := &rep.Files[i]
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

// hintFile fills fr from the inline states of one file, reading only the
// slices the download could not decide.
func hintFile(fr *FileReport, path string, f *File, ss int64, hint []SliceState, pr *tracker) error {
	fh, err := os.Open(path) //nolint:gosec // path built from the job directory
	if err != nil {
		return err
	}
	defer func() { _ = fh.Close() }()
	st, err := fh.Stat()
	if err != nil {
		return err
	}
	fr.Path, fr.Found, fr.ActualLength = path, true, st.Size()
	fr.Slices = make([]SliceState, len(hint))
	buf := make([]byte, min(ss, verifyChunk))
	allGood := true
	for i, h := range hint {
		switch h {
		case SliceGood:
			fr.Slices[i] = SliceGood
			continue
		case SliceDamaged:
			fr.Slices[i] = SliceDamaged
		default:
			state, err := checkSlice(fh, buf, int64(i)*ss, min(ss, f.Length-int64(i)*ss), ss, f.Slices[i])
			if err != nil {
				return err
			}
			fr.Slices[i] = state
			pr.add(min(ss, f.Length-int64(i)*ss))
		}
		allGood = allGood && fr.Slices[i] == SliceGood
	}
	fr.Intact = allGood && st.Size() == f.Length
	return nil
}

// checkSlice reads the slice of want bytes at start (zero-padded to ss, as the
// set's checksums are) and compares its CRC32 and MD5 with the set's.
func checkSlice(fh io.ReaderAt, buf []byte, start, want, ss int64, sum SliceSum) (SliceState, error) {
	h := md5.New() //nolint:gosec // see import
	var crc uint32
	var got int64
	for got < want {
		k, rerr := fh.ReadAt(buf[:min(int64(len(buf)), want-got)], start+got)
		if k > 0 {
			_, _ = h.Write(buf[:k])
			crc = crc32.Update(crc, crc32.IEEETable, buf[:k])
			got += int64(k)
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return SliceDamaged, rerr
		}
	}
	if got == 0 {
		return SliceMissing, nil
	}
	writeZeros(h, ss-got)
	crc = crc32PadZeros(crc, ss-got)
	if crc == sum.CRC32 && bytes.Equal(h.Sum(nil), sum.MD5[:]) {
		return SliceGood, nil
	}
	return SliceDamaged, nil
}
