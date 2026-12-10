package yenc

import (
	"bytes"
	"testing"
)

// FuzzYEncDecode fails if the rapidyenc path and the pure-Go oracle ever
// differ in decoded bytes, PartInfo or error class on the same input, or if
// decoding panics or crashes.
func FuzzYEncDecode(f *testing.F) {
	r := newRand(5)
	for _, n := range []int{0, 1, 2, 127, 128, 129, 300, 1000, 5000} {
		data := randomData(r, n)
		f.Add(encodeUnstuffed(PartInfo{Name: "seed.bin", FileSize: int64(n)}, data))
		f.Add(encodeUnstuffed(PartInfo{Name: "seed.bin", Part: 1, Total: 3, FileSize: int64(3 * n), Begin: 1, End: int64(n)}, data))
	}
	f.Add(encodeUnstuffed(PartInfo{Name: "all", FileSize: 256}, allBytes(256)))
	f.Add([]byte("=ybegin line=128 size=5 name=hello.txt\r\nr\x8f\x96\x96\x99\r\n=yend size=5 crc32=f7d18982\r\n"))
	f.Add([]byte("=ybegin line=128 size=4 name=esc.bin\r\n=@=J=M=}\r\n=yend size=4 crc32=7a740808\r\n"))
	f.Add([]byte("=ybegin line=128 size=3 name=x\n=\n=\r\n=yend size=3\n"))
	f.Add([]byte("junk\r\n=ybegin part=1 total=2 size=9 name=a b\r\n=ypart begin=1 end=5\r\nabcde\r\n=yend size=5 pcrc32=00000000\r\n"))
	f.Add([]byte("no yenc here"))

	f.Fuzz(func(t *testing.T, body []byte) {
		prefix := []byte("pre")
		info, out, err := DecodeArticle(body, append([]byte(nil), prefix...))
		oinfo, oout, oerr := decodeOracle(body)
		if errClass(err) != errClass(oerr) {
			t.Fatalf("error class differs: cgo %v, oracle %v", err, oerr)
		}
		if !bytes.HasPrefix(out, prefix) {
			t.Fatalf("dst prefix lost: %q", out[:min(len(out), 8)])
		}
		if err != nil {
			if len(out) != len(prefix) {
				t.Fatalf("dst grew by %d bytes on error %v", len(out)-len(prefix), err)
			}
			return
		}
		if info != oinfo {
			t.Fatalf("PartInfo differs: cgo %+v, oracle %+v", info, oinfo)
		}
		if !bytes.Equal(out[len(prefix):], oout) {
			t.Fatalf("decoded bytes differ: cgo %d bytes, oracle %d bytes", len(out)-len(prefix), len(oout))
		}
	})
}
