package yenc

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"slices"
	"strconv"
)

var (
	// ErrCRC reports that the CRC32 of the decoded bytes differs from the
	// pcrc32 (multi-part) or crc32 (single-part) the article declares.
	ErrCRC = errors.New("yenc: crc32 mismatch")
	// ErrNoYEnc reports that the body has no =ybegin line.
	ErrNoYEnc = errors.New("yenc: no =ybegin line")
	// ErrSize reports that the decoded size differs from the size in =yend or
	// from the =ypart range.
	ErrSize = errors.New("yenc: decoded size mismatch")
	// ErrFormat reports a malformed or truncated article: a missing =yend, or
	// a header line with a missing or unparsable value.
	ErrFormat = errors.New("yenc: malformed article")
)

// DecodeArticle decodes one article body: the dot-unstuffed NNTP BODY
// response (CRLF lines, without the terminating ".\r\n"), starting with
// =ybegin (possibly preceded by junk lines), with =ypart for multi-part and
// ending with =yend. It appends the decoded bytes to dst and returns the
// PartInfo parsed from the headers.
//
// The decoded size is checked against =yend size (and the =ypart range), and
// the CRC32 against pcrc32 (multi-part) or crc32 (single-part) when present.
// On error the returned slice is dst unchanged. A single-part article reports
// Begin 1 and End equal to its size.
//
// The data goes through one cgo call, which decodes and CRC32s in one pass.
// Neither body nor dst is retained after DecodeArticle returns.
func DecodeArticle(body []byte, dst []byte) (PartInfo, []byte, error) {
	hdr, data, err := locate(body)
	if err != nil {
		return hdr.info, dst, err
	}
	base := len(dst)
	// The decoded form is never longer than the encoded one. Keep at least one
	// byte of room so the address handed to C is always valid.
	dst = slices.Grow(dst, max(len(data), 1))
	n, crc := decodeData(data, dst[base:cap(dst)])
	dst = dst[:base+n]
	if err := hdr.check(n, crc); err != nil {
		return hdr.info, dst[:base], err
	}
	return hdr.info, dst, nil
}

// DecodeArticleInPlace is DecodeArticle for a body that is not needed
// afterwards: the decoded bytes are written over the start of body itself, so
// one buffer carries an article from the socket to the disk write. It returns
// the decoded bytes as body[:n].
//
// The decoded form is never longer than the encoded one and the data starts
// after the =ybegin line (at least 20 bytes in), so the write position stays
// behind the read position by at least that gap. The rapidyenc kernels load a
// block before they store its compacted bytes, store at most the block's
// length starting at or before its start, and look ahead only into input they
// have not stored over (audit: docs/spikes/download-memory.md), so overlapping
// source and destination is safe. TestDecodeInPlaceMatchesCopy holds it to
// that.
//
// On error the contents of body are undefined and the returned slice is
// empty: callers drop a bad article, they never write it.
func DecodeArticleInPlace(body []byte) (PartInfo, []byte, error) {
	hdr, data, err := locate(body)
	if err != nil {
		return hdr.info, body[:0], err
	}
	// The data starts at off >= 1 in body and n <= len(data), so the output
	// begins before the input and never passes it.
	off := cap(body) - cap(data)
	n, crc := decodeData(data, body[:off+len(data)])
	if err := hdr.check(n, crc); err != nil {
		return hdr.info, body[:0], err
	}
	return hdr.info, body[:n], nil
}

// header is what the =ybegin, =ypart and =yend lines declare.
type header struct {
	info      PartInfo
	multi     bool   // =ypart present, or part= in =ybegin
	hasPart   bool   // =ypart present, so info.Begin and info.End are valid
	endSize   int64  // size= of =yend
	crc       uint32 // pcrc32 (multi) or crc32 (single)
	crcStated bool
}

// locate parses the header lines of body and returns the data lines between
// the last header line and the =yend line.
func locate(body []byte) (header, []byte, error) {
	var h header
	// Find =ybegin at the start of a line, skipping junk lines before it.
	pos := 0
	for {
		if pos >= len(body) {
			return h, nil, ErrNoYEnc
		}
		line, next := splitLine(body, pos)
		if bytes.HasPrefix(line, []byte("=ybegin ")) {
			if err := h.parseBegin(line); err != nil {
				return h, nil, err
			}
			pos = next
			break
		}
		pos = next
	}
	if pos < len(body) {
		if line, next := splitLine(body, pos); bytes.HasPrefix(line, []byte("=ypart ")) {
			if err := h.parsePart(line); err != nil {
				return h, nil, err
			}
			pos = next
		}
	}
	// The data runs to the first line that starts with =yend. Search from the
	// newline that ends the last header line so an empty data section works.
	i := indexYend(body, pos-1)
	if i < 0 {
		return h, nil, fmt.Errorf("%w: no =yend line", ErrFormat)
	}
	end := i + 1
	endLine, _ := splitLine(body, end)
	if err := h.parseEnd(endLine); err != nil {
		return h, nil, err
	}
	return h, body[pos:end], nil
}

// yendTail is how much of the end of a body indexYend searches first. The
// =yend line is the last line of a well-formed article and about 80 bytes
// long, so the search touches a few hundred bytes instead of walking every
// data line of the article (GONZBD-111).
const yendTail = 512

// indexYend returns the index in body of the "\n" that precedes the =yend
// line, searching from from, or -1. It looks in the last yendTail bytes first
// and only walks the whole data section when the tail has no =yend line.
func indexYend(body []byte, from int) int {
	sep := []byte("\n=yend")
	if t := len(body) - yendTail; t > from {
		if i := bytes.Index(body[t:], sep); i >= 0 {
			return t + i
		}
	}
	if i := bytes.Index(body[from:], sep); i >= 0 {
		return from + i
	}
	return -1
}

// splitLine returns the line starting at pos without its line terminator, and
// the position of the next line.
func splitLine(body []byte, pos int) (line []byte, next int) {
	i := bytes.IndexByte(body[pos:], '\n')
	if i < 0 {
		return bytes.TrimSuffix(body[pos:], []byte("\r")), len(body)
	}
	return bytes.TrimSuffix(body[pos:pos+i], []byte("\r")), pos + i + 1
}

// check validates the decoded size and CRC against the headers.
func (h *header) check(n int, crc uint32) error {
	if int64(n) != h.endSize {
		return fmt.Errorf("%w: decoded %d bytes, =yend size %d", ErrSize, n, h.endSize)
	}
	if h.hasPart && int64(n) != h.info.End-h.info.Begin+1 {
		return fmt.Errorf("%w: decoded %d bytes, =ypart range %d-%d", ErrSize, n, h.info.Begin, h.info.End)
	}
	if h.crcStated && crc != h.crc {
		return fmt.Errorf("%w: got %08x, want %08x", ErrCRC, crc, h.crc)
	}
	return nil
}

func (h *header) parseBegin(line []byte) error {
	params, name := splitParams(line[len("=ybegin "):])
	h.info.Name = name
	var err error
	if h.info.Part, err = intParam(params, "part", false); err != nil {
		return err
	}
	if h.info.Total, err = intParam(params, "total", false); err != nil {
		return err
	}
	size, err := int64Param(params, "size", true)
	if err != nil {
		return err
	}
	h.info.FileSize = size
	h.multi = h.info.Part > 0
	return nil
}

func (h *header) parsePart(line []byte) error {
	params, _ := splitParams(line[len("=ypart "):])
	var err error
	if h.info.Begin, err = int64Param(params, "begin", true); err != nil {
		return err
	}
	if h.info.End, err = int64Param(params, "end", true); err != nil {
		return err
	}
	if h.info.End < h.info.Begin-1 || h.info.Begin < 1 {
		return fmt.Errorf("%w: bad =ypart range %d-%d", ErrFormat, h.info.Begin, h.info.End)
	}
	h.multi, h.hasPart = true, true
	return nil
}

func (h *header) parseEnd(line []byte) error {
	if h.multi && !h.hasPart {
		// part= in =ybegin promises a =ypart line; without it there is no
		// offset to write the data at.
		return fmt.Errorf("%w: multi-part article without =ypart line", ErrFormat)
	}
	params, _ := splitParams(line[len("=yend"):])
	var err error
	if h.endSize, err = int64Param(params, "size", true); err != nil {
		return err
	}
	key := "crc32"
	if h.multi {
		key = "pcrc32"
	}
	if v, ok := params[key]; ok {
		c, err := strconv.ParseUint(v, 16, 32)
		if err != nil {
			return fmt.Errorf("%w: bad %s %q", ErrFormat, key, v)
		}
		h.crc, h.crcStated = uint32(c), true
	}
	if !h.multi {
		h.info.Begin, h.info.End = 1, h.endSize
	}
	return nil
}

// splitParams parses "key=value key=value ... [name=rest of line]". name
// takes the rest of the line since file names contain spaces.
func splitParams(s []byte) (map[string]string, string) {
	params := make(map[string]string)
	name := ""
	str := string(s)
	if i := indexName(str); i >= 0 {
		name = str[i+len("name="):]
		str = str[:i]
	}
	for f := range bytes.FieldsSeq([]byte(str)) {
		k, v, ok := bytes.Cut(f, []byte("="))
		if ok {
			params[string(k)] = string(v)
		}
	}
	return params, name
}

// indexName returns the index of a "name=" parameter that starts a field.
func indexName(s string) int {
	if len(s) >= 5 && s[:5] == "name=" {
		return 0
	}
	for i := 0; i+6 <= len(s); i++ {
		if (s[i] == ' ' || s[i] == '\t') && s[i+1:i+6] == "name=" {
			return i + 1
		}
	}
	return -1
}

func int64Param(params map[string]string, key string, required bool) (int64, error) {
	v, ok := params[key]
	if !ok {
		if required {
			return 0, fmt.Errorf("%w: missing %s", ErrFormat, key)
		}
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%w: bad %s %q", ErrFormat, key, v)
	}
	return n, nil
}

func intParam(params map[string]string, key string, required bool) (int, error) {
	n, err := int64Param(params, key, required)
	if err != nil || n > 1<<31-1 {
		if err == nil {
			err = fmt.Errorf("%w: bad %s %d", ErrFormat, key, n)
		}
		return 0, err
	}
	return int(n), nil
}

// decodeOracle is a slow, byte-at-a-time reference decoder with the same
// contract as DecodeArticle. It does not use cgo. It exists so tests and fuzz
// targets have an independent answer to compare the rapidyenc path against.
//
// It shares only the header-line parsing with DecodeArticle; it finds the
// lines by scanning forward one at a time and decodes the data byte by byte.
func decodeOracle(body []byte) (PartInfo, []byte, error) {
	var h header
	pos := 0
	found := false
	for pos < len(body) {
		line, next := splitLine(body, pos)
		pos = next
		if bytes.HasPrefix(line, []byte("=ybegin ")) {
			if err := h.parseBegin(line); err != nil {
				return h.info, nil, err
			}
			found = true
			break
		}
	}
	if !found {
		return h.info, nil, ErrNoYEnc
	}
	if pos < len(body) {
		if line, next := splitLine(body, pos); bytes.HasPrefix(line, []byte("=ypart ")) {
			if err := h.parsePart(line); err != nil {
				return h.info, nil, err
			}
			pos = next
		}
	}
	var out []byte
	ended := false
	for pos < len(body) {
		line, next := splitLine(body, pos)
		if bytes.HasPrefix(line, []byte("=yend")) {
			if err := h.parseEnd(line); err != nil {
				return h.info, nil, err
			}
			ended = true
			break
		}
		// Stray CR and LF are skipped, as rapidyenc does, but a '=' escapes
		// the next byte even when that is a CR or LF, and a trailing '='
		// with nothing after it is dropped. The raw line, terminator
		// included, is decoded so that rule applies the same way.
		out = oracleLine(out, body[pos:next])
		pos = next
	}
	if !ended {
		return h.info, nil, fmt.Errorf("%w: no =yend line", ErrFormat)
	}
	if err := h.check(len(out), crc32.ChecksumIEEE(out)); err != nil {
		return h.info, nil, err
	}
	return h.info, out, nil
}

// oracleLine appends the decoded bytes of one raw line, terminator included.
func oracleLine(out, raw []byte) []byte {
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch c {
		case '\r', '\n':
			continue
		case '=':
			i++
			if i >= len(raw) {
				return out
			}
			c = raw[i] - 64
		}
		out = append(out, c-42)
	}
	return out
}
