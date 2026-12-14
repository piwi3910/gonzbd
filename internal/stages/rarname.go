package stages

import (
	"bytes"
	"encoding/binary"
	"path"
	"strings"
	"unicode/utf8"
)

// rarInfo is what the first block headers of a RAR volume say.
type rarInfo struct {
	v5        bool
	volume    bool   // part of a multi-volume set
	first     bool   // the first volume of its set (or a single archive)
	number    int    // volume number from 0 where the format records it, else -1
	newNumber bool   // RAR 4 "partNN.rar" naming (RAR 5 always uses it)
	name      string // the first entry's name, "" when headers are encrypted or absent
	encrypted bool   // block headers are encrypted: no name can be read
}

var (
	rar4Magic = []byte("Rar!\x1a\x07\x00")
	rar5Magic = []byte("Rar!\x1a\x07\x01\x00")
)

// parseRAR reads the block headers at the start of a RAR volume (head is the
// start of the file). It reads nothing but head and never allocates for a
// length the data does not hold. ok is false when head is not RAR.
func parseRAR(head []byte) (info rarInfo, ok bool) {
	info.number = -1
	switch {
	case bytes.HasPrefix(head, rar5Magic):
		info.v5 = true
		info.newNumber = true
		parseRAR5(head[len(rar5Magic):], &info)
		return info, true
	case bytes.HasPrefix(head, rar4Magic):
		parseRAR4(head[len(rar4Magic):], &info)
		return info, true
	}
	return info, false
}

// vint reads a RAR 5 variable-length integer.
func vint(b []byte) (v int, n int) {
	for i := 0; i < len(b) && i < 8; i++ {
		v |= int(b[i]&0x7f) << (7 * uint(i))
		if b[i]&0x80 == 0 {
			return v, i + 1
		}
	}
	return 0, 0
}

func parseRAR5(b []byte, info *rarInfo) {
	for len(b) >= 7 {
		hsize, n := vint(b[4:])
		if n == 0 || hsize == 0 || hsize > len(b)-4-n {
			return
		}
		hdr := b[4+n : 4+n+hsize] // from the header type on
		total := 4 + n + hsize
		typ, n1 := vint(hdr)
		if n1 == 0 {
			return
		}
		flags, n2 := vint(hdr[n1:])
		if n2 == 0 {
			return
		}
		pos := n1 + n2
		if flags&1 != 0 { // extra area size
			_, k := vint(hdr[pos:])
			if k == 0 {
				return
			}
			pos += k
		}
		var dataSize int
		if flags&2 != 0 {
			var k int
			if dataSize, k = vint(hdr[pos:]); k == 0 {
				return
			}
			pos += k
		}
		body := hdr[pos:]
		switch typ {
		case 4: // archive encryption header: everything after it is encrypted
			info.encrypted = true
			return
		case 1: // main archive header
			af, k := vint(body)
			if k == 0 {
				return
			}
			info.volume = af&1 != 0
			if af&2 != 0 {
				if num, _ := vint(body[k:]); num > 0 {
					info.number = min(num, 1<<20)
				}
			} else if info.volume {
				info.number = 0
			}
			info.first = !info.volume || info.number == 0
		case 2: // file header
			if name, ok := rar5FileName(body); ok {
				info.name = name
			}
			return
		}
		// Skip this block and its data when the data is inside head.
		if dataSize > len(b)-total {
			return
		}
		b = b[total+dataSize:]
	}
}

func rar5FileName(b []byte) (string, bool) {
	ff, k := vint(b)
	if k == 0 {
		return "", false
	}
	pos := k
	for range 2 { // unpacked size, attributes
		_, k := vint(b[min(pos, len(b)):])
		if k == 0 {
			return "", false
		}
		pos += k
	}
	if ff&2 != 0 { // mtime
		pos += 4
	}
	if ff&4 != 0 { // crc32
		pos += 4
	}
	for range 2 { // compression info, host os
		_, k := vint(b[min(pos, len(b)):])
		if k == 0 {
			return "", false
		}
		pos += k
	}
	if pos > len(b) {
		return "", false
	}
	nl, k := vint(b[pos:])
	if k == 0 || nl == 0 || nl > len(b)-pos-k {
		return "", false
	}
	return string(b[pos+k : pos+k+nl]), true
}

func parseRAR4(b []byte, info *rarInfo) {
	for len(b) >= 7 {
		typ := b[2]
		flags := binary.LittleEndian.Uint16(b[3:])
		size := int(binary.LittleEndian.Uint16(b[5:]))
		if size < 7 || size > len(b) {
			return
		}
		switch typ {
		case 0x73: // main header
			info.volume = flags&0x0001 != 0
			info.newNumber = flags&0x0010 != 0
			info.first = !info.volume || flags&0x0100 != 0
			if flags&0x0080 != 0 { // block headers encrypted
				info.encrypted = true
				return
			}
		case 0x74: // file header
			if size < 32 {
				return
			}
			nl := int(binary.LittleEndian.Uint16(b[26:]))
			off := 32
			if flags&0x100 != 0 {
				off += 8
			}
			if nl == 0 || off+nl > size {
				return
			}
			raw := b[off : off+nl]
			if i := bytes.IndexByte(raw, 0); i >= 0 && flags&0x200 != 0 {
				raw = raw[:i] // the OEM name; the unicode form follows
			}
			if utf8.Valid(raw) {
				info.name = string(raw)
			}
			return
		}
		add := 0
		if flags&0x8000 != 0 && size >= 11 {
			add = int(binary.LittleEndian.Uint32(b[7:]))
		}
		if add < 0 || size+add > len(b) {
			return
		}
		b = b[size+add:]
	}
}

// innerBase is the name of an archive's first entry without folders and
// extension, the base the volumes of the set are named after ("" if the
// entry name cannot serve).
func innerBase(entry string) string {
	e := strings.ReplaceAll(entry, `\`, "/")
	e = path.Base(e)
	stem, _ := splitExt(e)
	if stem == "." || stem == "/" || stem == "" || Obfuscated(stem) {
		return ""
	}
	return stem
}
