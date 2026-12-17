package nntp

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// sinkDec collects what a headerSkipper passes on, as a decoder would see it:
// all of it, until the article's terminating line.
type sinkDec struct{ got []byte }

func (d *sinkDec) Feed(raw []byte) (int, bool) {
	d.got = append(d.got, raw...)
	if bytes.HasSuffix(d.got, []byte("\r\n.\r\n")) || bytes.Equal(d.got, []byte(".\r\n")) {
		d.got = bytes.TrimSuffix(d.got, []byte(".\r\n"))
		return len(raw), true
	}
	return len(raw), false
}

func streamBody(t *testing.T, p *Pool, id string) ([]byte, error) {
	t.Helper()
	d := &sinkDec{}
	err := p.BodyStream(context.Background(), id, d)
	return d.got, err
}

// A random 500 to BODY keeps the connection and the next BODY on the same
// server succeeds.
func TestPoolBody500IsRetriedOnTheSameConnection(t *testing.T) {
	arts, ids := testArticles(4)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Error500: func(verb, id string, n int) bool {
		return verb == "BODY" && n == 0
	}})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1, PipelineDepth: 1})
	for _, id := range ids {
		body, err := p.Body(context.Background(), id, nil)
		if err != nil || !bytes.Equal(body, unstuff(arts[id])) {
			t.Fatalf("%s: %v", id, err)
		}
	}
	st := s.Stats()
	if st.Commands["ARTICLE"] != 0 {
		t.Fatalf("fell back to ARTICLE after one 500: %v", st.Commands)
	}
	if st.Commands["BODY"] != 2*len(ids) {
		t.Fatalf("BODY requests = %d, want %d", st.Commands["BODY"], 2*len(ids))
	}
	if d := p.Stats().Dials; d != 1 {
		t.Fatalf("connection was replaced after a 500 (%d dials)", d)
	}
}

// A server that answers 500 to every BODY is asked ARTICLE, with the headers
// dropped, and after a few articles BODY is not tried first any more.
func TestPoolFallsBackToArticle(t *testing.T) {
	arts, ids := testArticles(6)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Error500: func(verb, id string, n int) bool {
		return verb == "BODY"
	}})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1, PipelineDepth: 2})
	for i, id := range ids {
		var body []byte
		var err error
		if i%2 == 0 {
			body, err = p.Body(context.Background(), id, nil)
		} else {
			body, err = streamBody(t, p, id)
			body = unstuffStream(body)
		}
		if err != nil || !bytes.Equal(body, unstuff(arts[id])) {
			t.Fatalf("%s: %v (%d bytes, want %d)", id, err, len(body), len(unstuff(arts[id])))
		}
	}
	st := s.Stats()
	if st.Commands["ARTICLE"] != len(ids) {
		t.Fatalf("ARTICLE requests = %d, want %d", st.Commands["ARTICLE"], len(ids))
	}
	// Two BODY tries for each of the first two articles, then it gave up on BODY.
	if st.Commands["BODY"] > 2*bodyUnsupportedAfter {
		t.Fatalf("BODY still asked %d times: %v", st.Commands["BODY"], st.Commands)
	}
	if !p.bodyUnsupported() {
		t.Fatal("pool did not remember that BODY is unsupported")
	}
	if d := p.Stats().Dials; d != 1 {
		t.Fatalf("%d dials", d)
	}
}

// unstuffStream turns the raw body a decoder was fed (dot-stuffed) into the
// form Body returns.
func unstuffStream(b []byte) []byte { return unstuff(b) }

// A server that answers 500 to both commands fails the fetch with a 500 that
// IsTransient and names the request; the connection survives.
func TestPoolBoth500(t *testing.T) {
	arts, ids := testArticles(2)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Error500: func(verb, id string, n int) bool {
		return id == ids[0]
	}})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1, PipelineDepth: 1})
	_, err := p.Body(context.Background(), ids[0], nil)
	var e *Error
	if !errors.As(err, &e) || e.Code != 500 || e.Cmd != "ARTICLE" || e.ID != ids[0] {
		t.Fatalf("err = %v", err)
	}
	if !IsTransient(err) || !IsCommand500(err) || IsConnectionError(err) {
		t.Fatalf("classification of %v wrong", err)
	}
	if p.bodyUnsupported() {
		t.Fatal("marked BODY unsupported although ARTICLE failed too")
	}
	body, err := p.Body(context.Background(), ids[1], nil)
	if err != nil || !bytes.Equal(body, unstuff(arts[ids[1]])) {
		t.Fatalf("next article: %v", err)
	}
	if d := p.Stats().Dials; d != 1 {
		t.Fatalf("%d dials", d)
	}
}

func TestHeaderSkipperSplitAnywhere(t *testing.T) {
	raw := []byte("Message-ID: <a@b>\r\nSubject: x\r\n\r\nline1\r\n..dot\r\n.\r\n")
	for cut := 1; cut < len(raw); cut++ {
		d := &sinkDec{}
		h := &headerSkipper{d: d}
		var done bool
		for _, part := range [][]byte{raw[:cut], raw[cut:]} {
			for len(part) > 0 && !done {
				var n int
				n, done = h.Feed(part)
				part = part[n:]
			}
		}
		if !done || string(d.got) != "line1\r\n..dot\r\n" {
			t.Fatalf("cut %d: done=%v got %q", cut, done, d.got)
		}
	}
}
