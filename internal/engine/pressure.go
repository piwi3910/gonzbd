package engine

// Pressure is an aggregated snapshot of what limits downloading right now.
// The adaptive connection tuner (internal/tuning) samples it a few times per
// window; it is computed on demand and never emits per-article events.
type Pressure struct {
	Paused bool // downloads are globally paused
	// Queued maps a server ID to the segments waiting in the queue it takes
	// work from, summed over the running jobs. A fallback server only sees
	// the articles the primaries could not supply.
	Queued         map[string]int
	BandwidthLimit int64 // global limit in decoded bytes per second; 0 = none
	MemoryUsed     int64 // bytes of the memory budget held by articles in flight
	MemoryBudget   int64
	WriteBacklog   int64 // decoded bytes waiting between decode and write

	// Cumulative totals since start; the tuner differences them per window.
	StallNanos     int64 // writer time held by the dirty-data throttle (disk-bound)
	LimitWaitNanos int64 // writer time waiting for any speed limit
	RunEvents      int64 // job runs started plus ended
}

// Pressure returns the current Pressure. It takes the same short locks as
// progress reporting and is safe to call often.
func (e *Engine) Pressure() Pressure {
	p := Pressure{Paused: e.isPaused(), Queued: map[string]int{}, WriteBacklog: e.buffered.Load(),
		StallNanos: e.stallNs.Load(), LimitWaitNanos: limitWaitNs.Load(), RunEvents: e.runEvents.Load()}
	p.BandwidthLimit = lowest(e.lim.bps(), e.usenetLim.bps()) // the limit that holds the Usenet downloads back
	e.mem.mu.Lock()
	p.MemoryUsed, p.MemoryBudget = e.mem.used, e.mem.cap
	e.mem.mu.Unlock()
	e.mu.Lock()
	runs := make([]*jobRun, 0, len(e.runs))
	for r := range e.runs {
		runs = append(runs, r)
	}
	e.mu.Unlock()
	for _, r := range runs {
		r.mu.Lock()
		for _, srv := range r.snap {
			if q := r.queues[rankOf(srv)]; q != nil {
				p.Queued[srv.ID] += len(q.items) - q.head
			}
			if q := r.pq[srv.ID]; q != nil {
				p.Queued[srv.ID] += len(q.items) - q.head
			}
		}
		r.mu.Unlock()
	}
	return p
}

func (e *Engine) trackRun(r *jobRun, on bool) {
	e.runEvents.Add(1)
	e.mu.Lock()
	defer e.mu.Unlock()
	if on {
		e.runs[r] = struct{}{}
	} else if _, ok := e.runs[r]; ok {
		delete(e.runs, r)
		close(r.gone)
	}
}
