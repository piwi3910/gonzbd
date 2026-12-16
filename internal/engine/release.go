package engine

import (
	"runtime"
	"runtime/debug"
	"time"
)

// releaseMemoryEvery is the shortest time between two releases, so a queue of
// small jobs is not collected after every one of them.
const releaseMemoryEvery = 5 * time.Second

// releaseMemory collects twice, the second time returning the freed pages to
// the operating system. Two collections because a sync.Pool (the download's
// chunk buffers) keeps what it held for one more cycle.
func releaseMemory() {
	runtime.GC()
	debug.FreeOSMemory()
}

// releaseIdleMemory runs when a job's download phase has ended with everything
// fetched, before it is handed to post-processing. If no other download is
// running, the pooled buffers and the garbage of the download are of no use
// to anyone, while PAR2 repair or extraction (a worker process, its memory
// counted with ours) is about to start: handing the pages back first keeps the
// two from adding up. It takes a few milliseconds, on a goroutine of its own so the
// hand-off is not delayed, and happens at most every releaseMemoryEvery. The job's own run is still tracked while it is called.
func (e *Engine) releaseIdleMemory() {
	e.mu.Lock()
	running := len(e.runs)
	e.mu.Unlock()
	if running > 1 {
		return
	}
	now := time.Now().UnixNano()
	last := e.releasedAt.Load()
	if now-last < int64(releaseMemoryEvery) || !e.releasedAt.CompareAndSwap(last, now) {
		return
	}
	release := e.o.ReleaseMemory
	if release == nil {
		release = releaseMemory
	}
	go release() // the hand-off does not wait for it: a worker takes longer than this to start
}
