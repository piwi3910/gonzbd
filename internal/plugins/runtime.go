package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"runtime/metrics"
	"sync/atomic"
	"time"
)

// Instance is a loaded plugin of one kind.
type Instance interface {
	// Handle delivers ev and returns the plugin's reply (nil: no change). It
	// must stop when ctx ends. h is the host API of this invocation.
	Handle(ctx context.Context, h *Host, ev Event) (*Reply, error)
	// Close releases what the instance holds.
	Close() error
}

// Loader turns a plugin's files into an Instance. The three kinds have one
// each; tests replace them.
type Loader func(ctx context.Context, m *Manager, p *plugin) (Instance, error)

// LimitError says a call was stopped at one of its limits.
type LimitError struct {
	// What is "time" or "memory".
	What   string
	Detail string
}

func (e *LimitError) Error() string { return e.What + " limit: " + e.Detail }

// ErrAbandoned is returned when a call did not stop after its deadline: the
// caller is let go, the stuck call is left to end by itself.
var ErrAbandoned = errors.New("the plugin did not stop at its time limit and was abandoned")

// graceAfterDeadline is how long a call that ignores its deadline is waited
// for, after the deadline, before the caller moves on.
const graceAfterDeadline = 250 * time.Millisecond

// decodeReply reads the reply a plugin wrote. Unknown fields are refused so a
// misspelt "change" does not pass for "no change".
func decodeReply(b []byte) (*Reply, error) {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil, nil
	}
	if len(b) > MaxReplyBytes {
		return nil, fmt.Errorf("the reply is larger than %d bytes", MaxReplyBytes)
	}
	var r Reply
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("the reply is not valid: %s", scrub(err.Error()))
	}
	return &r, nil
}

// memMeter measures how much heap a JavaScript call retains. The Go heap cannot
// be split by caller, so it watches the whole process: a call is charged what the
// live heap grew by since it began. Garbage does not count, because an engine that
// boxes every number churns garbage without holding it: when the heap objects have
// grown by half the limit the meter forces a collection and reads the live heap
// that results (at most once in memCheckEvery, unless the growth is four times the
// limit, which is checked at once).
type memMeter struct {
	live, objects *[1]metrics.Sample
	startLive     uint64
	base          uint64
	initial       uint64
	lastGC        time.Time
	// peak is the largest growth of the heap objects seen during the call.
	peak atomic.Uint64
}

const memCheckEvery = 20 * time.Millisecond

func readMetric(s *[1]metrics.Sample) uint64 {
	metrics.Read(s[:])
	if s[0].Value.Kind() != metrics.KindUint64 {
		return 0
	}
	return s[0].Value.Uint64()
}

func newMemMeter() *memMeter {
	m := &memMeter{live: &[1]metrics.Sample{{Name: "/gc/heap/live:bytes"}}, objects: &[1]metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}}
	m.startLive, m.base = readMetric(m.live), readMetric(m.objects)
	m.initial = m.base
	return m
}

// exceeded reports whether the call holds more than limit bytes.
func (m *memMeter) exceeded(limit uint64) bool {
	objs := readMetric(m.objects)
	var growth uint64
	if objs > m.base {
		growth = objs - m.base
	} else {
		// The heap shrank (a collection freed garbage that was there when the call
		// began): measure growth from the new low, or the call would first have to
		// regrow the whole freed amount before the meter looked at it at all.
		m.base = objs
	}
	for {
		old := m.peak.Load()
		if growth <= old || m.peak.CompareAndSwap(old, growth) {
			break
		}
	}
	// The live figure is that of the last finished collection, which can be old
	// when the call begins (a lot of memory in use then, freed since): a lower
	// figure seen later is the better baseline.
	m.lowerStart(readMetric(m.live))
	if growth < limit/2 {
		return false
	}
	if time.Since(m.lastGC) < memCheckEvery && growth < 4*limit {
		return false
	}
	runtime.GC()
	m.lastGC = time.Now()
	live := readMetric(m.live)
	m.base = readMetric(m.objects)
	m.lowerStart(live)
	return live > m.startLive+limit
}

// lowerStart moves the live baseline down to live when the live heap is smaller.
func (m *memMeter) lowerStart(live uint64) {
	if live > 0 && live < m.startLive {
		m.startLive = live
	}
}

// peakBytes is the highest growth of the heap objects the call was seen at,
// including right now. It is read after the call, from the calling goroutine.
func (m *memMeter) peakBytes() uint64 {
	s := [1]metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	var now uint64
	if objs := readMetric(&s); objs > m.initial {
		now = objs - m.initial
	}
	return max(m.peak.Load(), now)
}
