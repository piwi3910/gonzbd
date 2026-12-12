package servers

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// forecastDays is how many local days the daily rate averages over: today so
// far and the six before it.
const forecastDays = 7

// minForecastSpan stops a server that just started from extrapolating a few
// minutes of traffic over a whole day.
const minForecastSpan = time.Hour

// Forecast says how long a server's quota lasts at its current daily rate.
type Forecast struct {
	ServerID       string `json:"server_id"`
	QuotaBytes     int64  `json:"quota_bytes"` // 0 = no quota, nothing to forecast
	QuotaPeriod    string `json:"quota_period"`
	UsedBytes      int64  `json:"used_bytes"`
	RemainingBytes int64  `json:"remaining_bytes"`
	// DailyRateBytes is the average bytes per day over the last seven local
	// days (or since the server was added, when that is shorter), today so far
	// included.
	DailyRateBytes float64 `json:"daily_rate_bytes"`
	// DaysLeft is the remaining bytes over the daily rate; null without a
	// quota or while the server is idle. 0 once the quota is used up.
	DaysLeft *float64 `json:"days_left"`
	// RunOutDate is the local date the quota runs out (YYYY-MM-DD), null when
	// DaysLeft is.
	RunOutDate *string `json:"run_out_date"`
	// NextReset is when the quota period renews; null for a block quota.
	NextReset *time.Time `json:"next_reset"`
	// ResetsFirst is set when the period renews before the quota would run out.
	ResetsFirst bool `json:"resets_before_run_out"`
}

// Forecast computes the quota forecast of one server. The boolean is false
// for an unknown server.
func (m *Manager) Forecast(ctx context.Context, id string) (Forecast, bool, error) {
	m.mu.RLock()
	e := m.entries[id]
	m.mu.RUnlock()
	if e == nil {
		return Forecast{}, false, nil
	}
	now := m.o.Now()
	_, next := e.roll(now)
	f := Forecast{ServerID: id, QuotaBytes: e.srv.QuotaBytes, QuotaPeriod: e.srv.QuotaPeriod, UsedBytes: e.usage.Load()}
	if !next.IsZero() {
		f.NextReset = &next
	}

	y, mo, d := now.Date()
	from := time.Date(y, mo, d-(forecastDays-1), 0, 0, 0, 0, now.Location())
	if c := e.srv.CreatedAt; c.After(from) {
		from = c
	}
	total := e.today.Load()
	today := dayOf(now)
	rows, err := m.st.Read().QueryContext(ctx, `SELECT bytes FROM server_daily WHERE server_id = ? AND day >= ? AND day < ?`,
		id, dayOf(from.In(now.Location())), today)
	if err != nil {
		return Forecast{}, true, fmt.Errorf("servers: forecast: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var b int64
		if err := rows.Scan(&b); err != nil {
			return Forecast{}, true, fmt.Errorf("servers: forecast: %w", err)
		}
		total += b
	}
	if err := rows.Err(); err != nil {
		return Forecast{}, true, fmt.Errorf("servers: forecast: %w", err)
	}
	span := max(now.Sub(from), minForecastSpan)
	f.DailyRateBytes = float64(total) / (float64(span) / float64(24*time.Hour))

	if f.QuotaBytes <= 0 {
		return f, true, nil
	}
	f.RemainingBytes = max(f.QuotaBytes-f.UsedBytes, 0)
	var days float64
	switch {
	case f.RemainingBytes == 0:
		days = 0
	case f.DailyRateBytes > 0:
		days = float64(f.RemainingBytes) / f.DailyRateBytes
	default:
		return f, true, nil
	}
	out := now.Add(time.Duration(days * float64(24*time.Hour)))
	date := dayOf(out)
	f.DaysLeft, f.RunOutDate = &days, &date
	f.ResetsFirst = f.NextReset != nil && f.NextReset.Before(out) && f.RemainingBytes > 0
	return f, true, nil
}

func (m *Manager) handleForecast(w http.ResponseWriter, r *http.Request) {
	f, ok, err := m.Forecast(r.Context(), r.PathValue("id"))
	switch {
	case err != nil:
		writeErr(w, err)
	case !ok:
		writeErr(w, ErrNotFound)
	default:
		writeJSON(w, http.StatusOK, f)
	}
}
