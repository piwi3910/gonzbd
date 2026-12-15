package stats

import (
	"context"
	"fmt"
	"time"
)

// hourLayout is the layout of an hour bucket: the UTC hour, so a bucket maps to
// one instant whatever the zone and daylight saving do.
const hourLayout = "2006-01-02T15"

// HourKey is the bucket (UTC hour) that t falls in.
func HourKey(t time.Time) string { return t.UTC().Format(hourLayout) }

// ServerHour is what one server delivered in one UTC hour (GONZBD-243).
type ServerHour struct {
	// Start is the beginning of the UTC hour.
	Start    time.Time
	ServerID string
	Bytes    int64
	// Active is the time the server was moving bytes, so Bytes over Active is
	// its speed while it worked.
	Active              time.Duration
	OK, Missing, Failed int64
}

// ServerHours returns the hourly rows of every server from the hour of since on,
// oldest first. What is counted but not yet flushed is left out.
func (s *Service) ServerHours(ctx context.Context, since time.Time) ([]ServerHour, error) {
	rows, err := s.o.Store.Read().QueryContext(ctx, `SELECT hour_start, server_id, bytes, active_ms, ok, missing, failed
		FROM stats_hour_server WHERE hour_start >= ? ORDER BY hour_start, server_id`, HourKey(since))
	if err != nil {
		return nil, fmt.Errorf("stats: server hours: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ServerHour
	for rows.Next() {
		var h ServerHour
		var start string
		var ms int64
		if err := rows.Scan(&start, &h.ServerID, &h.Bytes, &ms, &h.OK, &h.Missing, &h.Failed); err != nil {
			return nil, err
		}
		t, err := time.ParseInLocation(hourLayout, start, time.UTC)
		if err != nil {
			continue
		}
		h.Start, h.Active = t, time.Duration(ms)*time.Millisecond
		out = append(out, h)
	}
	return out, rows.Err()
}
