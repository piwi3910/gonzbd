package settings

import (
	"context"
	"fmt"
	"strconv"
)

// KeyBandwidthPercent holds the limit as a share of the measured line speed
// (GONZBD-157), 0 or absent when the limit is in bytes. The bytes in
// KeyBandwidthLimit are what that share came to when it was applied; they
// are worked out again when the line speed changes.
const KeyBandwidthPercent = "bandwidth_percent"

// MaxBandwidthPercent is the largest percentage of the line speed.
const MaxBandwidthPercent = 100

// BandwidthPercent returns the limit as a percentage of the line speed, 0 when
// the limit is set in bytes or there is none.
func (st *Store) BandwidthPercent(ctx context.Context) (int, error) {
	v, ok, err := st.Get(ctx, KeyBandwidthPercent)
	if err != nil || !ok {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > MaxBandwidthPercent {
		return 0, fmt.Errorf("settings: bad %s %q", KeyBandwidthPercent, v)
	}
	return n, nil
}

// SetBandwidthPercentFrom stores a limit of percent of the line speed, which
// is bytes per second now (0 while no line speed is known: the limit then does
// nothing). source is LimitManual or LimitRule. Any timed limit ends.
func (st *Store) SetBandwidthPercentFrom(ctx context.Context, percent int, bytes int64, source string) error {
	if percent < 1 || percent > MaxBandwidthPercent || bytes < 0 {
		return fmt.Errorf("settings: bad bandwidth percent %d", percent)
	}
	return st.setTx(ctx, map[string]string{
		KeyBandwidthLimit: strconv.FormatInt(bytes, 10), KeyBandwidthPercent: strconv.Itoa(percent), KeyLimitSource: source,
	}, KeyLimitUntil, KeyLimitBefore)
}

// RefreshBandwidthBytes stores the bytes a percentage limit comes to under a
// new line speed; the percentage and the source stay.
func (st *Store) RefreshBandwidthBytes(ctx context.Context, bytes int64) error {
	if bytes < 0 {
		return fmt.Errorf("settings: negative bandwidth limit %d", bytes)
	}
	return st.setTx(ctx, map[string]string{KeyBandwidthLimit: strconv.FormatInt(bytes, 10)})
}
