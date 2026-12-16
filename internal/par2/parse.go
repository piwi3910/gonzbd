package par2

import (
	"bytes"
	"crypto/md5" //nolint:gosec // PAR2 mandates MD5; it is an integrity check, not security.
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Packet type tags (16 bytes each) and framing constants.
const (
	typMain    = "PAR 2.0\x00Main\x00\x00\x00\x00"
	typDesc    = "PAR 2.0\x00FileDesc"
	typIFSC    = "PAR 2.0\x00IFSC\x00\x00\x00\x00"
	typRecv    = "PAR 2.0\x00RecvSlic"
	typCreator = "PAR 2.0\x00Creator\x00"

	magic     = "PAR2\x00PKT"
	headerLen = 64
)

// Parser limits: they bound memory no matter what the input claims.
const (
	maxSliceSize    = 1 << 31
	maxFileLength   = 1 << 50
	maxNameLen      = 4096
	maxMainBody     = 4 << 20
	maxIFSCBody     = 16 << 20
	maxCreatorBody  = 4096
	maxUnknownBody  = 16 << 20
	maxStreamBuffer = 64 << 20 // Parse(io.Reader) buffers at most this much
	maxExponent     = gfOrder  // exponents are < 65535
)

// ErrNoMain is returned when no valid main packet was found.
var ErrNoMain = errors.New("par2: no valid main packet")

// FileID identifies a file within a recovery set.
type FileID [16]byte

func (id FileID) String() string { return hex.EncodeToString(id[:]) }

// SliceSum holds the IFSC checksums of one input slice (the last slice of a
// file is zero-padded to the slice size before hashing).
type SliceSum struct {
	MD5   [16]byte
	CRC32 uint32
}

// File is a file description plus its per-slice checksums.
type File struct {
	ID       FileID
	MD5      [16]byte // of the whole file
	MD5_16k  [16]byte // of the first 16 KiB (or the whole file when shorter)
	Length   int64
	Name     string
	Slices   []SliceSum // nil when no valid IFSC packet was found
	sliceCnt int
}

// NumSlices returns how many input slices the file occupies.
func (f *File) NumSlices(sliceSize int64) int {
	return int((f.Length + sliceSize - 1) / sliceSize)
}

// HasChecksums reports whether the per-slice checksums are known.
func (f *File) HasChecksums() bool { return f.Slices != nil || f.sliceCnt == 0 }

// RecoverySlice locates one recovery slice's data (not held in memory).
type RecoverySlice struct {
	Exponent uint32
	Path     string // file holding the data; empty when parsed from a stream
	Offset   int64  // offset of the slice data (after the exponent field)
	ra       io.ReaderAt
}

// Set is the merged content of one or more PAR2 files of a single recovery set.
type Set struct {
	ID             [16]byte
	SliceSize      int64
	RecoveryIDs    []FileID // in main-packet order; input slices are numbered in this order
	NonRecoveryIDs []FileID
	Files          map[FileID]*File
	Recovery       map[uint32]RecoverySlice
	Creator        string
}

// RecoveryFiles returns the files protected by the set, in input-slice order.
func (s *Set) RecoveryFiles() []*File {
	out := make([]*File, 0, len(s.RecoveryIDs))
	for _, id := range s.RecoveryIDs {
		if f := s.Files[id]; f != nil {
			out = append(out, f)
		}
	}
	return out
}

// BlockCount returns the total number of input slices of the recovery set.
func (s *Set) BlockCount() int {
	n := 0
	for _, f := range s.RecoveryFiles() {
		n += f.NumSlices(s.SliceSize)
	}
	return n
}

// Exponents returns the available recovery exponents, ascending.
func (s *Set) Exponents() []uint32 {
	out := make([]uint32, 0, len(s.Recovery))
	for e := range s.Recovery {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Validate checks that the set is complete enough to verify and repair: every
// recovery-set file has a description and checksums.
func (s *Set) Validate() error {
	n := 0
	for _, id := range s.RecoveryIDs {
		f := s.Files[id]
		if f == nil {
			return fmt.Errorf("par2: missing file description for %s", id)
		}
		if !f.HasChecksums() {
			return fmt.Errorf("par2: missing checksums for %q", f.Name)
		}
		n += f.NumSlices(s.SliceSize)
	}
	if n > MaxInputSlices {
		return fmt.Errorf("par2: %d input slices exceed the limit of %d", n, MaxInputSlices)
	}
	return nil
}

type mainPkt struct {
	setID     [16]byte
	sliceSize int64
	rec, non  []FileID
}

type descPkt struct {
	setID [16]byte
	f     File
}

type ifscPkt struct {
	setID [16]byte
	id    FileID
	sums  []SliceSum
}

type recPkt struct {
	setID [16]byte
	exp   uint32
	size  int64
	rs    RecoverySlice
}

type creatorPkt struct {
	setID [16]byte
	text  string
}

type builder struct {
	mains    []mainPkt
	descs    []descPkt
	ifscs    []ifscPkt
	recs     []recPkt
	creators []creatorPkt
	retained int64 // bytes of metadata kept so far
}

// maxRetained bounds the bytes of parsed metadata kept across packets (a variable
// so a test can shrink it).
var maxRetained int64 = 64 << 20

func newBuilder() *builder { return &builder{} }

func (b *builder) retain(n int64) bool {
	if b.retained+n > maxRetained {
		return false
	}
	b.retained += n
	return true
}

// Parse reads one PAR2 stream. Garbage between packets, duplicate packets and
// packets with a bad MD5 are tolerated. Because packets are resynchronised by
// scanning, the stream is buffered in memory (up to 64 MiB); use ParseFiles
// for large recovery volumes, which are then read lazily from disk.
func Parse(r io.Reader) (*Set, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxStreamBuffer+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxStreamBuffer {
		return nil, fmt.Errorf("par2: stream exceeds %d bytes; use ParseFiles", maxStreamBuffer)
	}
	b := newBuilder()
	br := bytes.NewReader(data)
	if err := b.scan(br, int64(len(data)), ""); err != nil {
		return nil, err
	}
	return b.build()
}

// ParseFiles merges the given PAR2 files (index and volumes) into one Set.
// Recovery slice data is not loaded; it is read lazily from the files.
func ParseFiles(paths ...string) (*Set, error) {
	// Every packet is checked by its MD5, which is most of the work and costs
	// as much for a recovery volume as for the data it holds: the files are
	// scanned concurrently, each within the metadata limit, and joined in path
	// order. When together they keep more than the limit, the files after the
	// ones that fit are left out, so what is dropped does not depend on timing.
	parts := make([]*builder, len(paths))
	if err := parallelDo(len(paths), min(runtime.GOMAXPROCS(0), 4), func(i int) error {
		parts[i] = newBuilder()
		return parts[i].scanFile(paths[i])
	}); err != nil {
		return nil, err
	}
	b := newBuilder()
	for _, p := range parts {
		if b.retained+p.retained > maxRetained {
			continue
		}
		b.retained += p.retained
		b.mains = append(b.mains, p.mains...)
		b.descs = append(b.descs, p.descs...)
		b.ifscs = append(b.ifscs, p.ifscs...)
		b.recs = append(b.recs, p.recs...)
		b.creators = append(b.creators, p.creators...)
	}
	return b.build()
}

// ParseDir parses every *.par2 file in dir.
func ParseDir(dir string) (*Set, error) {
	paths, err := ListPar2Files(dir)
	if err != nil {
		return nil, err
	}
	return ParseFiles(paths...)
}

// ListPar2Files returns the *.par2 regular files in dir, sorted.
func ListPar2Files(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if e.Type().IsRegular() && strings.EqualFold(filepath.Ext(e.Name()), ".par2") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out, nil
}

func (b *builder) scanFile(path string) error {
	f, err := os.Open(path) //nolint:gosec // caller-supplied path by design
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	return b.scan(f, st.Size(), path)
}

func (b *builder) scan(ra io.ReaderAt, size int64, path string) error {
	budget := size*4 + 1<<20 // total bytes we are willing to hash
	buf := make([]byte, 64<<10)
	pos := int64(0)
	for pos+headerLen <= size {
		n, err := ra.ReadAt(buf[:min(int64(len(buf)), size-pos)], pos)
		if n == 0 {
			if err != nil && !errors.Is(err, io.EOF) {
				return err
			}
			break
		}
		i := bytes.Index(buf[:n], []byte(magic))
		if i < 0 {
			if n < len(magic) {
				break
			}
			pos += int64(n - len(magic) + 1)
			continue
		}
		q := pos + int64(i)
		consumed, err := b.packet(ra, q, size, path, &budget)
		if err != nil {
			return err
		}
		if consumed > 0 {
			pos = q + consumed
		} else {
			pos = q + 1
		}
		if budget < 0 {
			break
		}
	}
	return nil
}

func bodyCap(typ string) int64 {
	switch typ {
	case typMain:
		return maxMainBody
	case typDesc:
		return 56 + maxNameLen + 3
	case typIFSC:
		return maxIFSCBody
	case typRecv:
		return 4 + maxSliceSize
	case typCreator:
		return maxCreatorBody
	}
	return maxUnknownBody
}

// packet validates the packet at q and records it. It returns the packet
// length when the packet is valid, or 0 when it is not (caller resumes
// scanning one byte after the magic).
func (b *builder) packet(ra io.ReaderAt, q, size int64, path string, budget *int64) (int64, error) {
	var h [headerLen]byte
	if _, err := ra.ReadAt(h[:], q); err != nil && !errors.Is(err, io.EOF) {
		return 0, err
	}
	l := binary.LittleEndian.Uint64(h[8:16])
	if l < headerLen || l%4 != 0 || l > uint64(size-q) { //nolint:gosec // q<=size
		return 0, nil
	}
	length := int64(l) //nolint:gosec // bounded by size above
	typ := string(h[48:64])
	if length-headerLen > bodyCap(typ) {
		return 0, nil
	}
	*budget -= length
	if *budget < 0 {
		return 0, nil
	}
	hash := md5.New() //nolint:gosec // see import
	_, _ = hash.Write(h[32:64])
	var body []byte
	if typ == typRecv || length-headerLen > 1<<20 && typ != typMain && typ != typIFSC {
		if _, err := io.Copy(hash, io.NewSectionReader(ra, q+headerLen, length-headerLen)); err != nil {
			return 0, err
		}
	} else {
		body = make([]byte, length-headerLen)
		if _, err := ra.ReadAt(body, q+headerLen); err != nil && !errors.Is(err, io.EOF) {
			return 0, err
		}
		_, _ = hash.Write(body)
	}
	if !bytes.Equal(hash.Sum(nil), h[16:32]) {
		return 0, nil
	}
	var setID [16]byte
	copy(setID[:], h[32:48])
	switch typ {
	case typMain:
		b.addMain(setID, body)
	case typDesc:
		b.addDesc(setID, body)
	case typIFSC:
		b.addIFSC(setID, body)
	case typCreator:
		if b.retain(int64(len(body))) {
			b.creators = append(b.creators, creatorPkt{setID, strings.TrimRight(string(body), "\x00")})
		}
	case typRecv:
		var e [4]byte
		if length-headerLen < 4 {
			return length, nil
		}
		if _, err := ra.ReadAt(e[:], q+headerLen); err != nil && !errors.Is(err, io.EOF) {
			return 0, err
		}
		exp := binary.LittleEndian.Uint32(e[:])
		if exp < maxExponent && b.retain(64) {
			rs := RecoverySlice{Exponent: exp, Path: path, Offset: q + headerLen + 4}
			if path == "" {
				rs.ra = ra
			}
			b.recs = append(b.recs, recPkt{setID: setID, exp: exp, size: length - headerLen - 4, rs: rs})
		}
	}
	return length, nil
}

func (b *builder) addMain(setID [16]byte, body []byte) {
	if len(body) < 12 || (len(body)-12)%16 != 0 {
		return
	}
	if md5.Sum(body) != setID { //nolint:gosec // see import
		return
	}
	ss := binary.LittleEndian.Uint64(body[0:8])
	nrec := int64(binary.LittleEndian.Uint32(body[8:12]))
	total := int64(len(body)-12) / 16
	if ss == 0 || ss%4 != 0 || ss > maxSliceSize || nrec > total {
		return
	}
	if !b.retain(int64(len(body))) {
		return
	}
	m := mainPkt{setID: setID, sliceSize: int64(ss)} //nolint:gosec // bounded above
	for i := int64(0); i < total; i++ {
		var id FileID
		copy(id[:], body[12+16*i:])
		if i < nrec {
			m.rec = append(m.rec, id)
		} else {
			m.non = append(m.non, id)
		}
	}
	b.mains = append(b.mains, m)
}

func (b *builder) addDesc(setID [16]byte, body []byte) {
	if len(body) < 57 {
		return
	}
	var d descPkt
	d.setID = setID
	copy(d.f.ID[:], body[0:16])
	copy(d.f.MD5[:], body[16:32])
	copy(d.f.MD5_16k[:], body[32:48])
	ln := binary.LittleEndian.Uint64(body[48:56])
	if ln > maxFileLength {
		return
	}
	d.f.Length = int64(ln) //nolint:gosec // bounded above
	d.f.Name = strings.TrimRight(string(body[56:]), "\x00")
	if d.f.Name == "" || len(d.f.Name) > maxNameLen || !b.retain(int64(len(body))+64) {
		return
	}
	b.descs = append(b.descs, d)
}

func (b *builder) addIFSC(setID [16]byte, body []byte) {
	if len(body) < 16 || (len(body)-16)%20 != 0 {
		return
	}
	n := (len(body) - 16) / 20
	if !b.retain(int64(n)*24 + 64) {
		return
	}
	p := ifscPkt{setID: setID, sums: make([]SliceSum, n)}
	copy(p.id[:], body[:16])
	for i := range p.sums {
		o := 16 + 20*i
		copy(p.sums[i].MD5[:], body[o:o+16])
		p.sums[i].CRC32 = binary.LittleEndian.Uint32(body[o+16 : o+20])
	}
	b.ifscs = append(b.ifscs, p)
}

func (b *builder) build() (*Set, error) {
	if len(b.mains) == 0 {
		return nil, ErrNoMain
	}
	m := b.mains[0]
	s := &Set{
		ID:             m.setID,
		SliceSize:      m.sliceSize,
		RecoveryIDs:    append([]FileID(nil), m.rec...),
		NonRecoveryIDs: append([]FileID(nil), m.non...),
		Files:          map[FileID]*File{},
		Recovery:       map[uint32]RecoverySlice{},
	}
	for i := range b.descs {
		d := &b.descs[i]
		if d.setID != s.ID || s.Files[d.f.ID] != nil {
			continue
		}
		f := d.f
		f.sliceCnt = f.NumSlices(s.SliceSize)
		s.Files[f.ID] = &f
	}
	for i := range b.ifscs {
		p := &b.ifscs[i]
		f := s.Files[p.id]
		if p.setID != s.ID || f == nil || f.Slices != nil || len(p.sums) != f.sliceCnt || f.sliceCnt == 0 {
			continue
		}
		f.Slices = p.sums
	}
	for i := range b.recs {
		r := &b.recs[i]
		if r.setID != s.ID || r.size != s.SliceSize {
			continue
		}
		if _, dup := s.Recovery[r.exp]; !dup {
			s.Recovery[r.exp] = r.rs
		}
	}
	for _, c := range b.creators {
		if c.setID == s.ID {
			s.Creator = c.text
			break
		}
	}
	return s, nil
}

// packetBytes frames a packet: header (magic, length, MD5, set ID, type) + body.
func packetBytes(setID [16]byte, typ string, body []byte) []byte {
	out := make([]byte, headerLen+len(body))
	copy(out, magic)
	binary.LittleEndian.PutUint64(out[8:], uint64(len(out)))
	copy(out[32:], setID[:])
	copy(out[48:], typ)
	copy(out[64:], body)
	sum := md5.Sum(out[32:]) //nolint:gosec // see import
	copy(out[16:], sum[:])
	return out
}

// safeName reports whether a name from a PAR2 file may be used as a plain file
// name in the job directory (no separators, traversal or absolute paths).
func safeName(name string) bool {
	return name != "" && name != "." && name != ".." &&
		!strings.ContainsAny(name, "/\\\x00") && !strings.Contains(name, ":")
}
