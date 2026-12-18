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

	"github.com/klauspost/compress/flate"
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
	zipAES   = 99 // WinZip AES: the real method is in the 0x9901 extra field
)

// zipOpts carries what opening an entry needs besides the entry itself.
type zipOpts struct {
	password string
	// dictBytes bounds the memory of a decoder's window (MaxDictMB).
	dictBytes int64
	// noPeek leaves the password check of an encrypted entry to the moment the
	// entry is opened: checkZIPEntries would read the data of every entry up
	// front, which a set that is still downloading cannot give.
	noPeek bool
}

func newZipOpts(o *Options) zipOpts {
	mb := o.MaxDictMB
	if mb <= 0 {
		mb = 1024
	}
	return zipOpts{password: o.Password, dictBytes: int64(mb) << 20}
}

// plain reports whether f is stored or deflated and not encrypted: those go
// through archive/zip's own reader, which is the path for nearly every ZIP.
func plainZIPEntry(f *zip.File) bool {
	return f.Flags&0x1 == 0 && (f.Method == zip.Store || f.Method == zip.Deflate)
}

// zipMethod returns the compression method an entry uses once any encryption
// is removed.
func zipMethod(f *zip.File) (method uint16, aes *zipAESInfo, err error) {
	if f.Method != zipAES {
		return f.Method, nil, nil
	}
	a, err := parseZipAES(f.Extra)
	if err != nil {
		return 0, nil, err
	}
	return a.method, a, nil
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
// compression method we do not read, needs a password that was not given, or
// whose password does not match the first bytes of an encrypted entry.
func checkZIPEntries(files []*zip.File, zo zipOpts) error {
	for _, f := range files {
		if f.FileInfo().IsDir() {
			continue
		}
		m, aes, err := zipMethod(f)
		if err != nil {
			return unsupported("ZIP entry %q: %v", f.Name, err)
		}
		if !zipMethodSupported(m) {
			return unsupported("ZIP compression %s (%d) in entry %q", zipMethodName(m), m, f.Name)
		}
		if f.Flags&0x40 != 0 {
			return unsupported("ZIP strong encryption (PKWARE) in entry %q", f.Name)
		}
		if f.Flags&0x1 == 0 {
			continue
		}
		if zo.password == "" {
			return fmt.Errorf("%w: the ZIP archive is encrypted", ErrPasswordRequired)
		}
		if f.UncompressedSize64 == 0 && f.CompressedSize64 <= 12 {
			continue // an empty entry has no data to check a password against
		}
		if zo.noPeek {
			continue
		}
		raw, err := f.OpenRaw()
		if err != nil {
			return corrupt(f.Name, err)
		}
		if _, err := decryptZIP(f, raw, aes, zo.password); err != nil {
			return err
		}
	}
	return nil
}

// openZIPEntry returns a reader of the entry's uncompressed bytes. Plain
// stored and deflated entries use archive/zip directly.
func openZIPEntry(f *zip.File, zo zipOpts) (io.ReadCloser, error) {
	if plainZIPEntry(f) {
		rc, err := f.Open()
		if err != nil {
			return nil, corrupt(f.Name, err)
		}
		return rc, nil
	}
	method, aes, err := zipMethod(f)
	if err != nil {
		return nil, unsupported("ZIP entry %q: %v", f.Name, err)
	}
	raw, err := f.OpenRaw()
	if err != nil {
		return nil, corrupt(f.Name, err)
	}
	src := raw
	var dec *zipDecrypt
	if f.Flags&0x1 != 0 {
		if zo.password == "" {
			return nil, fmt.Errorf("%w: the ZIP archive is encrypted", ErrPasswordRequired)
		}
		dec, err = decryptZIP(f, raw, aes, zo.password)
		if err != nil {
			return nil, err
		}
		src = dec
	}
	data, closer, err := zipDecompress(method, f, src, zo)
	if err != nil {
		return nil, err
	}
	// AE-2 entries carry no CRC (the authentication code covers the data).
	check := aes == nil || aes.version == 1
	var want uint32
	if check {
		want = f.CRC32
	}
	return &zipEntryReader{r: data, closer: closer, dec: dec, name: f.Name, h: crc32.NewIEEE(), want: want, check: check, size: int64(f.UncompressedSize64)}, nil //nolint:gosec // a size beyond int64 fails the length checks
}

func zipDecompress(method uint16, f *zip.File, src io.Reader, zo zipOpts) (io.Reader, func() error, error) {
	switch method {
	case zip.Store:
		return src, nil, nil
	case zip.Deflate:
		fr := flate.NewReader(src)
		return fr, fr.Close, nil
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

// zipEntryReader checks the entry's CRC-32 at its end (and the AES
// authentication code, when the entry has one) and reports a damaged stream
// as ErrCorrupt. After a wrong ZipCrypto password the stream is garbage, so
// the error then matches ErrWrongPassword too.
type zipEntryReader struct {
	r      io.Reader
	closer func() error
	dec    *zipDecrypt
	name   string
	h      hash.Hash32
	want   uint32
	check  bool
	size   int64
	n      int64
}

func (e *zipEntryReader) Read(p []byte) (int, error) {
	n, err := e.r.Read(p)
	if n > 0 {
		e.n += int64(n)
		if e.check {
			_, _ = e.h.Write(p[:n])
		}
	}
	switch {
	case err == nil:
		return n, nil
	case errors.Is(err, io.EOF):
		if e.dec != nil {
			if aerr := e.dec.finish(); aerr != nil {
				return n, aerr
			}
		}
		if e.n != e.size {
			return n, e.garbled(errors.New("entry is shorter than its header declares"))
		}
		if e.check && e.h.Sum32() != e.want {
			return n, e.garbled(zip.ErrChecksum)
		}
		return n, io.EOF
	}
	return n, e.garbled(err)
}

// garbled wraps a stream failure. For ZipCrypto, whose password check is one
// byte, it is probably a wrong password.
func (e *zipEntryReader) garbled(cause error) error {
	err := corrupt(e.name, cause)
	if e.dec != nil && e.dec.cryptoKind == zipCrypto {
		return fmt.Errorf("%w: %w", ErrWrongPassword, err)
	}
	return err
}

func (e *zipEntryReader) Close() error {
	if e.closer != nil {
		return e.closer()
	}
	return nil
}
