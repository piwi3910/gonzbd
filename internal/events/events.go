// Package events aggregates live UI state into batched server-sent events.
//
// Producers call Bus.Publish as often as they like; the bus keeps only the
// latest value per (topic, key) and, once per interval, sends one batch event
// to every connected client. Per-article or per-buffer events never reach the
// wire.
//
// Wire format (text/event-stream):
//
//	event: hello   data: {"seq":N,"gap":false}   once per connection. A client
//	               fetches current state over the API when it sees hello.
//	event: batch   id: N  data: {"seq":N,"items":[{"topic","key","data"},...]}
//	               N rises by exactly 1 per batch. A client that sees a jump
//	               refetches state; there is no replay.
//	: heartbeat    comment line every 15s.
//
// A reconnecting client sends Last-Event-ID; if it differs from the current
// sequence the hello event carries "gap":true.
package events

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/metrics"
)

const (
	heartbeatEvery = 15 * time.Second
	clientBuffer   = 16 // batches a client may lag behind before it is dropped
)

// Item is one coalesced update in a batch.
type Item struct {
	Topic string `json:"topic"`
	Key   string `json:"key"`
	Data  any    `json:"data"`
}

// Batch is the payload of a batch event.
type Batch struct {
	Seq   uint64 `json:"seq"`
	Items []Item `json:"items"`
}

type pendingKey struct{ topic, key string }

// View decides, for one connected client, what it may see of an item: it returns the item to
// send (it may be a different one, for a summary computed for that client) and false to leave it
// out (GONZBD-241: a user is told about its own jobs only). A client without a view sees every
// item.
type View func(Item) (Item, bool)

// client is one connected stream.
type client struct {
	ch   chan []byte
	view View
}

// Bus coalesces published updates and fans them out to SSE clients.
type Bus struct {
	interval time.Duration

	mu      sync.Mutex
	pending map[pendingKey]Item
	order   []pendingKey // first-publish order, for stable batches
	seq     uint64
	clients map[*client]struct{}

	guard      func(*http.Request) bool // re-checks that a stream may go on; nil: always
	guardEvery time.Duration
	viewer     func(*http.Request) View // the view of a new stream; nil, or a nil View: no limits

	// Telemetry: how long the oldest update of a batch waited before it was
	// flushed (event freshness), and clients dropped for lagging.
	firstPending time.Time
	delay        *metrics.Hist
	dropped      int64
}

// NewBus returns a Bus that flushes every interval once Run is called.
func NewBus(interval time.Duration) *Bus {
	if interval <= 0 {
		interval = 250 * time.Millisecond
	}
	return &Bus{
		interval: interval,
		pending:  map[pendingKey]Item{},
		clients:  map[*client]struct{}{},
		delay:    metrics.NewHist(metrics.LatencyBounds),
	}
}

// Publish records the latest data for (topic, key). It never blocks on
// clients. data is marshalled at flush time, so the caller must not mutate it
// after publishing.
func (b *Bus) Publish(topic, key string, data any) {
	k := pendingKey{topic, key}
	b.mu.Lock()
	if _, ok := b.pending[k]; !ok {
		if len(b.order) == 0 {
			b.firstPending = time.Now()
		}
		b.order = append(b.order, k)
	}
	b.pending[k] = Item{Topic: topic, Key: key, Data: data}
	b.mu.Unlock()
}

// Run flushes every interval until ctx is done.
func (b *Bus) Run(ctx context.Context) {
	t := time.NewTicker(b.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			b.flush()
		}
	}
}

func (b *Bus) flush() {
	b.mu.Lock()
	if len(b.pending) == 0 {
		b.mu.Unlock()
		return
	}
	items := make([]Item, 0, len(b.order))
	for _, k := range b.order {
		items = append(items, b.pending[k])
	}
	clear(b.pending)
	b.order = b.order[:0]
	b.seq++
	seq := b.seq
	b.delay.Observe(time.Since(b.firstPending))
	b.mu.Unlock()

	payload, err := json.Marshal(Batch{Seq: seq, Items: items})
	if err != nil {
		// Unmarshalable data: send the batch without it rather than losing the seq.
		for i := range items {
			if _, e := json.Marshal(items[i].Data); e != nil {
				items[i].Data = nil
			}
		}
		payload, _ = json.Marshal(Batch{Seq: seq, Items: items})
	}
	frame := []byte("id: " + strconv.FormatUint(seq, 10) + "\nevent: batch\ndata: " + string(payload) + "\n\n")

	// The views may read the database, so they run outside the lock: the frames of the clients
	// that have one are made first, and a client that left meanwhile is skipped below.
	b.mu.Lock()
	var limited []*client
	for c := range b.clients {
		if c.view != nil {
			limited = append(limited, c)
		}
	}
	b.mu.Unlock()
	own := make(map[*client][]byte, len(limited))
	for _, c := range limited {
		own[c] = filteredFrame(seq, items, c.view)
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	for c := range b.clients {
		f := frame
		if c.view != nil {
			if f = own[c]; f == nil { // connected after the frames were made: it sees the next batch
				f = filteredFrame(seq, nil, c.view)
			}
		}
		select {
		case c.ch <- f:
		default:
			// Too slow: drop it. Its seq gap makes it refetch on reconnect.
			delete(b.clients, c)
			close(c.ch)
			b.dropped++
		}
	}
}

// filteredFrame is the batch a client with a view receives: the items the view lets through.
// It is sent even when empty, so the sequence of the client stays unbroken.
func filteredFrame(seq uint64, items []Item, view View) []byte {
	out := make([]Item, 0, len(items))
	for _, it := range items {
		if v, ok := view(it); ok {
			out = append(out, v)
		}
	}
	payload, err := json.Marshal(Batch{Seq: seq, Items: out})
	if err != nil {
		for i := range out {
			if _, e := json.Marshal(out[i].Data); e != nil {
				out[i].Data = nil
			}
		}
		payload, _ = json.Marshal(Batch{Seq: seq, Items: out})
	}
	return []byte("id: " + strconv.FormatUint(seq, 10) + "\nevent: batch\ndata: " + string(payload) + "\n\n")
}

// Stats is a snapshot of the bus for telemetry.
type Stats struct {
	Batches uint64 // batches flushed
	Clients int    // connected SSE clients
	Dropped int64  // clients dropped for lagging
	// FlushDelay is how long the oldest update of each batch waited for the
	// flush: the freshness of live updates.
	FlushDelay metrics.HistSnapshot
}

// Stats returns the bus telemetry.
func (b *Bus) Stats() Stats {
	b.mu.Lock()
	defer b.mu.Unlock()
	return Stats{Batches: b.seq, Clients: len(b.clients), Dropped: b.dropped, FlushDelay: b.delay.Snapshot()}
}

// Seq returns the sequence number of the last flushed batch.
func (b *Bus) Seq() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.seq
}

// DefaultGuardEvery is how often a guarded stream re-checks its caller.
const DefaultGuardEvery = 5 * time.Second

// SetGuard makes every stream re-run ok (with the request that opened it)
// each every (DefaultGuardEvery when zero) and end when it returns false: a
// session that was revoked, expired or whose user was deleted stops receiving
// events instead of only being refused at the next connect.
func (b *Bus) SetGuard(ok func(*http.Request) bool, every time.Duration) {
	if every <= 0 {
		every = DefaultGuardEvery
	}
	b.mu.Lock()
	b.guard, b.guardEvery = ok, every
	b.mu.Unlock()
}

// SetViewer makes every new stream ask for its view with the request that opened it. A view
// that is nil means the stream sees everything. The auth middleware has put the actor of the
// request into its context by then.
func (b *Bus) SetViewer(v func(*http.Request) View) {
	b.mu.Lock()
	b.viewer = v
	b.mu.Unlock()
}

// Handler serves the SSE stream.
func (b *Bus) Handler() http.Handler {
	return http.HandlerFunc(b.serve)
}

func (b *Bus) serve(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	c := &client{ch: make(chan []byte, clientBuffer)}
	b.mu.Lock()
	viewer := b.viewer
	b.mu.Unlock()
	if viewer != nil {
		c.view = viewer(r)
	}
	ch := c.ch
	b.mu.Lock()
	seq := b.seq
	b.clients[c] = struct{}{}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		if _, ok := b.clients[c]; ok {
			delete(b.clients, c)
			close(ch)
		}
		b.mu.Unlock()
	}()

	gap := false
	if last := r.Header.Get("Last-Event-ID"); last != "" {
		n, err := strconv.ParseUint(last, 10, 64)
		gap = err != nil || n != seq
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "event: hello\ndata: {\"seq\":%d,\"gap\":%t}\n\n", seq, gap)
	fl.Flush()

	hb := time.NewTicker(heartbeatEvery)
	defer hb.Stop()
	b.mu.Lock()
	guard, every := b.guard, b.guardEvery
	b.mu.Unlock()
	var recheck <-chan time.Time
	if guard != nil {
		t := time.NewTicker(every)
		defer t.Stop()
		recheck = t.C
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case frame, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(frame); err != nil {
				return
			}
			fl.Flush()
		case <-recheck:
			if !guard(r) {
				return
			}
		case <-hb.C:
			if _, err := w.Write([]byte(": heartbeat\n\n")); err != nil {
				return
			}
			fl.Flush()
		}
	}
}
