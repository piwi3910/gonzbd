package yenc

import (
	"bytes"
	"fmt"
	"io"
)

// Handler receives an article from a Stream as it is decoded.
type Handler interface {
	// Begin is called once, after the =ybegin (and =ypart) lines are parsed
	// and before the first byte of data. For a single-part article Begin is 1
	// and End is the size= of =ybegin (the real End is only known at =yend).
	// An error stops the delivery of data: the Stream still consumes the rest
	// of the article, so the connection stays in step, and reports the error
	// from Result.
	Begin(info PartInfo) error
	// Data is called with each decoded chunk, in order. p is only valid for the
	// duration of the call. crc is the CRC32 of p alone. An error has the
	// same effect as one from Begin.
	Data(p []byte, crc uint32) error
}

const (
	// streamLineMax is the longest header or trailer line a Stream keeps;
	// =ybegin lines carry a file name, so a few hundred bytes are normal.
	streamLineMax = 2048
	// streamJunkMax bounds the lines before =ybegin that a Stream skips.
	streamJunkMax = 64 << 10
)

type streamMode uint8

const (
	modeBegin streamMode = iota // looking for the =ybegin line
	modePeek                    // after =ybegin: is the next line =ypart?
	modePart                    // reading the =ypart line
	modeData                    // decoding data lines
	modeDrain                   // failed: decode (and drop) to find the end of the article
	modeTrail                   // after =y: reading the =yend line, then to the terminating "."
	modeDone                    // the terminating line was consumed
)

// Stream decodes one yEnc article from the raw NNTP body (dot-stuffed, ending
// in "\r\n.\r\n"), fed in chunks of any size. The data is decoded in place in
// the fed buffer and handed on as it arrives, so an article is never held
// whole; it also finds the end of the article, so that the bytes that follow
// (the next pipelined reply) are left alone.
//
// A Stream implements the Feed method of dl.BodyDecoder. It is not safe for
// concurrent use, and Reset makes it ready for the next article.
type Stream struct {
	h    Handler
	mode streamMode
	st   int // rapidyenc decoder state

	hdr     header
	line    []byte // streamLineMax bytes; a slice, not an array: it is handed to C
	nline   int    // bytes of the current header or trailer line held in line
	over    bool   // the current line was longer than line
	junk    int
	gotEnd  bool
	err     error  // the first error; the article is then only drained
	n       int64  // decoded bytes delivered so far
	limit   int64  // most decoded bytes the headers allow
	crc     uint32 // running CRC32 of the decoded bytes
	started bool   // Begin was called
}

// NewStream returns a Stream that delivers to h.
func NewStream(h Handler) *Stream {
	s := &Stream{line: make([]byte, streamLineMax)}
	s.Reset(h)
	return s
}

// Reset prepares s for a new article delivered to h.
func (s *Stream) Reset(h Handler) {
	line := s.line
	if line == nil {
		line = make([]byte, streamLineMax)
	}
	*s = Stream{h: h, line: line}
}

// Offset returns the number of decoded bytes delivered to the handler so far.
func (s *Stream) Offset() int64 { return s.n }

// Err returns the first error the article ran into, or nil. Result gives the
// final verdict.
func (s *Stream) Err() error { return s.err }

// Info returns the header fields parsed so far.
func (s *Stream) Info() PartInfo { return s.hdr.info }

// Result returns the article's PartInfo and whether it decoded cleanly: the
// error is the first failure (a header, the handler, or an overlong article)
// or else the verdict of the size and CRC checks against =yend. It must be
// called after Feed reported the end of the article; before that it reports
// io.ErrUnexpectedEOF.
func (s *Stream) Result() (PartInfo, error) {
	err := s.err
	switch {
	case err != nil:
	case s.mode != modeDone:
		err = io.ErrUnexpectedEOF
	case !s.gotEnd:
		err = fmt.Errorf("%w: no =yend line", ErrFormat)
	default:
		err = s.hdr.check(int(s.n), s.crc)
	}
	return s.hdr.info, err
}

// Feed processes the next bytes of the raw body, decoding over raw itself.
// It returns how many bytes it consumed and whether the end of the article
// (its "." line) was among them; when it was, the rest of raw is not part of
// this article and has not been touched. Until then it consumes all of raw.
func (s *Stream) Feed(raw []byte) (consumed int, done bool) {
	for consumed < len(raw) && s.mode != modeDone {
		b := raw[consumed:]
		var n int
		switch s.mode {
		case modeBegin:
			n = s.feedBegin(b)
		case modePeek:
			n = s.feedPeek(b)
		case modePart:
			n = s.feedPart(b)
		case modeData, modeDrain:
			n = s.feedData(b)
		case modeTrail:
			n = s.feedTrail(b)
		}
		consumed += n
	}
	return consumed, s.mode == modeDone
}

func (s *Stream) fail(err error) {
	if s.err == nil {
		s.err = err
	}
	if s.mode == modeData || s.mode == modePeek || s.mode == modePart || s.mode == modeBegin {
		s.mode = modeDrain
	}
}

// takeLine appends b up to the next LF to the held line. It returns the bytes
// consumed (the LF included) and whether the line is complete.
func (s *Stream) takeLine(b []byte) (n int, complete bool) {
	i := bytes.IndexByte(b, '\n')
	take := len(b)
	if i >= 0 {
		take = i
	}
	if room := len(s.line) - s.nline; take <= room {
		s.nline += copy(s.line[s.nline:], b[:take])
	} else {
		s.nline += copy(s.line[s.nline:], b[:room])
		s.over = true
	}
	if i < 0 {
		return len(b), false
	}
	return i + 1, true
}

// heldLine returns the completed line without its CR and clears it.
func (s *Stream) heldLine() (line []byte, over bool) {
	line = s.line[:s.nline]
	if n := len(line); n > 0 && line[n-1] == '\r' {
		line = line[:n-1]
	}
	over = s.over
	s.nline, s.over = 0, false
	return line, over
}

func isDot(line []byte) bool { return len(line) == 1 && line[0] == '.' }

func (s *Stream) feedBegin(b []byte) int {
	n, ok := s.takeLine(b)
	if !ok {
		return n
	}
	line, over := s.heldLine()
	if isDot(line) {
		s.fail(ErrNoYEnc)
		s.mode = modeDone
		return n
	}
	if len(line) >= 2 && line[0] == '.' && line[1] == '.' {
		line = line[1:]
	}
	if !bytes.HasPrefix(line, []byte("=ybegin ")) {
		if s.junk += n; s.junk > streamJunkMax {
			s.fail(fmt.Errorf("%w: no =ybegin line in the first %d bytes", ErrNoYEnc, streamJunkMax))
		}
		return n
	}
	if over {
		s.fail(fmt.Errorf("%w: =ybegin line longer than %d bytes", ErrFormat, streamLineMax))
		return n
	}
	if err := s.hdr.parseBegin(line); err != nil {
		s.fail(err)
		return n
	}
	s.mode = modePeek
	return n
}

// feedPeek decides whether the line after =ybegin is =ypart. It matches the
// tag a byte at a time, since the chunk may end anywhere inside it; bytes that
// matched are held in line and become data if the match fails.
func (s *Stream) feedPeek(b []byte) int {
	const tag = "=ypart "
	i := 0
	for i < len(b) && s.nline < len(tag) {
		if b[i] != tag[s.nline] {
			s.startData()
			return i
		}
		s.line[s.nline] = b[i]
		s.nline++
		i++
	}
	if s.nline == len(tag) {
		s.mode = modePart
	}
	return i
}

func (s *Stream) feedPart(b []byte) int {
	n, ok := s.takeLine(b)
	if !ok {
		return n
	}
	line, over := s.heldLine()
	if over {
		s.fail(fmt.Errorf("%w: =ypart line longer than %d bytes", ErrFormat, streamLineMax))
		return n
	}
	if err := s.hdr.parsePart(line); err != nil {
		s.fail(err)
		return n
	}
	s.startData()
	return n
}

// startData calls Begin and moves on to the data lines. Bytes held in line
// (a prefix that turned out not to be =ypart) are decoded first.
func (s *Stream) startData() {
	h := &s.hdr
	switch {
	case s.err != nil:
	case h.multi && !h.hasPart:
		// part= in =ybegin promises a =ypart line; without it there is no
		// offset to write the data at.
		s.fail(fmt.Errorf("%w: multi-part article without =ypart line", ErrFormat))
	default:
		if !h.hasPart {
			h.info.Begin, h.info.End = 1, h.info.FileSize
		}
		s.limit = h.info.End - h.info.Begin + 1
		s.started = true
		if err := s.h.Begin(h.info); err != nil {
			s.fail(err)
		}
	}
	if s.mode == modePeek || s.mode == modePart || s.mode == modeBegin {
		s.mode = modeData
	}
	if s.err != nil {
		s.mode = modeDrain
	}
	if s.nline > 0 {
		// A prefix of "=ypart " (at most 6 bytes). A control line ("=y") may
		// end the data inside it, and what follows belongs to the trailer
		// line, which reuses line: so work on a copy.
		var pre [len("=ypart ")]byte
		n := copy(pre[:], s.line[:s.nline])
		s.nline = 0
		s.Feed(pre[:n])
	}
}

func (s *Stream) feedData(b []byte) int {
	r := decodeInc(b, s.st, s.crc)
	s.st = r.state
	if r.n > 0 && s.mode == modeData {
		s.deliver(b[:r.n], r)
	}
	switch r.end {
	case endControl:
		// "\r\n=y" was found: the rest of the line is =yend (or garbage).
		s.mode = modeTrail
		s.line[0], s.line[1] = '=', 'y'
		s.nline, s.over = 2, false
	case endArticle:
		s.mode = modeDone // without =yend: Result reports it
	}
	if r.consumed == 0 && r.end == endNone {
		// A decoder that stops short without an end would loop forever.
		s.fail(fmt.Errorf("%w: decoder made no progress", ErrFormat))
		return len(b)
	}
	return r.consumed
}

func (s *Stream) deliver(p []byte, r incResult) {
	if s.n+int64(len(p)) > s.limit {
		s.fail(fmt.Errorf("%w: more decoded bytes than the headers declare (%d)", ErrSize, s.limit))
		return
	}
	s.n += int64(len(p))
	s.crc = r.crc
	if err := s.h.Data(p, r.chunkCRC); err != nil {
		s.fail(err)
	}
}

func (s *Stream) feedTrail(b []byte) int {
	n, ok := s.takeLine(b)
	if !ok {
		return n
	}
	line, over := s.heldLine()
	switch {
	case isDot(line):
		s.mode = modeDone
	case s.gotEnd:
		// Anything between =yend and the terminator is ignored.
	case !bytes.HasPrefix(line, []byte("=yend")):
		s.fail(fmt.Errorf("%w: unexpected line %q where =yend was expected", ErrFormat, truncateLine(line)))
		s.gotEnd = true // one error is enough; wait for the terminator
	case over:
		s.fail(fmt.Errorf("%w: =yend line longer than %d bytes", ErrFormat, streamLineMax))
		s.gotEnd = true
	default:
		if err := s.hdr.parseEnd(line); err != nil {
			s.fail(err)
		}
		s.gotEnd = true
	}
	return n
}

func truncateLine(b []byte) []byte {
	if len(b) > 40 {
		return b[:40]
	}
	return b
}
