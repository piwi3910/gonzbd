package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// TestZIPPasswords covers the right, wrong and missing password for every
// encrypted ZIP fixture: ZipCrypto over deflate and stored, and WinZip AES at
// three key sizes. A wrong or missing password must produce its typed error,
// leave nothing behind and never appear in the error text. It fails if the
// verifier or check byte is not applied before writing, or if the cases are
// confused.
func TestZIPPasswords(t *testing.T) {
	const wrong = "not-the-password-0xBEEF"
	want := expectedTree(t)
	for _, name := range []string{"zip-encrypted", "zip-zipcrypto-stored", "zip-aes-128", "zip-aes-192", "zip-aes-256"} {
		path := filepath.Join(fixtureDir, name+".zip")
		t.Run(name+"/wrong", func(t *testing.T) {
			dest := t.TempDir()
			_, err := Extract(context.Background(), path, Options{Dest: dest, Password: wrong})
			if !errors.Is(err, ErrWrongPassword) || errors.Is(err, ErrPasswordRequired) {
				t.Fatalf("error = %v, want ErrWrongPassword", err)
			}
			if strings.Contains(err.Error(), wrong) || strings.Contains(err.Error(), fixturePassword) {
				t.Errorf("error contains a password: %v", err)
			}
			assertEmptyDir(t, dest)
		})
		t.Run(name+"/missing", func(t *testing.T) {
			dest := t.TempDir()
			_, err := Extract(context.Background(), path, Options{Dest: dest})
			if !errors.Is(err, ErrPasswordRequired) || errors.Is(err, ErrWrongPassword) {
				t.Fatalf("error = %v, want ErrPasswordRequired", err)
			}
			assertEmptyDir(t, dest)
		})
	}
	t.Run("unneeded-password", func(t *testing.T) {
		dest := t.TempDir()
		if _, err := Extract(context.Background(), filepath.Join(fixtureDir, "zip-deflate.zip"), Options{Dest: dest, Password: wrong}); err != nil {
			t.Fatal(err)
		}
		assertTree(t, dest, want)
	})
}

// TestZIPAESTamper flips one byte of an entry's ciphertext. The authentication
// code must catch it as ErrCorrupt (not a wrong password), and nothing may be
// published.
func TestZIPAESTamper(t *testing.T) {
	b := readFixture(t, "zip-aes-256.zip")
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.UncompressedSize64 < 1000 {
			continue
		}
		off, err := f.DataOffset()
		if err != nil {
			t.Fatal(err)
		}
		bad := append([]byte{}, b...)
		bad[off+16+2+int64(f.CompressedSize64/2)] ^= 0x55 //nolint:gosec // small test fixture; salt (16) + verifier (2), then into the data
		dest := t.TempDir()
		_, err = Extract(context.Background(), writeTemp("t.zip", bad)(t), Options{Dest: dest, Password: fixturePassword})
		if !errors.Is(err, ErrCorrupt) || errors.Is(err, ErrWrongPassword) {
			t.Fatalf("Extract error = %v, want ErrCorrupt only", err)
		}
		assertEmptyDir(t, dest)
		return
	}
	t.Fatal("no entry big enough in the fixture")
}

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
	for _, name := range []string{"zip-method-bzip2.zip", "zip-method-lzma.zip", "zip-method-zstd.zip", "zip-method-xz.zip", "zip-aes-128.zip"} {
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
			_, err := Extract(context.Background(), writeTemp("t.zip", b)(t), Options{Dest: dest, Password: fixturePassword})
			if !errors.Is(err, ErrCorrupt) {
				t.Fatalf("Extract error = %v, want ErrCorrupt", err)
			}
			assertEmptyDir(t, dest)
		})
	}
}
