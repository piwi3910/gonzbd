package par2

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

// ErrUnknownFile is returned by Feed for files that are not in the set.
var ErrUnknownFile = errors.New("par2: unknown file")

// Inline verifies slices while a download is in progress, without re-reading
// files. Decoded article ranges are fed in any order; for every slice the CRC32
// of each intersecting piece is computed and, once the slice is fully covered,
// the pieces are merged with crc32Combine and compared with the IFSC CRC32.
//
// Inline status is CRC32-based: MD5 cannot be combined from pieces, so a
// damaged slice that still matches its 32-bit CRC (probability 2^-32 for random
// corruption) is accepted as good. The full Verify uses MD5 and is the
// authority before repair or publication. Memory is bounded by the number of
// slices (plus a few segments per partially covered slice), not by data size.
type Inline struct {
	mu     sync.Mutex
	set    *Set
	ss     int64
	files  map[FileID]*inlineFile
	byName map[string]*inlineFile
	order  []*inlineFile
}

type seg struct {
	start, end int64 // file offsets, [start,end)
	crc        uint32
}

type inlineSlice struct {
	state SliceState
	segs  []seg // sorted, disjoint, non-adjacent; nil once decided
}

type inlineFile struct {
	f      *File
	slices []inlineSlice
}

// NewInline prepares inline verification for the files of set.
func NewInline(set *Set) *Inline {
	in := &Inline{
		set:    set,
		ss:     set.SliceSize,
		files:  map[FileID]*inlineFile{},
		byName: map[string]*inlineFile{},
	}
	for _, f := range set.RecoveryFiles() {
		n := 0
		if f.Slices != nil {
			n = len(f.Slices)
		}
		ifl := &inlineFile{f: f, slices: make([]inlineSlice, n)}
		for i := range ifl.slices {
			ifl.slices[i].state = SliceIncomplete
		}
		in.files[f.ID] = ifl
		in.byName[f.Name] = ifl
		in.order = append(in.order, ifl)
	}
	return in
}

// FeedByName is Feed addressed by the file's expected name.
func (in *Inline) FeedByName(name string, offset int64, data []byte) error {
	in.mu.Lock()
	defer in.mu.Unlock()
	f := in.byName[name]
	if f == nil {
		return fmt.Errorf("%w: %q", ErrUnknownFile, name)
	}
	in.feed(f, offset, data)
	return nil
}

// Feed records that data is the content of file fileID at offset. Ranges may
// arrive in any order, may span slice boundaries and may overlap earlier
// ranges (the earlier bytes win). Bytes beyond the file length are ignored.
func (in *Inline) Feed(fileID FileID, offset int64, data []byte) error {
	in.mu.Lock()
	defer in.mu.Unlock()
	f := in.files[fileID]
	if f == nil {
		return fmt.Errorf("%w: %s", ErrUnknownFile, fileID)
	}
	if offset < 0 {
		return errors.New("par2: negative offset")
	}
	in.feed(f, offset, data)
	return nil
}

func (in *Inline) feed(f *inlineFile, offset int64, data []byte) {
	end := min(offset+int64(len(data)), f.f.Length)
	for pos := offset; pos < end; {
		si := pos / in.ss
		sliceEnd := min((si+1)*in.ss, f.f.Length)
		pieceEnd := min(end, sliceEnd)
		if si < int64(len(f.slices)) {
			in.addPiece(f, int(si), pos, data[pos-offset:pieceEnd-offset])
		}
		pos = pieceEnd
	}
}

func (in *Inline) addPiece(f *inlineFile, si int, off int64, data []byte) {
	sl := &f.slices[si]
	if sl.state != SliceIncomplete {
		return
	}
	end := off + int64(len(data))
	// New sub-ranges are the parts of [off,end) not already covered.
	cur := off
	var add []seg
	for _, s := range sl.segs {
		if s.end <= cur || s.start >= end {
			continue
		}
		if s.start > cur {
			add = append(add, seg{cur, s.start, crc32Of(data[cur-off : s.start-off])})
		}
		cur = max(cur, s.end)
	}
	if cur < end {
		add = append(add, seg{cur, end, crc32Of(data[cur-off:])})
	}
	in.mergeSegs(f, si, add)
}

// FeedCRCByName is FeedByName for a range whose CRC32 the caller already has
// (an article decoded in chunks): it records that [offset, offset+length) of
// the file has CRC32 crc, without the bytes. The range must lie within one
// slice, since a CRC cannot be split; a range that crosses a slice boundary,
// or overlaps bytes already recorded, is ignored. Ignoring is safe: the slice
// then stays incomplete and the full verify decides it.
func (in *Inline) FeedCRCByName(name string, offset, length int64, crc uint32) error {
	in.mu.Lock()
	defer in.mu.Unlock()
	f := in.byName[name]
	if f == nil {
		return fmt.Errorf("%w: %q", ErrUnknownFile, name)
	}
	if offset < 0 || length <= 0 || offset+length > f.f.Length {
		return nil
	}
	si := offset / in.ss
	if (offset+length-1)/in.ss != si || si >= int64(len(f.slices)) {
		return nil
	}
	sl := &f.slices[si]
	if sl.state != SliceIncomplete {
		return nil
	}
	for _, s := range sl.segs {
		if s.start < offset+length && s.end > offset {
			return nil
		}
	}
	in.mergeSegs(f, int(si), []seg{{offset, offset + length, crc}})
	return nil
}

// SliceSize returns the slice size of the set.
func (in *Inline) SliceSize() int64 { return in.ss }

// mergeSegs adds disjoint new pieces to slice si of f, merges neighbours and
// decides the slice once it is fully covered.
func (in *Inline) mergeSegs(f *inlineFile, si int, add []seg) {
	if len(add) == 0 {
		return
	}
	sl := &f.slices[si]
	all := append(sl.segs, add...)
	sort.Slice(all, func(i, j int) bool { return all[i].start < all[j].start })
	merged := all[:1]
	for _, s := range all[1:] {
		last := &merged[len(merged)-1]
		if last.end == s.start {
			last.crc = crc32Combine(last.crc, s.crc, s.end-s.start)
			last.end = s.end
		} else {
			merged = append(merged, s)
		}
	}
	sl.segs = merged
	start := int64(si) * in.ss
	realEnd := min(start+in.ss, f.f.Length)
	if len(merged) == 1 && merged[0].start == start && merged[0].end == realEnd {
		crc := crc32PadZeros(merged[0].crc, in.ss-(realEnd-start))
		if crc == f.f.Slices[si].CRC32 {
			sl.state = SliceGood
		} else {
			sl.state = SliceDamaged
		}
		sl.segs = nil
	}
}

// FileGood reports whether every slice of the named file has been received and
// matched its checksum. A file the set does not know is not good.
func (in *Inline) FileGood(name string) bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	f := in.byName[name]
	if f == nil || len(f.slices) == 0 {
		return false
	}
	for i := range f.slices {
		if f.slices[i].state != SliceGood {
			return false
		}
	}
	return true
}

// InlineFileReport is the inline status of one file.
type InlineFileReport struct {
	ID     FileID
	Name   string
	Length int64 // the file's length in the set
	// Disk is the name of the file the bytes came from (an obfuscated download
	// is fed under the set's name but lies on disk under another) and Size its
	// length on disk when the report was made; -1 when the caller did not say.
	// VerifyHint trusts the report only for the file that has this name and size.
	Disk       string
	Size       int64
	Slices     []SliceState // Good, Damaged or Incomplete
	Good       int
	Damaged    int
	Incomplete int
}

// InlineReport is a snapshot of the inline verification.
type InlineReport struct {
	// SetID and SliceSize name the set the report is about: slice states of
	// another set (other slice size, other main packet) mean nothing here.
	SetID      [16]byte
	SliceSize  int64
	Files      []InlineFileReport
	Good       int
	Damaged    int // fully received but CRC mismatch
	Incomplete int // not (fully) received yet
	// Complete is true when every slice of every file is Good.
	Complete bool
}

// Result returns a snapshot of the per-slice status.
func (in *Inline) Result() InlineReport {
	in.mu.Lock()
	defer in.mu.Unlock()
	r := InlineReport{SetID: in.set.ID, SliceSize: in.ss}
	for _, f := range in.order {
		fr := InlineFileReport{ID: f.f.ID, Name: f.f.Name, Length: f.f.Length, Disk: f.f.Name, Size: -1, Slices: make([]SliceState, len(f.slices))}
		for i := range f.slices {
			st := f.slices[i].state
			fr.Slices[i] = st
			switch st {
			case SliceGood:
				fr.Good++
			case SliceDamaged:
				fr.Damaged++
			default:
				fr.Incomplete++
			}
		}
		r.Good += fr.Good
		r.Damaged += fr.Damaged
		r.Incomplete += fr.Incomplete
		r.Files = append(r.Files, fr)
	}
	r.Complete = r.Damaged == 0 && r.Incomplete == 0
	return r
}
