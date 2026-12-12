package par2

import "sync/atomic"

// tracker counts bytes of work done and expected and hands both to fn after
// every step. A nil tracker does nothing, so the hot loops call it without a
// check; with a tracker a step costs two atomic operations and the call.
type tracker struct {
	done, total atomic.Int64
	fn          func(done, total int64)
}

func newTracker(fn func(done, total int64)) *tracker {
	if fn == nil {
		return nil
	}
	return &tracker{fn: fn}
}

func (t *tracker) grow(n int64) {
	if t != nil {
		t.total.Add(n)
	}
}

func (t *tracker) add(n int64) {
	if t == nil {
		return
	}
	total := t.total.Load()
	t.fn(min(t.done.Add(n), total), total)
}
