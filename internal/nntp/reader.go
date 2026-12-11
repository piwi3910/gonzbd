package nntp

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
)

const (
	readerBufSize = 64 << 10
	// maxBodyBytes bounds one article body so a hostile server cannot make
	// the client buffer without limit; real articles are well under 1 MiB.
	maxBodyBytes = 64 << 20
)

// ErrProtocol marks a reply that is not valid NNTP.
var ErrProtocol = errors.New("nntp: protocol error")

// reader parses server replies. It is separate from request writing so a
// pipelining layer can queue several commands and then read their replies in
// order.
type reader struct {
	br *bufio.Reader
}

func newReader(r io.Reader) *reader {
	return &reader{br: bufio.NewReaderSize(r, readerBufSize)}
}

// readLine returns the next line without its terminator (CRLF or bare LF).
// The slice is only valid until the next read.
func (r *reader) readLine() ([]byte, error) {
	line, err := r.br.ReadSlice('\n')
	switch {
	case err == nil:
	case errors.Is(err, bufio.ErrBufferFull):
		return nil, fmt.Errorf("%w: line longer than %d bytes", ErrProtocol, readerBufSize)
	case errors.Is(err, io.EOF) && len(line) > 0:
		return nil, io.ErrUnexpectedEOF
	default:
		return nil, err
	}
	line = line[:len(line)-1]
	if n := len(line); n > 0 && line[n-1] == '\r' {
		line = line[:n-1]
	}
	return line, nil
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
				_, _ = r.br.Discard(len(chunk))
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
	n := r.br.Buffered()
	if n == 0 {
		return nil, true
	}
	data, _ := r.br.Peek(n)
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
