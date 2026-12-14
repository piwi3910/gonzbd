package archive

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ulikunitz/xz"
)

var (
	gzipMagic = []byte{0x1f, 0x8b}
	xzMagic   = []byte{0xfd, '7', 'z', 'X', 'Z', 0x00}
)

type tarCompression int

const (
	tarPlain tarCompression = iota
	tarGzip
	tarXZ
)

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
		xr, err := xz.NewReader(cr)
		if err != nil {
			return corrupt("", err)
		}
		src = xr
	}
	tr := tar.NewReader(src)
	buf := make([]byte, zipCopyBuf)
	progress := func() {
		if o.OnProgress != nil && size > 0 {
			o.OnProgress(min(cr.n, size), size)
		}
	}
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
			if first && comp != tarPlain && errors.Is(err, tar.ErrHeader) {
				return unsupported("compressed file that is not a tar archive")
			}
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
