package storage

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

// syncFanout bounds the fsyncs of one stage's output that are in flight
// together. On a file system whose fsync is a log commit (ZFS without a
// separate log device, a network share) fsyncs in flight together share the
// commit, while one after the other each pays for its own.
const syncFanout = 16

// syncfsMinFiles is the number of files from which one syncfs of their file
// system replaces the fsync of each: below it every fsync goes out in the
// first wave; above it the files need several waves.
const syncfsMinFiles = syncFanout

// SyncTree makes every file below root, and the directories that hold them,
// durable. Publish calls it before the rename that makes the output visible,
// so a published output is never one the disk can still lose: files are
// written through the page cache by the stages and synced here, all together.
// Many files take one syncfs (which covers the directories too) and fall back
// to the fsyncs when it fails; fewer files, and any run with a SyncFile hook,
// are fsynced concurrently, then each directory once. Files that PublishOptions.
// Durable vouches for are not fsynced again; the directories always are.
func SyncTree(ctx context.Context, root string, o PublishOptions) error {
	dirs, err := syncTreeFiles(ctx, root, o)
	if err != nil || dirs == nil {
		return err
	}
	return dirs()
}

// syncTreeFiles is the first half of SyncTree: it makes the files durable and
// returns what is left, the fsync of the directories (nil when one syncfs
// covered them). Publish runs that part next to the destination record, which
// it does not depend on.
func syncTreeFiles(ctx context.Context, root string, o PublishOptions) (func() error, error) {
	var files, dirs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			dirs = append(dirs, p)
		case d.Type().IsRegular():
			// A file that an earlier fsync made durable, and that nothing has
			// touched since, needs no second one; its directory still does.
			if o.Durable != nil {
				if fi, err := d.Info(); err == nil && o.Durable.take(fi) {
					return nil
				}
			}
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	whole, err := syncFiles(ctx, files, o)
	if err != nil || whole {
		return nil, err
	}
	return func() error { return syncDirs(dirs, o) }, nil
}

// syncAndCommit makes the tree below root durable and runs commit (the
// destination record of the publish; nil is none), which both have to be done
// before the rename. The files are synced first, as before: the record never
// names an output whose files are not on disk. The fsync of the directories
// and the commit do not depend on each other, so they run together: on a file
// system whose fsync is a log commit they would otherwise queue one behind the
// other. Both are waited for, and the first error wins, so a failure of either
// leaves the rename undone.
func syncAndCommit(ctx context.Context, root string, o PublishOptions, commit func() error) error {
	dirs, err := syncTreeFiles(ctx, root, o)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var derr error
	var wg sync.WaitGroup
	if dirs != nil {
		wg.Go(func() { derr = dirs() })
	}
	var cerr error
	if commit != nil {
		cerr = commit()
	}
	wg.Wait()
	if derr != nil {
		return derr
	}
	return cerr
}

// syncFiles makes files durable; whole says one syncfs did it, directories
// included.
func syncFiles(ctx context.Context, files []string, o PublishOptions) (whole bool, err error) {
	if len(files) == 0 {
		return false, nil
	}
	if o.SyncFile == nil && len(files) >= syncfsMinFiles && syncWholeFS(files[0]) {
		return true, nil
	}
	return false, fanOut(ctx, files, func(p string) error { return o.syncFile(p) })
}

func syncWholeFS(path string) bool {
	f, err := os.Open(path) //nolint:gosec // a file of the tree being published
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	return syncFilesystem(f) == nil
}

// syncDirs fsyncs each directory once. A file system that refuses a directory
// sync is not an error: the rename that follows is still atomic.
func syncDirs(dirs []string, o PublishOptions) error {
	return fanOut(context.Background(), dirs, func(p string) error {
		if o.SyncDir != nil {
			return o.SyncDir(p)
		}
		_ = syncDir(p)
		return nil
	})
}

func (o PublishOptions) syncFile(p string) error {
	if o.SyncFile != nil {
		return o.SyncFile(p)
	}
	f, err := os.Open(p) //nolint:gosec // a file of the tree being published
	if err != nil {
		return err
	}
	err = f.Sync()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// fanOut runs fn over items, syncFanout at a time, and returns the first error.
func fanOut(ctx context.Context, items []string, fn func(string) error) error {
	if len(items) == 1 {
		return fn(items[0])
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		first error
		next  atomic.Int64
	)
	for range min(syncFanout, len(items)) {
		wg.Go(func() {
			for ctx.Err() == nil {
				i := int(next.Add(1)) - 1
				mu.Lock()
				stop := first != nil
				mu.Unlock()
				if i >= len(items) || stop {
					return
				}
				if err := fn(items[i]); err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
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
