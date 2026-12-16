package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

// TestZIPLZMADictionary patches the LZMA properties of the first entry of an
// LZMA ZIP to ask for a 2 GiB dictionary. It must be refused as unsupported
// before the dictionary is allocated.
func TestZIPLZMADictionary(t *testing.T) {
	b := readFixture(t, "zip-method-lzma.zip")
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	patched := 0
	for _, f := range zr.File {
		if f.Method != zipLZMA || f.UncompressedSize64 == 0 {
			continue
		}
		off, err := f.DataOffset()
		if err != nil {
			t.Fatal(err)
		}
		binary.LittleEndian.PutUint32(b[off+4+1:], 1<<31) // version(2) size(2) lc/lp/pb(1) dict(4)
		patched++
	}
	if patched == 0 {
		t.Fatal("no LZMA entry in the fixture")
	}
	dest := t.TempDir()
	_, err = Extract(context.Background(), writeTemp("t.zip", b)(t), Options{Dest: dest})
	if !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "dictionary") {
		t.Fatalf("Extract error = %v, want ErrUnsupported naming the dictionary", err)
	}
	assertEmptyDir(t, dest)
}

// TestZIPNewMethodsBomb checks the declared size limit for the new codecs: an
// entry that decompresses to more than its header declares is corrupt.
func TestZIPNewMethodsBomb(t *testing.T) {
	for _, name := range []string{"zip-method-bzip2.zip", "zip-method-lzma.zip", "zip-method-zstd.zip", "zip-method-xz.zip"} {
		t.Run(name, func(t *testing.T) {
			b := readFixture(t, name)
			// Declare a smaller uncompressed size for a.bin (12288 bytes) in
			// the central directory, which is what the reader goes by.
			n := 0
			for i := 0; i+46 < len(b); i++ {
				if !bytes.Equal(b[i:i+4], []byte{'P', 'K', 1, 2}) {
					continue
				}
				nl := int(binary.LittleEndian.Uint16(b[i+28:]))
				if i+46+nl <= len(b) && string(b[i+46:i+46+nl]) == "a.bin" {
					binary.LittleEndian.PutUint32(b[i+24:], 100)
					n++
				}
			}
			if n != 1 {
				t.Fatalf("patched %d headers of a.bin, want 1", n)
			}
			dest := t.TempDir()
			_, err := Extract(context.Background(), writeTemp("t.zip", b)(t), Options{Dest: dest})
			if !errors.Is(err, ErrCorrupt) {
				t.Fatalf("Extract error = %v, want ErrCorrupt", err)
			}
			assertEmptyDir(t, dest)
		})
	}
}
