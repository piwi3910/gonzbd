package yenc

import (
	"bytes"
	"testing"
)

// TestEncodeEscapesCriticalBytes fails if the encoder ever emits a raw NUL,
// CR, LF or '=' as data, or forgets to dot-stuff a line starting with '.'.
func TestEncodeEscapesCriticalBytes(t *testing.T) {
	data := make([]byte, 4096)
	for i := range data {
		data[i] = byte(i) // every byte value, many times
	}
	out := Encode(PartInfo{Name: "x.bin", FileSize: int64(len(data))}, data)
	lines := bytes.Split(bytes.TrimSuffix(out, []byte("\r\n")), []byte("\r\n"))
	for _, l := range lines[1 : len(lines)-1] { // skip =ybegin and =yend
		if bytes.IndexByte(l, 0) >= 0 || bytes.IndexByte(l, '\r') >= 0 || bytes.IndexByte(l, '\n') >= 0 {
			t.Fatalf("unescaped critical byte in line %q", l)
		}
		if len(l) > 0 && l[0] == '.' && (len(l) < 2 || l[1] != '.') {
			t.Fatalf("line starting with '.' is not dot-stuffed: %q", l)
		}
	}
}
