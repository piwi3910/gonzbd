package debrid

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"
)

// The warning period of a premium that is about to end (GONZBD-328): how many days before the end
// the user is told, once. It is a setting of the notifications, kept in the settings table.
const (
	keyWarningDays = "debrid_expiry_warning_days"
	// DefaultWarningDays is the warning period until it is set.
	DefaultWarningDays = 7
	// MaxWarningDays bounds the setting.
	MaxWarningDays = 90
)

// Expiry events (the state param of debrid.premium_expiring).
const (
	// ExpiryEnding is a premium that nears its end: the warning, raised once for each end date.
	ExpiryEnding = "expiring"
	// ExpiryEnded is a premium that ended, raised once more for the same end date.
	ExpiryEnded = "ended"
)

// WarningDays reads the warning period in days.
func (r *Accounts) WarningDays(ctx context.Context) int {
	var v string
	if r.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, keyWarningDays).Scan(&v) == nil {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= MaxWarningDays {
			return n
		}
	}
	return DefaultWarningDays
}

// SetWarningDays stores the warning period; it must be 1 to MaxWarningDays days.
func (r *Accounts) SetWarningDays(ctx context.Context, days int) error {
	if days < 1 || days > MaxWarningDays {
		return fmt.Errorf("%w: the warning is 1 to %d days", ErrInvalid, MaxWarningDays)
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			keyWarningDays, strconv.Itoa(days), time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}
