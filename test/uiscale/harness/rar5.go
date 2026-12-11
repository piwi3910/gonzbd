package harness

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
)

// RAR5File is one file to store in a RAR5 archive.
type RAR5File struct {
	Name string
	Data []byte
}

// StoredRAR5 builds a single-volume RAR5 archive holding files uncompressed
// (method "store"), so a test can make a RAR of any size without the
// proprietary compressor. It is a minimal writer: a main header, one file
// header per file with a data CRC32, and the end-of-archive header.
func StoredRAR5(files []RAR5File) []byte {
	var out bytes.Buffer
	out.Write([]byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x01, 0x00})
	// Main archive header: type 1, no flags, archive flags 0.
	out.Write(rar5Header(1, 0, nil, nil))
	for _, f := range files {
		var body []byte
		body = appendVint(body, 0x0004)              // file flags: data CRC32 present
		body = appendVint(body, uint64(len(f.Data))) // unpacked size
		body = appendVint(body, 0o644)               // attributes
		body = binary.LittleEndian.AppendUint32(body, crc32.ChecksumIEEE(f.Data))
		body = appendVint(body, 0) // compression: version 0, method store
		body = appendVint(body, 1) // host OS: Unix
		body = appendVint(body, uint64(len(f.Name)))
		body = append(body, f.Name...)
		out.Write(rar5Header(2, 0x0002, []uint64{uint64(len(f.Data))}, body))
		out.Write(f.Data)
	}
	// End of archive: type 5, end flags 0.
	out.Write(rar5Header(5, 0, nil, []byte{0}))
	return out.Bytes()
}

// rar5Header encodes one header: CRC32, size, type, flags, the optional data
// size and the type-specific body. The CRC covers everything after itself.
func rar5Header(typ, flags uint64, dataSize []uint64, body []byte) []byte {
	var inner []byte
	inner = appendVint(inner, typ)
	inner = appendVint(inner, flags)
	for _, d := range dataSize {
		inner = appendVint(inner, d)
	}
	if typ == 1 {
		body = appendVint(body, 0) // archive flags
	}
	inner = append(inner, body...)
	size := appendVint(nil, uint64(len(inner)))
	crc := crc32.ChecksumIEEE(append(append([]byte{}, size...), inner...))
	out := binary.LittleEndian.AppendUint32(nil, crc)
	out = append(out, size...)
	return append(out, inner...)
}

func appendVint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}
