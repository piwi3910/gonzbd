package yenc

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"math/rand"
	"runtime"
	"sync"
	"testing"
)

// unstuff reverses NNTP dot-stuffing: a leading '.' on a line is removed.
func unstuff(b []byte) []byte {
	var out []byte
	for i := 0; i < len(b); {
		j := bytes.IndexByte(b[i:], '\n')
		var line []byte
		if j < 0 {
			line, i = b[i:], len(b)
		} else {
			line, i = b[i:i+j+1], i+j+1
		}
		if len(line) > 0 && line[0] == '.' {
			line = line[1:]
		}
		out = append(out, line...)
	}
	return out
}

func encodeUnstuffed(p PartInfo, data []byte) []byte { return unstuff(Encode(p, data)) }

// newRand returns a deterministic generator so failures reproduce.
func newRand(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed)) //nolint:gosec // test data, not security
}

func randomData(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	_, _ = r.Read(b)
	return b
}

func allBytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i)
	}
	return b
}

// decodeBoth decodes body with the cgo path and the oracle and fails if they
// disagree; it returns the shared result.
func decodeBoth(t *testing.T, body []byte) (PartInfo, []byte, error) {
	t.Helper()
	info, out, err := DecodeArticle(body, nil)
	oinfo, oout, oerr := decodeOracle(body)
	if errClass(err) != errClass(oerr) {
		t.Fatalf("error class: cgo %v, oracle %v", err, oerr)
	}
	if err == nil && (info != oinfo || !bytes.Equal(out, oout)) {
		t.Fatalf("cgo and oracle disagree: %+v vs %+v, %d vs %d bytes", info, oinfo, len(out), len(oout))
	}
	return info, out, err
}

// errClass names the sentinel an error wraps: "" for nil, "other" for
// anything unclassified.
func errClass(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrCRC):
		return "crc"
	case errors.Is(err, ErrNoYEnc):
		return "noyenc"
	case errors.Is(err, ErrSize):
		return "size"
	case errors.Is(err, ErrFormat):
		return "format"
	}
	return "other"
}

// TestYEncDecodeCRC fails if decoding mis-handles any byte value or length,
// if multi-part headers are not honoured, or if a corrupt part is not
// rejected by the CRC check.
func TestYEncDecodeCRC(t *testing.T) {
	r := newRand(1)

	// Fails if some length (empty, a line boundary, one SIMD block) decodes wrongly.
	t.Run("single-part sizes", func(t *testing.T) {
		sizes := []int{}
		for n := 0; n <= 600; n++ {
			sizes = append(sizes, n)
		}
		sizes = append(sizes, 4095, 4096, 4097, 65535, 65536, 65537, 750000)
		for _, n := range sizes {
			data := randomData(r, n)
			p := PartInfo{Name: "a b.bin", FileSize: int64(n)}
			info, out, err := decodeBoth(t, encodeUnstuffed(p, data))
			if err != nil {
				t.Fatalf("size %d: %v", n, err)
			}
			if !bytes.Equal(out, data) {
				t.Fatalf("size %d: decoded bytes differ", n)
			}
			want := PartInfo{Name: "a b.bin", FileSize: int64(n), Begin: 1, End: int64(n)}
			if info != want {
				t.Fatalf("size %d: info %+v, want %+v", n, info, want)
			}
		}
	})

	// Fails if any byte value, especially the escaped ones, decodes wrongly.
	t.Run("all byte values", func(t *testing.T) {
		for _, n := range []int{256, 257, 4096, 100000} {
			data := allBytes(n)
			_, out, err := decodeBoth(t, encodeUnstuffed(PartInfo{Name: "x", FileSize: int64(n)}, data))
			if err != nil || !bytes.Equal(out, data) {
				t.Fatalf("size %d: err %v, equal %v", n, err, bytes.Equal(out, data))
			}
		}
	})

	// Fails if =ypart is ignored, or the PartInfo fields are misparsed.
	t.Run("multi-part", func(t *testing.T) {
		file := randomData(r, 5000)
		var joined []byte
		const per = 1500
		total := (len(file) + per - 1) / per
		for i := 0; i < total; i++ {
			lo, hi := i*per, min((i+1)*per, len(file))
			want := PartInfo{Name: "multi part.bin", Part: i + 1, Total: total, FileSize: int64(len(file)), Begin: int64(lo + 1), End: int64(hi)}
			info, out, err := decodeBoth(t, encodeUnstuffed(want, file[lo:hi]))
			if err != nil {
				t.Fatalf("part %d: %v", i+1, err)
			}
			if info != want {
				t.Fatalf("part %d: info %+v, want %+v", i+1, info, want)
			}
			joined = append(joined, out...)
		}
		if !bytes.Equal(joined, file) {
			t.Fatal("reassembled file differs")
		}
	})

	// Fails if the CRC check is removed or compares the wrong field.
	t.Run("flipped data byte is rejected", func(t *testing.T) {
		data := randomData(r, 3000)
		for _, p := range []PartInfo{
			{Name: "s.bin", FileSize: 3000},
			{Name: "m.bin", Part: 2, Total: 3, FileSize: 9000, Begin: 3001, End: 6000},
		} {
			body := encodeUnstuffed(p, data)
			start := bytes.Index(body, []byte("\r\n"))
			if p.Total > 0 {
				start += 2 + bytes.Index(body[start+2:], []byte("\r\n"))
			}
			// Pick a data byte that is neither an escape nor an escaped byte, and
			// swap it for another plain byte so only the CRC can notice.
			i := start + 2 + 700
			for body[i] == '=' || body[i-1] == '=' || body[i] == '\r' || body[i] == '\n' {
				i++
			}
			if body[i] == 'A' {
				body[i] = 'B'
			} else {
				body[i] = 'A'
			}
			prefix := []byte("keep")
			_, out, err := DecodeArticle(body, prefix)
			if !errors.Is(err, ErrCRC) {
				t.Fatalf("%s: err = %v, want ErrCRC", p.Name, err)
			}
			if string(out) != "keep" {
				t.Fatalf("%s: dst changed on error: %q", p.Name, out)
			}
			if _, _, oerr := decodeOracle(body); !errors.Is(oerr, ErrCRC) {
				t.Fatalf("%s: oracle err = %v, want ErrCRC", p.Name, oerr)
			}
		}
	})

	// Fails if a decoder bug or header mismatch goes unnoticed, or the error class is wrong.
	t.Run("error classes", func(t *testing.T) {
		good := encodeUnstuffed(PartInfo{Name: "e.bin", FileSize: 300}, randomData(r, 300))
		cases := []struct {
			name string
			body []byte
			want error
		}{
			{"empty", nil, ErrNoYEnc},
			{"no =ybegin", []byte("hello\r\nworld\r\n"), ErrNoYEnc},
			{"wrong yend size", bytes.Replace(good, []byte("=yend size=300"), []byte("=yend size=299"), 1), ErrSize},
			{"no =yend", good[:len(good)-30], ErrFormat},
			{"missing size", bytes.Replace(good, []byte(" size=300 name"), []byte(" name"), 1), ErrFormat},
			{"bad crc field", bytes.Replace(good, []byte("crc32="), []byte("crc32=zz"), 1), ErrFormat},
		}
		for _, c := range cases {
			_, _, err := decodeBoth(t, c.body)
			if !errors.Is(err, c.want) {
				t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
			}
		}
		// A =ypart range that disagrees with the decoded size is a size error.
		short := encodeUnstuffed(PartInfo{Name: "e.bin", Part: 1, Total: 2, FileSize: 600, Begin: 1, End: 301}, randomData(r, 300))
		if _, _, err := decodeBoth(t, short); !errors.Is(err, ErrSize) {
			t.Errorf("ypart range: err = %v, want ErrSize", err)
		}
	})

	// Fails if leading junk lines stop being skipped or trailing junk after =yend is read.
	t.Run("junk around the article", func(t *testing.T) {
		data := randomData(r, 500)
		body := append([]byte("junk line\r\n\r\nmore junk\r\n"), encodeUnstuffed(PartInfo{Name: "j.bin", FileSize: 500}, data)...)
		body = append(body, "trailing\r\n=yend size=1\r\n"...)
		_, out, err := decodeBoth(t, body)
		if err != nil || !bytes.Equal(out, data) {
			t.Fatalf("err %v, equal %v", err, bytes.Equal(out, data))
		}
	})

	// Fails if the decoder disagrees with these hand-written, independently computed articles.
	t.Run("hand-written vectors", func(t *testing.T) {
		// "Hello": every byte is the plain byte plus 42; CRC32 from zlib.
		single := "=ybegin line=128 size=5 name=hello.txt\r\nr\x8f\x96\x96\x99\r\n=yend size=5 crc32=f7d18982\r\n"
		info, out, err := decodeBoth(t, []byte(single))
		if err != nil || string(out) != "Hello" {
			t.Fatalf("single: %q, %v", out, err)
		}
		if want := (PartInfo{Name: "hello.txt", FileSize: 5, Begin: 1, End: 5}); info != want {
			t.Fatalf("single: info %+v, want %+v", info, want)
		}
		// Bytes D6 E0 E3 13 encode to NUL, LF, CR and '=' and so are escaped.
		escapes := "=ybegin line=128 size=4 name=esc.bin\r\n=@=J=M=}\r\n=yend size=4 crc32=7A740808\r\n"
		if _, out, err = decodeBoth(t, []byte(escapes)); err != nil || !bytes.Equal(out, []byte{0xD6, 0xE0, 0xE3, 0x13}) {
			t.Fatalf("escapes: %x, %v", out, err)
		}
		// "Hello, world!" in two parts, each with its own pcrc32 (and the
		// whole-file crc32 only on the last, which must be ignored).
		p1 := "=ybegin part=1 total=2 line=128 size=13 name=hw.txt\r\n=ypart begin=1 end=7\r\nr\x8f\x96\x96\x99VJ\r\n=yend size=7 part=1 pcrc32=de576f05\r\n"
		p2 := "=ybegin part=2 total=2 line=128 size=13 name=hw.txt\r\n=ypart begin=8 end=13\r\n\xa1\x99\x9c\x96\x8eK\r\n=yend size=6 part=2 pcrc32=718498e8 crc32=00000000\r\n"
		info, o1, err := decodeBoth(t, []byte(p1))
		if err != nil || string(o1) != "Hello, " || info.Part != 1 || info.Total != 2 || info.FileSize != 13 || info.Begin != 1 || info.End != 7 {
			t.Fatalf("part 1: %q %+v %v", o1, info, err)
		}
		info, o2, err := decodeBoth(t, []byte(p2))
		if err != nil || string(o2) != "world!" || info.Part != 2 || info.Begin != 8 || info.End != 13 {
			t.Fatalf("part 2: %q %+v %v", o2, info, err)
		}
		// LF-only line endings are accepted as well.
		lf := bytes.ReplaceAll([]byte(single), []byte("\r\n"), []byte("\n"))
		if _, out, err = decodeBoth(t, lf); err != nil || string(out) != "Hello" {
			t.Fatalf("LF endings: %q, %v", out, err)
		}
	})

	// Fails if the decoded bytes alias the article body instead of being copied into dst.
	t.Run("output does not alias the body", func(t *testing.T) {
		data := randomData(r, 1000)
		body := encodeUnstuffed(PartInfo{Name: "a", FileSize: 1000}, data)
		_, out, err := DecodeArticle(body, nil)
		if err != nil {
			t.Fatal(err)
		}
		clear(body)
		if !bytes.Equal(out, data) {
			t.Fatal("output changed when the body was overwritten")
		}
	})
}

// TestOneCgoCallPerArticle fails if DecodeArticle makes more or fewer than one
// call into C per article (for example a separate CRC call, or a call per line).
func TestOneCgoCallPerArticle(t *testing.T) {
	r := newRand(2)
	articles := [][]byte{
		encodeUnstuffed(PartInfo{Name: "a", FileSize: 0}, nil),
		encodeUnstuffed(PartInfo{Name: "a", FileSize: 1}, []byte{1}),
		encodeUnstuffed(PartInfo{Name: "a", FileSize: 100000}, randomData(r, 100000)),
		encodeUnstuffed(PartInfo{Name: "a", Part: 1, Total: 2, FileSize: 50, Begin: 1, End: 25}, randomData(r, 25)),
		append([]byte("junk\r\n"), encodeUnstuffed(PartInfo{Name: "a", FileSize: 9}, randomData(r, 9))...),
		[]byte("=ybegin line=128 size=1 name=x\r\n=yend size=1 crc32=00000000\r\n"), // wrong size: still decoded once
	}
	dst := make([]byte, 0, 200000) // one buffer reused across calls, never concurrently
	for i, a := range articles {
		before := cgoCalls.Load()
		_, _, _ = DecodeArticle(a, dst[:0])
		if got := cgoCalls.Load() - before; got != 1 {
			t.Errorf("article %d: %d cgo calls, want 1", i, got)
		}
	}
	// A body with no =ybegin never reaches C.
	before := cgoCalls.Load()
	_, _, _ = DecodeArticle([]byte("nothing here\r\n"), nil)
	if got := cgoCalls.Load() - before; got != 0 {
		t.Errorf("article without =ybegin: %d cgo calls, want 0", got)
	}
}

// TestDecodeConcurrentBuffers fails (under -race, or by corrupt output) if
// decoding keeps using a buffer after returning, or shares state between
// concurrent calls.
func TestDecodeConcurrentBuffers(t *testing.T) {
	r := newRand(3)
	data := randomData(r, 200000)
	body := encodeUnstuffed(PartInfo{Name: "c", FileSize: int64(len(data))}, data)
	var wg sync.WaitGroup
	for g := 0; g < 2*runtime.GOMAXPROCS(0); g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			own := append([]byte(nil), body...) // each goroutine owns its input and output
			dst := make([]byte, 0, len(data))
			for i := 0; i < 20; i++ {
				_, out, err := DecodeArticle(own, dst[:0])
				if err != nil || !bytes.Equal(out, data) {
					t.Errorf("iteration %d: err %v, equal %v", i, err, bytes.Equal(out, data))
					return
				}
				clear(out) // the buffer is ours again as soon as the call returns
			}
		}()
	}
	wg.Wait()
}

// TestSIMDKernelActive fails if rapidyenc falls back to its generic kernels,
// which means the per-ISA packages are not linked in or the CPU dispatch broke.
func TestSIMDKernelActive(t *testing.T) {
	dec, crc := kernels()
	t.Logf("rapidyenc kernels: decode=%#x crc=%#x (%s/%s)", dec, crc, runtime.GOOS, runtime.GOARCH)
	switch runtime.GOARCH {
	case "arm64":
		if dec != 0x1000 { // RYKERN_NEON
			t.Errorf("decode kernel %#x, want NEON (0x1000)", dec)
		}
		if runtime.GOOS == "linux" && crc == 0 {
			t.Errorf("crc kernel is generic, want an ARM CRC kernel")
		}
	case "amd64":
		if dec < 0x100 { // at least RYKERN_SSE2
			t.Errorf("decode kernel %#x is generic", dec)
		}
	}
}

// TestCRCIsIEEE fails if the CRC used for validation is not the IEEE polynomial.
func TestCRCIsIEEE(t *testing.T) {
	data := randomData(newRand(4), 12345)
	body := Encode(PartInfo{Name: "i", FileSize: int64(len(data))}, data)
	want := fmt.Sprintf("crc32=%08x", crc32.ChecksumIEEE(data))
	if !bytes.Contains(body, []byte(want)) {
		t.Fatalf("encoder footer lacks %s", want)
	}
	if _, _, err := DecodeArticle(unstuff(body), nil); err != nil {
		t.Fatal(err)
	}
}
