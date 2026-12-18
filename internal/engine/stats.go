package engine

import (
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/metrics"
)

// stats is what the engine counts for telemetry (GONZBD-81). Every field is
// an atomic or a lock-free histogram, updated on the paths that already
// exist; nothing is emitted per article. Options.DisableStats turns the
// updates into no-ops, which is how the collection overhead is measured.
type stats struct {
	off bool

	decodedBytes             atomic.Int64
	writtenBytes             atomic.Int64 // bytes the writer put into files, counted per write
	articlesOK               atomic.Int64
	articlesMissing          atomic.Int64
	articlesFailed           atomic.Int64
	retries                  atomic.Int64
	decodeNs                 atomic.Int64
	throttleNs               atomic.Int64 // time writers waited in throttleDirty
	writeQueued              atomic.Int64 // decoded articles waiting for or in a file write
	activeJobs               atomic.Int64
	writeHist, checkpointDur *metrics.Hist
}

func newStats(disabled bool) *stats {
	return &stats{off: disabled, writeHist: metrics.NewHist(metrics.IOBounds), checkpointDur: metrics.NewHist(metrics.IOBounds)}
}

// start returns the current time, or the zero time when stats are off.
func (s *stats) start() time.Time {
	if s.off {
		return time.Time{}
	}
	return time.Now()
}

// Stats is a snapshot of the engine's counters.
type Stats struct {
	DecodedBytes    int64 // decoded bytes written to files, all jobs, since start
	WrittenBytes    int64 // bytes the writer wrote into files, counted per write
	ArticlesOK      int64
	ArticlesMissing int64 // missing responses, including ones a fallback then served
	ArticlesFailed  int64 // failed fetch attempts and corrupt articles
	Retries         int64 // fetches retried after a transient error
	DecodeSeconds   float64

	WriteQueueDepth   int64 // decoded articles waiting for a file write
	WriteBacklogBytes int64 // decoded bytes held between decode and write
	WriteBacklogPeak  int64
	MemoryBudget      int64
	MemoryInUse       int64      // bytes of the budget held by articles in flight or buffered
	Budget            BudgetInfo // how the budget was sized
	ActiveJobs        int64

	ThrottleSeconds   float64              // time connections waited for a checkpoint to take over written data
	WriteLatency      metrics.HistSnapshot // file write (WriteAt) latency
	CheckpointLatency metrics.HistSnapshot // checkpoint transaction latency
}

// Stats returns the engine's telemetry counters. It is cheap and safe to
// call from any goroutine.
func (e *Engine) Stats() Stats {
	used, capacity := e.mem.usage()
	s := e.st
	return Stats{
		DecodedBytes: s.decodedBytes.Load(), WrittenBytes: s.writtenBytes.Load(), ArticlesOK: s.articlesOK.Load(),
		ArticlesMissing: s.articlesMissing.Load(), ArticlesFailed: s.articlesFailed.Load(),
		Retries: s.retries.Load(), ThrottleSeconds: float64(s.throttleNs.Load()) / 1e9, DecodeSeconds: float64(s.decodeNs.Load()) / 1e9,
		WriteQueueDepth: s.writeQueued.Load(), WriteBacklogBytes: e.buffered.Load(), WriteBacklogPeak: e.peakBuffered.Load(),
		MemoryBudget: capacity, MemoryInUse: used, Budget: e.BudgetInfo(), ActiveJobs: s.activeJobs.Load(),
		WriteLatency: s.writeHist.Snapshot(), CheckpointLatency: s.checkpointDur.Snapshot(),
	}
}
