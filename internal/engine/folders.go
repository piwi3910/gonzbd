package engine

import (
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// jobDir is where job id keeps its files: the folder they are already in
// (the incomplete folder may have changed since the job started, GONZBD-153),
// else the current incomplete folder.
func (e *Engine) jobDir(id string) string {
	if p, err := e.o.Folders.JobDir(id); err == nil {
		return p
	}
	return filepath.Join(e.o.Folders.Incomplete(), id)
}

// removeJobDir deletes the job's own directory wherever it is: in the current
// incomplete folder or in an earlier one. It touches nothing else.
func (e *Engine) removeJobDir(id string) error {
	for _, root := range e.o.Folders.IncompleteRoots() {
		if err := storage.RemoveJobDir(root, id); err != nil {
			return err
		}
	}
	return nil
}

// softFloor is the pause-intake threshold running jobs honour on the
// incomplete folder: the byte threshold or the share of the volume,
// whichever is larger.
func (e *Engine) softFloor() int64 { return e.jobFloorFor(e.o.Folders.Incomplete()) }

// jobFloorFor is the threshold of the settings for a given folder: a share of
// the volume is of that folder's own volume.
func (e *Engine) jobFloorFor(dir string) int64 {
	s := e.o.Folders.Get()
	var total uint64
	if s.MinFreePercent > 0 {
		total, _ = e.space.total(dir)
	}
	return s.Floor(total)
}

// softFloorFor is what keeps a new job from starting on a folder: the
// threshold of the settings or Options.StartFloor, whichever is larger.
func (e *Engine) softFloorFor(dir string) int64 {
	f := e.jobFloorFor(dir)
	if e.o.StartFloor != nil {
		f = max(f, e.o.StartFloor())
	}
	return f
}

// floor is the floor jobs honour now: the soft one, or a quarter of it after
// "resume anyway" until free space is back above the soft one.
func (e *Engine) floor() int64 {
	f := e.softFloor()
	if e.waived.Load() {
		return hardFloor(f)
	}
	return f
}

// ResumeAnyway lets intake go on although free space is below the threshold
// (GONZBD-153): only the hard floor, a quarter of the threshold, still holds
// jobs. It lasts until free space is above the threshold again, then the
// threshold applies as before. Nothing is deleted.
func (e *Engine) ResumeAnyway() {
	if e.waived.CompareAndSwap(false, true) {
		e.log.Warn("engine: low-disk hold waived by the user; only the hard floor holds intake")
	}
	e.space.invalidate()
}

// IntakeWaived reports whether "resume anyway" is in force.
func (e *Engine) IntakeWaived() bool { return e.waived.Load() }
