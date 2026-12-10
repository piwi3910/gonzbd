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
	for {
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
