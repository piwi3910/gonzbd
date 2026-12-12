package nntp

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/piwi3910/gonzbd/internal/yenc"
)

// wireArticle returns a dot-stuffed yEnc body as a server sends it, with the
// terminating line, for random data heavy in bytes that encode to dots and
// escapes.
func wireArticle(seed, n int) (wire, decoded []byte) {
	data := make([]byte, n)
	rng := uint32(seed) //nolint:gosec // test seed
	for i := range data {
		rng = rng*1664525 + 1013904223
		data[i] = byte(rng >> 24)
		if rng>>8&7 == 0 {
			data[i] = '.' - 42 // encodes to '.', which starts lines now and then
		}
	}
	part := yenc.PartInfo{Name: "d.bin", Part: 1, Total: 1, FileSize: int64(n), Begin: 1, End: int64(n)}
	wire = append(bytes.Clone(yenc.Encode(part, data)), ".\r\n"...)
	return wire, data
}

// TestReadBodyDirectMatchesLineReference: GONZBD-120. Large dot-stuffed bodies
// read straight into the destination come out identical to the line-by-line
// parse for every read size, whether dst is presized or not, and the stream
// is in sync for the reply after the body.
// Fails if: the in-place unstuffing drops or keeps a dot wrongly at a read
// boundary, the carried partial line is lost, or bytes past the terminator
// are not handed to the next reply.
func TestReadBodyDirectMatchesLineReference(t *testing.T) {
	for _, size := range []int{0, 1, 300, 5000, 70000, 400000} {
		wire, _ := wireArticle(size+1, size)
		in := string(wire) + "430 next\r\n"
		for _, n := range []int{1, 2, 7, 129, 4096, 65535, 65536, 65537, 1 << 20} {
			for _, presize := range []int{0, len(wire) + 2048} {
				ref := newReader(trickleReader{strings.NewReader(in), n})
				want, werr := readBodyLines(ref, nil)
				rd := newReader(trickleReader{strings.NewReader(in), n})
				got, err := rd.readBody(make([]byte, 0, presize))
				if (err == nil) != (werr == nil) || !bytes.Equal(got, want) {
					t.Fatalf("size=%d read=%d presize=%d: got %d bytes (%v), want %d (%v)", size, n, presize, len(got), err, len(want), werr)
				}
				code, _, err := rd.readStatus()
				if err != nil || code != 430 {
					t.Fatalf("size=%d read=%d: next reply %d %v, want 430", size, n, code, err)
				}
			}
		}
	}
}

// TestReadBodyDirectPipelined: GONZBD-120. Several replies arriving together
// in reads far larger than the reader buffer are all parsed, in order.
// Fails if: bytes read past one body's terminator are dropped or reordered.
func TestReadBodyDirectPipelined(t *testing.T) {
	var in bytes.Buffer
	var want [][]byte
	for i := range 6 {
		wire, _ := wireArticle(i+10, 30000*(i+1))
		in.WriteString("222 0 <x>\r\n")
		in.Write(wire)
		w, _ := readBodyLines(newReader(bytes.NewReader(wire)), nil)
		want = append(want, w)
	}
	in.WriteString("430 end\r\n")
	for _, n := range []int{3000, 100000, 1 << 22} {
		rd := newReader(trickleReader{bytes.NewReader(in.Bytes()), n})
		for i := range want {
			if code, _, err := rd.readStatus(); err != nil || code != 222 {
				t.Fatalf("read=%d body %d: status %d %v", n, i, code, err)
			}
			got, err := rd.readBody(make([]byte, 0, 4096))
			if err != nil || !bytes.Equal(got, want[i]) {
				t.Fatalf("read=%d body %d: %d bytes, %v; want %d bytes", n, i, len(got), err, len(want[i]))
			}
		}
		if code, _, err := rd.readStatus(); err != nil || code != 430 {
			t.Fatalf("read=%d: last reply %d %v", n, code, err)
		}
		if rd.spare != nil {
			t.Fatalf("read=%d: reader still holds the large buffer after it drained", n)
		}
	}
}

// TestReadBodyOddLineEndingsLate: GONZBD-120. A body that is CRLF for a long
// stretch and then has bare LF lines is normalised the same as by the line
// parse.
// Fails if: the switch from direct reads to line parsing loses or reorders
// the bytes read but not yet parsed.
func TestReadBodyOddLineEndingsLate(t *testing.T) {
	wire, _ := wireArticle(5, 200000)
	cut := len(wire) * 3 / 4
	cut += bytes.IndexByte(wire[cut:], '\n') + 1
	in := string(wire[:cut]) + "bare lf line\n.dotted\n" + strings.Repeat("more\n", 3000) + string(wire[cut:]) + "430 next\r\n"
	for _, n := range []int{100, 70000, 1 << 20} {
		want, werr := readBodyLines(newReader(trickleReader{strings.NewReader(in), n}), nil)
		rd := newReader(trickleReader{strings.NewReader(in), n})
		got, err := rd.readBody(make([]byte, 0, 1<<20))
		if (err == nil) != (werr == nil) || !bytes.Equal(got, want) {
			t.Fatalf("read=%d: got %d bytes (%v), want %d (%v)", n, len(got), err, len(want), werr)
		}
		if code, _, err := rd.readStatus(); err != nil || code != 430 {
			t.Fatalf("read=%d: next reply %d %v", n, code, err)
		}
	}
}

// TestReadBodyDirectErrors: GONZBD-120. A cut-off body is an unexpected EOF
// and a hostile one is bounded, as on the buffered path, including when the
// last read returns data together with the error.
// Fails if: a truncated article is returned as complete, or a line longer
// than the buffer is accepted.
func TestReadBodyDirectErrors(t *testing.T) {
	wire, _ := wireArticle(9, 100000)
	whole := string(wire)
	for name, in := range map[string]string{
		"cut inside a line": whole[:len(whole)/2],
		"cut at a line end": whole[:len(whole)/2+bytes.IndexByte(wire[len(whole)/2:], '\n')+1],
		"no terminator":     strings.TrimSuffix(whole, ".\r\n"),
	} {
		for _, wrap := range []func(io.Reader) io.Reader{func(r io.Reader) io.Reader { return r }, iotest.DataErrReader} {
			_, err := newReader(wrap(strings.NewReader(in))).readBody(make([]byte, 0, 1<<20))
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Errorf("%s: error %v, want unexpected EOF", name, err)
			}
		}
	}
	// A terminated body whose final read carries the EOF is still complete.
	got, err := newReader(iotest.DataErrReader(strings.NewReader(whole))).readBody(make([]byte, 0, 1<<20))
	want, _ := readBodyLines(newReader(strings.NewReader(whole)), nil)
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("data+EOF read: %d bytes, %v; want %d", len(got), err, len(want))
	}
	long := "a\r\n" + strings.Repeat("x", 3*readerBufSize) + "\r\nb\r\n.\r\n"
	if _, err := newReader(strings.NewReader(long)).readBody(make([]byte, 0, 1<<20)); !errors.Is(err, ErrProtocol) {
		t.Errorf("long line: error %v, want ErrProtocol", err)
	}
	if _, err := newReader(strings.NewReader("a\r\n" + strings.Repeat("x", 3*readerBufSize))).readBody(make([]byte, 0, 1<<20)); !errors.Is(err, ErrProtocol) {
		t.Errorf("long unterminated line: error %v, want ErrProtocol", err)
	}
}

// TestReadBodyPresizedDoesNotAllocate: GONZBD-118/120. Reading an article
// into a destination with room for it allocates nothing and leaves the bytes
// in that array.
// Fails if: the body path copies through a second buffer, or reallocates dst
// although it has room.
func TestReadBodyPresizedDoesNotAllocate(t *testing.T) {
	wire, _ := wireArticle(3, 380000)
	dst := make([]byte, 0, len(wire)+2048)
	src := bytes.NewReader(wire)
	rd := newReader(src)
	run := func() {
		src.Reset(wire)
		rd.r, rd.w = 0, 0
		out, err := rd.readBody(dst[:0])
		if err != nil || len(out) == 0 || &out[0] != &dst[:1][0] {
			t.Fatalf("read: %d bytes, %v, in place %v", len(out), err, len(out) > 0 && &out[0] == &dst[:1][0])
		}
	}
	run()
	if n := testing.AllocsPerRun(5, run); n != 0 {
		t.Fatalf("%v allocations per article, want 0", n)
	}
}

// TestReadBodyDirectNoGrowthWhenItFits: GONZBD-118/120. Socket-sized reads
// that end close to the end of a presized destination do not make it grow.
// Fails if: readDirect wants more spare room than the engine's headroom
// leaves at the end of an article, so every article reallocates.
func TestReadBodyDirectNoGrowthWhenItFits(t *testing.T) {
	wire, _ := wireArticle(4, 395000)
	for _, n := range []int{1460, 7000, 65536, 262144} {
		dst := make([]byte, 0, len(wire)+2048)
		out, err := newReader(trickleReader{bytes.NewReader(wire), n}).readBody(dst)
		if err != nil || len(out) == 0 || &out[0] != &dst[:1][0] {
			t.Fatalf("read=%d: %d bytes, %v, same array %v", n, len(out), err, len(out) > 0 && &out[0] == &dst[:1][0])
		}
	}
}
