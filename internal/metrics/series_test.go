package metrics

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func seriesSummary(at time.Time, net float64) *Summary {
	return &Summary{
		Time: at, IntervalSeconds: 2, NetworkBytesPerSec: net, DecodedBytesPerSec: net * 0.9,
		Process: ProcessSummary{CPUPercent: 12, ResidentBytes: 1 << 28},
		Local:   LocalSummary{WriteBacklogBytes: 4096},
		Servers: []ServerSummary{
			{ID: "a", NetworkBytesPerSec: net / 2, DecodedBytesPerSec: net * 0.45, ActiveConns: 4, LatencyMs: 30},
			{ID: "b", NetworkBytesPerSec: net / 2, DecodedBytesPerSec: net * 0.45, ActiveConns: 6, LatencyMs: 50},
		},
	}
}

func TestSeriesRingBounded(t *testing.T) {
	// Fails if the ring grows with the number of samples, if it keeps more
	// than 24 hours, or if a removed server's series is never released.
	s := NewSeries()
	g, per := s.Bytes()
	all := SeriesSlots + 7*24*60 + 31*24*6
	if g != 9*all*4 || per != 6*all*4 {
		t.Fatalf("memory per ring: %d, %d", g, per)
	}
	t0 := time.Unix(1_700_000_000, 0)
	// Three days of two-second samples.
	for i := 0; i < 3*24*3600/2; i++ {
		s.Observe(seriesSummary(t0.Add(time.Duration(i)*2*time.Second), 1000))
	}
	if len(s.global.r[0].data) != 9*SeriesSlots || len(s.servers) != 2 || len(s.servers["a"].r[0].data) != 6*SeriesSlots {
		t.Fatalf("ring sizes changed: global %d, servers %d", len(s.global.r[0].data), len(s.servers))
	}
	res, err := s.Query(24*time.Hour, time.Hour, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Points != 24 || len(res.NetworkBytesPerSec) != 24 || len(res.MemoryBytes) != 24 {
		t.Fatalf("points: %+v", res)
	}
	for i, v := range res.NetworkBytesPerSec {
		if v != 1000 {
			t.Fatalf("bucket %d = %v, want 1000 (a day is still covered after three)", i, v)
		}
	}
	if _, err := s.Query(32*24*time.Hour, time.Hour, ""); err == nil {
		t.Fatal("a window over 31d must be refused")
	}
	// Server "b" disappears; after a full window it is released.
	only := func(at time.Time) *Summary {
		x := seriesSummary(at, 1000)
		x.Servers = x.Servers[:1]
		return x
	}
	end := t0.Add(40 * 24 * time.Hour)
	for i := 0; i < 100; i++ {
		s.Observe(only(end.Add(time.Duration(i) * 2 * time.Second)))
	}
	if _, ok := s.servers["b"]; ok || len(s.servers) != 1 {
		t.Fatalf("removed server still held: %d series", len(s.servers))
	}
	if _, err := s.Query(time.Hour, time.Minute, "b"); !errors.Is(err, ErrUnknownServer) {
		t.Fatalf("err = %v", err)
	}
}

func TestSeriesDownsampleAndGaps(t *testing.T) {
	// Fails if buckets are not the mean of their slots, or a stall (no
	// samples) is drawn as zero instead of a gap.
	s := NewSeries()
	t0 := time.Unix(1_700_000_000, 0).Truncate(time.Minute)
	for i := 0; i < 30; i++ { // minute 0: 100 B/s
		s.Observe(seriesSummary(t0.Add(time.Duration(i)*2*time.Second), 100))
	}
	// minute 1 has no samples; minute 2: 300 B/s.
	for i := 0; i < 30; i++ {
		s.Observe(seriesSummary(t0.Add(2*time.Minute+time.Duration(i)*2*time.Second), 300))
	}
	res, err := s.Query(3*time.Minute, time.Minute, "")
	if err != nil {
		t.Fatal(err)
	}
	n := res.NetworkBytesPerSec
	if len(n) != 3 || n[0] != 100 || !math.IsNaN(float64(n[1])) || n[2] != 300 {
		t.Fatalf("buckets = %v", n)
	}
	b, _ := json.Marshal(res)
	var back map[string][]any
	_ = json.Unmarshal(b, &back)
	if back["network_bytes_per_sec"][1] != nil {
		t.Fatalf("a gap must be null: %s", b)
	}
	sv, err := s.Query(3*time.Minute, time.Minute, "a")
	if err != nil || sv.Server != "a" || sv.NetworkBytesPerSec[0] != 50 || sv.Connections[2] != 4 || sv.LatencyMs[0] != 30 || sv.CPUPercent != nil {
		t.Fatalf("server series: %+v %v", sv, err)
	}
}

func TestSeriesHandler(t *testing.T) {
	// Fails if the route stops validating its parameters or serving columns.
	s := &Sampler{Series: NewSeries()}
	s.Series.Observe(seriesSummary(time.Now(), 500))
	mux := http.NewServeMux()
	s.Routes(mux)
	get := func(q string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/metrics/series"+q, nil))
		return rec
	}
	if rec := get("?window=1h&step=60s"); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	} else {
		var r SeriesResult
		if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Points != 60 || r.StepSeconds != 60 {
			t.Fatalf("%+v %v", r, err)
		}
	}
	for q, code := range map[string]int{"?window=x": 400, "?window=800h": 400, "?window=1h&step=nope": 400, "?server=zzz": 404, "": 200} {
		if rec := get(q); rec.Code != code {
			t.Errorf("%q: %d, want %d", q, rec.Code, code)
		}
	}
}

func BenchmarkSeriesSample(b *testing.B) {
	s := NewSeries()
	sum := seriesSummary(time.Unix(1_700_000_000, 0), 1000)
	s.Observe(sum) // allocates the server rings once
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sum.Time = sum.Time.Add(2 * time.Second) // crosses a slot every fifth sample
		s.Observe(sum)
	}
}

func TestSeriesSampleAllocatesNothing(t *testing.T) {
	// Fails if a sample tick allocates (the series is on the sampler's path).
	s := NewSeries()
	sum := seriesSummary(time.Unix(1_700_000_000, 0), 1000)
	s.Observe(sum)
	if n := testing.AllocsPerRun(200, func() {
		sum.Time = sum.Time.Add(2 * time.Second)
		s.Observe(sum)
	}); n != 0 {
		t.Fatalf("%v allocations per sample", n)
	}
}
