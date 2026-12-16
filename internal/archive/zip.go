package archive

import (
	"archive/zip"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/klauspost/compress/flate"
)

// zipWorkers is how many entries of one ZIP are copied at once.
const zipWorkers = 4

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
	// The faster inflate of klauspost/compress decodes the same streams.
	zr.RegisterDecompressor(zip.Deflate, func(r io.Reader) io.ReadCloser { return flate.NewReader(r) })

	// Entries are copied several at a time: begin, which decides every name
	// and creates the file, runs one entry after the other in archive order
	// under the sink's lock, the copy and the commit run concurrently. The
	// first failure (by entry order) is the one reported.
	workers := min(zipWorkers, runtime.GOMAXPROCS(0))
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg      sync.WaitGroup
		errMu   sync.Mutex
		failAt  = -1
		failErr error
		sem     = make(chan struct{}, max(workers, 1))
		order   []string // names of the entries, in archive order, as begun
		rank    = map[string]int{}
	)
	fail := func(i int, err error) {
		errMu.Lock()
		defer errMu.Unlock()
		if failAt >= 0 && errors.Is(err, context.Canceled) {
			return // another entry failed first and stopped this one
		}
		if failAt < 0 || i < failAt {
			failAt, failErr = i, err
		}
		cancel()
	}
	failed := func() bool {
		errMu.Lock()
		defer errMu.Unlock()
		return failAt >= 0
	}
	finish := func() error {
		wg.Wait()
		errMu.Lock()
		defer errMu.Unlock()
		if failAt >= 0 {
			return failErr
		}
		// Entries finish in any order; the result lists them in archive order.
		s.locked(func() {
			slices.SortFunc(s.files, func(a, b string) int { return cmp.Compare(rank[a], rank[b]) })
		})
		return nil
	}
	for i, f := range zr.File {
		if err := ctx.Err(); err != nil || failed() {
			break
		}
		mode := f.Mode()
		switch {
		case f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/"):
			s.locked(func() { s.mkdirEntry(f.Name) })
			continue
		case mode&fs.ModeSymlink != 0:
			s.locked(func() {
				s.reject(f.Name, RejectLink, "link entries are not extracted (symlinks, hard links and file references)")
			})
			continue
		case !mode.IsRegular():
			s.locked(func() { s.reject(f.Name, RejectType, "special file entries are not extracted") })
			continue
		}
		sem <- struct{}{} // at most workers files are open at once
		var p *pending
		var err error
		s.locked(func() { p, err = s.begin(f.Name, mode.Perm()&0o111 != 0, f.Modified) })
		if err != nil {
			<-sem
			fail(i, err)
			break
		}
		if p == nil {
			<-sem
			continue
		}
		order = append(order, p.rel)
		rank[p.rel] = len(order)
		p.pack, p.unp = int64(f.CompressedSize64), int64(f.UncompressedSize64) //nolint:gosec // see above
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if err := copyZIPEntry(ctx, p, f); err != nil {
				s.locked(p.abort)
				fail(i, err)
				return
			}
			var cerr error
			s.locked(func() { cerr = p.commit() })
			if cerr != nil {
				fail(i, cerr)
			}
		}()
	}
	if err := finish(); err != nil {
		return err
	}
	return ctx.Err()
}

func copyZIPEntry(ctx context.Context, p *pending, f *zip.File) error {
	rc, err := f.Open()
	if err != nil {
		if errors.Is(err, zip.ErrAlgorithm) {
			return unsupported("ZIP compression method in entry %q", f.Name)
		}
		return corrupt(f.Name, err)
	}
	defer func() { _ = rc.Close() }()
	// Never read more than the header declares (decompression bomb guard).
	want := int64(f.UncompressedSize64) //nolint:gosec // sizes beyond int64 are rejected by the limit below
	lr := &io.LimitedReader{R: rc, N: want + 1}
	rerr, werr := copyPipelined(ctx, lr, want, func(b []byte) error {
		if _, err := p.Write(b); err != nil {
			return fmt.Errorf("archive: write %q: %w", p.rel, err)
		}
		return nil
	})
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case werr != nil:
		return werr
	case rerr != nil:
		return corrupt(f.Name, rerr)
	case lr.N <= 0:
		return corrupt(f.Name, errors.New("entry is larger than its header declares"))
	}
	return nil
}
