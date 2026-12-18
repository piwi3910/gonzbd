package archive

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Split ZIP archives come in two kinds, both read as one logical file:
//
//   - spanned (Info-ZIP `zip -s`, WinZip): name.z01, name.z02, ..., then
//     name.zip with the end of the central directory. Offsets in the central
//     directory are relative to the part (disk) an entry starts on.
//   - a plain byte split (`split`, 7-Zip -v): name.zip.001, name.zip.002, ...
//     whose concatenation is an ordinary ZIP.
//
// archive/zip reads offsets as absolute positions in one file, so a spanned
// archive is presented to it as the parts one after the other, followed by a
// copy of the central directory whose offsets are rewritten to absolute ones.
// Nothing is written to disk; the parts are only read.

var (
	zipPartRe = lazyre.New(`(?i)^(.*)\.z(\d{2,})$`)
	zipNumRe  = lazyre.New(`(?i)^(.*\.zip)\.(\d{3,})$`)
)

// openZIPSet opens the archive at path for archive/zip. A plain ZIP is opened
// as before; a split one is stitched together. closeFn releases the files.
func openZIPSet(path string) (zr *zip.Reader, closeFn func() error, err error) {
	parts, spanned, err := zipParts(path)
	if err != nil {
		return nil, nil, err
	}
	if parts == nil {
		rc, err := zip.OpenReader(path)
		if err != nil {
			return nil, nil, err
		}
		return &rc.Reader, rc.Close, nil
	}
	var files []*os.File
	closeAll := func() error {
		var first error
		for _, f := range files {
			if err := f.Close(); err != nil && first == nil {
				first = err
			}
		}
		return first
	}
	sizes := make([]int64, len(parts))
	for i, p := range parts {
		f, err := os.Open(p) //nolint:gosec // the parts are siblings of the archive the caller chose
		if err != nil {
			_ = closeAll()
			return nil, nil, fmt.Errorf("%w: %s", ErrMissingVolume, filepath.Base(p))
		}
		files = append(files, f)
		st, err := f.Stat()
		if err != nil {
			_ = closeAll()
			return nil, nil, err
		}
		sizes[i] = st.Size()
	}
	ra := &multiReaderAt{}
	for i, f := range files {
		ra.add(f, sizes[i])
	}
	if spanned {
		tail, err := spannedTail(ra, sizes)
		if err != nil {
			_ = closeAll()
			return nil, nil, err
		}
		ra.add(bytes.NewReader(tail), int64(len(tail)))
	}
	zr, err = zip.NewReader(ra, ra.size)
	if err != nil {
		_ = closeAll()
		return nil, nil, err
	}
	return zr, closeAll, nil
}

// zipParts returns the files of a split archive in order, or nil for a plain
// ZIP. spanned tells the .zNN kind from the byte split. A part that is missing
// from the middle of the set is ErrMissingVolume.
func zipParts(path string) (parts []string, spanned bool, err error) {
	dir, base := filepath.Dir(path), filepath.Base(path)
	ents, _ := os.ReadDir(dir)
	find := func(name string) string {
		for _, e := range ents {
			if strings.EqualFold(e.Name(), name) {
				return filepath.Join(dir, e.Name())
			}
		}
		return ""
	}
	if m := zipNumRe.FindStringSubmatch(base); m != nil {
		if n, _ := strconv.Atoi(m[2]); n != 1 {
			return nil, false, unsupported("a split ZIP must be opened from its first part (%s.001), not %s", m[1], base)
		}
		last := 0
		have := map[int]string{}
		for _, e := range ents {
			if mm := zipNumRe.FindStringSubmatch(e.Name()); mm != nil && strings.EqualFold(mm[1], m[1]) {
				n, _ := strconv.Atoi(mm[2])
				have[n] = filepath.Join(dir, e.Name())
				last = max(last, n)
			}
		}
		for n := 1; n <= last; n++ {
			if have[n] == "" {
				return nil, false, fmt.Errorf("%w: %s.%03d", ErrMissingVolume, m[1], n)
			}
			parts = append(parts, have[n])
		}
		return parts, false, nil
	}
	stem := ""
	last := ""
	if m := zipPartRe.FindStringSubmatch(base); m != nil {
		stem = m[1]
		last = find(stem + ".zip")
		if last == "" {
			return nil, false, fmt.Errorf("%w: %s.zip (the last part, which holds the directory of the archive)", ErrMissingVolume, stem)
		}
	} else if strings.HasSuffix(strings.ToLower(base), ".zip") {
		stem = base[:len(base)-4]
		last = path
	} else {
		return nil, false, nil
	}
	// How many parts the set has is written in the last part's directory.
	disk, err := lastDiskNumber(last)
	if err != nil {
		if last == path && !zipPartRe.MatchString(base) {
			return nil, false, nil // not found here: the plain reader reports what is wrong
		}
		return nil, false, err
	}
	if disk == 0 {
		return nil, false, nil // a single-part archive that merely has the span marker
	}
	for n := 1; n <= disk; n++ {
		name := fmt.Sprintf("%s.z%02d", stem, n)
		p := find(name)
		if p == "" {
			return nil, false, fmt.Errorf("%w: %s", ErrMissingVolume, name)
		}
		parts = append(parts, p)
	}
	return append(parts, last), true, nil
}

const (
	sigEOCD    = 0x06054b50
	sigEOCD64  = 0x06064b50
	sigLoc64   = 0x07064b50
	sigCentral = 0x02014b50
)

// eocd is the end of central directory, ZIP64 values included.
type eocd struct {
	disk, cdDisk uint32
	entries      uint64
	cdSize       uint64
	cdOffset     uint64
}

// readEOCD finds the end of central directory record in the last part f.
func readEOCD(f *os.File, size int64) (eocd, error) {
	n := min(size, 22+0xffff+20)
	buf := make([]byte, n)
	if _, err := f.ReadAt(buf, size-n); err != nil && !errors.Is(err, io.EOF) {
		return eocd{}, corrupt("", err)
	}
	for i := len(buf) - 22; i >= 0; i-- {
		if binary.LittleEndian.Uint32(buf[i:]) != sigEOCD {
			continue
		}
		if i+22+int(binary.LittleEndian.Uint16(buf[i+20:])) > len(buf) {
			continue
		}
		e := eocd{
			disk:     uint32(binary.LittleEndian.Uint16(buf[i+4:])),
			cdDisk:   uint32(binary.LittleEndian.Uint16(buf[i+6:])),
			entries:  uint64(binary.LittleEndian.Uint16(buf[i+10:])),
			cdSize:   uint64(binary.LittleEndian.Uint32(buf[i+12:])),
			cdOffset: uint64(binary.LittleEndian.Uint32(buf[i+16:])),
		}
		if e.disk == 0xffff || e.entries == 0xffff || e.cdSize == 0xffffffff || e.cdOffset == 0xffffffff {
			// ZIP64: the locator sits 20 bytes before the record.
			if i >= 20 && binary.LittleEndian.Uint32(buf[i-20:]) == sigLoc64 {
				// The ZIP64 record is read from this part: every writer in use
				// puts it on the last disk, next to the locator.
				z64Off := binary.LittleEndian.Uint64(buf[i-20+8:])
				rec := make([]byte, 56)
				if _, err := f.ReadAt(rec, int64(z64Off)); err != nil { //nolint:gosec // a bad offset is a read error
					return eocd{}, corrupt("", err)
				}
				if binary.LittleEndian.Uint32(rec) == sigEOCD64 {
					e.disk = binary.LittleEndian.Uint32(rec[16:])
					e.cdDisk = binary.LittleEndian.Uint32(rec[20:])
					e.entries = binary.LittleEndian.Uint64(rec[32:])
					e.cdSize = binary.LittleEndian.Uint64(rec[40:])
					e.cdOffset = binary.LittleEndian.Uint64(rec[48:])
				}
			}
		}
		return e, nil
	}
	return eocd{}, corrupt("", errors.New("no end of central directory record"))
}

// lastDiskNumber reads the disk number of the end of central directory of the
// last part, which is the number of parts before it.
func lastDiskNumber(path string) (int, error) {
	f, err := os.Open(path) //nolint:gosec // the caller's archive
	if err != nil {
		return 0, fmt.Errorf("%w: %s", ErrMissingVolume, filepath.Base(path))
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	e, err := readEOCD(f, st.Size())
	if err != nil {
		return 0, err
	}
	if e.disk > 9999 {
		return 0, corrupt("", fmt.Errorf("implausible disk number %d", e.disk))
	}
	return int(e.disk), nil
}

// spannedTail returns the central directory of a spanned archive with every
// entry's offset made absolute in the concatenation of the parts, followed by
// an end of central directory record (ZIP64 when needed) for it.
func spannedTail(ra *multiReaderAt, sizes []int64) ([]byte, error) {
	last := ra.parts[len(ra.parts)-1].r.(*os.File)
	e, err := readEOCD(last, sizes[len(sizes)-1])
	if err != nil {
		return nil, err
	}
	starts := make([]int64, len(sizes)+1)
	for i, sz := range sizes {
		starts[i+1] = starts[i] + sz
	}
	if int(e.cdDisk) >= len(sizes) || e.cdSize > uint64(starts[len(sizes)]) { //nolint:gosec // starts are positive
		return nil, corrupt("", errors.New("the central directory is out of range"))
	}
	cdStart := starts[e.cdDisk] + int64(e.cdOffset)         //nolint:gosec // bounded by the check below
	if int64(e.cdOffset) > sizes[e.cdDisk] || cdStart < 0 { //nolint:gosec // see above
		return nil, corrupt("", errors.New("the central directory starts outside its part"))
	}
	cd := make([]byte, e.cdSize)
	if _, err := ra.ReadAt(cd, cdStart); err != nil {
		return nil, corrupt("", fmt.Errorf("central directory: %w", err))
	}
	return rebaseDirectory(cd, starts, ra.size)
}

// rebaseDirectory rewrites the central directory cd of a spanned archive so
// every entry's offset is absolute (starts[d] is where part d begins; the last
// element is where the directory itself will be placed, cdAbs) and returns it
// followed by an end of central directory record for it.
func rebaseDirectory(cd []byte, starts []int64, cdAbs int64) ([]byte, error) {
	var out []byte
	var count uint64
	for pos := 0; pos < len(cd); {
		if pos+46 > len(cd) || binary.LittleEndian.Uint32(cd[pos:]) != sigCentral {
			break
		}
		nameLen := int(binary.LittleEndian.Uint16(cd[pos+28:]))
		extraLen := int(binary.LittleEndian.Uint16(cd[pos+30:]))
		commentLen := int(binary.LittleEndian.Uint16(cd[pos+32:]))
		end := pos + 46 + nameLen + extraLen + commentLen
		if end > len(cd) {
			return nil, corrupt("", errors.New("truncated central directory entry"))
		}
		rec, err := rebaseEntry(cd[pos:end], nameLen, extraLen, starts)
		if err != nil {
			return nil, err
		}
		out = append(out, rec...)
		count++
		pos = end
	}
	tail := append([]byte{}, out...)
	if count >= 0xffff || cdAbs >= 0xffffffff || len(out) >= 0xffffffff {
		z64Pos := cdAbs + int64(len(out))
		tail = binary.LittleEndian.AppendUint32(tail, sigEOCD64)
		tail = binary.LittleEndian.AppendUint64(tail, 44)
		tail = binary.LittleEndian.AppendUint16(tail, 45)
		tail = binary.LittleEndian.AppendUint16(tail, 45)
		tail = binary.LittleEndian.AppendUint32(tail, 0)
		tail = binary.LittleEndian.AppendUint32(tail, 0)
		tail = binary.LittleEndian.AppendUint64(tail, count)
		tail = binary.LittleEndian.AppendUint64(tail, count)
		tail = binary.LittleEndian.AppendUint64(tail, uint64(len(out)))
		tail = binary.LittleEndian.AppendUint64(tail, uint64(cdAbs)) //nolint:gosec // positive
		tail = binary.LittleEndian.AppendUint32(tail, sigLoc64)
		tail = binary.LittleEndian.AppendUint32(tail, 0)
		tail = binary.LittleEndian.AppendUint64(tail, uint64(z64Pos)) //nolint:gosec // positive
		tail = binary.LittleEndian.AppendUint32(tail, 1)
		tail = binary.LittleEndian.AppendUint32(tail, sigEOCD)
		// The record's fields (disk, directory disk, two counts, size, offset: 16 bytes) all say "see the ZIP64 record", then the comment length.
		tail = append(tail, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0, 0)
		return tail, nil
	}
	tail = binary.LittleEndian.AppendUint32(tail, sigEOCD)
	tail = append(tail, 0, 0, 0, 0)
	tail = binary.LittleEndian.AppendUint16(tail, uint16(count))
	tail = binary.LittleEndian.AppendUint16(tail, uint16(count))
	tail = binary.LittleEndian.AppendUint32(tail, uint32(len(out))) //nolint:gosec // bounded by the check above
	tail = binary.LittleEndian.AppendUint32(tail, uint32(cdAbs))    //nolint:gosec // below 4 GiB by the branch above
	tail = append(tail, 0, 0)
	return tail, nil
}

// rebaseEntry returns a copy of one central directory record with the disk
// number cleared and the local header offset made absolute. The ZIP64 extra
// field is rebuilt without the disk number and with the offset when the
// record needs one.
func rebaseEntry(rec []byte, nameLen, extraLen int, starts []int64) ([]byte, error) {
	out := append([]byte{}, rec...)
	disk := uint32(binary.LittleEndian.Uint16(rec[34:]))
	off := uint64(binary.LittleEndian.Uint32(rec[42:]))
	usize := binary.LittleEndian.Uint32(rec[24:])
	csize := binary.LittleEndian.Uint32(rec[20:])
	extraAt := 46 + nameLen
	extra := rec[extraAt : extraAt+extraLen]

	// Split the extra into its fields, taking the ZIP64 one apart.
	var others []byte
	var z64 []byte
	hasZ64 := false
	for len(extra) >= 4 {
		id, n := binary.LittleEndian.Uint16(extra), int(binary.LittleEndian.Uint16(extra[2:]))
		if 4+n > len(extra) {
			break
		}
		if id == 1 {
			hasZ64, z64 = true, extra[4:4+n]
		} else {
			others = append(others, extra[:4+n]...)
		}
		extra = extra[4+n:]
	}
	var vals struct {
		usize, csize, off uint64
		disk              uint32
	}
	useU, useC, useO, useD := usize == 0xffffffff, csize == 0xffffffff, off == 0xffffffff, disk == 0xffff
	if hasZ64 {
		take := func(n int) ([]byte, bool) {
			if len(z64) < n {
				return nil, false
			}
			b := z64[:n]
			z64 = z64[n:]
			return b, true
		}
		var b []byte
		var ok bool
		if useU {
			if b, ok = take(8); ok {
				vals.usize = binary.LittleEndian.Uint64(b)
			}
		}
		if useC {
			if b, ok = take(8); ok {
				vals.csize = binary.LittleEndian.Uint64(b)
			}
		}
		if useO {
			if b, ok = take(8); ok {
				off = binary.LittleEndian.Uint64(b)
			}
		}
		if useD {
			if b, ok = take(4); ok {
				disk = binary.LittleEndian.Uint32(b)
			}
		}
	}
	if int(disk) >= len(starts)-1 {
		return nil, corrupt("", fmt.Errorf("an entry starts on part %d of %d", disk+1, len(starts)-1))
	}
	abs := uint64(starts[disk]) + off //nolint:gosec // starts are positive
	needO := useO || abs >= 0xffffffff
	var nz []byte
	if useU {
		nz = binary.LittleEndian.AppendUint64(nz, vals.usize)
	}
	if useC {
		nz = binary.LittleEndian.AppendUint64(nz, vals.csize)
	}
	if needO {
		nz = binary.LittleEndian.AppendUint64(nz, abs)
		binary.LittleEndian.PutUint32(out[42:], 0xffffffff)
	} else {
		binary.LittleEndian.PutUint32(out[42:], uint32(abs)) //nolint:gosec // below 4 GiB by the test above
	}
	binary.LittleEndian.PutUint16(out[34:], 0)
	var newExtra []byte
	if len(nz) > 0 {
		newExtra = binary.LittleEndian.AppendUint16(newExtra, 1)
		newExtra = binary.LittleEndian.AppendUint16(newExtra, uint16(len(nz))) //nolint:gosec // a ZIP64 field is at most 24 bytes
		newExtra = append(newExtra, nz...)
	}
	newExtra = append(newExtra, others...)
	if len(newExtra) > 0xffff {
		return nil, corrupt("", errors.New("central directory entry too large"))
	}
	res := append([]byte{}, out[:extraAt]...)
	binary.LittleEndian.PutUint16(res[30:], uint16(len(newExtra))) //nolint:gosec // checked against 0xffff above
	res = append(res, newExtra...)
	res = append(res, out[extraAt+extraLen:]...)
	return res, nil
}

// multiReaderAt presents several readers as one file.
type multiReaderAt struct {
	parts []rpart
	size  int64
}

type rpart struct {
	r     io.ReaderAt
	start int64
	size  int64
}

func (m *multiReaderAt) add(r io.ReaderAt, size int64) {
	m.parts = append(m.parts, rpart{r: r, start: m.size, size: size})
	m.size += size
}

func (m *multiReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fs.ErrInvalid
	}
	i := sort.Search(len(m.parts), func(i int) bool { return m.parts[i].start+m.parts[i].size > off })
	total := 0
	for ; i < len(m.parts) && len(p) > 0; i++ {
		pt := m.parts[i]
		n := int(min(int64(len(p)), pt.start+pt.size-off))
		got, err := pt.r.ReadAt(p[:n], off-pt.start)
		total += got
		if got < n {
			if err == nil || errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return total, err
		}
		p = p[n:]
		off += int64(n)
	}
	if len(p) > 0 {
		return total, io.EOF
	}
	return total, nil
}
