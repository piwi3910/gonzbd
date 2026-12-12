package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const zipCopyBuf = 256 << 10

func extractZIP(ctx context.Context, path string, s *sink) error {
	base := strings.TrimSuffix(path, filepath.Ext(path))
	for _, ext := range []string{".z01", ".Z01"} {
		if _, err := os.Stat(base + ext); err == nil {
			return unsupported("split (multi-part) ZIP archives")
		}
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		if errors.Is(err, zip.ErrAlgorithm) {
			return unsupported("ZIP compression method")
		}
		return corrupt("", err)
	}
	defer func() { _ = zr.Close() }()

	// Refuse the whole archive before writing anything if it needs a feature
	// we do not implement.
	for _, f := range zr.File {
		if f.Flags&0x1 != 0 {
			return unsupported("encrypted ZIP entries (ZipCrypto and AES); entry %q", f.Name)
		}
		if f.Method != zip.Store && f.Method != zip.Deflate {
			return unsupported("ZIP compression method %d in entry %q (only stored and deflate)", f.Method, f.Name)
		}
	}

	for _, f := range zr.File {
		s.total += int64(f.CompressedSize64) //nolint:gosec // a size beyond int64 fails the entry's own checks
	}
	buf := make([]byte, zipCopyBuf)
	for _, f := range zr.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		mode := f.Mode()
		switch {
		case f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/"):
			s.mkdirEntry(f.Name)
			continue
		case mode&fs.ModeSymlink != 0:
			s.reject(f.Name, RejectLink, "link entries are not extracted (symlinks, hard links and file references)")
			continue
		case !mode.IsRegular():
			s.reject(f.Name, RejectType, "special file entries are not extracted")
			continue
		}
		p, err := s.begin(f.Name, mode.Perm()&0o111 != 0, f.Modified)
		if err != nil {
			return err
		}
		if p == nil {
			continue
		}
		p.pack, p.unp = int64(f.CompressedSize64), int64(f.UncompressedSize64) //nolint:gosec // see above
		if err := copyZIPEntry(ctx, p, f, buf); err != nil {
			p.abort()
			return err
		}
		if err := p.commit(); err != nil {
			return err
		}
	}
	return nil
}

func copyZIPEntry(ctx context.Context, p *pending, f *zip.File, buf []byte) error {
	rc, err := f.Open()
	if err != nil {
		if errors.Is(err, zip.ErrAlgorithm) {
			return unsupported("ZIP compression method in entry %q", f.Name)
		}
		return corrupt(f.Name, err)
	}
	defer func() { _ = rc.Close() }()
	// Never read more than the header declares (decompression bomb guard).
	lr := &io.LimitedReader{R: rc, N: int64(f.UncompressedSize64) + 1} //nolint:gosec // sizes beyond int64 are rejected by the limit below
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, rerr := lr.Read(buf)
		if n > 0 {
			if lr.N <= 0 {
				return corrupt(f.Name, errors.New("entry is larger than its header declares"))
			}
			if _, werr := p.Write(buf[:n]); werr != nil {
				return fmt.Errorf("archive: write %q: %w", p.rel, werr)
			}
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return corrupt(f.Name, rerr)
		}
	}
}
