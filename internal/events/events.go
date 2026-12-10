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

// Bus coalesces published updates and fans them out to SSE clients.
type Bus struct {
	interval time.Duration

	mu      sync.Mutex
	pending map[pendingKey]Item
	order   []pendingKey // first-publish order, for stable batches
	seq     uint64
	clients map[chan []byte]struct{}
}

// NewBus returns a Bus that flushes every interval once Run is called.
func NewBus(interval time.Duration) *Bus {
	if interval <= 0 {
		interval = 250 * time.Millisecond
	}
	return &Bus{
		interval: interval,
		pending:  map[pendingKey]Item{},
		clients:  map[chan []byte]struct{}{},
	}
}

// Publish records the latest data for (topic, key). It never blocks on
// clients. data is marshalled at flush time, so the caller must not mutate it
// after publishing.
func (b *Bus) Publish(topic, key string, data any) {
	k := pendingKey{topic, key}
	b.mu.Lock()
	if _, ok := b.pending[k]; !ok {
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

	b.mu.Lock()
	defer b.mu.Unlock()
	for c := range b.clients {
		select {
		case c <- frame:
		default:
			// Too slow: drop it. Its seq gap makes it refetch on reconnect.
			delete(b.clients, c)
			close(c)
		}
	}
}

// Seq returns the sequence number of the last flushed batch.
func (b *Bus) Seq() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.seq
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
	ch := make(chan []byte, clientBuffer)
	b.mu.Lock()
	seq := b.seq
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		if _, ok := b.clients[ch]; ok {
			delete(b.clients, ch)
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
		case <-hb.C:
			if _, err := w.Write([]byte(": heartbeat\n\n")); err != nil {
				return
			}
			fl.Flush()
		}
	}
}
