package nzb

import (
	"bytes"
	"strconv"
)

// NewestDate returns the newest date attribute of the <file> elements of an
// NZB document, unix seconds, or 0 when no file carries one. It scans the
// bytes for the attribute instead of parsing the document, so it costs one
// pass without allocating per file, and it never fails: what it cannot read
// counts as no date. Parse validates the document itself.
func NewestDate(data []byte) int64 {
	var newest int64
	for rest := data; ; {
		i := bytes.Index(rest, []byte("<file"))
		if i < 0 {
			return newest
		}
		rest = rest[i+len("<file"):]
		if len(rest) == 0 || !isSpace(rest[0]) {
			continue // <files> or similar
		}
		end := bytes.IndexByte(rest, '>')
		if end < 0 {
			return newest
		}
		if d := dateAttr(rest[:end]); d > newest {
			newest = d
		}
		rest = rest[end:]
	}
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// dateAttr reads the date="..." (or date='...') attribute out of the
// attributes of a start tag.
func dateAttr(tag []byte) int64 {
	for off := 0; ; {
		i := bytes.Index(tag[off:], []byte("date="))
		if i < 0 {
			return 0
		}
		i += off
		off = i + len("date=")
		if i > 0 && !isSpace(tag[i-1]) {
			continue // part of another attribute name
		}
		if off >= len(tag) || (tag[off] != '"' && tag[off] != '\'') {
			continue
		}
		j := bytes.IndexByte(tag[off+1:], tag[off])
		if j < 0 {
			return 0
		}
		n, err := strconv.ParseInt(string(bytes.TrimSpace(tag[off+1:off+1+j])), 10, 64)
		if err != nil {
			return 0
		}
		return n
	}
}
