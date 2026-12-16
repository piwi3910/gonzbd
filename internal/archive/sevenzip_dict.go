package archive

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/bodgit/sevenzip"
	"github.com/stangelandcl/ppmd"
	"github.com/ulikunitz/xz/lzma"
)

// The sevenzip library allocates an LZMA or LZMA2 dictionary (and a PPMd model)
// of the size the archive's own header asks for, so a crafted header is a
// memory bomb. These decoders replace the library's for those three methods:
// they check the size against Options.MaxDictMB first and then decode exactly
// as the library does. The limit is process-wide state, guarded by sevenMu,
// which serializes 7z extractions (the extract worker runs one at a time).
var (
	sevenMu    sync.Mutex
	sevenLimit int64 // bytes
	sevenProbe bool  // check only: return a stub instead of allocating
)

// dictLimitError is returned by a decoder whose dictionary exceeds the limit.
type dictLimitError struct {
	method string
	size   uint64
	limit  int64
}

func (e *dictLimitError) Error() string {
	return fmt.Sprintf("%s dictionary of %d MiB is above the limit of %d MiB", e.method, e.size>>20, e.limit>>20)
}

func init() {
	sevenzip.RegisterDecompressor([]byte{0x03, 0x01, 0x01}, newLZMA7z)
	sevenzip.RegisterDecompressor([]byte{0x21}, newLZMA27z)
	sevenzip.RegisterDecompressor([]byte{0x03, 0x04, 0x01}, newPPMd7z)
}

func checkDict(method string, size uint64) error {
	if sevenLimit > 0 && size > uint64(sevenLimit) {
		return &dictLimitError{method, size, sevenLimit}
	}
	return nil
}

// stubReader stands in for a decoder while an archive is only being probed.
type stubReader struct{ c io.Closer }

func (stubReader) Read([]byte) (int, error) { return 0, io.EOF }
func (s stubReader) Close() error           { return s.c.Close() }

type decoder struct {
	c io.Closer
	r io.Reader
}

func (d *decoder) Read(p []byte) (int, error) { return d.r.Read(p) }
func (d *decoder) Close() error               { return d.c.Close() }

func newLZMA7z(p []byte, size uint64, in []io.ReadCloser) (io.ReadCloser, error) {
	if len(in) != 1 {
		return nil, errors.New("lzma: need exactly one reader")
	}
	if len(p) != 5 {
		return nil, errors.New("lzma: invalid properties")
	}
	if err := checkDict("LZMA", uint64(binary.LittleEndian.Uint32(p[1:]))); err != nil {
		return nil, err
	}
	if sevenProbe {
		return stubReader{in[0]}, nil
	}
	h := bytes.NewBuffer(append([]byte(nil), p...))
	_ = binary.Write(h, binary.LittleEndian, size)
	lr, err := lzma.NewReader(multiReader(h, in[0]))
	if err != nil {
		return nil, fmt.Errorf("lzma: error creating reader: %w", err)
	}
	return &decoder{c: in[0], r: lr}, nil
}

func newLZMA27z(p []byte, _ uint64, in []io.ReadCloser) (io.ReadCloser, error) {
	if len(in) != 1 {
		return nil, errors.New("lzma2: need exactly one reader")
	}
	if len(p) != 1 || p[0] > 40 {
		return nil, errors.New("lzma2: invalid properties")
	}
	dict := (2 | (int(p[0]) & 1)) << (p[0]/2 + 11)           // Lzma2Dec.c
	if err := checkDict("LZMA2", uint64(dict)); err != nil { //nolint:gosec // dict is positive
		return nil, err
	}
	if sevenProbe {
		return stubReader{in[0]}, nil
	}
	cfg := lzma.Reader2Config{DictCap: dict}
	if err := cfg.Verify(); err != nil {
		return nil, fmt.Errorf("lzma2: error verifying config: %w", err)
	}
	lr, err := cfg.NewReader2(in[0])
	if err != nil {
		return nil, fmt.Errorf("lzma2: error creating reader: %w", err)
	}
	return &decoder{c: in[0], r: lr}, nil
}

func newPPMd7z(p []byte, size uint64, in []io.ReadCloser) (io.ReadCloser, error) {
	if len(in) != 1 {
		return nil, errors.New("ppmd: need exactly one reader")
	}
	if len(p) != 5 {
		return nil, errors.New("ppmd: invalid properties")
	}
	mem := binary.LittleEndian.Uint32(p[1:])
	if err := checkDict("PPMd", uint64(mem)); err != nil {
		return nil, err
	}
	if sevenProbe {
		return stubReader{in[0]}, nil
	}
	pr, err := ppmd.NewH7zReader(in[0], int(p[0]), int(mem), int(size)) //nolint:gosec // bounded by the check above
	if err != nil {
		return nil, fmt.Errorf("ppmd: error creating reader: %w", err)
	}
	return &decoder{c: in[0], r: &pr}, nil
}

func multiReader(b *bytes.Buffer, rc io.ReadCloser) io.Reader {
	mr := io.MultiReader(b, rc)
	if br, ok := rc.(io.ByteReader); ok {
		return &multiByteReader{b: b, br: br, mr: mr}
	}
	return mr
}

// multiByteReader keeps io.ByteReader on a header-prefixed stream, which the
// LZMA decoder uses to avoid wrapping the input in another buffer.
type multiByteReader struct {
	b  *bytes.Buffer
	br io.ByteReader
	mr io.Reader
}

func (m *multiByteReader) ReadByte() (byte, error) {
	if m.b.Len() > 0 {
		return m.b.ReadByte()
	}
	return m.br.ReadByte()
}

func (m *multiByteReader) Read(p []byte) (int, error) { return m.mr.Read(p) }

// probeDictionaries opens the first file of every compressed stream with the
// decoders in probe mode, so an archive whose header asks for more memory than
// the limit is refused before anything is extracted or allocated.
func probeDictionaries(files []*sevenzip.File) error {
	sevenProbe = true
	defer func() { sevenProbe = false }()
	seen := map[int]bool{}
	for _, f := range files {
		if f.UncompressedSize == 0 || seen[f.Stream] {
			continue
		}
		seen[f.Stream] = true
		// The reader is deliberately not closed: Close would hand the stub
		// decoder to the library's reader pool, where real reads would find it.
		_, err := f.Open()
		var de *dictLimitError
		if errors.As(err, &de) {
			return unsupported("7z %v", de)
		}
	}
	return nil
}
