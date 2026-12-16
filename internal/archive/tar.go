package archive

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

var (
	gzipMagic  = []byte{0x1f, 0x8b}
	xzMagic    = []byte{0xfd, '7', 'z', 'X', 'Z', 0x00}
	bzip2Magic = []byte("BZh")
	zstdMagic  = []byte{0x28, 0xb5, 0x2f, 0xfd}
)

type tarCompression int

const (
	tarPlain tarCompression = iota
	tarGzip
	tarXZ
	tarBzip2
	tarZstd
)

// compressedExts are the extensions of a single compressed file, longest
// first, mapped to what is left of the name once the extension is removed.
var compressedExts = []string{".gz", ".xz", ".bz2", ".zst", ".tgz", ".txz", ".tbz2", ".tzst", ".tbz", ".tzs"}

// decompressedName is the name a compressed file that is not a tar gets: the
// archive's own name without its compression extension. The name inside the
// compressed stream is never used, it comes from the sender.
func decompressedName(path string) string {
	base := filepath.Base(path)
	l := strings.ToLower(base)
	for _, ext := range compressedExts {
		if strings.HasSuffix(l, ext) && len(base) > len(ext) {
			return base[:len(base)-len(ext)]
		}
	}
	return base + ".out"
}

// claimsTar reports whether the file's name says it holds a tar archive.
func claimsTar(path string) bool {
	l := strings.ToLower(path)
	for _, ext := range []string{".tar.gz", ".tar.xz", ".tar.bz2", ".tar.zst", ".tgz", ".txz", ".tbz2", ".tbz", ".tzst"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

// isTarHeader reports whether b (at least 512 bytes) starts with a tar header:
// the ustar magic, or a v7 header whose checksum field matches.
func isTarHeader(b []byte) bool {
	if len(b) < 512 {
		return false
	}
	if bytes.HasPrefix(b[257:], []byte("ustar")) {
		return true
	}
	field := strings.Trim(string(b[148:156]), " \x00")
	want, err := strconv.ParseUint(field, 8, 32)
	if err != nil {
		return false
	}
	var sum uint64
	for i, c := range b[:512] {
		if i >= 148 && i < 156 {
			c = ' '
		}
		sum += uint64(c)
	}
	return sum == want
}

// countingReader counts the bytes read from the archive file, the progress of
// a compressed tar.
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.n += int64(n)
	return n, err
}

func extractTar(ctx context.Context, path string, comp tarCompression, o *Options, s *sink) error {
	f, err := os.Open(path) //nolint:gosec // the archive path is chosen by the caller
	if err != nil {
		return fmt.Errorf("archive: %w", err)
	}
	defer func() { _ = f.Close() }()
	var size int64
	if st, err := f.Stat(); err == nil {
		size = st.Size()
	}
	cr := &countingReader{r: f}
	var src io.Reader = cr
	switch comp {
	case tarGzip:
		gz, err := gzip.NewReader(cr)
		if err != nil {
			return corrupt("", err)
		}
		defer func() { _ = gz.Close() }()
		src = gz
	case tarXZ:
		xr, err := xz.ReaderConfig{DictCap: dictLimit(o)}.NewReader(cr)
		if err != nil {
			return corrupt("", err)
		}
		src = xr
	case tarBzip2:
		src = bzip2.NewReader(cr)
	case tarZstd:
		zr, err := zstd.NewReader(cr, zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true),
			zstd.WithDecoderMaxWindow(uint64(dictLimit(o))), zstd.WithDecoderMaxMemory(uint64(dictLimit(o)))) //nolint:gosec // positive by construction
		if err != nil {
			return corrupt("", err)
		}
		defer zr.Close()
		src = zr
	}
	progress := func() {
		if o.OnProgress != nil && size > 0 {
			o.OnProgress(min(cr.n, size), size)
		}
	}
	if comp != tarPlain {
		// Whether the stream holds a tar is decided from its first block; a
		// compressed file that is not a tar is written out as one file.
		br := bufio.NewReaderSize(src, 64<<10)
		head, err := br.Peek(512)
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			return corrupt("", err)
		}
		if !isTarHeader(head) {
			if claimsTar(path) {
				return unsupported("compressed file that is not a tar archive, although its name says it is one")
			}
			return extractSingle(ctx, path, br, o, s, progress)
		}
		src = br
	}
	tr := tar.NewReader(src)
	buf := make([]byte, 256<<10)
	first := true
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			if first {
				return corrupt("", errors.New("the tar archive has no entries"))
			}
			return nil
		}
		if err != nil {
			return corrupt("", err)
		}
		first = false
		switch h.Typeflag {
		case tar.TypeDir:
			if strings.Trim(h.Name, "./") == "" {
				continue // the archive's own root ("./"), made by `tar -C dir .`
			}
			s.mkdirEntry(h.Name)
			continue
		case tar.TypeSymlink, tar.TypeLink:
			s.reject(h.Name, RejectLink, "link entries are not extracted (symlinks, hard links and file references)")
			continue
		case tar.TypeReg, tar.TypeGNUSparse:
		case tar.TypeChar, tar.TypeBlock, tar.TypeFifo:
			s.reject(h.Name, RejectType, "special file entries are not extracted")
			continue
		default:
			s.reject(h.Name, RejectType, fmt.Sprintf("tar entry type %q is not extracted", string(h.Typeflag)))
			continue
		}
		p, err := s.begin(h.Name, h.FileInfo().Mode().Perm()&0o111 != 0, h.ModTime)
		if err != nil {
			return err
		}
		if p == nil {
			continue
		}
		if err := copyTarEntry(ctx, p, tr, h.Name, buf, progress); err != nil {
			p.abort()
			return err
		}
		if err := p.commit(); err != nil {
			return err
		}
		progress()
	}
}

func copyTarEntry(ctx context.Context, p *pending, tr *tar.Reader, name string, buf []byte, progress func()) error {
	return copyTarEntryFrom(ctx, p, tr, name, buf, progress)
}

func copyTarEntryFrom(ctx context.Context, p *pending, tr io.Reader, name string, buf []byte, progress func()) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, rerr := tr.Read(buf)
		if n > 0 {
			if _, werr := p.Write(buf[:n]); werr != nil {
				return fmt.Errorf("archive: write %q: %w", p.rel, werr)
			}
			progress()
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return corrupt(name, rerr)
		}
	}
}

// extractSingle writes the decompressed stream of a compressed file that is
// not a tar as one file named after the archive.
func extractSingle(ctx context.Context, path string, src io.Reader, o *Options, s *sink, progress func()) error {
	name := decompressedName(path)
	p, err := s.begin(name, false, time.Time{})
	if err != nil {
		return err
	}
	if p == nil {
		return nil
	}
	buf := make([]byte, 256<<10)
	if err := copyTarEntryFrom(ctx, p, src, name, buf, progress); err != nil {
		p.abort()
		return err
	}
	if err := p.commit(); err != nil {
		return err
	}
	progress()
	return nil
}

// dictLimit is Options.MaxDictMB in bytes (default 1024 MiB), bounded to int.
func dictLimit(o *Options) int {
	mb := o.MaxDictMB
	if mb <= 0 {
		mb = 1024
	}
	return min(mb, 2047) << 20
}
