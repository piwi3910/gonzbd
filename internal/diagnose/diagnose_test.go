package diagnose

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/yenc"
)

// rig is a test server plus the Options that probe it.
type rig struct {
	o   Options
	ids []string
}

type rigSpec struct {
	artSize  int
	conns    int
	perConn  int // server bytes/s per connection, 0 = unlimited
	latency  time.Duration
	block    int
	decode   Decoder
	storage  Storage
	duration time.Duration
}

func newRig(t *testing.T, s rigSpec) rig {
	t.Helper()
	rel := nntptest.GenerateRelease(1, nntptest.ReleaseSpec{
		Name: "diag", ArticleSize: s.artSize,
		Files: []nntptest.FileSpec{{Name: "a.bin", Size: s.artSize * 400}},
	})
	srv := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, BytesPerSec: s.perConn, Latency: s.latency})
	host, port, err := net.SplitHostPort(srv.Addr())
	if err != nil {
		t.Fatal(err)
	}
	p, _ := strconv.Atoi(port)
	pool := nntp.NewPool(nntp.Config{Host: host, Port: p, DialTimeout: 3 * time.Second, IOTimeout: 10 * time.Second},
		nntp.PoolOptions{MaxConns: s.conns})
	t.Cleanup(func() { _ = pool.Close() })
	o := Options{
		Servers:  func() []dl.Server { return []dl.Server{{ID: "s1", Name: "test", Slots: s.conns, Fetcher: pool}} },
		Dir:      t.TempDir(),
		Duration: cmpDur(s.duration, 3*time.Second), SampleInterval: 30 * time.Millisecond,
		MinSamples: 5, MinArticles: 8, Cores: 2, Target: 10e6,
		StorageBlock: s.block, Decode: s.decode, Storage: s.storage,
		Context: context.Background(),
	}
	var ids []string
	for _, v := range rel.IDs {
		ids = append(ids, v...)
	}
	return rig{o: o, ids: ids}
}

func cmpDur(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

func (r rig) run(t *testing.T) Result {
	t.Helper()
	res, err := New(r.o).Run(context.Background(), r.ids, "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("verdict=%s confidence=%.2f\n%s", res.Verdict.Cause, res.Verdict.Confidence, res.Verdict.Uncertainty)
	for _, e := range res.Evidence {
		t.Logf("  %s = %.4g %s (%s)", e.Name, e.Value, e.Unit, e.Note)
	}
	return res
}

// throttledStorage models slow storage: every write takes n/rate seconds.
type throttledStorage struct{ rate float64 }

func (s throttledStorage) Create(dir string) (StorageFile, error) {
	f, err := osStorage{}.Create(dir)
	if err != nil {
		return nil, err
	}
	return throttledFile{f, s.rate}, nil
}

type throttledFile struct {
	StorageFile
	rate float64
}

func (f throttledFile) Write(p []byte) (int, error) {
	time.Sleep(time.Duration(float64(len(p)) / f.rate * float64(time.Second)))
	return f.StorageFile.Write(p)
}

// cpuLimited makes every decode burn CPU until it has taken len/rate seconds,
// a per-core decode ceiling of rate decoded bytes per second.
func cpuLimited(rate float64) Decoder {
	return func(body, dst []byte) (yenc.PartInfo, []byte, error) {
		t0 := time.Now()
		info, out, err := yenc.DecodeArticle(body, dst)
		want := time.Duration(float64(len(out)) / rate * float64(time.Second))
		for time.Since(t0) < want {
			// busy-wait: the limit must consume CPU, as a slow CPU would.
		}
		return info, out, err
	}
}

func TestDiagnosticBottleneck(t *testing.T) {
	// Each subtest constrains one part about 10x below the 10 MB/s target
	// (decode 2 cores x 0.5 MB/s, storage 1 MB/s, provider 4 conns x 256 kB/s)
	// and leaves the others unconstrained.
	t.Run("slow storage", func(t *testing.T) {
		// Fails if a run with throttled storage writes is not attributed to storage with stated uncertainty.
		r := newRig(t, rigSpec{artSize: 32000, conns: 4, block: 32 << 10, storage: throttledStorage{1e6}})
		res := r.run(t)
		expect(t, res, CauseStorage)
	})
	t.Run("cpu limit", func(t *testing.T) {
		// Fails if a run whose decoder is CPU-limited is not attributed to decode with stated uncertainty.
		r := newRig(t, rigSpec{artSize: 16000, conns: 4, block: 128 << 10, decode: cpuLimited(0.5e6)})
		res := r.run(t)
		expect(t, res, CauseDecode)
	})
	t.Run("provider cap", func(t *testing.T) {
		// Fails if a provider that caps each connection is not attributed to the provider (scaling with connections) with stated uncertainty.
		r := newRig(t, rigSpec{artSize: 8000, conns: 4, perConn: 256000, block: 128 << 10})
		res := r.run(t)
		expect(t, res, CauseProvider)
		sc := res.Measurements.Network.Scaling
		if sc == nil || sc.Efficiency < scaleClear {
			t.Errorf("scaling = %+v, want efficiency >= %.2f", sc, scaleClear)
		}
	})
	t.Run("balanced", func(t *testing.T) {
		// Fails if a run with nothing constrained names a bottleneck instead of none.
		r := newRig(t, rigSpec{artSize: 32000, conns: 4, block: 128 << 10})
		res := r.run(t)
		expect(t, res, CauseNone)
	})
}

func expect(t *testing.T, res Result, cause string) {
	t.Helper()
	v := res.Verdict
	if v.Cause != cause {
		t.Fatalf("cause = %s, want %s", v.Cause, cause)
	}
	if v.Confidence < 0.8 || v.Confidence > 1 {
		t.Errorf("confidence = %v, want in [0.8, 1]", v.Confidence)
	}
	if !strings.Contains(v.Uncertainty, "bootstrap") || !strings.Contains(v.Uncertainty, "one after the other") {
		t.Errorf("uncertainty does not state method limits: %q", v.Uncertainty)
	}
	if len(res.Evidence) < 6 {
		t.Errorf("only %d evidence items", len(res.Evidence))
	}
	m := res.Measurements
	if m.Network == nil || m.Decode == nil || m.Storage == nil {
		t.Fatalf("measurements incomplete: %+v", m)
	}
}

func TestDiagnosticInsufficientData(t *testing.T) {
	// Fails if a run without measurements (no server, no articles, an unreachable provider, too short, unusable dir) names a bottleneck instead of insufficient_data with a reason.
	good := newRig(t, rigSpec{artSize: 16000, conns: 2, block: 64 << 10})
	cases := map[string]func(o *Options, ids *[]string){
		"no providers": func(o *Options, _ *[]string) { o.Servers = func() []dl.Server { return nil } },
		"no articles":  func(_ *Options, ids *[]string) { *ids = nil },
		"unknown articles": func(_ *Options, ids *[]string) {
			*ids = []string{"nope1@x", "nope2@x", "nope3@x"}
		},
		"too short": func(o *Options, _ *[]string) { o.Duration = 120 * time.Millisecond },
		"unusable dir": func(o *Options, _ *[]string) {
			o.Dir = "/nonexistent-gonzbd-diag/dir"
		},
		"unreachable provider": func(o *Options, _ *[]string) {
			l, _ := net.Listen("tcp", "127.0.0.1:0")
			addr := l.Addr().(*net.TCPAddr)
			_ = l.Close()
			p := nntp.NewPool(nntp.Config{Host: "127.0.0.1", Port: addr.Port, DialTimeout: 200 * time.Millisecond}, nntp.PoolOptions{MaxConns: 2})
			o.Servers = func() []dl.Server { return []dl.Server{{ID: "x", Name: "dead", Slots: 2, Fetcher: p}} }
		},
	}
	for name, mod := range cases {
		t.Run(name, func(t *testing.T) {
			o, ids := good.o, append([]string(nil), good.ids...)
			mod(&o, &ids)
			res, err := New(o).Run(context.Background(), ids, "test")
			if err != nil {
				t.Fatal(err)
			}
			if res.Verdict.Cause != CauseInsuff {
				t.Fatalf("cause = %s (%s), want insufficient_data", res.Verdict.Cause, res.Verdict.Uncertainty)
			}
			if res.Verdict.Confidence != 0 || !strings.Contains(res.Verdict.Uncertainty, "Not enough measurements") {
				t.Errorf("verdict = %+v", res.Verdict)
			}
			t.Log(res.Verdict.Uncertainty)
		})
	}
}

func TestAttributeSplitsProviderFromNetwork(t *testing.T) {
	// Fails if a rate that stays flat as connections double is not reported as network, or a scaling one as provider.
	mk := func(eff float64) *NetworkMeasurement {
		return &NetworkMeasurement{Scaling: &Scaling{HalfWorkers: 2, FullWorkers: 4, HalfRate: 1e6, FullRate: 1e6 * 2 * eff, Efficiency: eff}}
	}
	for eff, want := range map[float64]string{1: CauseProvider, 0.2: CauseNetwork} {
		if got, _, _ := splitNetwork(mk(eff)); got != want {
			t.Errorf("efficiency %v: %s, want %s", eff, got, want)
		}
	}
	if c, f, _ := splitNetwork(mk(0.55)); f >= 1 || (c != CauseProvider && c != CauseNetwork) {
		t.Errorf("ambiguous efficiency gave %s with factor %v, want reduced factor", c, f)
	}
	if _, f, _ := splitNetwork(&NetworkMeasurement{}); f >= 1 {
		t.Errorf("no scaling data must reduce confidence, factor %v", f)
	}
}

func TestStorageProbeRemovesItsFile(t *testing.T) {
	// Fails if the storage probe leaves its temporary file behind or exceeds its byte bound.
	r := newRig(t, rigSpec{artSize: 16000, conns: 1, block: 64 << 10})
	run := New(r.o)
	sm, reason := run.probeStorage(context.Background(), 400*time.Millisecond)
	if reason != "" {
		t.Fatal(reason)
	}
	ents, _ := os.ReadDir(r.o.Dir)
	if len(ents) != 0 {
		t.Errorf("left %d files in %s", len(ents), r.o.Dir)
	}
	if sm.Bytes > run.o.MaxBytes/2 {
		t.Errorf("wrote %d bytes, bound %d", sm.Bytes, run.o.MaxBytes/2)
	}
}

func TestBenchmarkEndpoint(t *testing.T) {
	// Fails if the benchmark API stops answering idle/running/done, or starts a second run while one is running (must be 409).
	r := newRig(t, rigSpec{artSize: 32000, conns: 2, block: 128 << 10, duration: 2 * time.Second})
	r.o.Articles = func(context.Context) ([]string, string, error) { return r.ids, "test job", nil }
	run := New(r.o)
	mux := http.NewServeMux()
	run.Routes(mux)
	do := func(method string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, "/api/v1/diagnostics/benchmark", nil))
		return rec
	}
	if rec := do(http.MethodGet); !strings.Contains(rec.Body.String(), `"state":"idle"`) {
		t.Fatalf("idle: %s", rec.Body)
	}
	if rec := do(http.MethodPost); rec.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	if rec := do(http.MethodPost); rec.Code != http.StatusConflict {
		t.Fatalf("second start: %d, want 409", rec.Code)
	}
	if rec := do(http.MethodGet); !strings.Contains(rec.Body.String(), `"state":"running"`) {
		t.Fatalf("running: %s", rec.Body)
	}
	run.Wait()
	rec := do(http.MethodGet)
	body := rec.Body.String()
	for _, want := range []string{`"state":"done"`, `"verdict":{"cause":`, `"confidence":`, `"uncertainty":`, `"evidence":[`, `"measurements":{`, `"started_at"`, `"finished_at"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
}
