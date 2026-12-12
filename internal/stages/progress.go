package stages

import (
	"os"
	"sync"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// volumesSize is the combined size of the volumes of the archive at first.
func volumesSize(first string) int64 {
	var size int64
	for _, v := range Volumes(first) {
		if fi, err := os.Stat(v); err == nil {
			size += fi.Size()
		}
	}
	return size
}

// extractProgress turns the progress of the extract workers of one stage
// into one fraction: the archives of the first level share it by size, and the
// value never goes down.
type extractProgress struct {
	mu    sync.Mutex
	done  int64   // volume bytes of the finished first-level archives
	total int64   // volume bytes of all first-level archives
	high  float64 // the largest fraction reported
}

// hook returns the OnProgress of the worker extracting an archive of size
// bytes, or nil when nothing listens.
func (p *extractProgress) hook(s *Set, j job.Job, top bool, size int64) func(worker.Progress) {
	if s.o.OnProgress == nil {
		return nil
	}
	return func(w worker.Progress) {
		if w.Total <= 0 {
			return
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		if !top || p.total <= 0 {
			s.o.OnProgress(j, "extract", p.high) // nested archives: hold
			return
		}
		f := (float64(p.done) + float64(size)*min(float64(w.Done)/float64(w.Total), 1)) / float64(p.total)
		p.high = max(p.high, min(f, 1))
		s.o.OnProgress(j, "extract", p.high)
	}
}
