package yenc

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"testing"
)

// criticalData returns n bytes of which pct percent encode to characters
// yEnc must escape (NUL, LF, CR, '=') or that start a dot-stuffed line, so
// escapes land on every offset of a SIMD block.
func criticalData(seed int64, n, pct int) []byte {
	r := newRand(seed)
	b := randomData(r, n)
	// encoded = data+42: 214 -> NUL, 224 -> LF, 227 -> CR, 19 -> '=', 4 -> '.'
	crit := []byte{214, 224, 227, '=' - 42, '.' - 42}
	for i := range b {
		if r.Intn(100) < pct {
			b[i] = crit[r.Intn(len(crit))]
		}
	}
	return b
}

// checkInPlace decodes body with DecodeArticle and DecodeArticleInPlace (on a
// copy sitting in a buffer with spare capacity) and fails if they differ in
// error class, header, bytes or CRC.
func checkInPlace(t *testing.T, name string, body []byte) {
	t.Helper()
	info, want, werr := DecodeArticle(body, nil)
	buf := make([]byte, len(body), len(body)+64)
	copy(buf, body)
	ginfo, got, gerr := DecodeArticleInPlace(buf)
	if errClass(werr) != errClass(gerr) {
		t.Fatalf("%s: error class: copy %v, in place %v", name, werr, gerr)
	}
	if werr != nil {
		if len(got) != 0 {
			t.Fatalf("%s: in place returned %d bytes with error %v", name, len(got), gerr)
		}
		return
	}
	if info != ginfo {
		t.Fatalf("%s: info: copy %+v, in place %+v", name, info, ginfo)
	}
	if !bytes.Equal(want, got) {
		t.Fatalf("%s: output differs (%d vs %d bytes)", name, len(want), len(got))
	}
	if crc32.ChecksumIEEE(want) != crc32.ChecksumIEEE(got) {
		t.Fatalf("%s: crc differs", name)
	}
	if len(got) > 0 && &buf[0] != &got[0] {
		t.Fatalf("%s: output is not at the start of the buffer", name)
	}
}

// TestDecodeInPlaceMatchesCopy fails if decoding over the input buffer gives a
// different result than decoding into a separate one: escapes at every
// offset of a SIMD block, line-ending variants, multi-part headers, junk
// before =ybegin (which moves the data's alignment against the output),
// corrupt articles and every small size.
func TestDecodeInPlaceMatchesCopy(t *testing.T) {
	t.Run("sizes", func(t *testing.T) {
		for n := 0; n <= 400; n++ {
			for _, pct := range []int{0, 3, 40, 100} {
				d := criticalData(int64(n*1000+pct), n, pct)
				checkInPlace(t, fmt.Sprintf("n=%d pct=%d", n, pct), encodeUnstuffed(PartInfo{Name: "a b.bin", FileSize: int64(n)}, d))
			}
		}
	})
	t.Run("escape at every block offset", func(t *testing.T) {
		for _, n := range []int{150, 700, 4096} {
			for pos := 0; pos < n; pos++ {
				d := randomData(newRand(int64(pos)), n)
				d[pos] = '=' - 42
				if pos+1 < n {
					d[pos+1] = 227 // encodes to CR
				}
				checkInPlace(t, fmt.Sprintf("n=%d pos=%d", n, pos), encodeUnstuffed(PartInfo{Name: "e", FileSize: int64(n)}, d))
			}
		}
	})
	t.Run("junk and multipart", func(t *testing.T) {
		d := criticalData(7, 5000, 10)
		p := PartInfo{Name: "m", Part: 2, Total: 9, FileSize: 99999, Begin: 5001, End: 10000}
		body := encodeUnstuffed(p, d)
		for junk := 0; junk < 80; junk++ {
			pre := bytes.Repeat([]byte("x"), junk)
			if junk > 0 {
				pre[junk-1] = '\n'
			}
			checkInPlace(t, fmt.Sprintf("junk=%d", junk), append(pre, body...))
		}
		checkInPlace(t, "multipart", body)
	})
	t.Run("line endings", func(t *testing.T) {
		d := criticalData(11, 20000, 5)
		body := encodeUnstuffed(PartInfo{Name: "l", FileSize: int64(len(d))}, d)
		checkInPlace(t, "bare LF", bytes.ReplaceAll(body, []byte("\r\n"), []byte("\n")))
		checkInPlace(t, "no trailing newline", bytes.TrimSuffix(body, []byte("\r\n")))
		checkInPlace(t, "mixed", bytes.Replace(body, []byte("\r\n"), []byte("\n"), 40))
	})
	t.Run("corrupt", func(t *testing.T) {
		d := criticalData(13, 3000, 10)
		body := encodeUnstuffed(PartInfo{Name: "c", FileSize: int64(len(d))}, d)
		for _, at := range []int{60, 500, 1500, 2900} {
			b := append([]byte(nil), body...)
			b[at] ^= 0x55
			checkInPlace(t, fmt.Sprintf("flip %d", at), b)
		}
		checkInPlace(t, "truncated", body[:len(body)/2])
		checkInPlace(t, "empty", nil)
		checkInPlace(t, "no ybegin", []byte("hello\r\nworld\r\n"))
	})
}
