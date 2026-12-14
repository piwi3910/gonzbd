package settings

import (
	"context"
	"fmt"
	"strconv"
)

// KeyPropagationDelay is the setting that holds back very new posts (GONZBD-178).
const KeyPropagationDelay = "propagation_delay_minutes"

// MaxPropagationDelay is the longest propagation delay, in minutes: a day.
const MaxPropagationDelay = 1440

// PropagationDelay returns how many minutes a job whose newest article is
// younger than that waits before it starts; 0, the default, holds nothing.
func (st *Store) PropagationDelay(ctx context.Context) (int, error) {
	n, err := st.getInt(ctx, KeyPropagationDelay, 0)
	if n < 0 || n > MaxPropagationDelay {
		n = 0 // a damaged value holds nothing
	}
	return n, err
}

// SetPropagationDelay stores the delay in minutes, 0 to MaxPropagationDelay.
func (st *Store) SetPropagationDelay(ctx context.Context, minutes int) error {
	if minutes < 0 || minutes > MaxPropagationDelay {
		return fmt.Errorf("settings: propagation delay %d is outside 0 to %d minutes", minutes, MaxPropagationDelay)
	}
	return st.Set(ctx, KeyPropagationDelay, strconv.Itoa(minutes))
}
