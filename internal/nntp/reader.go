package nntp

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/piwi3910/gonzbd/internal/dl"
)

const (
	readerBufSize = dl.ChunkSize
	// maxBodyBytes bounds one article body so a hostile server cannot make
	// the client buffer without limit; real articles are well under 1 MiB.
	maxBodyBytes = 64 << 20

	// directMinRoom is the least spare room readDirect hands to a socket
	// read; below it the destination grows by directGrow first. It is small
	// so that an article that fits its presized buffer never makes it grow:
	// the engine leaves 2 KiB of headroom past the declared size.
	directMinRoom = 1 << 10
	directGrow    = 64 << 10
)

// ErrProtocol marks a reply that is not valid NNTP.
var ErrProtocol = errors.New("nntp: protocol error")

// reader parses server replies. It is separate from request writing so a
// pipelining layer can queue several commands and then read their replies in
// order.
//
// Status lines and the start of a body are read into buf. The rest of a body
// is read from the socket straight into the caller's article buffer
// (readDirect): fewer, larger reads than a 64 KiB buffer allows, and the only
// copying of the payload is the dot-unstuffing that shifts it over a removed
// dot (GONZBD-120).
type reader struct {
	src   io.Reader
	chunk *dl.Chunk // owns buf while a decoder may take it (readStream)
	buf   []byte    // buf[r:w] has been received and not parsed
	r, w  int
	err   error // read error held back until buf[r:w] is parsed

	// spare is the readerBufSize buffer while buf is a larger one holding
	// bytes that did not fit it: input read past the end of a body when
	// replies are pipelined, or a body whose line endings are not CRLF. It is
	// swapped back once buf is empty, so a connection does not keep the large
	// buffer.
	spare []byte
}

func newReader(src io.Reader) *reader {
	return &reader{src: src, buf: make([]byte, readerBufSize)}
}

// errBufFull is fill's report that buf has no room left.
var errBufFull = errors.New("nntp: reader buffer full")

// fill reads more data into buf, moving unparsed data to its start when the
// end is reached. It returns errBufFull if buf[r:w] is all of buf.
func (r *reader) fill() error {
	if r.r == r.w {
		if r.spare != nil {
			r.buf, r.spare = r.spare, nil
		}
		r.r, r.w = 0, 0
	}
	if r.err != nil {
		err := r.err
		r.err = nil
		return err
	}
	if r.r > 0 && r.w == len(r.buf) {
		r.w = copy(r.buf, r.buf[r.r:r.w])
		r.r = 0
	}
	if r.w == len(r.buf) {
		return errBufFull
	}
	for range 100 {
		n, err := r.src.Read(r.buf[r.w:])
		r.w += n
		if n > 0 {
			r.err = err
			return nil
		}
		if err != nil {
			return err
		}
	}
	return io.ErrNoProgress
}

// await blocks until a reply byte is available, without consuming it.
func (r *reader) await() error {
	if r.r < r.w {
		return nil
	}
	return r.fill()
}

// stash puts data, which was read past the end of a reply or must be parsed
// line by line, in front of whatever arrives next. buf must be empty and data
// must not alias buf.
func (r *reader) stash(data []byte) {
	if len(data) > len(r.buf) {
		if r.spare == nil {
			r.spare = r.buf
		}
		r.buf = make([]byte, len(data))
	}
	r.r, r.w = 0, copy(r.buf, data)
}

// readLine returns the next line without its terminator (CRLF or bare LF).
// The slice is only valid until the next read.
func (r *reader) readLine() ([]byte, error) {
	for {
		if i := bytes.IndexByte(r.buf[r.r:r.w], '\n'); i >= 0 {
			line := r.buf[r.r : r.r+i]
			r.r += i + 1
			if n := len(line); n > 0 && line[n-1] == '\r' {
				line = line[:n-1]
			}
			if r.r == r.w && r.spare != nil {
				r.buf, r.spare = r.spare, nil // line stays valid: it points into the old array
				r.r, r.w = 0, 0
			}
			return line, nil
		}
		switch err := r.fill(); {
		case err == nil:
		case errors.Is(err, errBufFull):
			return nil, fmt.Errorf("%w: line longer than %d bytes", ErrProtocol, readerBufSize)
		case errors.Is(err, io.EOF) && r.w > r.r:
			return nil, io.ErrUnexpectedEOF
		default:
			return nil, err
		}
	}
}

// readStatus reads a status line: a three-digit code, optionally followed by a
// space and text.
func (r *reader) readStatus() (code int, msg string, err error) {
	line, err := r.readLine()
	if err != nil {
		return 0, "", err
	}
	if len(line) < 3 || (len(line) > 3 && line[3] != ' ') {
		return 0, "", fmt.Errorf("%w: bad status line %q", ErrProtocol, truncate(line))
	}
	for _, c := range line[:3] {
		if c < '0' || c > '9' {
			return 0, "", fmt.Errorf("%w: bad status line %q", ErrProtocol, truncate(line))
		}
	}
	code = int(line[0]-'0')*100 + int(line[1]-'0')*10 + int(line[2]-'0')
	if len(line) > 4 {
		msg = string(line[4:])
	}
	return code, msg, nil
}

// readBody appends a dot-terminated multi-line block to dst, undoing
// dot-stuffing. Every output line ends in CRLF; the terminating "." line is
// consumed but not appended.
//
// What is already in buf is copied over; once buf has no complete line left
// the rest is read into dst's spare capacity (readDirect), so a dst that was
// presized to the article never grows. A body with line endings other than
// CRLF is parsed line by line, which normalises them.
func (r *reader) readBody(dst []byte) ([]byte, error) {
	start := len(dst)
	bulk := true
	for {
		if bulk {
			chunk, ok := r.plainLines()
			if !ok {
				bulk = false // odd line endings: parse line by line from here on
			}
			if len(chunk) > 0 {
				if len(dst)-start+len(chunk) > maxBodyBytes {
					return dst, fmt.Errorf("%w: body larger than %d bytes", ErrProtocol, maxBodyBytes)
				}
				dst = append(dst, chunk...)
				r.r += len(chunk)
				continue
			}
			if bulk && bytes.IndexByte(r.buf[r.r:r.w], '\n') < 0 {
				var res directResult
				var err error
				if dst, res, err = r.readDirect(dst, start); err != nil {
					return dst, err
				}
				if res == bodyDone {
					return dst, nil
				}
				bulk = false
				continue
			}
		}
		line, err := r.readLine()
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return dst, err
		}
		if len(line) > 0 && line[0] == '.' {
			if len(line) == 1 {
				return dst, nil
			}
			line = line[1:]
		}
		if len(dst)-start+len(line)+2 > maxBodyBytes {
			return dst, fmt.Errorf("%w: body larger than %d bytes", ErrProtocol, maxBodyBytes)
		}
		dst = append(dst, line...)
		dst = append(dst, '\r', '\n')
	}
}

// readStream hands the raw body that follows a status line to d as it
// arrives, in the reader's own buffer: whatever the status line left behind
// first, then one socket read at a time. d decodes in place and says where the
// body ends (dl.BodyDecoder); bytes after that, the start of the next
// pipelined reply, stay in buf. Nothing of the body is kept here, so a
// connection holds readerBufSize bytes whatever the article size.
//
// d is expected to keep consuming after a content error (it only drops the
// data), so a bad article does not leave the connection mid-body; an I/O
// error, or a body past maxBodyBytes, is returned and the connection is not
// reusable. The result counts the body bytes received.
func (r *reader) readStream(d dl.BodyDecoder) (int64, error) {
	var total int64
	od, owned := d.(dl.OwnedDecoder)
	for {
		if r.r == r.w {
			if err := r.fill(); err != nil {
				if errors.Is(err, io.EOF) {
					err = io.ErrUnexpectedEOF
				}
				return total, err
			}
		}
		var n int
		var done bool
		if owned && r.spare == nil && len(r.buf) == dl.ChunkSize {
			if r.chunk == nil {
				r.chunk = &dl.Chunk{B: r.buf}
			}
			var kept bool
			if n, done, kept = od.FeedOwned(r.buf[r.r:r.w], r.chunk); kept {
				// The decoder owns the buffer now: carry on in a fresh one,
				// with whatever was received past what it consumed.
				total += int64(n)
				rest := r.buf[r.r+n : r.w]
				nc := dl.GetChunk()
				w := copy(nc.B, rest)
				r.chunk, r.buf = nc, nc.B
				r.r, r.w = 0, w
				n = 0
				od.Handoff()
			}
		} else {
			n, done = d.Feed(r.buf[r.r:r.w])
		}
		r.r += n
		total += int64(n)
		if done {
			if r.r == r.w && r.spare != nil {
				r.buf, r.spare = r.spare, nil
				r.r, r.w = 0, 0
			}
			return total, nil
		}
		if total > maxBodyBytes {
			return total, fmt.Errorf("%w: body larger than %d bytes", ErrProtocol, maxBodyBytes)
		}
	}
}

// directResult says how readDirect ended.
type directResult int

const (
	bodyDone    directResult = iota // the terminating line was found
	bodyOddEnds                     // line endings that are not CRLF: parse the rest by line
)

// readDirect reads the rest of a body from the socket into dst's spare
// capacity, unstuffing dots in place. buf holds at most a partial line; it is
// moved into dst first. Bytes held in dst past the processed length are the
// partial line at the end of the last read, which starts at a line boundary,
// so every pass sees whole lines from its first byte.
//
// On bodyDone, bytes read past the terminating line are stashed in buf for
// the next reply. On bodyOddEnds the unprocessed bytes are stashed in buf and
// dst ends at the last processed line.
func (r *reader) readDirect(dst []byte, start int) ([]byte, directResult, error) {
	if r.err != nil {
		err := r.err
		r.err = nil
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return dst, bodyDone, err
	}
	done := len(dst) // dst[:done] is output; dst[done:] a partial line
	if n := r.w - r.r; n > 0 {
		dst = append(dst, r.buf[r.r:r.w]...)
		r.r = r.w
	}
	for stalls := 0; ; {
		if cap(dst)-len(dst) < directMinRoom {
			dst = slices.Grow(dst, directGrow)
		}
		n, err := r.src.Read(dst[len(dst):cap(dst)])
		dst = dst[:len(dst)+n]
		if n > 0 {
			stalls = 0
			var res directResult
			var fin bool
			var perr error
			if dst, done, res, fin, perr = r.unstuff(dst, done, start, err); fin || perr != nil {
				return dst, res, perr
			}
		}
		switch {
		case errors.Is(err, io.EOF):
			return dst[:done], bodyDone, io.ErrUnexpectedEOF
		case err != nil:
			return dst[:done], bodyDone, err
		case n == 0:
			if stalls++; stalls >= 100 {
				return dst[:done], bodyDone, io.ErrNoProgress
			}
		}
	}
}

// unstuff processes dst[done:], which starts at a line boundary: it removes
// the stuffing dot of every line that has one, moving the lines over it, and
// stops at the terminating "." line. fin reports that readDirect is over, with
// res and the returned error as its outcome; otherwise the caller reads on
// and done is the new processed length. readErr is the error that came with
// the read; it is held back in r.err when the body ends here, for the next
// read to report. The returned error is a protocol error only.
func (r *reader) unstuff(dst []byte, done, start int, readErr error) (out []byte, newDone int, res directResult, fin bool, err error) {
	region := dst[done:]
	last := bytes.LastIndexByte(region, '\n')
	if last < 0 {
		if len(region) > readerBufSize {
			return dst[:done], done, bodyDone, true, fmt.Errorf("%w: line longer than %d bytes", ErrProtocol, readerBufSize)
		}
		return dst, done, bodyDone, false, nil
	}
	chunk := region[:last+1]
	if hasLongLine(chunk) {
		return dst[:done], done, bodyDone, true, fmt.Errorf("%w: line longer than %d bytes", ErrProtocol, readerBufSize)
	}
	// Every LF must follow a CR. yEnc data never holds a raw CR or LF, so
	// equal counts are the CRLF framing; anything else goes line by line.
	if bytes.Count(chunk, lf) != bytes.Count(chunk, cr) {
		r.stash(region)
		r.err = readErr
		return dst[:done], done, bodyOddEnds, true, nil
	}
	w, pos := done, 0
	for pos < len(chunk) {
		q := nextDotLine(chunk, pos)
		w += copy(dst[w:], chunk[pos:q])
		if q == len(chunk) {
			break
		}
		j := bytes.IndexByte(chunk[q:], '\n') // the chunk ends in LF
		if ln := chunk[q : q+j]; len(ln) == 1 || len(ln) == 2 && ln[1] == '\r' {
			// The terminating line. Whatever follows belongs to the next reply.
			if w-start > maxBodyBytes {
				return dst[:w], w, bodyDone, true, fmt.Errorf("%w: body larger than %d bytes", ErrProtocol, maxBodyBytes)
			}
			if rest := region[q+j+1:]; len(rest) > 0 {
				r.stash(rest)
			}
			r.err = readErr
			return dst[:w], w, bodyDone, true, nil
		}
		pos = q + 1 // drop the stuffing dot, keep the rest of the line
	}
	if w-start > maxBodyBytes {
		return dst[:w], w, bodyDone, true, fmt.Errorf("%w: body larger than %d bytes", ErrProtocol, maxBodyBytes)
	}
	if len(region)-len(chunk) > readerBufSize {
		return dst[:w], w, bodyDone, true, fmt.Errorf("%w: line longer than %d bytes", ErrProtocol, readerBufSize)
	}
	tail := copy(dst[w:], region[len(chunk):])
	return dst[:w+tail], w, bodyDone, false, nil
}

// hasLongLine reports whether c, which ends in LF, holds a line of at least
// readerBufSize bytes, the limit a line has when it goes through buf. It looks
// for a half-buffer window without an LF, which every such line contains, and
// so costs one IndexByte per 32 KiB.
func hasLongLine(c []byte) bool {
	const w = readerBufSize / 2
	for p := 0; p+w <= len(c); p += w {
		if bytes.IndexByte(c[p:p+w], '\n') < 0 {
			return true
		}
	}
	return false
}

// nextDotLine returns the index of the first '.' at or after from that
// starts a line, or len(c).
func nextDotLine(c []byte, from int) int {
	for k := from; ; {
		i := bytes.IndexByte(c[k:], '.')
		if i < 0 {
			return len(c)
		}
		k += i
		if k == 0 || c[k-1] == '\n' {
			return k
		}
		k++
	}
}

// plainLines returns the complete lines already buffered that need no
// rewriting: they end in CRLF and none starts with '.', so they are copied
// to the body as they are. It stops before the first line that starts with
// '.' (dot-stuffing or the terminator), which the caller parses on its own,
// and before a trailing partial line. It does not consume the lines and
// never reads from the connection. The result is empty when the next line
// is not plain or nothing complete is buffered; ok is false when the
// buffered lines have line endings other than CRLF.
//
// Walking a body this way costs a few passes over the buffer instead of a
// ReadSlice, a dot check and two appends per ~130 byte yEnc line, which is
// the largest client-side CPU cost of a plain download on arm64
// (GONZBD-111, docs/spikes/arm64-download-profile.md).
func (r *reader) plainLines() (chunk []byte, ok bool) {
	data := r.buf[r.r:r.w]
	if len(data) == 0 {
		return nil, true
	}
	last := bytes.LastIndexByte(data, '\n')
	if last < 0 || data[0] == '.' {
		return nil, true
	}
	chunk = data[:last+1]
	// Cut before the first line that starts with '.'. Dots are rarer than
	// line ends in yEnc data, so hunt for them and look back one byte.
	for off := 0; ; {
		k := bytes.IndexByte(chunk[off:], '.')
		if k < 0 {
			break
		}
		off += k
		if off > 0 && chunk[off-1] == '\n' {
			chunk = chunk[:off]
			break
		}
		off++
	}
	// Every LF must follow a CR. yEnc data never holds a raw CR or LF, so
	// equal counts are the CRLF framing; anything else goes line by line.
	if bytes.Count(chunk, lf) != bytes.Count(chunk, cr) {
		return nil, false
	}
	return chunk, true
}

var (
	lf = []byte{'\n'}
	cr = []byte{'\r'}
)

// skipBody consumes a dot-terminated block without keeping it.
func (r *reader) skipBody() error {
	for {
		line, err := r.readLine()
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return err
		}
		if len(line) == 1 && line[0] == '.' {
			return nil
		}
	}
}

func truncate(b []byte) []byte {
	if len(b) > 64 {
		return bytes.Clone(b[:64])
	}
	return b
}
