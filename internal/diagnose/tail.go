package diagnose

import (
	"bytes"
	"strings"
	"sync"
)

// Tail keeps the last log lines in memory so the support bundle can include
// recent logs. It is an io.Writer to put behind the (already redacting) slog
// handler with io.MultiWriter; the bundle scrubs the lines again.
//
// It is bounded twice: by line count and by line length, so a flood of logs
// or one huge line cannot grow it. When the structured log ring of the
// activity log exists, the bundle should read from that instead.
type Tail struct {
	mu      sync.Mutex
	lines   []string
	next    int
	n       int
	partial []byte
}

// Tail limits.
const (
	// TailLines is how many lines are kept.
	TailLines = 500
	// TailLineBytes is the longest line kept; longer ones are cut.
	TailLineBytes = 2048
)

// NewTail returns a Tail holding the last lines lines (TailLines if <= 0).
func NewTail(lines int) *Tail {
	if lines <= 0 {
		lines = TailLines
	}
	return &Tail{lines: make([]string, lines)}
}

// Write implements io.Writer. It never fails and never blocks the logger.
func (t *Tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	data := p
	if len(t.partial) > 0 {
		data = append(t.partial, p...)
		t.partial = nil
	}
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		t.add(data[:i])
		data = data[i+1:]
	}
	if len(data) > 0 {
		t.partial = append([]byte(nil), data[:min(len(data), TailLineBytes)]...)
	}
	return len(p), nil
}

func (t *Tail) add(line []byte) {
	if len(line) > TailLineBytes {
		line = line[:TailLineBytes]
	}
	t.lines[t.next] = string(line)
	t.next = (t.next + 1) % len(t.lines)
	t.n = min(t.n+1, len(t.lines))
}

// Lines returns the kept lines, oldest first.
func (t *Tail) Lines() []string {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, 0, t.n)
	start := (t.next - t.n + len(t.lines)) % len(t.lines)
	for i := range t.n {
		out = append(out, t.lines[(start+i)%len(t.lines)])
	}
	return out
}

// Text returns the kept lines joined by newlines.
func (t *Tail) Text() string {
	l := t.Lines()
	if len(l) == 0 {
		return ""
	}
	return strings.Join(l, "\n") + "\n"
}
