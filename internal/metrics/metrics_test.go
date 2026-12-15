package metrics

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHistBucketsAndQuantile(t *testing.T) {
	// Fails if an observation lands in the wrong bucket, the sum or count
	// drift, or the quantile estimate is not the bucket's upper bound.
	h := NewHist([]float64{0.01, 0.1, 1})
	for _, d := range []time.Duration{5 * time.Millisecond, 10 * time.Millisecond, 50 * time.Millisecond, 2 * time.Second} {
		h.Observe(d)
	}
	s := h.Snapshot()
	want := []uint64{2, 1, 0, 1}
	for i, c := range want {
		if s.Counts[i] != c {
			t.Fatalf("counts = %v, want %v", s.Counts, want)
		}
	}
	if s.Count != 4 || s.Sum < 2.064 || s.Sum > 2.066 {
		t.Fatalf("count %d sum %v", s.Count, s.Sum)
	}
	if got := s.Quantile(0.5); got != 0.01 {
		t.Errorf("p50 = %v, want 0.01", got)
	}
	if got := s.Quantile(1); got != 1 { // the +Inf bucket reports the highest finite bound
		t.Errorf("p100 = %v, want 1", got)
	}
}

func TestHistConcurrent(t *testing.T) {
	// Fails if observations are lost under concurrency (run with -race).
	h := NewHist(LatencyBounds)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 1000 {
				h.Observe(time.Millisecond)
			}
		})
	}
	wg.Wait()
	if s := h.Snapshot(); s.Count != 8000 {
		t.Fatalf("count = %d", s.Count)
	}
}

func TestHistVecIsBounded(t *testing.T) {
	// Fails if label values can grow a vector without bound.
	v := NewHistVec("x_seconds", "x", "k", LatencyBounds, 3)
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		v.With(k).Observe(time.Millisecond)
	}
	f := v.Collect()
	if len(f) != 1 || len(f[0].Samples) != 4 { // a, b, c and the shared "other"
		t.Fatalf("samples = %+v", f)
	}
}

func TestWriteTextFormat(t *testing.T) {
	// Fails if the output stops being valid Prometheus text: HELP/TYPE
	// lines, label escaping, cumulative buckets with +Inf, _sum and _count.
	reg := NewRegistry()
	h := NewHist([]float64{0.1, 1})
	h.Observe(50 * time.Millisecond)
	h.Observe(500 * time.Millisecond)
	h.Observe(5 * time.Second)
	reg.Register(CollectorFunc(func() []Family {
		return []Family{
			Counter("t_bytes_total", "Bytes.\nSecond line.", 42, Label{"server", `a "b"\c`}),
			Gauge("t_depth", "Depth.", 2.5),
			HistogramFamily("t_latency_seconds", "Latency.", h.Snapshot(), Label{"server", "s1"}),
		}
	}))
	var buf bytes.Buffer
	if err := WriteText(&buf, reg.Gather()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		"# HELP t_bytes_total Bytes.\\nSecond line.\n",
		"# TYPE t_bytes_total counter\n",
		`t_bytes_total{server="a \"b\"\\c"} 42` + "\n",
		"# TYPE t_depth gauge\nt_depth 2.5\n",
		`t_latency_seconds_bucket{server="s1",le="0.1"} 1` + "\n",
		`t_latency_seconds_bucket{server="s1",le="1"} 2` + "\n",
		`t_latency_seconds_bucket{server="s1",le="+Inf"} 3` + "\n",
		`t_latency_seconds_count{server="s1"} 3` + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, `t_latency_seconds_sum{server="s1"} 5.55`) {
		t.Errorf("sum missing:\n%s", out)
	}
}

func TestGatherMergesAndSorts(t *testing.T) {
	// Fails if two collectors producing the same family overwrite each other
	// or the output order is unstable.
	reg := NewRegistry()
	reg.Register(CollectorFunc(func() []Family { return []Family{Gauge("b", "b", 1, Label{"k", "2"})} }))
	reg.Register(CollectorFunc(func() []Family {
		return []Family{Gauge("a", "a", 1), Gauge("b", "b", 3, Label{"k", "1"})}
	}))
	fams := reg.Gather()
	if len(fams) != 2 || fams[0].Name != "a" || fams[1].Name != "b" || len(fams[1].Samples) != 2 || fams[1].Samples[0].LabelValue("k") != "1" {
		t.Fatalf("gather = %+v", fams)
	}
}

func TestLookupSelectors(t *testing.T) {
	fams := []Family{{Name: "n", Kind: KindCounter, Samples: []Sample{
		{Labels: Labels("outcome", "ok"), Value: 5}, {Labels: Labels("outcome", "missing"), Value: 2}}}}
	for spec, want := range map[string]float64{`n`: 7, `n{outcome="missing"}`: 2, `n{outcome="x"}`: 0} {
		if got, ok := Lookup(fams, spec); !ok || got != want {
			t.Errorf("Lookup(%q) = %v %v, want %v", spec, got, ok, want)
		}
	}
	if _, ok := Lookup(fams, "absent"); ok {
		t.Error("absent family reported present")
	}
}

func TestProcessCollectorCgroupV2(t *testing.T) {
	// Fails if cgroup v2 figures are not read from memory.current/max and
	// cpu.stat/cpu.max, if "max" (unlimited) produces a bogus limit, or if a
	// host without cgroup v2 stops falling back to process figures.
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("cgroup.controllers", "cpu memory io\n")
	write("memory.current", "123456\n")
	write("memory.max", "1073741824\n")
	write("cpu.stat", "usage_usec 2500000\nuser_usec 2000000\nsystem_usec 500000\nthrottled_usec 750000\n")
	write("cpu.max", "150000 100000\n")
	fams := NewProcessCollector(dir).Collect()
	for name, want := range map[string]float64{
		NameCgroupPresent: 1, NameCgroupMemory: 123456, NameCgroupMemoryMax: 1 << 30,
		NameCgroupCPU: 2.5, NameCgroupThrottled: 0.75, NameCgroupCPULimit: 1.5,
	} {
		if got, ok := Lookup(fams, name); !ok || got != want {
			t.Errorf("%s = %v (present %v), want %v", name, got, ok, want)
		}
	}
	write("memory.max", "max\n")
	write("cpu.max", "max 100000\n")
	fams = NewProcessCollector(dir).Collect()
	for _, name := range []string{NameCgroupMemoryMax, NameCgroupCPULimit} {
		if _, ok := Lookup(fams, name); ok {
			t.Errorf("%s reported for an unlimited cgroup", name)
		}
	}

	none := NewProcessCollector(filepath.Join(dir, "absent")).Collect()
	if v, ok := Lookup(none, NameCgroupPresent); !ok || v != 0 {
		t.Errorf("cgroup_present = %v %v without cgroup v2", v, ok)
	}
	for _, name := range []string{NameProcessCPU, NameProcessRSS, NameGoMemory, NameGoroutines, NameChildrenCPU} {
		if _, ok := Lookup(none, name); !ok {
			t.Errorf("fallback lacks %s", name)
		}
	}
	if v, _ := Lookup(none, NameProcessRSS); v <= 0 {
		t.Errorf("rss = %v", v)
	}
}

// The worker CPU family comes from the supplied source (the supervisor, which
// sees running workers), not from getrusage(RUSAGE_CHILDREN), which only
// counts reaped children.
func TestChildrenCPUFromSource(t *testing.T) {
	p := NewProcessCollector(t.TempDir())
	p.ChildrenCPU = func() (float64, float64) { return 12.5, 3.25 }
	fams := p.Collect()
	for mode, want := range map[string]float64{"user": 12.5, "system": 3.25} {
		if v, ok := Lookup(fams, NameChildrenCPU+`{mode="`+mode+`"}`); !ok || v != want {
			t.Errorf("%s %s = %v %v, want %v", NameChildrenCPU, mode, v, ok, want)
		}
	}
}

func TestSummarizeRates(t *testing.T) {
	// Fails if rates are not the counter delta over the interval, if the
	// per-server split mixes servers, or if histogram means use lifetime
	// values instead of the interval.
	t0 := time.Unix(1000, 0)
	mk := func(decoded, netA, netB float64, latSum float64, latCount uint64) []Family {
		lat := HistSnapshot{Bounds: []float64{0.01, 0.1}, Counts: []uint64{latCount, 0, 0}, Sum: latSum, Count: latCount}
		return []Family{
			Counter(NameDecodedBytes, "", decoded),
			Counter(NameNetworkBytes, "", netA+netB),
			Counter(NameDecodeSeconds, "", decoded/1e9),
			{Name: NameServerEnabled, Kind: KindGauge, Samples: []Sample{
				{Labels: Labels("server", "A", "server_id", "a"), Value: 1}, {Labels: Labels("server", "B", "server_id", "b"), Value: 0}}},
			{Name: NameServerNetBytes, Kind: KindCounter, Samples: []Sample{
				{Labels: Labels("server", "A", "server_id", "a"), Value: netA}, {Labels: Labels("server", "B", "server_id", "b"), Value: netB}}},
			{Name: NameServerLatency, Kind: KindHistogram, Samples: []Sample{
				{Labels: Labels("server", "A", "server_id", "a"), Value: float64(latCount), Hist: &lat}}},
		}
	}
	prev := mk(1000, 600, 100, 0.10, 10)
	cur := mk(1000+20_000, 600+30_000, 100+5_000, 0.10+0.05, 20)
	s := Summarize(cur, prev, t0.Add(10*time.Second), t0)
	if s.DecodedBytesPerSec != 2000 || s.NetworkBytesPerSec != 3500 {
		t.Errorf("rates decoded %v network %v", s.DecodedBytesPerSec, s.NetworkBytesPerSec)
	}
	if len(s.Servers) != 2 || s.Servers[0].NetworkBytesPerSec != 3000 || s.Servers[1].NetworkBytesPerSec != 500 || s.Servers[1].Enabled {
		t.Errorf("servers = %+v", s.Servers)
	}
	if got := s.Servers[0].LatencyMs; got < 4.9 || got > 5.1 { // 0.05 s over 10 requests
		t.Errorf("interval latency = %v ms, want 5", got)
	}
	if first := Summarize(cur, nil, t0, time.Time{}); first.DecodedBytesPerSec != 0 || first.IntervalSeconds != 0 {
		t.Errorf("first sample has rates: %+v", first)
	}
}

// TestWriteThroughputMetric fails if the write rate is derived from the
// decoded counter instead of the writer's own, or is not the counter delta
// over the interval.
func TestWriteThroughputMetric(t *testing.T) {
	t0 := time.Unix(1000, 0)
	mk := func(decoded, written float64) []Family {
		return []Family{Counter(NameDecodedBytes, "", decoded), Counter(NameWrittenBytes, "", written)}
	}
	s := Summarize(mk(50_000, 30_000), mk(0, 10_000), t0.Add(4*time.Second), t0)
	if s.Local.WriteBytesPerSec != 5000 {
		t.Errorf("write rate = %v, want 5000 (20000 bytes in 4 s)", s.Local.WriteBytesPerSec)
	}
	if s.DecodedBytesPerSec != 12500 {
		t.Errorf("decoded rate = %v, want 12500", s.DecodedBytesPerSec)
	}
}

type recordingBus struct {
	mu    sync.Mutex
	items []string
}

func (b *recordingBus) Publish(topic, key string, _ any) {
	b.mu.Lock()
	b.items = append(b.items, topic+"/"+key)
	b.mu.Unlock()
}

func TestSamplerPublishesAndSnapshotRoutes(t *testing.T) {
	// Fails if the sampler does not publish topic "metrics", or the JSON
	// route does not serve the same sample.
	reg := NewRegistry()
	var n float64
	reg.Register(CollectorFunc(func() []Family { n += 100; return []Family{Counter(NameDecodedBytes, "", n)} }))
	bus := &recordingBus{}
	smp := &Sampler{Reg: reg, Bus: bus, Interval: 10 * time.Millisecond}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { smp.Run(ctx); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		bus.mu.Lock()
		got := len(bus.items)
		bus.mu.Unlock()
		if got >= 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sampler did not publish")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if bus.items[0] != "metrics/summary" {
		t.Errorf("published %q", bus.items[0])
	}
	if s := smp.Latest(); s.DecodedBytesPerSec <= 0 {
		t.Errorf("latest has no rate: %+v", s)
	}

	mux := http.NewServeMux()
	smp.Routes(muxAdapter{mux})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/metrics", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"families"`) || !strings.Contains(rec.Body.String(), NameDecodedBytes) {
		t.Errorf("snapshot = %d %s", rec.Code, rec.Body)
	}
}

type muxAdapter struct{ m *http.ServeMux }

func (a muxAdapter) Handle(p string, h http.Handler) { a.m.Handle(p, h) }

func TestAPIKeyAuthSources(t *testing.T) {
	// Fails if a key is accepted from an unintended place or a missing key
	// is treated as valid.
	auth := APIKeyAuth(func(_ context.Context, k string) bool { return k == "fake-key" })
	for name, tc := range map[string]struct {
		target string
		hdr    map[string]string
		want   bool
	}{
		"query":       {"/metrics?apikey=fake-key", nil, true},
		"bearer":      {"/metrics", map[string]string{"Authorization": "Bearer fake-key"}, true},
		"x-api-key":   {"/metrics", map[string]string{"X-Api-Key": "fake-key"}, true},
		"none":        {"/metrics", nil, false},
		"wrong":       {"/metrics?apikey=other", nil, false},
		"basic":       {"/metrics", map[string]string{"Authorization": "Basic fake-key"}, false},
		"empty query": {"/metrics?apikey=", nil, false},
	} {
		r := httptest.NewRequest(http.MethodGet, tc.target, nil)
		for k, v := range tc.hdr {
			r.Header.Set(k, v)
		}
		if got := auth(r); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

func TestRecorderAndRouteClass(t *testing.T) {
	// Fails if stage results are mislabelled or request paths fall into
	// unbounded classes.
	r := NewRecorder()
	r.Stage("verify", time.Second, nil)
	r.Stage("verify", time.Second, context.Canceled)
	r.JobCompleted(time.Minute)
	r.HTTP(RouteClass("/api/v1/queue"), time.Millisecond)
	fams := (&Registry{collectors: []Collector{r}}).Gather()
	if v, _ := Lookup(fams, NameStageRuns+`{stage="verify",result="failed"}`); v != 1 {
		t.Errorf("failed runs = %v", v)
	}
	if v, _ := Lookup(fams, NameStageDuration+`{stage="verify"}`); v != 2 {
		t.Errorf("verify observations = %v", v)
	}
	for path, want := range map[string]string{
		"/api/v1/events": "events", "/api/v1/queue": "native_api", "/api": "sabnzbd_api", "/sabnzbd/api": "sabnzbd_api",
		"/healthz/live": "health", "/metrics": "metrics", "/": "ui", "/assets/x.js": "ui",
	} {
		if got := RouteClass(path); got != want {
			t.Errorf("RouteClass(%q) = %q, want %q", path, got, want)
		}
	}
}
