package activity

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Quota alert settings (GONZBD-184).
const (
	keyQuotaAlerts = "quota_alert_thresholds"
	// maxQuotaThresholds bounds the list a user can set.
	maxQuotaThresholds = 6
)

// DefaultQuotaThresholds are the shares of a server's quota, in percent, at
// which an alert fires once per quota period.
var DefaultQuotaThresholds = []int{75, 90, 100}

// QuotaAlertSettings says when a server's quota raises an alert. With
// Enabled false nothing fires; Thresholds stay stored for turning it back on.
type QuotaAlertSettings struct {
	Enabled    bool  `json:"enabled"`
	Thresholds []int `json:"thresholds"`
}

// QuotaAlerts stores the alert thresholds and the thresholds already
// announced in each quota period. Only the main process writes it.
type QuotaAlerts struct{ st *store.Store }

// NewQuotaAlerts returns the quota alert store on st.
func NewQuotaAlerts(st *store.Store) *QuotaAlerts { return &QuotaAlerts{st: st} }

// Settings reads the thresholds; the defaults apply until they are set.
func (q *QuotaAlerts) Settings(ctx context.Context) QuotaAlertSettings {
	s := QuotaAlertSettings{Enabled: true, Thresholds: slices.Clone(DefaultQuotaThresholds)}
	var v string
	if q.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, keyQuotaAlerts).Scan(&v) != nil {
		return s
	}
	var got QuotaAlertSettings
	if json.Unmarshal([]byte(v), &got) != nil {
		return s
	}
	if _, err := got.normalize(); err != nil {
		return s
	}
	return got
}

func (s *QuotaAlertSettings) normalize() (QuotaAlertSettings, error) {
	if len(s.Thresholds) == 0 || len(s.Thresholds) > maxQuotaThresholds {
		return *s, fmt.Errorf("choose 1 to %d thresholds, or turn the alerts off", maxQuotaThresholds)
	}
	for _, t := range s.Thresholds {
		if t < 1 || t > 100 {
			return *s, fmt.Errorf("a threshold must be 1 to 100 percent")
		}
	}
	sort.Ints(s.Thresholds)
	s.Thresholds = slices.Compact(s.Thresholds)
	return *s, nil
}

// SetSettings validates and stores the thresholds.
func (q *QuotaAlerts) SetSettings(ctx context.Context, s QuotaAlertSettings) (QuotaAlertSettings, error) {
	if s.Thresholds == nil {
		s.Thresholds = []int{}
	}
	s.Thresholds = slices.Clone(s.Thresholds)
	if _, err := s.normalize(); err != nil {
		return s, err
	}
	b, _ := json.Marshal(s)
	err := q.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			keyQuotaAlerts, string(b), time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	return s, err
}

// fired returns the thresholds already announced for a server in a period.
func (q *QuotaAlerts) fired(ctx context.Context, server, period string) (map[int]bool, error) {
	rows, err := q.st.Read().QueryContext(ctx, `SELECT threshold FROM quota_alerts WHERE server_id = ? AND period = ?`, server, period)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[int]bool{}
	for rows.Next() {
		var t int
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out[t] = true
	}
	return out, rows.Err()
}

// mark records thresholds as announced and forgets the server's older periods.
func (q *QuotaAlerts) mark(ctx context.Context, server, period string, ts []int, now time.Time) error {
	return q.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM quota_alerts WHERE server_id = ? AND period <> ?`, server, period); err != nil {
			return err
		}
		for _, t := range ts {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO quota_alerts(server_id, period, threshold, fired_at) VALUES (?, ?, ?, ?)`,
				server, period, t, now.UTC().Format(time.RFC3339)); err != nil {
				return err
			}
		}
		return nil
	})
}
