package nntp

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

// parseStream drives the reply parser the way Conn does: status lines, and a
// body after every 222. It returns when the input is exhausted or malformed.
func parseStream(in []byte) {
	r := newReader(bytes.NewReader(in))
	var buf []byte
	for range 10000 {
		code, _, err := r.readStatus()
		if err != nil {
			return
		}
		if code == 222 || code == 220 {
			if buf, err = r.readBody(buf[:0]); err != nil {
				return
			}
		}
	}
}

// FuzzNNTPReader fails if the reply parser panics or hangs on any input.
func FuzzNNTPReader(f *testing.F) {
	for _, s := range []string{
		"200 hi\r\n",
		"222 0 <a>\r\nline\r\n..dot\r\n.\r\n",
		"222\r\n.\r\n",
		"223 0 <a>\r\n430 gone\r\n",
		"22",
		"abc def\r\n",
		"2222 x\r\n",
		"222 x\nbare lf\n.\n",
		"222 x\r\n.\r",
		"\r\n\r\n\r\n",
		"\x00\xff\xfe 222 \r\n",
		"222 x\r\n" + strings.Repeat("a", readerBufSize+10) + "\r\n",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(_ *testing.T, in []byte) { parseStream(in) })
}

// TestReaderMalformedReplies fails if malformed status lines stop being
// rejected with ErrProtocol, or truncated bodies stop reporting an
// unexpected EOF.
func TestReaderMalformedReplies(t *testing.T) {
	for _, in := range []string{"hello\r\n", "20\r\n", "2000 x\r\n", "2x0 y\r\n", strings.Repeat("a", readerBufSize+1) + "\r\n"} {
		_, _, err := newReader(strings.NewReader(in)).readStatus()
		if !errors.Is(err, ErrProtocol) {
			t.Errorf("%.20q: got %v, want ErrProtocol", in, err)
		}
	}
	if _, _, err := newReader(strings.NewReader("")).readStatus(); !errors.Is(err, io.EOF) {
		t.Errorf("empty input: got %v, want EOF", err)
	}
	if _, err := newReader(strings.NewReader("a\r\nb")).readBody(nil); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("truncated body: got %v", err)
	}
	if _, err := newReader(strings.NewReader("a\r\n")).readBody(nil); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("unterminated body: got %v", err)
	}
	if code, msg, err := newReader(strings.NewReader("205\n")).readStatus(); err != nil || code != 205 || msg != "" {
		t.Errorf("bare status: %d %q %v", code, msg, err)
	}
}
