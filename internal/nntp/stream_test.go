package nntp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

// sink is a yenc.Handler that keeps the decoded bytes.
type sink struct {
	out   []byte
	begin yenc.PartInfo
}

func (s *sink) Begin(i yenc.PartInfo) error { s.begin = i; return nil }
func (s *sink) Data(p []byte, _ uint32) error {
	s.out = append(s.out, p...)
	return nil
}

// TestReadStreamLeavesNextReply: GONZBD-121. readStream consumes exactly one
// body, however the bytes arrive, and leaves the start of the next pipelined
// reply in the buffer.
// Fails if: bytes of the following reply are eaten or modified by the decoder,
// or a body split over 1-byte reads is mishandled.
func TestReadStreamLeavesNextReply(t *testing.T) {
	rel := nntptest.GenerateRelease(3, nntptest.ReleaseSpec{
		Name: "r", ArticleSize: 5000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 10_000}},
	})
	ids := rel.IDs["a.bin"]
	var wire bytes.Buffer
	for _, id := range ids {
		wire.WriteString("222 0 <" + id + ">\r\n")
		wire.Write(rel.Articles[id])
		wire.WriteString(".\r\n")
	}
	wire.WriteString("430 no such article\r\n")
	for name, src := range map[string]io.Reader{
		"whole":     bytes.NewReader(wire.Bytes()),
		"one byte":  iotest.OneByteReader(bytes.NewReader(wire.Bytes())),
		"half read": iotest.HalfReader(bytes.NewReader(wire.Bytes())),
	} {
		t.Run(name, func(t *testing.T) {
			r := newReader(src)
			var got []byte
			for range ids {
				code, _, err := r.readStatus()
				if err != nil || code != 222 {
					t.Fatalf("status %d, %v", code, err)
				}
				s := &sink{}
				d := yenc.NewStream(s)
				n, err := r.readStream(d)
				if err != nil {
					t.Fatal(err)
				}
				if n == 0 {
					t.Fatal("no bytes counted")
				}
				if _, err := d.Result(); err != nil {
					t.Fatal(err)
				}
				got = append(got, s.out...)
			}
			if !bytes.Equal(got, rel.Files[0].Data) {
				t.Fatalf("decoded %d bytes, want the file's %d", len(got), len(rel.Files[0].Data))
			}
			code, _, err := r.readStatus()
			if err != nil || code != 430 {
				t.Fatalf("reply after the bodies: %d, %v", code, err)
			}
		})
	}
}

// TestReadStreamErrors: a connection cut in the middle of a body, and a
// body that never ends, fail instead of hanging or succeeding.
// Fails if: EOF in a body is reported as a complete article.
func TestReadStreamErrors(t *testing.T) {
	r := newReader(strings.NewReader("222 ok\r\n=ybegin line=128 size=10 name=x\r\nabc"))
	if _, _, err := r.readStatus(); err != nil {
		t.Fatal(err)
	}
	_, err := r.readStream(yenc.NewStream(&sink{}))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error %v, want unexpected EOF", err)
	}
}

// streamFetch fetches id through BodyStream and returns the decoded bytes.
func streamFetch(ctx context.Context, p *Pool, id string) (info yenc.PartInfo, out []byte, err error) {
	s := &sink{}
	d := yenc.NewStream(s)
	if err = p.BodyStream(ctx, id, d); err != nil {
		return info, nil, err
	}
	info, err = d.Result()
	return info, s.out, err
}

// TestPoolBodyStreamPipelined: GONZBD-121. Streamed requests share pipelined
// connections like buffered ones: every reply reaches its own caller, 430s
// complete only their request, and the bodies decode to the right bytes.
// Fails if: the response end is mis-found so a reply is cut short or the next
// one starts at the wrong byte (a body then decodes to another article's data).
func TestPoolBodyStreamPipelined(t *testing.T) {
	rel := nntptest.GenerateRelease(5, nntptest.ReleaseSpec{
		Name: "p", ArticleSize: 20_000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 20_000 * 60}},
	})
	missing := map[string]bool{}
	for i, id := range rel.IDs["a.bin"] {
		if i%7 == 3 {
			missing[id] = true
		}
	}
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: missing, Latency: time.Millisecond})
	for _, depth := range []int{1, 4} {
		t.Run(fmt.Sprintf("depth=%d", depth), func(t *testing.T) {
			p := newTestPool(t, srv, PoolOptions{MaxConns: 3, PipelineDepth: depth})
			var wg sync.WaitGroup
			errs := make(chan error, 200)
			for i, id := range rel.IDs["a.bin"] {
				wg.Add(1)
				go func() {
					defer wg.Done()
					info, out, err := streamFetch(context.Background(), p, id)
					switch {
					case missing[id]:
						if !errors.Is(err, ErrArticleNotFound) {
							errs <- fmt.Errorf("%s: err %w, want not found", id, err)
						}
					case err != nil:
						errs <- fmt.Errorf("%s: %w", id, err)
					case !bytes.Equal(out, rel.Files[0].Data[i*20_000:(i+1)*20_000]):
						errs <- fmt.Errorf("%s: wrong bytes (part %d)", id, info.Part)
					}
				}()
			}
			wg.Wait()
			close(errs)
			for err := range errs {
				t.Error(err)
			}
		})
	}
}

// TestPoolBodyStreamCancel: GONZBD-121. Cancelling a streamed request while
// the body arrives drops that connection only; the other requests, queued
// behind it or elsewhere, still get their own bodies.
// Fails if: a cancelled stream wedges the pool or hands its connection's next
// reply to the wrong decoder.
func TestPoolBodyStreamCancel(t *testing.T) {
	rel := nntptest.GenerateRelease(6, nntptest.ReleaseSpec{
		Name: "c", ArticleSize: 50_000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000 * 12}},
	})
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, BytesPerSec: 400_000})
	p := newTestPool(t, srv, PoolOptions{MaxConns: 2, PipelineDepth: 3})
	ids := rel.IDs["a.bin"]
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := context.Background()
			if i == 1 {
				c = ctx
			}
			for range 5 {
				info, out, err := streamFetch(c, p, id)
				if i == 1 && err != nil {
					return // cancelled
				}
				if err == nil {
					if !bytes.Equal(out, rel.Files[0].Data[i*50_000:(i+1)*50_000]) {
						t.Errorf("article %d (part %d): wrong bytes", i, info.Part)
					}
					return
				}
				if !IsTransient(err) && !errors.Is(err, errConnKilled) { // a neighbour on the dropped connection
					t.Errorf("article %d: %v", i, err)
					return
				}
			}
			t.Errorf("article %d: retries exhausted", i)
		}()
	}
	time.Sleep(60 * time.Millisecond)
	cancel()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("requests still running after the cancel")
	}
}

// ownedSink is an OwnedDecoder that keeps every buffer it is offered, as the
// engine's writer does.
type ownedSink struct {
	*yenc.Stream
	s    *sink
	held *dl.Chunk
	kept []*dl.Chunk
}

func (o *ownedSink) FeedOwned(raw []byte, c *dl.Chunk) (int, bool, bool) {
	n, done := o.Feed(raw)
	o.held = c
	return n, done, true
}

// Handoff plays the writer that gets the buffer: it is free to reuse it at
// once, so the reader must have copied what it needed already.
func (o *ownedSink) Handoff() {
	c := o.held
	o.kept = append(o.kept, c)
	for i := range c.B[:16<<10] { // wire data of the test sits in the first bytes
		c.B[i] = 0xEE
	}
	dl.PutChunk(c)
}

// TestReadStreamOwnedBuffers: GONZBD-121. A decoder that keeps the buffer
// gets it whole, the reader carries on in a fresh one with the bytes of the
// next reply, and the kept buffers are not written to again.
// Fails if: bytes read past the end of an article are lost when the buffer
// changes hands, or the reader reuses a buffer it gave away.
func TestReadStreamOwnedBuffers(t *testing.T) {
	rel := nntptest.GenerateRelease(4, nntptest.ReleaseSpec{
		Name: "o", ArticleSize: 7000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 35_000}},
	})
	ids := rel.IDs["a.bin"]
	var wire bytes.Buffer
	for _, id := range ids {
		wire.WriteString("222 0 <" + id + ">\r\n")
		wire.Write(rel.Articles[id])
		wire.WriteString(".\r\n")
	}
	for name, src := range map[string]io.Reader{
		"whole":    bytes.NewReader(wire.Bytes()),
		"one byte": iotest.OneByteReader(bytes.NewReader(wire.Bytes())),
		"half":     iotest.HalfReader(bytes.NewReader(wire.Bytes())),
	} {
		t.Run(name, func(t *testing.T) {
			r := newReader(src)
			var got []byte
			for range ids {
				if code, _, err := r.readStatus(); err != nil || code != 222 {
					t.Fatalf("status %d, %v", code, err)
				}
				s := &sink{}
				o := &ownedSink{Stream: yenc.NewStream(s), s: s}
				if _, err := r.readStream(o); err != nil {
					t.Fatal(err)
				}
				if _, err := o.Result(); err != nil {
					t.Fatal(err)
				}
				got = append(got, s.out...)
			}
			if !bytes.Equal(got, rel.Files[0].Data) {
				t.Fatalf("decoded %d bytes, want %d", len(got), len(rel.Files[0].Data))
			}
		})
	}
}
