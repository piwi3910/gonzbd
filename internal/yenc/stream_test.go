package yenc

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"math/rand"
	"testing"
)

// collector is a Handler that keeps what a Stream delivers.
type collector struct {
	info    PartInfo
	begun   int
	out     []byte
	crcs    []uint32
	lens    []int
	beginFn func(PartInfo) error
	dataFn  func([]byte) error
}

func (c *collector) Begin(info PartInfo) error {
	c.begun++
	c.info = info
	if c.beginFn != nil {
		return c.beginFn(info)
	}
	return nil
}

func (c *collector) Data(p []byte, crc uint32) error {
	if c.dataFn != nil {
		if err := c.dataFn(p); err != nil {
			return err
		}
	}
	c.out = append(c.out, p...)
	c.crcs = append(c.crcs, crc)
	c.lens = append(c.lens, len(p))
	return nil
}

// rawBody is what a server sends after the 222 line: the dot-stuffed article
// and the terminating line.
func rawBody(p PartInfo, data []byte) []byte {
	return append(Encode(p, data), '.', '\r', '\n')
}

// feedChunks feeds raw in pieces of the sizes next() returns, each in its own
// copy (the decoder works in place), followed by the bytes of the next reply,
// which must come back unconsumed and untouched.
func feedChunks(t *testing.T, s *Stream, raw []byte, next func() int) {
	t.Helper()
	tail := []byte("223 next reply\r\n")
	all := append(append([]byte(nil), raw...), tail...)
	for pos := 0; pos < len(all); {
		n := min(max(next(), 1), len(all)-pos)
		chunk := append([]byte(nil), all[pos:pos+n]...)
		used, done := s.Feed(chunk)
		if done {
			if pos+used != len(raw) {
				t.Fatalf("article ended after %d bytes, want %d", pos+used, len(raw))
			}
			if !bytes.Equal(chunk[used:], all[pos+used:pos+n]) {
				t.Fatalf("bytes after the article were modified")
			}
			return
		}
		if used != n {
			t.Fatalf("Feed consumed %d of %d bytes without reaching the end", used, n)
		}
		pos += n
	}
	t.Fatalf("end of article never reported")
}

// checkStream feeds raw to a Stream in chunks and compares the outcome with
// DecodeArticle on the unstuffed body: same error class, PartInfo, bytes and
// whole-article CRC.
func checkStream(t *testing.T, name string, raw []byte, next func() int) {
	t.Helper()
	checkStreamClass(t, name, raw, next, true)
}

// checkStreamClass is checkStream; sameClass false only requires that both
// fail or both succeed (an article with several faults reports the first one
// each decoder meets, and the two meet them in a different order).
func checkStreamClass(t *testing.T, name string, raw []byte, next func() int, sameClass bool) {
	t.Helper()
	body := unstuff(bytes.TrimSuffix(raw, []byte(".\r\n")))
	winfo, want, werr := DecodeArticle(body, nil)
	c := &collector{}
	s := NewStream(c)
	feedChunks(t, s, raw, next)
	ginfo, gerr := s.Result()
	if !sameClass && werr == nil && errors.Is(gerr, ErrSize) && int64(len(want)) > winfo.FileSize {
		return // the streamed decoder also holds a single-part article to the size= of =ybegin
	}
	if !sameClass && werr == nil && errors.Is(gerr, ErrFormat) && bytes.Contains(raw, []byte("\r\n=y")) {
		// A data line that starts with "=y" is an escape of 'y' to the
		// buffered decoder (no encoder produces it); the raw decoder, like
		// every NNTP yEnc decoder, takes it for a control line.
		return
	}
	if (werr == nil) != (gerr == nil) || sameClass && errClass(werr) != errClass(gerr) {
		t.Fatalf("%s: error: buffered %v, streamed %v", name, werr, gerr)
	}
	if werr != nil {
		return
	}
	if winfo != ginfo {
		t.Fatalf("%s: info: buffered %+v, streamed %+v", name, winfo, ginfo)
	}
	if !bytes.Equal(want, c.out) {
		t.Fatalf("%s: output differs (%d vs %d bytes)", name, len(want), len(c.out))
	}
	if c.begun != 1 {
		t.Fatalf("%s: Begin called %d times", name, c.begun)
	}
	if s.crc != crc32.ChecksumIEEE(want) {
		t.Fatalf("%s: running crc %08x, want %08x", name, s.crc, crc32.ChecksumIEEE(want))
	}
	off := 0
	for i, n := range c.lens {
		if c.crcs[i] != crc32.ChecksumIEEE(want[off:off+n]) {
			t.Fatalf("%s: chunk %d crc wrong", name, i)
		}
		off += n
	}
}

func fixedChunks(n int) func() int { return func() int { return n } }

func randomChunks(r *rand.Rand, limit int) func() int {
	return func() int {
		if r.Intn(4) == 0 {
			return 1 + r.Intn(3)
		}
		return 1 + r.Intn(limit)
	}
}

// TestStreamedArticleMatchesBuffered: GONZBD-121. Streaming an article in
// chunks of any size gives the output, header info, error class and CRC that
// DecodeArticle gives for the whole body.
// Fails if: a chunk boundary inside a header line, the =ypart tag, an escape,
// a dot-stuffed line, the =yend line or the terminating line changes the
// result; or the running or per-chunk CRC is wrong.
func TestStreamedArticleMatchesBuffered(t *testing.T) {
	r := newRand(21)
	t.Run("corpus", func(t *testing.T) {
		for i := 0; i < 300; i++ {
			n := r.Intn(3000)
			pct := []int{0, 2, 30, 100}[r.Intn(4)]
			data := criticalData(int64(i), n, pct)
			p := PartInfo{Name: fmt.Sprintf("file %d.bin", i), FileSize: int64(n)}
			if i%2 == 1 {
				p = PartInfo{Name: "m.bin", Part: 1 + i%7, Total: 9, FileSize: int64(n) * 9, Begin: int64(i%7)*int64(n) + 1, End: int64(i%7)*int64(n) + int64(n)}
			}
			raw := rawBody(p, data)
			name := fmt.Sprintf("article %d (n=%d pct=%d)", i, n, pct)
			checkStream(t, name+" whole", raw, fixedChunks(len(raw)+100))
			checkStream(t, name+" 1-byte", raw, fixedChunks(1))
			checkStream(t, name+" 7", raw, fixedChunks(7))
			checkStream(t, name+" random", raw, randomChunks(r, 400))
		}
	})
	t.Run("big article", func(t *testing.T) {
		data := randomData(r, 750_000)
		raw := rawBody(PartInfo{Name: "big", Part: 2, Total: 3, FileSize: 3 * 750_000, Begin: 750_001, End: 1_500_000}, data)
		for _, c := range []int{1 << 16, 4096, 1000, 33} {
			checkStream(t, fmt.Sprintf("chunk %d", c), raw, fixedChunks(c))
		}
	})
	t.Run("every split of a small article", func(t *testing.T) {
		data := criticalData(3, 300, 30)
		for _, p := range []PartInfo{
			{Name: "s.bin", FileSize: 300},
			{Name: "s.bin", Part: 1, Total: 2, FileSize: 600, Begin: 1, End: 300},
		} {
			raw := rawBody(p, data)
			for cut := 1; cut < len(raw); cut++ {
				first := true
				checkStream(t, fmt.Sprintf("cut %d", cut), raw, func() int {
					if first {
						first = false
						return cut
					}
					return 1 << 20
				})
			}
		}
	})
	t.Run("dot-stuffed lines", func(t *testing.T) {
		// Data byte '.'-42 encodes to '.', so every line starts with a dot.
		data := bytes.Repeat([]byte{'.' - 42}, 700)
		raw := rawBody(PartInfo{Name: "dots", FileSize: 700}, data)
		if !bytes.Contains(raw, []byte("\r\n..")) {
			t.Fatal("test article has no stuffed line")
		}
		for _, c := range []int{1, 2, 3, 128, 1000} {
			checkStream(t, fmt.Sprintf("chunk %d", c), raw, fixedChunks(c))
		}
	})
	t.Run("no pcrc32 and junk lines before =ybegin", func(t *testing.T) {
		data := randomData(r, 500)
		raw := rawBody(PartInfo{Name: "n", Part: 1, Total: 2, FileSize: 1000, Begin: 1, End: 500}, data)
		raw = bytes.ReplaceAll(raw, []byte(fmt.Sprintf(" pcrc32=%08x", crc32.ChecksumIEEE(data))), nil)
		checkStream(t, "no pcrc32", raw, fixedChunks(5))
		junk := append([]byte("some junk\r\n..stuffed junk\r\n"), raw...)
		checkStream(t, "junk", junk, fixedChunks(3))
	})
	t.Run("errors", func(t *testing.T) {
		data := randomData(r, 2000)
		p := PartInfo{Name: "e", FileSize: 2000}
		good := rawBody(p, data)
		flip := append([]byte(nil), good...)
		flip[len(flip)/2] ^= 0x01
		cases := map[string][]byte{
			"flipped byte":    flip,
			"no yend":         good[:bytes.LastIndex(good, []byte("=yend"))],
			"not yenc":        []byte("hello\r\nworld\r\n.\r\n"),
			"empty":           []byte(".\r\n"),
			"short":           bytes.Replace(good, []byte("size=2000 crc32"), []byte("size=1999 crc32"), 1),
			"bad crc":         bytes.Replace(good, []byte(fmt.Sprintf("crc32=%08x", crc32.ChecksumIEEE(data))), []byte("crc32=00000001"), 1),
			"part no ypart":   bytes.Replace(good, []byte("=ybegin "), []byte("=ybegin part=1 total=2 "), 1),
			"bad ypart range": rawBody(PartInfo{Name: "e", Part: 1, Total: 2, FileSize: 4000, Begin: 10, End: 5}, data),
		}
		for name, raw := range cases {
			if !bytes.HasSuffix(raw, []byte(".\r\n")) {
				raw = append(append([]byte(nil), raw...), '.', '\r', '\n')
			}
			for _, c := range []int{1, 64, 1 << 20} {
				checkStream(t, fmt.Sprintf("%s chunk %d", name, c), raw, fixedChunks(c))
			}
		}
	})
}

// TestStreamHandlerErrorDrains: a handler that fails stops the delivery but
// the Stream still finds the end of the article, so the next reply is intact.
// Fails if: the Stream stops consuming at the handler error (the connection
// would then be left in the middle of an article), or reports success.
func TestStreamHandlerErrorDrains(t *testing.T) {
	data := randomData(newRand(4), 20000)
	raw := rawBody(PartInfo{Name: "d", FileSize: 20000}, data)
	boom := errors.New("disk on fire")
	for _, at := range []string{"begin", "data"} {
		c := &collector{}
		calls := 0
		if at == "begin" {
			c.beginFn = func(PartInfo) error { return boom }
		} else {
			c.dataFn = func([]byte) error {
				if calls++; calls == 2 {
					return boom
				}
				return nil
			}
		}
		s := NewStream(c)
		feedChunks(t, s, raw, fixedChunks(1000))
		if _, err := s.Result(); !errors.Is(err, boom) {
			t.Fatalf("%s: Result error %v, want the handler's", at, err)
		}
		if at == "begin" && len(c.out) != 0 {
			t.Fatalf("data delivered after Begin failed")
		}
		if at == "data" && calls != 2 {
			t.Fatalf("data delivered after a handler error: %d calls", calls)
		}
	}
}

// TestStreamLimitsDecodedSize: an article that carries more data than its
// headers declare never delivers the excess.
// Fails if: a hostile article can make the engine write past the declared range.
func TestStreamLimitsDecodedSize(t *testing.T) {
	data := randomData(newRand(5), 3000)
	raw := rawBody(PartInfo{Name: "l", Part: 1, Total: 2, FileSize: 6000, Begin: 1, End: 1000}, data)
	c := &collector{}
	s := NewStream(c)
	feedChunks(t, s, raw, fixedChunks(100))
	if _, err := s.Result(); !errors.Is(err, ErrSize) {
		t.Fatalf("error %v, want ErrSize", err)
	}
	if len(c.out) > 1000 {
		t.Fatalf("delivered %d bytes for a 1000 byte part", len(c.out))
	}
}

// TestStreamReset: a Stream is reusable.
func TestStreamReset(t *testing.T) {
	s := NewStream(&collector{})
	for i := 0; i < 3; i++ {
		c := &collector{}
		s.Reset(c)
		data := randomData(newRand(int64(i)), 1500)
		feedChunks(t, s, rawBody(PartInfo{Name: "r", FileSize: 1500}, data), fixedChunks(100))
		if _, err := s.Result(); err != nil || !bytes.Equal(c.out, data) {
			t.Fatalf("round %d: err %v", i, err)
		}
	}
}

// FuzzStreamMatchesBuffered fails if streaming a well-formed (CRLF) raw body
// in arbitrary chunks ever disagrees with DecodeArticle on the unstuffed body.
func FuzzStreamMatchesBuffered(f *testing.F) {
	r := newRand(9)
	for _, n := range []int{0, 1, 127, 300, 3000} {
		data := randomData(r, n)
		f.Add(rawBody(PartInfo{Name: "seed.bin", FileSize: int64(n)}, data), uint8(7), uint8(0))
		f.Add(rawBody(PartInfo{Name: "seed.bin", Part: 1, Total: 3, FileSize: int64(3 * n), Begin: 1, End: int64(n)}, data), uint8(1), uint8(3))
	}
	f.Add(rawBody(PartInfo{Name: "dots", FileSize: 300}, bytes.Repeat([]byte{'.' - 42}, 300)), uint8(2), uint8(1))
	f.Add([]byte("junk\r\n=ybegin part=1 total=2 size=9 name=a b\r\n=ypart begin=1 end=5\r\nabcde\r\n=yend size=5 pcrc32=00000000\r\n.\r\n"), uint8(3), uint8(0))
	f.Add([]byte("no yenc here\r\n.\r\n"), uint8(5), uint8(0))

	f.Fuzz(func(t *testing.T, raw []byte, chunk, seed uint8) {
		// The terminator is the framing, not payload: exactly one, at the end,
		// and the lines are CRLF terminated (what NNTP servers send).
		raw = bytes.TrimSuffix(raw, []byte(".\r\n"))
		if n := bytes.Count(raw, []byte("\n")); n != bytes.Count(raw, []byte("\r\n")) || n != bytes.Count(raw, []byte("\r")) {
			t.Skip("bare CR or LF")
		}
		if len(raw) > 0 && !bytes.HasSuffix(raw, []byte("\r\n")) {
			t.Skip("unterminated last line")
		}
		if bytes.Contains(raw, []byte("\r\n.\r\n")) || bytes.HasPrefix(raw, []byte(".\r\n")) {
			t.Skip("terminator inside the body")
		}
		raw = append(raw, '.', '\r', '\n')
		r := newRand(int64(seed))
		checkStreamClass(t, "fuzz", raw, randomChunks(r, int(chunk)+1), false)
	})
}
