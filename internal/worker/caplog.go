package worker

import (
	"bytes"
	"fmt"
	"sync"
)

// DefaultLogCap is the per-task log cap when Options.LogCap is zero.
const DefaultLogCap = 1 << 20

// capLog keeps the head and the tail of what is written to it, at most cap
// bytes in total, and says how much it dropped in between. The head shows how
// a tool started, the tail shows why it failed.
type capLog struct {
	mu      sync.Mutex
	head    []byte
	tail    []byte
	half    int
	dropped int64
}

func newCapLog(capBytes int) *capLog {
	if capBytes <= 0 {
		capBytes = DefaultLogCap
	}
	half := capBytes / 2
	if half < 1 {
		half = 1
	}
	return &capLog{half: half}
}

func (c *capLog) Write(p []byte) (int, error) {
	n := len(p)
	c.mu.Lock()
	defer c.mu.Unlock()
	if room := c.half - len(c.head); room > 0 && c.dropped == 0 && len(c.tail) == 0 {
		take := min(room, len(p))
		c.head = append(c.head, p[:take]...)
		p = p[take:]
	}
	if len(p) == 0 {
		return n, nil
	}
	c.tail = append(c.tail, p...)
	// Trim lazily so appends stay amortised O(1).
	if len(c.tail) > 2*c.half {
		cut := len(c.tail) - c.half
		c.dropped += int64(cut)
		c.tail = append(c.tail[:0], c.tail[cut:]...)
	}
	return n, nil
}

func (c *capLog) line(s string) { _, _ = c.Write([]byte(s + "\n")) }

// Bytes returns the captured log, with a truncation marker if anything was
// dropped.
func (c *capLog) Bytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	tail := c.tail
	dropped := c.dropped
	if len(tail) > c.half {
		dropped += int64(len(tail) - c.half)
		tail = tail[len(tail)-c.half:]
	}
	var b bytes.Buffer
	b.Write(c.head)
	if dropped > 0 {
		if len(c.head) > 0 && c.head[len(c.head)-1] != '\n' {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "[... log truncated: %d bytes dropped ...]\n", dropped)
	}
	b.Write(tail)
	return b.Bytes()
}
