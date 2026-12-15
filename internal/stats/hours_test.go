package stats

import (
	"context"
	"testing"
	"time"
)

// TestServerHourRows: GONZBD-243. The statistics keep, per server and UTC hour,
// the bytes, the time the server was moving them and the answers, written in
// batches; the rows older than the retention are pruned and a reset empties
// them.
// Fails if: bytes or answers are lost or counted twice, idle samples count as
// active time, the hour is not the UTC hour, old rows stay, or Reset keeps them.
func TestServerHourRows(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.now = time.Date(2026, 12, 12, 15, 59, 50, 0, time.UTC)
	e.srv = []ServerInfo{{ID: "s1", Name: "Alpha"}}
	e.svc.Sample() // the baseline
	step := func(dBytes, dOK, dMissing, dFailed int64) {
		e.now = e.now.Add(5 * time.Second)
		e.srv[0].Bytes += dBytes
		e.srv[0].OK += dOK
		e.srv[0].Missing += dMissing
		e.srv[0].Failed += dFailed
		e.svc.Sample()
	}
	step(1000, 10, 1, 0) // 15:59:55, moving
	step(0, 0, 0, 0)     // 16:00:00, idle: nothing is counted
	step(2000, 20, 0, 2) // 16:00:05, moving, in the next UTC hour
	e.flush()

	rows, err := e.svc.ServerHours(ctx, e.now.Add(-48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("%d rows, want 2: %+v", len(rows), rows)
	}
	first, second := rows[0], rows[1]
	if !first.Start.Equal(time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)) || first.Bytes != 1000 || first.OK != 10 || first.Missing != 1 || first.Failed != 0 || first.Active != 5*time.Second {
		t.Errorf("first hour %+v, want 15:00Z with 1000 bytes, 10 ok, 1 missing and 5 s active", first)
	}
	if !second.Start.Equal(time.Date(2026, 12, 12, 16, 0, 0, 0, time.UTC)) || second.Bytes != 2000 || second.OK != 20 || second.Failed != 2 || second.Active != 5*time.Second {
		t.Errorf("second hour %+v, want 16:00Z with 2000 bytes, 20 ok, 2 failed and 5 s active (the idle sample adds nothing)", second)
	}
	if e.count("stats_hour_server") != 2 {
		t.Fatalf("%d stored rows", e.count("stats_hour_server"))
	}

	// Older than the retention: pruned; the recent rows stay.
	e.now = e.now.Add(HourRetention + 2*time.Hour)
	e.srv[0].Bytes += 10
	e.srv[0].OK += 1
	e.svc.Sample()
	e.svc.Sample()
	e.flush()
	if err := e.svc.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	rows, _ = e.svc.ServerHours(ctx, time.Time{})
	for _, r := range rows {
		if r.Start.Before(e.now.Add(-HourRetention)) {
			t.Errorf("row of %s survived the prune", r.Start)
		}
	}

	if err := e.svc.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.count("stats_hour_server"); n != 0 {
		t.Errorf("%d hourly rows after Reset", n)
	}
}
