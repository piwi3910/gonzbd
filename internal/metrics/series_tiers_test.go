package metrics

import (
	"context"
	"database/sql"
	"math"
	"path/filepath"
	"testing"
	"time"
)

const dayRate = 100.0 // network bytes per second on the first day; day d runs at dayRate*(d+1)

// feedDays feeds whole days from t0 with a rate that differs per day.
func feedDays(s *Series, t0 time.Time, days int) {
	for d := 0; d < days; d++ {
		feed(s, t0.Add(time.Duration(d)*24*time.Hour), 24*3600, dayRate*float64(d+1))
	}
}

func rateAt(t0, at time.Time) float64 {
	return dayRate * float64(int(at.Sub(t0)/(24*time.Hour))+1)
}

func TestSeriesOldHistoryAtTierResolution(t *testing.T) {
	// Fails without the tiers: a 7d or 30d window was refused and nothing older
	// than 24h existed.
	t0 := time.Unix(1_700_000_000, 0).Truncate(24 * time.Hour)
	s := NewSeries()
	feedDays(s, t0, 9)
	for _, c := range []struct {
		window, step time.Duration
		interval     int
		points       int
	}{
		{24 * time.Hour, time.Hour, 10, 24},
		{7 * 24 * time.Hour, time.Hour, 60, 168},
		{30 * 24 * time.Hour, 6 * time.Hour, 600, 120},
	} {
		res, err := s.Query(c.window, c.step, "")
		if err != nil {
			t.Fatalf("%v: %v", c.window, err)
		}
		if res.IntervalSeconds != c.interval || res.Points != c.points {
			t.Fatalf("%v: interval %d points %d, want %d, %d", c.window, res.IntervalSeconds, res.Points, c.interval, c.points)
		}
		var checked int
		for j, v := range res.NetworkBytesPerSec {
			lo := res.Start.Add(time.Duration(j) * c.step)
			hi := lo.Add(c.step - time.Second)
			if lo.Before(t0) {
				if hi.Before(t0) && v == v {
					t.Fatalf("%v: bucket %d before any data holds %v", c.window, j, v)
				}
				continue
			}
			if rateAt(t0, lo) != rateAt(t0, hi) {
				continue // the bucket straddles two days
			}
			if math.Abs(float64(v)-rateAt(t0, lo)) > 0.5 {
				t.Fatalf("%v: bucket %d = %v, want %v", c.window, j, v, rateAt(t0, lo))
			}
			checked++
		}
		if checked < c.points/2 && c.window <= 7*24*time.Hour {
			t.Fatalf("%v: only %d buckets checked", c.window, checked)
		}
	}
	// A window older than a day must really reach the older days.
	res, _ := s.Query(7*24*time.Hour, 6*time.Hour, "")
	if res.NetworkBytesPerSec[0] == res.NetworkBytesPerSec[len(res.NetworkBytesPerSec)-1] {
		t.Fatalf("the oldest and newest day look the same: %v", res.NetworkBytesPerSec)
	}
}

func TestSeriesRollupMath(t *testing.T) {
	// Fails if a rollup is not the mean of its slots (rates, gauges) and the sum
	// of its slots (bytes), or if a missing slot is counted as zero.
	t0 := time.Unix(1_700_000_000, 0).Truncate(time.Hour)
	s := NewSeries()
	// First minute: 100 B/s for 30 s, nothing for 30 s; second minute 300 B/s.
	feed(s, t0, 30, 100)
	feed(s, t0.Add(time.Minute), 60, 300)
	feed(s, t0.Add(2*time.Minute), 4, 1) // completes minute 1
	if got := s.global.r[1].at(chNetwork, t0.Unix()/60); got != 100 {
		t.Fatalf("minute mean %v, want 100 (slots without samples are not zeros)", got)
	}
	if got := s.global.r[1].at(chNetwork, t0.Unix()/60+1); got != 300 {
		t.Fatalf("second minute mean %v", got)
	}
	// 15 samples of 2 s at 100 B/s network: exactly 3000 bytes, decoded 2700.
	if got := s.global.r[1].at(chNetBytes, t0.Unix()/60); got != 3000 {
		t.Fatalf("minute bytes %v, want 3000", got)
	}
	if got := s.global.r[1].at(chDecBytes, t0.Unix()/60+1); got != 300*0.9*60 {
		t.Fatalf("minute decoded bytes %v", got)
	}
	if got := s.global.r[1].at(chConns, t0.Unix()/60+1); got != 10 {
		t.Fatalf("a gauge is a mean: %v", got)
	}
	// Ten complete minutes make a tier-2 slot: mean of the tier-1 means.
	s2 := NewSeries()
	for m := 0; m < 21; m++ {
		feed(s2, t0.Add(time.Duration(m)*time.Minute), 60, float64(100*(m%10+1)))
	}
	if got := s2.global.r[2].at(chNetwork, t0.Unix()/600); got != 550 {
		t.Fatalf("ten-minute mean %v, want 550", got)
	}
	if got := s2.global.r[2].at(chNetBytes, t0.Unix()/600); got != 550*600 {
		t.Fatalf("ten-minute bytes %v, want %v", got, 550*600)
	}
}

func TestSeriesBytesTotalsAcrossTiersAndRestart(t *testing.T) {
	// Fails if byte totals are rebuilt from averaged rates, differ between the
	// tiers, differ between the servers and the global figure, or change over a
	// restart. Downtime counts as zero bytes.
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "s.db")
	st := openSeriesDB(t, path)
	addServers(t, st, "a", "b")
	p := &SeriesStore{St: st}
	t0 := time.Unix(1_700_000_000, 0).Truncate(24 * time.Hour)
	s := NewSeries()
	feedDays(s, t0, 3) // 100, 200, 300 B/s network, decoded x0.9
	if err := p.Flush(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	want := 0.9 * (100 + 200 + 300) * 86400
	check := func(label string, s *Series, extra float64) {
		t.Helper()
		for _, w := range []time.Duration{time.Hour, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour, 30 * 24 * time.Hour} {
			step := map[time.Duration]time.Duration{time.Hour: time.Minute, 6 * time.Hour: 5 * time.Minute, 24 * time.Hour: 15 * time.Minute, 7 * 24 * time.Hour: time.Hour, 30 * 24 * time.Hour: 24 * time.Hour}[w]
			r, err := s.QueryServers(w, step)
			if err != nil {
				t.Fatalf("%s %v: %v", label, w, err)
			}
			var sum float64
			for _, sv := range r.Servers {
				sum += sv.DecodedTotal
				if sv.DecodedTotal != sv.DecodedBytes.sum() {
					t.Fatalf("%s: server total differs from its buckets", label)
				}
			}
			if math.Abs(sum-r.DecodedBytesTotal) > r.DecodedBytesTotal*1e-4+1 || len(r.Servers) != 2 {
				t.Fatalf("%s %v: servers add up to %v, global %v", label, w, sum, r.DecodedBytesTotal)
			}
			if w >= 7*24*time.Hour {
				if math.Abs(r.DecodedBytesTotal-want-extra) > want*1e-4 {
					t.Fatalf("%s %v: total %v, want %v", label, w, r.DecodedBytesTotal, want+extra)
				}
			}
		}
	}
	check("live", s, 0)
	_ = st.Close()

	// Restart two hours after the last sample: the downtime adds nothing.
	st2 := openSeriesDB(t, path)
	p2 := &SeriesStore{St: st2}
	s2 := NewSeries()
	restart := t0.Add(3*24*time.Hour + 2*time.Hour)
	if err := p2.Load(ctx, s2, restart); err != nil {
		t.Fatal(err)
	}
	check("restarted", s2, 0)
	feed(s2, restart, 600, 1000) // ten more minutes
	check("after more samples", s2, 0.9*1000*600)
}

func TestSeriesTiersPrunedAndServerDropped(t *testing.T) {
	// Fails if a tier outgrows its window (the table would grow forever) or a
	// deleted server's rollups stay behind.
	ctx := context.Background()
	st := openSeriesDB(t, filepath.Join(t.TempDir(), "s.db"))
	addServers(t, st, "a", "b")
	p := &SeriesStore{St: st}
	s := NewSeries()
	t0 := time.Unix(1_700_000_000, 0)
	for d := 0; d < 40; d++ {
		feed(s, t0.Add(time.Duration(d)*24*time.Hour), 24*3600, 1000)
		if err := p.Flush(ctx, s, false); err != nil {
			t.Fatal(err)
		}
	}
	for tier, max := range map[int]int{1: 7 * 24 * 60, 2: 31 * 24 * 6} {
		var n int
		var oldest int64
		if err := st.Read().QueryRow(`SELECT count(*), min(slot) FROM series_rollups WHERE tier = ? AND scope = 'global'`, tier).Scan(&n, &oldest); err != nil {
			t.Fatal(err)
		}
		if n == 0 || n > max {
			t.Fatalf("tier %d holds %d rows, want 1..%d", tier, n, max)
		}
		if newest := s.global.r[tier].slot; oldest <= newest-int64(max) {
			t.Fatalf("tier %d keeps slot %d, older than its window before %d", tier, oldest, newest)
		}
	}
	if n := countRows(t, st, `WHERE scope = 'global'`); n > SeriesSlots {
		t.Fatalf("tier 0 holds %d rows", n)
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error { _, err := tx.Exec(`DELETE FROM servers WHERE id = 'b'`); return err }); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := st.Read().QueryRow(`SELECT count(*) FROM series_rollups WHERE scope = 's:b'`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d rollup rows of the deleted server remain (%v)", left, err)
	}
	if err := p.Flush(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.QueryServers(7*24*time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Query(7*24*time.Hour, time.Hour, "b"); err == nil {
		t.Fatal("the deleted server must be gone from memory")
	}
}
