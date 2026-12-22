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

// ObserveOwned is Observe for a file whose only writer the caller controls and
// has stopped for the length of the fsync: it skips the margin. The caller
// proves two things itself, which the margin otherwise stands in for: no write
// was in flight when it observed, and none began before Commit (the engine's
// write counters, see engine.fileState.observe). The stamp (size, modification
// time, identity, mode, owner) still has to match at Commit and at publish.
func (d *DurableSet) ObserveOwned(f *os.File) Observation {
	if d == nil || f == nil {
		return Observation{}
	}
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return Observation{}
	}
	key, st, ok := stampOf(fi)
	return Observation{ok: ok, key: key, st: st}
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

// Stamp is what an fsync of a file made durable, as another process reports it:
// the file's identity with its size, modification time, mode and owner, the
// same fields a DurableSet entry holds. The extract worker sends one per
// extracted file it fsynced, so the main process does not fsync that file a
// second time at publish.
type Stamp struct {
	Dev   uint64 `json:"dev"`
	Ino   uint64 `json:"ino"`
	Size  int64  `json:"size"`
	MTime int64  `json:"mtime"` // ns
	Mode  uint32 `json:"mode"`
	UID   uint32 `json:"uid"`
	GID   uint32 `json:"gid"`
}

func (s Stamp) parts() (fileKey, fileStamp) {
	return fileKey{dev: s.Dev, ino: s.Ino}, fileStamp{size: s.Size, mtime: s.MTime, mode: s.Mode, uid: s.UID, gid: s.GID}
}

// SyncClosed fsyncs f through sync and returns the stamp of what that made
// durable. ok is false (the file is fsynced all the same) when the stamp cannot
// be vouched for: the file changed during the fsync, is not a regular file, or
// was modified less than durableMargin before the fsync ended.
//
// The caller states that no writer holds the file open: the process that wrote
// it has closed it and nothing else writes it. Then a write after the fsync is
// stamped with a time at least durableMargin after the one the stamp carries
// (file systems stamp with a clock that lags by a few milliseconds at most), so
// it cannot leave the stamp unchanged. The margin is measured at the end of the
// fsync, not at its start as Observe does: Observe guards against a writer that
// is still running during the fsync, which the caller has ruled out here, and
// measuring at the start would reject every file that is fsynced right after it
// was written.
func SyncClosed(f *os.File, sync func(*os.File) error) (Stamp, bool) {
	before, err := f.Stat()
	if err != nil {
		_ = sync(f)
		return Stamp{}, false
	}
	if err := sync(f); err != nil {
		return Stamp{}, false
	}
	after, err := f.Stat()
	if err != nil || !after.Mode().IsRegular() || !before.Mode().IsRegular() {
		return Stamp{}, false
	}
	k0, s0, ok0 := stampOf(before)
	k1, s1, ok1 := stampOf(after)
	if !ok0 || !ok1 || k0 != k1 || s0 != s1 || time.Since(after.ModTime()) < durableMargin {
		return Stamp{}, false
	}
	return Stamp{Dev: k1.dev, Ino: k1.ino, Size: s1.size, MTime: s1.mtime, Mode: s1.mode, UID: s1.uid, GID: s1.gid}, true
}

// Adopt records the file at path as durable if it still carries exactly the
// stamp s that an fsync in another process made durable. A file that changed
// since (content, size, time, mode, owner), another file under that name, or a
// path that is not a regular file is not recorded, and publish fsyncs it.
func (d *DurableSet) Adopt(path string, s Stamp) bool {
	if d == nil {
		return false
	}
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	key, st, ok := stampOf(fi)
	wantKey, wantSt := s.parts()
	if !ok || key != wantKey || st != wantSt {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.m) >= durableMax {
		clear(d.m)
	}
	d.m[key] = st
	return true
}
