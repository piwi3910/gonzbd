package archive

import (
	"archive/zip"
	"bytes"
	"compress/bzip2"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
	"github.com/ulikunitz/xz/lzma"
)

// ZIP compression methods beyond stored and deflate (APPNOTE 4.4.5).
const (
	zipBzip2 = 12
	zipLZMA  = 14
	zipZstd  = 93
	zipXZ    = 95
)

// zipOpts carries what opening an entry needs besides the entry itself.
type zipOpts struct {
	// dictBytes bounds the memory of a decoder's window (MaxDictMB).
	dictBytes int64
}

func newZipOpts(o *Options) zipOpts {
	mb := o.MaxDictMB
	if mb <= 0 {
		mb = 1024
	}
	return zipOpts{dictBytes: int64(mb) << 20}
}

func zipMethodSupported(m uint16) bool {
	switch m {
	case zip.Store, zip.Deflate, zipBzip2, zipLZMA, zipZstd, zipXZ:
		return true
	}
	return false
}

func zipMethodName(m uint16) string {
	switch m {
	case 1:
		return "shrink"
	case 6:
		return "implode"
	case 9:
		return "Deflate64"
	case 10:
		return "PKWARE DCL implode"
	case 98:
		return "PPMd"
	}
	return fmt.Sprintf("method %d", m)
}

// checkZIPEntries refuses, before anything is written, an archive that uses a
// compression method we do not read or an encrypted entry.
func checkZIPEntries(files []*zip.File) error {
	for _, f := range files {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.Flags&0x1 != 0 {
			return unsupported("encrypted ZIP entries (ZipCrypto and AES); entry %q", f.Name)
		}
		if !zipMethodSupported(f.Method) {
			return unsupported("ZIP compression %s (%d) in entry %q", zipMethodName(f.Method), f.Method, f.Name)
		}
	}
	return nil
}

// openZIPEntry returns a reader of the entry's uncompressed bytes. Stored and
// deflated entries use archive/zip directly (the caller registered the faster
// deflate); the other methods are read from the entry's raw bytes and checked
// against its CRC-32 here.
func openZIPEntry(f *zip.File, zo zipOpts) (io.ReadCloser, error) {
	if f.Method == zip.Store || f.Method == zip.Deflate {
		rc, err := f.Open()
		if err != nil {
			return nil, corrupt(f.Name, err)
		}
		return rc, nil
	}
	raw, err := f.OpenRaw()
	if err != nil {
		return nil, corrupt(f.Name, err)
	}
	data, closer, err := zipDecompress(f.Method, f, raw, zo)
	if err != nil {
		return nil, err
	}
	return &zipEntryReader{r: data, closer: closer, name: f.Name, h: crc32.NewIEEE(), want: f.CRC32, size: int64(f.UncompressedSize64)}, nil //nolint:gosec // a size beyond int64 fails the length checks
}

func zipDecompress(method uint16, f *zip.File, src io.Reader, zo zipOpts) (io.Reader, func() error, error) {
	switch method {
	case zipBzip2:
		return bzip2.NewReader(src), nil, nil
	case zipXZ:
		xr, err := xz.ReaderConfig{DictCap: int(min(zo.dictBytes, 1<<31-1)), SingleStream: true}.NewReader(src)
		if err != nil {
			return nil, nil, corrupt(f.Name, err)
		}
		return xr, nil, nil
	case zipZstd:
		zr, err := zstd.NewReader(src, zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true),
			zstd.WithDecoderMaxWindow(uint64(zo.dictBytes)), zstd.WithDecoderMaxMemory(uint64(zo.dictBytes))) //nolint:gosec // positive by construction
		if err != nil {
			return nil, nil, corrupt(f.Name, err)
		}
		return zr, func() error { zr.Close(); return nil }, nil
	case zipLZMA:
		// 2 bytes version, 2 bytes properties size (5), the properties, then
		// the raw LZMA stream.
		var hdr [4]byte
		if _, err := io.ReadFull(src, hdr[:]); err != nil {
			return nil, nil, corrupt(f.Name, err)
		}
		if binary.LittleEndian.Uint16(hdr[2:]) != 5 {
			return nil, nil, corrupt(f.Name, errors.New("unexpected LZMA properties size"))
		}
		var props [5]byte
		if _, err := io.ReadFull(src, props[:]); err != nil {
			return nil, nil, corrupt(f.Name, err)
		}
		if dict := int64(binary.LittleEndian.Uint32(props[1:])); dict > zo.dictBytes {
			return nil, nil, unsupported("ZIP entry %q: LZMA dictionary of %d MiB is above the limit of %d MiB", f.Name, dict>>20, zo.dictBytes>>20)
		}
		h := make([]byte, 13)
		copy(h, props[:])
		binary.LittleEndian.PutUint64(h[5:], f.UncompressedSize64)
		lr, err := lzma.NewReader(io.MultiReader(bytes.NewReader(h), src))
		if err != nil {
			return nil, nil, corrupt(f.Name, err)
		}
		return lr, nil, nil
	}
	return nil, nil, unsupported("ZIP compression %s (%d) in entry %q", zipMethodName(method), method, f.Name)
}

// zipEntryReader checks the entry's length and CRC-32 at its end and reports a
// damaged stream as ErrCorrupt.
type zipEntryReader struct {
	r      io.Reader
	closer func() error
	name   string
	h      hash.Hash32
	want   uint32
	size   int64
	n      int64
}

func (e *zipEntryReader) Read(p []byte) (int, error) {
	n, err := e.r.Read(p)
	if n > 0 {
		e.n += int64(n)
		_, _ = e.h.Write(p[:n])
	}
	switch {
	case err == nil:
		return n, nil
	case errors.Is(err, io.EOF):
		if e.n != e.size {
			return n, corrupt(e.name, errors.New("entry is shorter than its header declares"))
		}
		if e.h.Sum32() != e.want {
			return n, corrupt(e.name, zip.ErrChecksum)
		}
		return n, io.EOF
	}
	return n, corrupt(e.name, err)
}

func (e *zipEntryReader) Close() error {
	if e.closer != nil {
		return e.closer()
	}
	return nil
}
