package engine

import (
	"github.com/piwi3910/gonzbd/internal/membudget"
)

// dirtyInputs is what the bound on a job's unsynced data is derived from.
type dirtyInputs struct {
	// memLimit is the memory gonzbd may use (the container's cgroup limit,
	// else the physical memory), 0 when unknown.
	memLimit int64
	// zfsDirtyMax is zfs_dirty_data_max when the download folder is on ZFS,
	// 0 on any other file system (or when it cannot be read).
	zfsDirtyMax int64
	// dirtyRatio is vm.dirty_ratio in percent, 0 when unknown.
	dirtyRatio int64
}

// maxDirtyBound caps the derived bound, however much memory there is.
const maxDirtyBound int64 = 4 << 30

// deriveDirtyBound is how much data a job may have written and not yet
// fsynced before its writers wait, from the memory the file system may hold
// dirty. base is the floor, the fixed bound of earlier versions (FsyncLagBytes
// plus twice CheckpointBytes): memory never lowers it.
//
// On ZFS the dirty data of a pool is capped by zfs_dirty_data_max, and ZFS
// starts to delay every writer at 60 % of it (zfs_delay_min_dirty_percent), so
// a job takes up to 40 % of it: below the delay, with room left for the pool's
// other writers. ZFS keeps that data outside the container's memory limit.
// On a file system that uses the page cache the dirty pages are charged to the
// container, and the kernel itself holds writers once dirty pages pass
// vm.dirty_ratio of the memory; the job takes half of that ratio, and never
// more than a quarter of the limit (the rest is for the download buffers, gonzbd
// itself and the workers; see membudget.MaxShare). Without a known limit the
// bound stays at base.
func deriveDirtyBound(in dirtyInputs, base int64) int64 {
	var want int64
	switch {
	case in.zfsDirtyMax > 0:
		want = in.zfsDirtyMax / 100 * 40
	case in.memLimit > 0:
		ratio := in.dirtyRatio
		if ratio <= 0 {
			ratio = 20
		}
		want = in.memLimit / 100 * ratio / 2
		want = min(want, int64(float64(in.memLimit)*membudget.MaxShare))
	}
	return max(base, min(want, maxDirtyBound))
}

// dirtyBound is the bound the writers of a run wait at: DirtyBytes when set,
// else what the memory allows for the folder the job writes to, never less
// than the fixed bound (the lag bytes plus twice the checkpoint bytes), which
// a negative DirtyBytes keeps.
func (e *Engine) dirtyBound(dir string) int64 {
	base := e.o.FsyncLagBytes + 2*e.o.CheckpointBytes
	switch {
	case e.o.DirtyBytes < 0:
		return base
	case e.o.DirtyBytes > 0:
		return max(e.o.DirtyBytes, base)
	}
	in := probeDirty(dir)
	in.memLimit, _ = membudget.Limit(membudget.DefaultCgroupRoot, membudget.Physical())
	return deriveDirtyBound(in, base)
}
