package nntp

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/yenc"
)

// readBodyLines is the line-by-line reference readBody must match.
func readBodyLines(r *reader, dst []byte) ([]byte, error) {
	for {
		line, err := r.readLine()
		if err != nil {
			return dst, err
		}
		if len(line) > 0 && line[0] == '.' {
			if len(line) == 1 {
				return dst, nil
			}
			line = line[1:]
		}
		dst = append(dst, line...)
		dst = append(dst, '\r', '\n')
	}
}

// BenchmarkReadBody measures parsing one ~390 KB yEnc article body off a
// connection-like reader with the production buffer size, reusing the
// destination as the download workers do. MB/s is of wire bytes.
func BenchmarkReadBody(b *testing.B) {
	data := make([]byte, 384000)
	rng := uint32(1)
	for i := range data {
		rng = rng*1664525 + 1013904223
		data[i] = byte(rng >> 24)
	}
	part := yenc.PartInfo{Name: "bench.bin", Part: 1, Total: 1, FileSize: int64(len(data)), Begin: 1, End: int64(len(data))}
	wire := append(bytes.Clone(yenc.Encode(part, data)), ".\r\n"...)
	dst := make([]byte, 0, len(wire))
	src := bytes.NewReader(wire)
	b.SetBytes(int64(len(wire)))
	b.ReportAllocs()
	for b.Loop() {
		src.Reset(wire)
		var err error
		if dst, err = newReader(src).readBody(dst[:0]); err != nil {
			b.Fatal(err)
		}
	}
}

// trickleReader hands out at most n bytes per Read so lines straddle buffer
// fills.
type trickleReader struct {
	r io.Reader
	n int
}

func (s trickleReader) Read(p []byte) (int, error) { return s.r.Read(p[:min(len(p), s.n)]) }

// TestReadBodyMatchesLineReference checks the bulk copy of readBody against
// the per-line parse on bodies with dot-stuffed lines, bare LF lines and
// empty lines, read in 1 byte to 4 KiB pieces.
func TestReadBodyMatchesLineReference(t *testing.T) {
	pieces := []string{"abc", "x=y", ".", "..", ".dot", "\r\n", "\r\n", "\r\n", "\n", "=n", " "}
	rng := uint32(7)
	next := func(n int) int { rng = rng*1664525 + 1013904223; return int(rng>>8) % n }
	for range 500 {
		var b strings.Builder
		for range next(60) {
			b.WriteString(pieces[next(len(pieces))])
		}
		b.WriteString("\r\n.\r\nnext\r\n")
		in := b.String()
		for _, n := range []int{1, 3, 7, 4096} {
			ref := newReader(trickleReader{strings.NewReader(in), n})
			want, wantErr := readBodyLines(ref, nil)
			rd := newReader(trickleReader{strings.NewReader(in), n})
			got, err := rd.readBody(nil)
			if (err == nil) != (wantErr == nil) || !bytes.Equal(got, want) {
				t.Fatalf("n=%d %q: got %q (%v), want %q (%v)", n, in, got, err, want, wantErr)
			}
			wl, we := ref.readLine()
			gl, ge := rd.readLine()
			if string(wl) != string(gl) || (we == nil) != (ge == nil) {
				t.Fatalf("n=%d %q: stream out of sync: %q %v, reference %q %v", n, in, gl, ge, wl, we)
			}
		}
	}
}
