package corpus

import (
	"encoding/binary"
	"hash/crc32"
)

// BuildSevenZip packs files into one 7z archive with the copy method (stored,
// no compression: random payloads do not compress, as with the stored RAR
// volumes) in a single folder. It writes the plain header layout of the 7z
// format: signature header, the packed streams, then a header with the pack
// info, the folder, the sizes and CRC32s of the files and their names. The
// writer exists so the benchmark corpus is generated without a 7z binary; the
// test of this package reads the result back with an independent reader.
func BuildSevenZip(files []RARFile) []byte {
	var pack []byte
	var total uint64
	for _, f := range files {
		pack = append(pack, f.Data...)
		total += uint64(len(f.Data))
	}

	var h []byte
	h = append(h, 0x01) // Header
	h = append(h, 0x04) // MainStreamsInfo
	h = append(h, 0x06) // PackInfo
	h = appendNumber(h, 0)
	h = appendNumber(h, 1)
	h = append(h, 0x09) // Size
	h = appendNumber(h, total)
	h = append(h, 0x00)
	h = append(h, 0x07) // UnpackInfo
	h = append(h, 0x0B) // Folder
	h = appendNumber(h, 1)
	h = append(h, 0x00)       // not external
	h = appendNumber(h, 1)    // one coder
	h = append(h, 0x01, 0x00) // id size 1, simple coder, no properties; id 00 = copy
	h = append(h, 0x0C)       // CodersUnpackSize
	h = appendNumber(h, total)
	h = append(h, 0x00)
	h = append(h, 0x08) // SubStreamsInfo
	h = append(h, 0x0D) // NumUnpackStream
	h = appendNumber(h, uint64(len(files)))
	if len(files) > 1 {
		h = append(h, 0x09) // Size of all but the last file
		for _, f := range files[:len(files)-1] {
			h = appendNumber(h, uint64(len(f.Data)))
		}
	}
	h = append(h, 0x0A, 0x01) // CRC, all defined
	for _, f := range files {
		h = binary.LittleEndian.AppendUint32(h, crc32.ChecksumIEEE(f.Data))
	}
	h = append(h, 0x00) // end SubStreamsInfo
	h = append(h, 0x00) // end StreamsInfo
	h = append(h, 0x05) // FilesInfo
	h = appendNumber(h, uint64(len(files)))
	var names []byte
	names = append(names, 0x00) // not external
	for _, f := range files {
		for _, r := range f.Name {
			names = binary.LittleEndian.AppendUint16(names, uint16(r)) //nolint:gosec // file names are ASCII
		}
		names = append(names, 0, 0)
	}
	h = append(h, 0x11) // Names
	h = appendNumber(h, uint64(len(names)))
	h = append(h, names...)
	h = append(h, 0x00) // end FilesInfo
	h = append(h, 0x00) // end Header

	var start []byte
	start = binary.LittleEndian.AppendUint64(start, uint64(len(pack)))
	start = binary.LittleEndian.AppendUint64(start, uint64(len(h)))
	start = binary.LittleEndian.AppendUint32(start, crc32.ChecksumIEEE(h))
	out := []byte{'7', 'z', 0xBC, 0xAF, 0x27, 0x1C, 0, 4}
	out = binary.LittleEndian.AppendUint32(out, crc32.ChecksumIEEE(start))
	out = append(out, start...)
	out = append(out, pack...)
	return append(out, h...)
}

// appendNumber appends v in the 7z NUMBER encoding: the count of leading one
// bits of the first byte is the number of extra bytes (little endian); the
// remaining low bits of the first byte are the high part of the value.
func appendNumber(dst []byte, v uint64) []byte {
	for n := 0; n < 8; n++ {
		if v < uint64(1)<<(7*(n+1)) {
			first := byte(0xFF<<(8-n)) | byte(v>>(8*n)) //nolint:gosec // bounded by the loop condition
			dst = append(dst, first)
			for i := 0; i < n; i++ {
				dst = append(dst, byte(v>>(8*i))) //nolint:gosec // low bytes of v are what is written
			}
			return dst
		}
	}
	dst = append(dst, 0xFF)
	return binary.LittleEndian.AppendUint64(dst, v)
}
