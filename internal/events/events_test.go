package events

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type sseClient struct {
	mu      sync.Mutex
	hello   string
	batches []Batch
	done    chan struct{}
}

func connect(t *testing.T, url string, hdr map[string]string) *sseClient {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content-type %q", ct)
	}
	c := &sseClient{done: make(chan struct{})}
	t.Cleanup(func() { _ = resp.Body.Close() })
	ready := make(chan struct{})
	go func() {
		defer close(c.done)
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		var ev string
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "event: "):
				ev = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				d := strings.TrimPrefix(line, "data: ")
				c.mu.Lock()
				switch ev {
				case "hello":
					c.hello = d
					close(ready)
				case "batch":
					var b Batch
					if err := json.Unmarshal([]byte(d), &b); err == nil {
						c.batches = append(c.batches, b)
					}
				}
				c.mu.Unlock()
			}
		}
	}()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("no hello")
	}
	return c
}

func (c *sseClient) snapshot() []Batch {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Batch(nil), c.batches...)
}

func TestSSEAggregation(t *testing.T) {
	// Fails if Publish forwards per update instead of coalescing, or keeps a stale value per key.
	b := NewBus(250 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	srv := httptest.NewServer(b.Handler())
	t.Cleanup(srv.Close)
	c := connect(t, srv.URL, nil)

	const total = 10000
	start := time.Now()
	for i := range total {
		b.Publish("job", []string{"a", "b", "c"}[i%3], i)
		if i%100 == 0 {
			time.Sleep(time.Second / (total / 100)) // spread over ~1s
		}
	}
	t.Logf("published %d in %v", total, time.Since(start))
	time.Sleep(600 * time.Millisecond) // let the last flush happen

	bs := c.snapshot()
	if len(bs) == 0 || len(bs) > 6 {
		t.Fatalf("got %d batch events, want 1..6", len(bs))
	}
	latest := map[string]float64{}
	var last uint64
	for _, batch := range bs {
		if batch.Seq <= last {
			t.Fatalf("seq not increasing: %d after %d", batch.Seq, last)
		}
		last = batch.Seq
		for _, it := range batch.Items {
			latest[it.Key] = it.Data.(float64)
		}
	}
	// The final values published per key were total-3.. total-1.
	for i := total - 3; i < total; i++ {
		k := []string{"a", "b", "c"}[i%3]
		if latest[k] != float64(i) {
			t.Errorf("key %s = %v, want %d", k, latest[k], i)
		}
	}
}

func TestSSESequenceNumbers(t *testing.T) {
	// Fails if seq skips, repeats, or advances for a flush with nothing pending.
	b := NewBus(10 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	srv := httptest.NewServer(b.Handler())
	t.Cleanup(srv.Close)
	c := connect(t, srv.URL, nil)
	for i := range 5 {
		b.Publish("t", "k", i)
		time.Sleep(60 * time.Millisecond)
	}
	bs := c.snapshot()
	if len(bs) != 5 {
		t.Fatalf("got %d batches", len(bs))
	}
	for i, batch := range bs {
		if batch.Seq != bs[0].Seq+uint64(i) {
			t.Fatalf("batch %d seq %d, first %d", i, batch.Seq, bs[0].Seq)
		}
	}
}

func TestHelloReportsSeqAndGap(t *testing.T) {
	// Fails if hello omits the current seq or Last-Event-ID mismatch stops flagging a gap.
	b := NewBus(5 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	srv := httptest.NewServer(b.Handler())
	t.Cleanup(srv.Close)
	b.Publish("t", "k", 1)
	time.Sleep(50 * time.Millisecond)
	seq := b.Seq()
	if seq != 1 {
		t.Fatalf("seq %d", seq)
	}
	if h := connect(t, srv.URL, nil).hello; h != `{"seq":1,"gap":false}` {
		t.Fatalf("hello %s", h)
	}
	if h := connect(t, srv.URL, map[string]string{"Last-Event-ID": "1"}).hello; h != `{"seq":1,"gap":false}` {
		t.Fatalf("hello %s", h)
	}
	if h := connect(t, srv.URL, map[string]string{"Last-Event-ID": "0"}).hello; h != `{"seq":1,"gap":true}` {
		t.Fatalf("hello %s", h)
	}
}

func TestSlowClientDoesNotBlockPublish(t *testing.T) {
	// Fails if Publish or flush block on a client that never reads.
	b := NewBus(time.Millisecond)
	b.clients[&client{ch: make(chan []byte)}] = struct{}{} // unbuffered and never read: always full
	b.Publish("t", "k", 1)
	done := make(chan struct{})
	go func() { b.flush(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("flush blocked on a slow client")
	}
	if len(b.clients) != 0 {
		t.Fatal("slow client not dropped")
	}
}
