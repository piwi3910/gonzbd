package storage

import (
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// durableMargin is how much older than the moment it is looked at a file's
// modification time must be for an fsync to count as covering the file's
// later contents. A write after that moment is stamped with a later time (file
// systems stamp with a clock that lags by a few milliseconds at most), so it
// cannot leave the timestamp the fsync saw unchanged.
const durableMargin = 100 * time.Millisecond

// durableMax bounds the set; a job that never publishes leaves its entries
// behind, so a set that grows past it is dropped (the files are fsynced again
// at publish, which is only slower).
const durableMax = 1 << 16

// DurableSet remembers files that an fsync already made durable and that
// nothing has touched since, so the publish step does not fsync them a second
// time. It is in memory only: after a restart nothing is remembered and every
// file is fsynced at publish, as before.
//
// An entry is the file's identity (device and inode, which hard links share)
// with its size, modification time, mode and owner, taken right before the
// fsync and recorded only if they are the same right after it. A file counts as
// durable at publish only if all of them still match. A nil *DurableSet
// remembers nothing.
type DurableSet struct {
	mu sync.Mutex
	m  map[fileKey]fileStamp
}

// NewDurableSet returns an empty set.
func NewDurableSet() *DurableSet { return &DurableSet{m: map[fileKey]fileStamp{}} }

type fileKey struct{ dev, ino uint64 }

type fileStamp struct {
	size     int64
	mtime    int64 // ns
	mode     uint32
	uid, gid uint32
}

// Observation is what Observe saw of a file before its fsync.
type Observation struct {
	ok  bool
	key fileKey
	st  fileStamp
}

// Observe stamps f just before it is fsynced. The result is unusable (Commit
// records nothing) for a file that was modified within durableMargin: its next
// write could carry the same timestamp.
func (d *DurableSet) Observe(f *os.File) Observation {
	if d == nil || f == nil {
		return Observation{}
	}
	fi, err := f.Stat()
	if err != nil {
		return Observation{}
	}
	return observe(fi, time.Now())
}

func observe(fi fs.FileInfo, now time.Time) Observation {
	if !fi.Mode().IsRegular() || now.Sub(fi.ModTime()) < durableMargin {
		return Observation{}
	}
	key, st, ok := stampOf(fi)
	return Observation{ok: ok, key: key, st: st}
}

// Commit records f as durable if the fsync that followed Observe succeeded and
// the file still carries the stamp that Observe took, which means no write
// landed in between. The caller makes the same proof for writers it knows
// about (the engine counts its own writes) before it calls Commit.
func (d *DurableSet) Commit(f *os.File, o Observation) {
	if d == nil || !o.ok || f == nil {
		return
	}
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return
	}
	key, st, ok := stampOf(fi)
	if !ok || key != o.key || st != o.st {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.m) >= durableMax {
		clear(d.m)
	}
	d.m[key] = st
}

// take reports whether fi is a file whose content, size, mode and owner are
// the ones an fsync made durable, and forgets it either way: a file is
// published once.
func (d *DurableSet) take(fi fs.FileInfo) bool {
	if d == nil {
		return false
	}
	key, st, ok := stampOf(fi)
	if !ok {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	got, found := d.m[key]
	delete(d.m, key)
	return found && got == st
}

// Len is the number of files remembered.
func (d *DurableSet) Len() int {
	if d == nil {
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.m)
}

// ForgetTree drops every file below root from the set, so publishing it fsyncs
// each one again. A stage that rewrites files of a job (the PAR2 repair) calls
// it for the job's folder: the stamp already tells a changed file apart, this
// is for the change that could land in the same timestamp tick as the write
// the fsync covered.
func (d *DurableSet) ForgetTree(root string) {
	if d == nil {
		return
	}
	_ = filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return nil
		}
		if fi, err := e.Info(); err == nil {
			if key, _, ok := stampOf(fi); ok {
				d.mu.Lock()
				delete(d.m, key)
				d.mu.Unlock()
			}
		}
		return nil
	})
}
