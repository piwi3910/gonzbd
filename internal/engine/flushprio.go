package engine

import (
	"sync"
	"time"
)

// flushPrio gives a job that finished downloading the disk for its final
// checkpoint (GONZBD-112). The fsync of its files competes with every other
// job's writes for the same device; with a second job writing at network
// speed the flush gets a fraction of the bandwidth, and the job's
// post-processing starts late and varies from run to run. While a flush
// runs, the other jobs' writers wait (their fetching goes on until the
// memory budget is full), so the flush gets the whole device. The wait is
// capped, so a flush on a stalled disk cannot hold other jobs.
type flushPrio struct {
	mu    sync.Mutex
	n     int           // final flushes in progress
	epoch uint64        // changes whenever the first flush begins
	done  chan struct{} // closed when n drops to 0
}

func (f *flushPrio) begin() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.n == 0 {
		f.epoch++
		f.done = make(chan struct{})
	}
	f.n++
}

func (f *flushPrio) end() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n--
	if f.n == 0 {
		close(f.done)
	}
}

// wait blocks while a final flush runs, at most limit. skip is the epoch the
// caller already waited out (its cap expired); wait returns the epoch to
// remember.
func (f *flushPrio) wait(skip uint64, limit time.Duration) uint64 {
	f.mu.Lock()
	n, epoch, done := f.n, f.epoch, f.done
	f.mu.Unlock()
	if n == 0 || epoch == skip {
		return skip
	}
	t := time.NewTimer(limit)
	defer t.Stop()
	select {
	case <-done:
		return skip
	case <-t.C:
		return epoch
	}
}
