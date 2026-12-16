//nolint:gosec // the archive builders convert small constants and test paths
package archive

import (
	"bufio"
	"context"
	"encoding/binary"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// The ZIP64 tests below build archives larger than 4 GiB at test time: the
// first has one entry whose size does not fit 32 bits (a deflate stream of
// zeros made by hand, so the archive is tens of MB, extracted to 4.5 GB of
// output), the second a sparse hole that pushes the second entry's offset and
// the central directory past 4 GiB. Both are skipped under -short and need
// about 5 GB of free disk for the output of the first.

const bigZeros = 1 + 258*17_500_000 // 4_515_000_001 bytes, above 1<<32

// bitWriter writes a deflate stream bit by bit, least significant bit first.
type bitWriter struct {
	w    *bufio.Writer
	acc  uint64
	nacc uint
	n    int64
}

func (b *bitWriter) bits(v uint64, n uint) {
	b.acc |= v << b.nacc
	b.nacc += n
	for b.nacc >= 8 {
		_ = b.w.WriteByte(byte(b.acc))
		b.n++
		b.acc >>= 8
		b.nacc -= 8
	}
}

// huff writes a Huffman code, which deflate stores most significant bit first.
func (b *bitWriter) huff(code uint64, n uint) {
	var r uint64
	for i := range n {
		r |= (code >> i & 1) << (n - 1 - i)
	}
	b.bits(r, n)
}

func (b *bitWriter) flush() {
	if b.nacc > 0 {
		b.bits(0, 8-b.nacc)
	}
	_ = b.w.Flush()
}

// zerosDeflate writes a deflate stream that inflates to bigZeros zero bytes:
// one literal, then matches of length 258 at distance 1 (fixed Huffman codes).
func zerosDeflate(w io.Writer) (int64, error) {
	bw := &bitWriter{w: bufio.NewWriterSize(w, 1<<20)}
	bw.bits(0, 1)    // not final
	bw.bits(1, 2)    // fixed Huffman
	bw.huff(0x30, 8) // literal 0
	for range 17_500_000 {
		bw.huff(0xc5, 8) // length 258 (symbol 285)
		bw.huff(0, 5)    // distance 1
	}
	bw.huff(0, 7) // end of block
	bw.bits(1, 1) // final, empty fixed block
	bw.bits(1, 2)
	bw.huff(0, 7)
	bw.flush()
	return bw.n, nil
}

func crcOfZeros(n int64) uint32 {
	buf := make([]byte, 1<<20)
	var c uint32
	for n > 0 {
		k := int64(len(buf))
		if n < k {
			k = n
		}
		c = crc32.Update(c, crc32.IEEETable, buf[:k])
		n -= k
	}
	return c
}

func le16(v uint16) []byte { return binary.LittleEndian.AppendUint16(nil, v) }
func le32(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }
func le64(v uint64) []byte { return binary.LittleEndian.AppendUint64(nil, v) }

func cat(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// TestZIP64EntryAbove4GiB extracts an entry of 4.5 GB. It fails if a size or
// offset above 32 bits is cut, or if the entry is not checked end to end.
func TestZIP64EntryAbove4GiB(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and extracts a 4.5 GB entry")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "big.zip")
	f, err := os.Create(path) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}
	name := []byte("zeros.bin")
	extraLocal := cat(le16(1), le16(16), le64(bigZeros), le64(0)) // compressed size is patched below
	hdrPos := int64(30 + len(name) + len(extraLocal))
	crc := crcOfZeros(bigZeros)
	// Local header with a placeholder compressed size, rewritten once known.
	local := func(comp uint64) []byte {
		extra := cat(le16(1), le16(16), le64(bigZeros), le64(comp))
		return cat(le32(0x04034b50), le16(45), le16(0), le16(8), le16(0), le16(0x21), le32(crc), le32(0xffffffff), le32(0xffffffff), le16(uint16(len(name))), le16(uint16(len(extra))), name, extra)
	}
	if _, err := f.Write(local(0)); err != nil {
		t.Fatal(err)
	}
	comp, err := zerosDeflate(f)
	if err != nil {
		t.Fatal(err)
	}
	cdStart := hdrPos + comp
	extraCD := cat(le16(1), le16(16), le64(bigZeros), le64(uint64(comp)))
	cd := cat(le32(0x02014b50), le16(45), le16(45), le16(0), le16(8), le16(0), le16(0x21), le32(crc), le32(0xffffffff), le32(0xffffffff),
		le16(uint16(len(name))), le16(uint16(len(extraCD))), le16(0), le16(0), le16(0), le32(0o100644<<16), le32(0), name, extraCD)
	eocd := cat(le32(0x06054b50), le16(0), le16(0), le16(1), le16(1), le32(uint32(len(cd))), le32(uint32(cdStart)), le16(0))
	if _, err := f.Write(cat(cd, eocd)); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "out")
	res, err := Extract(context.Background(), path, Options{Dest: dest})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if res.Bytes != bigZeros || len(res.Files) != 1 {
		t.Fatalf("Result = %d bytes in %v, want %d bytes in one file", res.Bytes, res.Files, int64(bigZeros))
	}
	st, err := os.Stat(filepath.Join(dest, "zeros.bin"))
	if err != nil || st.Size() != bigZeros {
		t.Fatalf("output %v, %v: want %d bytes", st, err, int64(bigZeros))
	}
}

// TestZIP64OffsetAbove4GiB puts a 4.5 GB hole between two stored entries, so
// the second entry's local header offset and the central directory sit above
// 4 GiB (ZIP64 end of central directory record and locator, 64-bit offsets).
func TestZIP64OffsetAbove4GiB(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a sparse 4.5 GB archive")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "offset.zip")
	f, err := os.Create(path) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}
	type ent struct {
		name   string
		data   []byte
		offset int64
	}
	ents := []*ent{{name: "first.txt", data: []byte("first entry\n")}, {name: "second.txt", data: []byte("second entry, behind 4 GiB\n")}}
	pos := int64(0)
	for i, e := range ents {
		if i == 1 {
			pos = 4_500_000_000 // a hole: the file is sparse where nothing is written
		}
		e.offset = pos
		hdr := cat(le32(0x04034b50), le16(20), le16(0), le16(0), le16(0), le16(0x21), le32(crc32.ChecksumIEEE(e.data)), le32(uint32(len(e.data))), le32(uint32(len(e.data))), le16(uint16(len(e.name))), le16(0), []byte(e.name), e.data)
		if _, err := f.WriteAt(hdr, pos); err != nil {
			t.Fatal(err)
		}
		pos += int64(len(hdr))
	}
	cdStart := pos
	var cd []byte
	for _, e := range ents {
		var extra []byte
		off := uint32(e.offset)
		if e.offset >= 1<<32 {
			extra = cat(le16(1), le16(8), le64(uint64(e.offset)))
			off = 0xffffffff
		}
		cd = cat(cd, le32(0x02014b50), le16(45), le16(20), le16(0), le16(0), le16(0), le16(0x21), le32(crc32.ChecksumIEEE(e.data)), le32(uint32(len(e.data))), le32(uint32(len(e.data))),
			le16(uint16(len(e.name))), le16(uint16(len(extra))), le16(0), le16(0), le16(0), le32(0o100644<<16), le32(off), []byte(e.name), extra)
	}
	z64Pos := cdStart + int64(len(cd))
	z64 := cat(le32(0x06064b50), le64(44), le16(45), le16(45), le32(0), le32(0), le64(2), le64(2), le64(uint64(len(cd))), le64(uint64(cdStart)))
	loc := cat(le32(0x07064b50), le32(0), le64(uint64(z64Pos)), le32(1))
	eocd := cat(le32(0x06054b50), le16(0xffff), le16(0xffff), le16(0xffff), le16(0xffff), le32(0xffffffff), le32(0xffffffff), le16(0))
	if _, err := f.WriteAt(cat(cd, z64, loc, eocd), cdStart); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "out")
	res, err := Extract(context.Background(), path, Options{Dest: dest})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(res.Files) != 2 {
		t.Fatalf("Files = %v, want two", res.Files)
	}
	for _, e := range ents {
		got, err := os.ReadFile(filepath.Join(dest, e.name)) //nolint:gosec // test path
		if err != nil || string(got) != string(e.data) {
			t.Errorf("%s = %q, %v; want %q", e.name, got, err, e.data)
		}
	}
}
