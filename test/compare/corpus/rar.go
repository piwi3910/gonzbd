package corpus

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
)

// RARFile is one file to pack.
type RARFile struct {
	Name string
	Data []byte
}

// BuildRAR5 packs files into a multi-volume RAR5 set of stored (method 0)
// volumes of at most volSize bytes, named base.part1.rar, base.part2.rar, ...
// Random payloads do not compress, so stored volumes are what a RAR tool
// would write for them too; the writer exists so the benchmark corpus is
// generated without the proprietary rar binary. The headers follow the
// layout of the fixtures that rar 7.2 wrote (testdata/archives): main header
// with the volume flags, one file header per file or file part, an end of
// archive header with the "more volumes" flag. For a part that continues in
// the next volume the header CRC32 covers that part's data; the last part
// carries the CRC32 of the whole file.
func BuildRAR5(base string, files []RARFile, volSize int) map[string][]byte {
	type part struct {
		f        *RARFile
		off, n   int
		splitBef bool
		splitAft bool
	}
	// Distribute the files over volumes.
	var vols [][]part
	var cur []part
	free := volSize - 64 // main header, end header and signature
	flush := func() {
		vols = append(vols, cur)
		cur = nil
		free = volSize - 64
	}
	for i := range files {
		f := &files[i]
		off := 0
		for {
			overhead := 40 + len(f.Name)
			room := free - overhead
			if room < 1 {
				flush()
				continue
			}
			n := min(len(f.Data)-off, room)
			p := part{f: f, off: off, n: n, splitBef: off > 0, splitAft: off+n < len(f.Data)}
			cur = append(cur, p)
			free -= overhead + n
			off += n
			if off >= len(f.Data) {
				break
			}
			flush()
		}
	}
	if len(cur) > 0 {
		flush()
	}

	out := map[string][]byte{}
	for v, parts := range vols {
		var b []byte
		b = append(b, 0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x01, 0x00)
		// Main archive header: flags 0 (no extra, no data), archive flags
		// 0x1 (volume), plus 0x2 and the volume number from the second volume.
		var main []byte
		main = appendVint(main, 1) // type
		main = appendVint(main, 0) // header flags
		if v == 0 {
			main = appendVint(main, 1)
		} else {
			main = appendVint(main, 3)
			main = appendVint(main, uint64(v))
		}
		b = appendBlock(b, main, nil)
		for _, p := range parts {
			data := p.f.Data[p.off : p.off+p.n]
			flags := uint64(0x2)
			if p.splitBef {
				flags |= 0x8
			}
			if p.splitAft {
				flags |= 0x10
			}
			crc := crc32.ChecksumIEEE(data)
			if !p.splitAft {
				crc = crc32.ChecksumIEEE(p.f.Data)
			}
			var h []byte
			h = appendVint(h, 2) // file header
			h = appendVint(h, flags)
			h = appendVint(h, uint64(len(data))) // data size
			h = appendVint(h, 0x6)               // file flags: mtime and CRC32 present
			h = appendVint(h, uint64(len(p.f.Data)))
			h = appendVint(h, 0x81a4) // attributes
			h = binary.LittleEndian.AppendUint32(h, 1704193445)
			h = binary.LittleEndian.AppendUint32(h, crc)
			h = appendVint(h, 0) // compression: version 0, store
			h = appendVint(h, 1) // host OS: unix
			h = appendVint(h, uint64(len(p.f.Name)))
			h = append(h, p.f.Name...)
			b = appendBlock(b, h, data)
		}
		var end []byte
		end = appendVint(end, 5)
		end = appendVint(end, 0x4)
		if v < len(vols)-1 {
			end = appendVint(end, 1) // end flags: more volumes follow
		} else {
			end = appendVint(end, 0)
		}
		b = appendBlock(b, end, nil)
		out[fmt.Sprintf("%s.part%d.rar", base, v+1)] = b
	}
	return out
}

// appendBlock appends header (starting at the header type) as a RAR5 block:
// CRC32, header size, the header and then its data area.
func appendBlock(dst, header, data []byte) []byte {
	size := appendVint(nil, uint64(len(header)))
	crc := crc32.NewIEEE()
	_, _ = crc.Write(size)
	_, _ = crc.Write(header)
	dst = binary.LittleEndian.AppendUint32(dst, crc.Sum32())
	dst = append(dst, size...)
	dst = append(dst, header...)
	return append(dst, data...)
}

// appendVint appends v as a RAR5 variable length integer (7 bits per byte,
// low bits first, high bit set when more follow).
func appendVint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}
