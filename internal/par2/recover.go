package par2

import (
	"sort"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Recoverable reports whether damaged-or-missing blocks can be rebuilt from the
// available recovery blocks. PAR2 needs one recovery block per bad block.
func Recoverable(missingOrDamaged int, recoveryAvailable int) bool {
	return missingOrDamaged >= 0 && recoveryAvailable >= 0 && missingOrDamaged <= recoveryAvailable
}

var volRe = lazyre.New(`(?i)\.vol(\d+)\+(\d+)\.par2$`)

// ParseVolumeName extracts the first exponent and block count from a volume
// file name such as "x.vol07+08.par2". ok is false for any other name
// (including the index file "x.par2").
func ParseVolumeName(name string) (first, count int, ok bool) {
	m := volRe.FindStringSubmatch(name)
	if m == nil || len(m[1]) > 6 || len(m[2]) > 6 {
		return 0, 0, false
	}
	first, _ = strconv.Atoi(m[1])
	count, _ = strconv.Atoi(m[2])
	if count <= 0 || first+count > maxExponent {
		return 0, 0, false
	}
	return first, count, true
}

// RecoveryBlocksFromNames counts the distinct recovery blocks offered by a list
// of PAR2 file names (volume names carry their exponent range), without
// downloading them. Overlapping exponent ranges are counted once.
func RecoveryBlocksFromNames(names []string) int {
	type iv struct{ a, b int }
	var ivs []iv
	for _, n := range names {
		if f, c, ok := ParseVolumeName(n); ok {
			ivs = append(ivs, iv{f, f + c})
		}
	}
	sort.Slice(ivs, func(i, j int) bool { return ivs[i].a < ivs[j].a })
	total, end := 0, -1
	for _, v := range ivs {
		if v.a > end {
			end = v.a
		}
		if v.b > end {
			total += v.b - end
			end = v.b
		}
	}
	return total
}

// ByteRange is a range of file bytes, for example the range an unavailable
// article would have covered.
type ByteRange struct {
	Offset, Length int64
}

// SlicesForRanges maps missing byte ranges of a file to the sorted, distinct
// indices of the slices they touch. Unknown files and out-of-range parts yield
// nothing for the affected part.
func (s *Set) SlicesForRanges(id FileID, ranges []ByteRange) []int {
	f := s.Files[id]
	if f == nil || s.SliceSize <= 0 {
		return nil
	}
	n := int64(f.NumSlices(s.SliceSize))
	hit := map[int]bool{}
	for _, r := range ranges {
		if r.Length <= 0 || r.Offset < 0 || r.Offset >= f.Length {
			continue
		}
		end := min(r.Offset+r.Length, f.Length)
		for i := r.Offset / s.SliceSize; i <= (end-1)/s.SliceSize && i < n; i++ {
			hit[int(i)] = true
		}
	}
	out := make([]int, 0, len(hit))
	for i := range hit {
		out = append(out, i)
	}
	sort.Ints(out)
	return out
}

// BadBlocksForRanges counts the distinct slices touched by missing byte ranges
// across files; compare the result with the available recovery blocks to decide
// early whether a job is recoverable.
func (s *Set) BadBlocksForRanges(missing map[FileID][]ByteRange) int {
	n := 0
	for id, rs := range missing {
		n += len(s.SlicesForRanges(id, rs))
	}
	return n
}
