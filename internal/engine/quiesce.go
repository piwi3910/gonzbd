package engine

import "context"

// Quiesce stops every running download after its final checkpoint and keeps
// the engine from starting jobs until Unquiesce. The jobs keep the state they
// had (downloading), exactly as after a shutdown, so Reconcile puts them
// back in the queue. It is what a restore of the database does first, so no
// run writes into the database while it is replaced. It returns when every
// run has ended or ctx is done.
func (e *Engine) Quiesce(ctx context.Context) error {
	e.quiesced.Store(true)
	e.mu.Lock()
	handles := make([]*runHandle, 0, len(e.running))
	for _, h := range e.running {
		handles = append(handles, h)
	}
	e.mu.Unlock()
	for _, h := range handles {
		h.cancel(errLeftDownloading)
	}
	for _, h := range handles {
		select {
		case <-h.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// Unquiesce lets the engine start jobs again.
func (e *Engine) Unquiesce() { e.quiesced.Store(false) }
