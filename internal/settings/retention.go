package settings

import (
	"context"
	"errors"
	"fmt"
	"strconv"
)

// Keys for history retention (GONZBD-75). Both limits only ever remove
// history rows; published output is never touched.
const (
	KeyHistoryRetentionDays  = "history_retention_days"  // 0 keeps history forever
	KeyHistoryRetentionCount = "history_retention_count" // 0 means no cap
)

func (st *Store) getNonNegative(ctx context.Context, key string) (int, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("settings: %s holds %q, want a non-negative integer", key, v)
	}
	return n, nil
}

// HistoryRetention returns the retention limits: jobs finished more than
// days days ago go, and so do jobs beyond the newest count. 0 disables a limit.
func (st *Store) HistoryRetention(ctx context.Context) (days, count int, err error) {
	if days, err = st.getNonNegative(ctx, KeyHistoryRetentionDays); err != nil {
		return 0, 0, err
	}
	count, err = st.getNonNegative(ctx, KeyHistoryRetentionCount)
	return days, count, err
}

// SetHistoryRetention stores both retention limits.
func (st *Store) SetHistoryRetention(ctx context.Context, days, count int) error {
	if days < 0 || count < 0 {
		return errors.New("settings: retention limits must not be negative")
	}
	if err := st.Set(ctx, KeyHistoryRetentionDays, strconv.Itoa(days)); err != nil {
		return err
	}
	return st.Set(ctx, KeyHistoryRetentionCount, strconv.Itoa(count))
}
