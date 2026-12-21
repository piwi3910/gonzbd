package engine

import (
	"context"
	"sync"
)

// durableGate is the point in a job's tail at which its downloaded data is
// fsynced and the checkpoint that records it has committed. Post-processing
// starts before it (see runJob) and writes nothing about the job until it is
// open.
type durableGate struct{ done chan struct{} }

// gates are the jobs whose final checkpoint is running. A job that is not in
// it (a restart, a retry, no overlap) has no gate to wait for.
type gates struct {
	mu sync.Mutex
	m  map[string]*durableGate
}

func (e *Engine) openGate(id string) *durableGate {
	g := &durableGate{done: make(chan struct{})}
	e.gates.mu.Lock()
	if e.gates.m == nil {
		e.gates.m = map[string]*durableGate{}
	}
	e.gates.m[id] = g
	e.gates.mu.Unlock()
	return g
}

// openedGate opens the gate of the job: its final checkpoint committed (or
// failed; a failure is logged and the job goes on, as it always has).
func (e *Engine) openedGate(id string) {
	e.gates.mu.Lock()
	g := e.gates.m[id]
	e.gates.mu.Unlock()
	if g != nil {
		g.once()
	}
}

func (g *durableGate) once() {
	select {
	case <-g.done:
	default:
		close(g.done)
	}
}

// closeGate opens g if it is still closed and forgets it; deferred, so no exit
// of runJob leaves a post-processing run waiting.
func (e *Engine) closeGate(id string, g *durableGate) {
	g.once()
	e.gates.mu.Lock()
	if e.gates.m[id] == g {
		delete(e.gates.m, id)
	}
	e.gates.mu.Unlock()
}

// DurablePending reports whether the job's final checkpoint is still running.
func (e *Engine) DurablePending(id string) bool {
	e.gates.mu.Lock()
	g := e.gates.m[id]
	e.gates.mu.Unlock()
	if g == nil {
		return false
	}
	select {
	case <-g.done:
		return false
	default:
		return true
	}
}

// AwaitDurable blocks until the job's final checkpoint committed (at once when
// none is running) or ctx ends.
func (e *Engine) AwaitDurable(ctx context.Context, id string) error {
	e.gates.mu.Lock()
	g := e.gates.m[id]
	e.gates.mu.Unlock()
	if g == nil {
		return ctx.Err()
	}
	select {
	case <-g.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
