package servers

import (
	"context"
	"errors"
)

// Toggle turns servers on and off for the schedule's disable_server rules
// (GONZBD-157): the same change the server's own enabled switch makes, stored
// and then picked up by the running pool.
type Toggle struct {
	Repo *Repo
	// Manager, when set, reloads the pool after a change.
	Manager *Manager
}

// Enabled reports whether the server is on; found is false when it is gone.
func (t Toggle) Enabled(ctx context.Context, id string) (enabled, found bool, err error) {
	s, err := t.Repo.Get(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return s.Enabled, true, nil
}

// SetEnabled stores the server's enabled flag and reloads the pool.
func (t Toggle) SetEnabled(ctx context.Context, id string, enabled bool) error {
	s, err := t.Repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if s.Enabled == enabled {
		return nil
	}
	s.Enabled = enabled
	if _, err := t.Repo.Update(ctx, s); err != nil {
		return err
	}
	if t.Manager != nil {
		return t.Manager.Reload(ctx)
	}
	return nil
}
