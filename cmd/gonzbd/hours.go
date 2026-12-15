package main

import (
	"context"
	"time"

	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/stats"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// hourSource gives the provider-hours tuner the servers, their routing and the
// hourly statistics (GONZBD-243).
type hourSource struct {
	mgr   *servers.Manager
	stats *stats.Service
}

func (h hourSource) HourServers() []tuning.HourServer { return h.mgr.HourServers() }

func (h hourSource) SetHourAdjust(id string, a tuning.HourAdjust) { h.mgr.SetHourAdjust(id, a) }

func (h hourSource) ServerHours(ctx context.Context, since time.Time) ([]tuning.HourRow, error) {
	rows, err := h.stats.ServerHours(ctx, since)
	if err != nil {
		return nil, err
	}
	out := make([]tuning.HourRow, len(rows))
	for i, r := range rows {
		out[i] = tuning.HourRow{Start: r.Start, ServerID: r.ServerID, Bytes: r.Bytes, Active: r.Active, OK: r.OK, Missing: r.Missing, Failed: r.Failed}
	}
	return out, nil
}
