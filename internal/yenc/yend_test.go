package yenc

import (
	"bytes"
	"strings"
	"testing"
)

// TestYendFoundBeyondTailWindow checks that the tail-first =yend search falls
// back to the whole data section when trailing lines push the =yend line out
// of the last yendTail bytes, and still agrees with the oracle.
func TestYendFoundBeyondTailWindow(t *testing.T) {
	data := randomData(newRand(3), 5000)
	info := PartInfo{Name: "tail.bin", Part: 1, Total: 1, FileSize: int64(len(data)), Begin: 1, End: int64(len(data))}
	body := encodeUnstuffed(info, data)
	for _, trailer := range []string{"", "x\r\n", strings.Repeat("trailing junk line\r\n", 100)} {
		in := append(bytes.Clone(body), trailer...)
		_, got, err := DecodeArticle(in, nil)
		if err != nil {
			t.Fatalf("trailer %d bytes: %v", len(trailer), err)
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("trailer %d bytes: decoded data differs", len(trailer))
		}
		if _, want, werr := decodeOracle(in); werr != nil || !bytes.Equal(got, want) {
			t.Fatalf("trailer %d bytes: oracle disagrees: %v", len(trailer), werr)
		}
	}
}
