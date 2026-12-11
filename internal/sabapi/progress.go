package sabapi

import (
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
)

// ProgressInfo is what the queue shows for a downloading job.
type ProgressInfo struct {
	BytesDone  int64
	BytesTotal int64
	Speed      int64 // bytes per second
	ETA        time.Duration
}

// Progress reports live progress of a running job.
type Progress interface {
	Progress(jobID string) (ProgressInfo, bool)
}

// Publisher is the shape of the engine's event sink (dl.Publisher).
type Publisher interface {
	Publish(topic, key string, data any)
}

// ProgressTracker keeps the latest engine.Progress per job. It sits between
// the engine and the events bus (Tee), so the SABnzbd queue reads the same
// aggregated values the UI gets, with no extra per-article work.
type ProgressTracker struct {
	mu  sync.Mutex
	m   map[string]tracked
	now func() time.Time
}

type tracked struct {
	p  engine.Progress
	at time.Time
}

// staleAfter is how long a progress value stays valid; the engine publishes
// every ProgressInterval (500 ms by default) while a job runs.
const staleAfter = 15 * time.Second

// NewProgressTracker returns an empty tracker.
func NewProgressTracker() *ProgressTracker {
	return &ProgressTracker{m: map[string]tracked{}, now: time.Now}
}

// Tee returns a publisher that records "job" progress and forwards every
// publication to next (which may be nil).
func (t *ProgressTracker) Tee(next Publisher) Publisher { return teePublisher{t: t, next: next} }

type teePublisher struct {
	t    *ProgressTracker
	next Publisher
}

func (p teePublisher) Publish(topic, key string, data any) {
	if topic == "job" {
		if pr, ok := data.(engine.Progress); ok {
			p.t.record(pr)
		}
	}
	if p.next != nil {
		p.next.Publish(topic, key, data)
	}
}

func (t *ProgressTracker) record(p engine.Progress) {
	now := t.now()
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m[p.JobID] = tracked{p: p, at: now}
	if len(t.m) > 64 {
		for id, v := range t.m {
			if now.Sub(v.at) > time.Minute {
				delete(t.m, id)
			}
		}
	}
}

// Progress implements Progress.
func (t *ProgressTracker) Progress(id string) (ProgressInfo, bool) {
	t.mu.Lock()
	v, ok := t.m[id]
	t.mu.Unlock()
	if !ok || t.now().Sub(v.at) > staleAfter {
		return ProgressInfo{}, false
	}
	eta := v.p.ETA
	if eta == 0 && v.p.ETASeconds > 0 {
		eta = time.Duration(v.p.ETASeconds) * time.Second
	}
	return ProgressInfo{BytesDone: v.p.BytesDone, BytesTotal: v.p.BytesTotal, Speed: v.p.Speed, ETA: eta}, true
}
