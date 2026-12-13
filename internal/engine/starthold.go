package engine

import (
	"fmt"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// StartHold reports whether starting jobs is held because the free space on
// the incomplete or the complete folder is below the threshold of
// Options.StartFloor (GONZBD-145), and why.
func (e *Engine) StartHold() (reason string, held bool) {
	e.startMu.Lock()
	defer e.startMu.Unlock()
	return e.startWhy, e.startWhy != ""
}

// checkStartHold looks at the free space of both folders (cached readings, so
// a poll costs a statfs per folder per interval, not one per article) and
// reports whether no new job may start. It tells Options.OnStartHold only
// when the answer changes. A failing statfs counts as enough space: the write
// path reports real errors.
func (e *Engine) checkStartHold() bool {
	var why string
	waived, belowSoft := e.waived.Load(), false
	for _, dir := range []string{e.o.Folders.Incomplete(), e.o.Folders.Complete()} {
		if dir == "" {
			continue
		}
		soft := e.softFloorFor(dir)
		if soft <= 0 {
			continue
		}
		free, err := e.space.free(dir)
		if err != nil || free >= uint64(soft) {
			continue
		}
		belowSoft = true
		floor := soft
		if waived {
			floor = hardFloor(soft) // "resume anyway": only the hard floor holds
		}
		if why == "" && free < uint64(floor) {
			why = fmt.Sprintf("only %s free on %s, below the %s threshold; no new job starts until space returns",
				storage.FormatBytes(free), dir, storage.FormatBytes(uint64(floor)))
		}
	}
	if waived && !belowSoft && e.waived.CompareAndSwap(true, false) {
		e.log.Info("engine: free space is above the threshold again, the threshold applies as before")
	}
	e.startMu.Lock()
	changed := (why == "") != (e.startWhy == "")
	e.startWhy = why
	e.startMu.Unlock()
	if changed {
		if why != "" {
			e.log.Warn("engine: low disk space, no new job starts", "reason", why)
		} else {
			e.log.Info("engine: free space is above the threshold again, jobs start")
		}
		if e.o.OnStartHold != nil {
			e.o.OnStartHold(why != "", why)
		}
	}
	return why != ""
}
