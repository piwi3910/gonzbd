package logring

import (
	"context"
	"strconv"
	"sync/atomic"
	"time"
)

// Lease is how long one Subscribe call keeps the "log" topic on: a log view
// renews it while it is open, so a closed tab stops the stream by itself.
const Lease = 30 * time.Second

// Streaming bounds: lines are sent in batches at most every StreamEvery, and
// a batch holds at most StreamBatch lines (the rest is counted as skipped).
const (
	StreamEvery = 400 * time.Millisecond
	StreamBatch = 200
)

// Publisher receives the aggregated batches (events.Bus).
type Publisher interface {
	Publish(topic, key string, data any)
}

// Batch is the data of one "log" topic item.
type Batch struct {
	Lines []Entry `json:"lines"`
	// Skipped counts lines that were logged but not sent because more than
	// StreamBatch arrived within one interval.
	Skipped int `json:"skipped,omitempty"`
}

type subscribers struct {
	until atomic.Int64 // unix nanoseconds the lease runs to
}

// Subscribe keeps the "log" topic on for another Lease. The stream costs
// nothing while no lease is running.
func (r *Ring) Subscribe() { r.subs.until.Store(r.now().Add(Lease).UnixNano()) }

// Subscribed reports whether a lease is running.
func (r *Ring) Subscribed() bool { return r.now().UnixNano() < r.subs.until.Load() }

// Stream publishes new lines on topic "log" while a lease is running, until
// ctx is done. While nobody subscribes it only moves its position forward, so
// a view that opens later starts from the lines logged from then on (it loads
// the backlog over GET /api/v1/logs).
func (r *Ring) Stream(ctx context.Context, pub Publisher) {
	t := time.NewTicker(StreamEvery)
	defer t.Stop()
	var last uint64
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		r.mu.Lock()
		cur := r.seq
		r.mu.Unlock()
		if !r.Subscribed() {
			last = cur
			continue
		}
		if cur == last {
			continue
		}
		lines, skipped := r.after(last, StreamBatch)
		last = cur
		if len(lines) == 0 {
			continue
		}
		pub.Publish("log", strconv.FormatUint(lines[0].Seq, 10), Batch{Lines: lines, Skipped: skipped})
	}
}
