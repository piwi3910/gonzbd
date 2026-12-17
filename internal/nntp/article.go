package nntp

import (
	"bytes"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/dl"
)

// Some providers answer a random BODY request "500", and a few never accept
// BODY at all. Like SABnzbd (newswrapper.py, have_body) the pool then asks for
// ARTICLE instead and drops the headers itself. The 500 is a complete status
// line, so the connection is kept.
const (
	// bodyAttempts is how many times one fetch asks BODY before it falls back
	// to ARTICLE for the rest of that fetch.
	bodyAttempts = 2
	// bodyUnsupportedAfter is the number of 500 replies to BODY in a row, with
	// no BODY success in between, after which the pool asks ARTICLE first.
	bodyUnsupportedAfter = 3
)

// bodyUnsupported reports whether the pool has concluded that its server does
// not answer BODY (it asks ARTICLE first). It resets when the pool has no
// connection left and dials a new one.
func (p *Pool) bodyUnsupported() bool { return p.noBody.Load() }

func (p *Pool) noteBodyOK() { p.body500.Store(0) }

// headerSkipper feeds a decoder the body of an ARTICLE reply: it drops the
// header lines and the blank line after them.
type headerSkipper struct {
	d    dl.BodyDecoder
	body bool // the blank line was seen
	n    int  // bytes of the current line, without its CR and LF
	dot  bool // the current line so far is a single "."
}

func (h *headerSkipper) Feed(raw []byte) (int, bool) {
	if h.body {
		return h.d.Feed(raw)
	}
	for i, b := range raw {
		switch b {
		case '\r':
		case '\n':
			if h.n == 0 {
				h.body = true
				if i+1 == len(raw) {
					return i + 1, false
				}
				n, done := h.d.Feed(raw[i+1:])
				return i + 1 + n, done
			}
			if h.n == 1 && h.dot {
				// The article ended inside its headers: no body at all.
				return i + 1, true
			}
			h.n, h.dot = 0, false
		default:
			h.dot = h.n == 0 && b == '.'
			h.n++
		}
	}
	return len(raw), false
}

// stripHeaders removes the header block from body[start:] (a dot-unstuffed
// ARTICLE reply appended to dst) and returns the shortened slice.
func stripHeaders(body []byte, start int) ([]byte, error) {
	part := body[start:]
	var skip int
	switch {
	case bytes.HasPrefix(part, []byte("\r\n")):
		skip = 2
	default:
		i := bytes.Index(part, []byte("\r\n\r\n"))
		if i < 0 {
			return body, fmt.Errorf("%w: article without a blank line after its headers", ErrProtocol)
		}
		skip = i + 4
	}
	n := copy(part, part[skip:])
	return body[:start+n], nil
}
