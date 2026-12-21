package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// StagingPrefix names the temporary directories a cross-filesystem publish
// builds inside the destination parent. They never contain finished output.
const StagingPrefix = ".gonzbd-staging-"

// ErrUnsupportedEntry is returned when the tree to publish holds something
// other than regular files and directories (a symlink, device, socket...).
// Such entries are refused rather than followed or silently dropped.
var ErrUnsupportedEntry = errors.New("storage: cannot publish a tree containing a non-regular file")

// PublishOptions are the test seams of Publish; the zero value is production.
type PublishOptions struct {
	// SameFS decides whether src and destParent share a filesystem.
	// Default: SameFilesystem.
	SameFS func(a, b string) (bool, error)
	// CopyFile copies one regular file and makes it durable. Default: copy,
	// then fsync. Only used on the cross-filesystem path, where up to
	// copyFanout calls run together.
	CopyFile func(ctx context.Context, dst, src string) error
	// SyncFile, when set, replaces the fsync of one file of the output before
	// it is published, and turns the syncfs of many files off (test seam).
	SyncFile func(path string) error
	// Durable, when set, remembers the files that an fsync made durable and
	// that nothing has touched since (the engine records the download files at
	// its checkpoints), so publishing them does not fsync them again. Directory
	// syncs are not affected.
	Durable *DurableSet
	// SyncDir, when set, replaces the fsync of one directory of the output
	// (test seam).
	SyncDir func(path string) error
	// BeforeCommit runs with the final destination once the output is ready
	// and just before the atomic rename that publishes it, so the caller can
	// record where the output is going to appear.
	BeforeCommit func(dest string) error
	// Ownership, when set and returning non-nil, gives the owner and mode to
	// the output before it is published, so it never appears with the wrong
	// ones (GONZBD-153). It is called once per publish, so a changed setting
	// reaches the next job.
	Ownership func() *Ownership
	// OnCrossDevice is called once per publish that copied because the
	// output folder is on another filesystem (GONZBD-159). It must not block.
	OnCrossDevice func()
	// OnOwnership receives what applying the ownership did, including why an
	// owner could not be set.
	OnOwnership func(OwnershipResult)
}

// commitFor is BeforeCommit bound to dest, nil when there is none.
func (o PublishOptions) commitFor(dest string) func() error {
	if o.BeforeCommit == nil {
		return nil
	}
	return func() error { return o.BeforeCommit(dest) }
}

// applyOwnership gives root the configured owner and mode.
func (o PublishOptions) applyOwnership(root string) error {
	if o.Ownership == nil {
		return nil
	}
	own := o.Ownership()
	if own == nil {
		return nil
	}
	res, err := ApplyOwnership(root, *own)
	if err != nil {
		return err
	}
	if o.OnOwnership != nil {
		o.OnOwnership(res)
	}
	return nil
}

// Publish makes the directory src appear as destParent/<name> (or
// "<name> (2)" etc. when that exists) and returns that path.
//
// On one filesystem it is a single os.Rename and copies nothing. Across
// filesystems it copies into destParent/.gonzbd-staging-*, fsyncs, validates
// every file against the source by size and SHA-256, renames the staging
// directory to the final name and fsyncs destParent. Any failure removes the
// staging directory and leaves src and destParent otherwise untouched.
// Publish never deletes src; the caller does that after it returns nil.
func Publish(ctx context.Context, src, destParent, name string, o PublishOptions) (string, error) {
	if o.SameFS == nil {
		o.SameFS = SameFilesystem
	}
	if o.CopyFile == nil {
		o.CopyFile = copyFile
	}
	if fi, err := os.Lstat(src); err != nil {
		return "", fmt.Errorf("storage: publish source: %w", err)
	} else if !fi.IsDir() {
		return "", fmt.Errorf("storage: publish source %s is not a directory", src)
	}
	if err := os.MkdirAll(destParent, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return "", err
	}
	dest, err := FreePath(destParent, name)
	if err != nil {
		return "", err
	}
	same, err := o.SameFS(src, destParent)
	if err != nil {
		return "", err
	}
	if same {
		if err := o.applyOwnership(src); err != nil {
			return "", err
		}
		// Everything the stages wrote reaches the disk before the output is
		// visible, all of it together and not file by file.
		if err := syncAndCommit(ctx, src, o, o.commitFor(dest)); err != nil {
			return "", err
		}
		if err := os.Rename(src, dest); err != nil {
			return "", err
		}
		_ = syncDir(destParent)
		return dest, nil
	}
	if err := crossFS(ctx, src, destParent, dest, o); err != nil {
		return "", err
	}
	if o.OnCrossDevice != nil {
		o.OnCrossDevice()
	}
	return dest, nil
}

func crossFS(ctx context.Context, src, destParent, dest string, o PublishOptions) (err error) {
	staging, err := os.MkdirTemp(destParent, StagingPrefix+"*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(staging)
		}
	}()
	if err := os.Chmod(staging, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return err
	}
	if err := copyTree(ctx, src, staging, o.CopyFile); err != nil {
		return err
	}
	if err := verifyTree(ctx, src, staging); err != nil {
		return err
	}
	if err := o.applyOwnership(staging); err != nil {
		return err
	}
	if err := syncAndCommit(ctx, staging, o, o.commitFor(dest)); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(staging, dest); err != nil {
		return err
	}
	// The output is published and cannot be rolled back, so a failing
	// directory sync (some filesystems reject it) is not an error.
	_ = syncDir(destParent)
	return nil
}

// copyFanout bounds the file copies of one cross-filesystem publish that run
// together. Each copy ends in an fsync; on a file system where that is a log
// commit (ZFS without a separate log device) fsyncs in flight together share
// the commit, while one after the other each pays for its own.
const copyFanout = 8

// copyTree makes the directories of src in dst in walk order, then copies its
// regular files copyFanout at a time.
func copyTree(ctx context.Context, src, dst string, cp func(context.Context, string, string) error) error {
	type pair struct{ to, from string }
	var files []pair
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			if rel == "." {
				return nil
			}
			return os.Mkdir(target, 0o755) //nolint:gosec // output must be readable by other tools
		case d.Type().IsRegular():
			files = append(files, pair{target, p})
			return nil
		}
		return fmt.Errorf("%w: %s", ErrUnsupportedEntry, p)
	})
	if err != nil {
		return err
	}
	gctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		first error
		next  atomic.Int64
	)
	for range min(copyFanout, len(files)) {
		wg.Go(func() {
			for gctx.Err() == nil {
				i := int(next.Add(1)) - 1
				if i >= len(files) {
					return
				}
				if err := cp(gctx, files[i].to, files[i].from); err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
					cancel()
					return
				}
			}
		})
	}
	wg.Wait()
	if first != nil {
		return first
	}
	return ctx.Err()
}

// verifyTree checks dst holds exactly the files of src with identical size
// and SHA-256. It reads both trees back from disk, so it also catches a
// short or corrupted copy.
func verifyTree(ctx context.Context, src, dst string) error {
	seen := map[string]bool{}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		seen[rel] = true
		a, err := fileDigest(p)
		if err != nil {
			return err
		}
		b, err := fileDigest(filepath.Join(dst, rel))
		if err != nil {
			return fmt.Errorf("validate %s: %w", rel, err)
		}
		if a.size != b.size || !bytes.Equal(a.sum, b.sum) {
			return fmt.Errorf("validate %s: copy differs from the source (%d vs %d bytes)", rel, b.size, a.size)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return filepath.WalkDir(dst, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		if rel, _ := filepath.Rel(dst, p); !seen[rel] {
			return fmt.Errorf("validate: unexpected file %s in the copy", rel)
		}
		return nil
	})
}

type digest struct {
	size int64
	sum  []byte
}

func fileDigest(path string) (digest, error) {
	f, err := os.Open(path) //nolint:gosec // path comes from walking a tree we own
	if err != nil {
		return digest{}, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return digest{size: n, sum: h.Sum(nil)}, err
}

func copyFile(ctx context.Context, dst, src string) error {
	in, err := os.Open(src) //nolint:gosec // path comes from walking a tree we own
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // output must be readable by other tools
	if err != nil {
		return err
	}
	buf := make([]byte, 1<<20)
	for {
		if err = ctx.Err(); err != nil {
			break
		}
		var n int
		n, err = in.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				err = werr
				break
			}
		}
		if err != nil {
			break
		}
	}
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(dst, fi.Mode().Perm()|0o444) //nolint:gosec // output must be readable by other tools
	}
	return err
}

func syncDir(p string) error {
	d, err := os.Open(p) //nolint:gosec // directory we created or validated
	if err != nil {
		return err
	}
	err = d.Sync()
	if cerr := d.Close(); err == nil {
		err = cerr
	}
	return err
}

// CleanStaging removes staging directories left in destParent by a crash
// during a cross-filesystem publish. Only plain directories whose name starts
// with StagingPrefix are touched.
func CleanStaging(destParent string) error {
	ents, err := os.ReadDir(destParent)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range ents {
		if e.IsDir() && e.Type()&fs.ModeSymlink == 0 && strings.HasPrefix(e.Name(), StagingPrefix) {
			errs = append(errs, os.RemoveAll(filepath.Join(destParent, e.Name())))
		}
	}
	return errors.Join(errs...)
}

// TreeSize returns the total bytes of the regular files under dir.
func TreeSize(dir string) (int64, error) {
	var n int64
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		n += fi.Size()
		return nil
	})
	return n, err
}

// SafeName reduces s to one path element that is safe to create under the
// completed directory; fallback is used when nothing usable remains.
func SafeName(s, fallback string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r < 0x20 || r == 0x7f, r == '/', r == '\\', r == ':', r == '*', r == '?', r == '"', r == '<', r == '>', r == '|':
			return '_'
		}
		return r
	}, s)
	s = strings.Trim(strings.TrimSpace(s), ".")
	s = strings.TrimSpace(s)
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "")
	}
	if s == "" {
		return fallback
	}
	return s
}

// FreePath returns dir/name, or dir/name (2), (3)... if that exists.
func FreePath(dir, name string) (string, error) {
	for i := 1; ; i++ {
		p := filepath.Join(dir, name)
		if i > 1 {
			p = filepath.Join(dir, fmt.Sprintf("%s (%d)", name, i))
		}
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			return p, nil
		} else if err != nil {
			return "", err
		}
		if i > 10000 {
			return "", errors.New("no free output name")
		}
	}
}
