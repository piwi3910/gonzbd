// Package yenc decodes (and, for tests and fixtures, encodes) yEnc articles.
package yenc

import (
	"bytes"
	"fmt"
	"hash/crc32"
)

// LineLength is the encoded line length used by Encode.
const LineLength = 128

// PartInfo describes one part of a (possibly multi-part) yEnc-encoded file.
type PartInfo struct {
	Name     string
	Part     int   // 1-based part number; 0 for a single-part article
	Total    int   // total parts; 0 for a single-part article
	FileSize int64 // size of the whole file
	Begin    int64 // 1-based offset of the first byte of this part
	End      int64 // 1-based offset of the last byte of this part
}

// Encode returns the yEnc article body for data, the bytes of part p of a
// file, ready to be served by an NNTP server (lines end in CRLF and lines
// starting with '.' are dot-stuffed). It exists for tests and fixtures; the
// download path only decodes.
func Encode(p PartInfo, data []byte) []byte {
	var b bytes.Buffer
	if p.Total > 0 {
		fmt.Fprintf(&b, "=ybegin part=%d total=%d line=%d size=%d name=%s\r\n", p.Part, p.Total, LineLength, p.FileSize, p.Name)
		fmt.Fprintf(&b, "=ypart begin=%d end=%d\r\n", p.Begin, p.End)
	} else {
		fmt.Fprintf(&b, "=ybegin line=%d size=%d name=%s\r\n", LineLength, p.FileSize, p.Name)
	}
	col := 0
	line := make([]byte, 0, LineLength+4)
	flush := func() {
		if len(line) > 0 && line[0] == '.' {
			b.WriteByte('.') // NNTP dot-stuffing
		}
		b.Write(line)
		b.WriteString("\r\n")
		line = line[:0]
		col = 0
	}
	for i, c := range data {
		e := c + 42
		escape := e == 0 || e == '\n' || e == '\r' || e == '='
		// Whitespace at the start or end of a line is unsafe in transit.
		if (e == '\t' || e == ' ') && (col == 0 || col >= LineLength-1 || i == len(data)-1) {
			escape = true
		}
		if escape {
			line = append(line, '=', e+64)
			col += 2
		} else {
			line = append(line, e)
			col++
		}
		if col >= LineLength {
			flush()
		}
	}
	if col > 0 {
		flush()
	}
	crc := crc32.ChecksumIEEE(data)
	if p.Total > 0 {
		fmt.Fprintf(&b, "=yend size=%d part=%d pcrc32=%08x\r\n", len(data), p.Part, crc)
	} else {
		fmt.Fprintf(&b, "=yend size=%d crc32=%08x\r\n", len(data), crc)
	}
	return b.Bytes()
}
