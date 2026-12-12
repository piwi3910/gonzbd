package diagnose

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/metrics"
)

const mb = 1 << 20

// busy is a healthy download: every field has headroom.
func busy() Signals {
	return Signals{
		WindowSeconds: 300, Samples: 30,
		NetworkBytesPerSec: 86 * mb, DecodedBytesPerSec: 84 * mb,
		ActiveConns: 60, ConnCeiling: 112,
		ProcessCPUPercent: 150, CPUCores: 4, DecodeCPUPercent: 124, // 31% of four cores
		WriteBacklogBytes: 12 * mb, WriteLatencyMs: 3,
		MemoryBudget: 1024 * mb, MemoryInUse: 412 * mb,
		ActiveDownloads: 1,
	}
}

func TestVerdictFromEvidence(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*Signals)
		cause string
		label string // "" = not checked
		idle  bool
	}{
		{"provider: connections used up, local stages idle", func(s *Signals) { s.ActiveConns = 110 }, CauseProvider, "high", false},
		{"provider needs saturated connections", func(s *Signals) {}, CauseUnknown, "low", false},
		{"decode: cores busy", func(s *Signals) { s.DecodeCPUPercent = 380; s.ProcessCPUPercent = 390 }, CauseDecode, "high", false},
		{"decode beats a saturated provider", func(s *Signals) { s.ActiveConns = 112; s.DecodeCPUPercent = 380 }, CauseDecode, "", false},
		{"decode by the CPU quota", func(s *Signals) { s.CPULimitCores = 1; s.ProcessCPUPercent = 99 }, CauseDecode, "", false},
		{"disk: backlog fills the budget", func(s *Signals) { s.WriteBacklogBytes = 700 * mb; s.WriteLatencyMs = 90 }, CauseDisk, "high", false},
		{"disk: slow writes alone", func(s *Signals) { s.WriteLatencyMs = 120 }, CauseDisk, "", false},
		{"memory: budget in use", func(s *Signals) { s.MemoryInUse = 1020 * mb }, CauseMemory, "", false},
		{"memory: container near its limit", func(s *Signals) { s.CgroupMemory = 1990 * mb; s.CgroupMemoryMax = 2048 * mb }, CauseMemory, "", false},
		{"idle: nothing downloads", func(s *Signals) {
			s.NetworkBytesPerSec, s.DecodedBytesPerSec, s.ActiveDownloads, s.ActiveConns = 0, 0, 0, 0
		}, CauseUnknown, "low", true},
		{"no samples", func(s *Signals) { s.Samples = 0 }, CauseUnknown, "low", false},
		{"short window caps the confidence", func(s *Signals) { s.ActiveConns = 110; s.Samples = 2 }, CauseProvider, "low", false},
		{"no ceilings configured", func(s *Signals) { s.ConnCeiling = 0 }, CauseUnknown, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := busy()
			c.edit(&s)
			b := VerdictFromEvidence(s)
			if b.Cause != c.cause {
				t.Fatalf("cause = %q, want %q (scores %v)", b.Cause, c.cause, b.Scores)
			}
			if c.label != "" && b.ConfidenceLabel != c.label {
				t.Errorf("confidence label = %q (%.2f), want %q", b.ConfidenceLabel, b.Confidence, c.label)
			}
			if b.Idle != c.idle {
				t.Errorf("idle = %v, want %v", b.Idle, c.idle)
			}
			if b.Title == "" || b.Summary == "" || len(b.Evidence) == 0 {
				t.Errorf("verdict lacks text or evidence: %+v", b)
			}
		})
	}
}

func TestVerdictConfidenceDropsWhenRunnerUpIsClose(t *testing.T) {
	s := busy()
	s.ActiveConns = 100 // provider ramp about 0.8 before the local score cuts it
	s.DecodeCPUPercent = 4 * 80
	clear := VerdictFromEvidence(s)
	s.WriteLatencyMs = 70 // disk now scores close to decode
	close := VerdictFromEvidence(s)
	if close.Confidence >= clear.Confidence {
		t.Errorf("confidence with a close runner-up %.2f, without %.2f; want lower", close.Confidence, clear.Confidence)
	}
}

func TestSignalsFromSeriesSummaryAndEngine(t *testing.T) {
	nan := func() float32 { var z float32; return z / z }
	ser := metrics.SeriesResult{
		WindowSeconds:      60,
		NetworkBytesPerSec: metrics.Floats{nan(), 100, 200},
		DecodedBytesPerSec: metrics.Floats{90, 190},
		Connections:        metrics.Floats{10, 20},
		CPUPercent:         metrics.Floats{50},
		WorkerCPUPercent:   metrics.Floats{20},
		WriteBacklogBytes:  metrics.Floats{},
	}
	sum := metrics.Summary{
		Servers: []metrics.ServerSummary{{Enabled: true, ConnCeiling: 30}, {Enabled: false, ConnCeiling: 99}},
		Local:   metrics.LocalSummary{DecodeCPUPercent: 120, WriteLatencyMs: 4},
		Process: metrics.ProcessSummary{CPUCores: 4, CgroupCPULimit: 2},
	}
	eng := engine.Stats{MemoryBudget: 1000, MemoryInUse: 500, WriteBacklogBytes: 77, ActiveJobs: 2, WriteQueueDepth: 3}
	s := SignalsFrom(ser, sum, &eng)
	if s.Samples != 2 || s.NetworkBytesPerSec != 150 {
		t.Errorf("network: %d samples, mean %v; gaps must not count", s.Samples, s.NetworkBytesPerSec)
	}
	if s.ConnCeiling != 30 {
		t.Errorf("ceiling %v counts a disabled server", s.ConnCeiling)
	}
	if s.MemoryInUse != 500 || s.ActiveDownloads != 2 || s.WriteQueueDepth != 3 {
		t.Errorf("engine figures not used: %+v", s)
	}
	if s.WriteBacklogBytes != 77 {
		t.Errorf("without series backlog the engine counter is the evidence, got %v", s.WriteBacklogBytes)
	}
	if s.CPULimitCores != 2 || s.WorkerCPUPercent != 20 {
		t.Errorf("process figures: %+v", s)
	}
}

func TestVerdictEndpoint(t *testing.T) {
	ser := metrics.NewSeries()
	now := time.Now()
	for i := range 6 {
		ser.Observe(&metrics.Summary{
			Time: now.Add(time.Duration(i-6) * metrics.SeriesInterval), NetworkBytesPerSec: 80 * mb, DecodedBytesPerSec: 78 * mb,
			Servers: []metrics.ServerSummary{{ID: "a", Enabled: true, ActiveConns: 20, ConnCeiling: 20}},
		})
	}
	svc := &Service{
		Series: ser,
		Summary: func() metrics.Summary {
			return metrics.Summary{
				Servers: []metrics.ServerSummary{{ID: "a", Enabled: true, ConnCeiling: 20, ActiveConns: 20}},
				Local:   metrics.LocalSummary{ActiveDownloads: 1}, Process: metrics.ProcessSummary{CPUCores: 4},
			}
		},
		Engine: func() engine.Stats { return engine.Stats{MemoryBudget: 1 << 30, ActiveJobs: 1} },
	}
	mux := http.NewServeMux()
	svc.Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/diagnostics/verdict?window=1m", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var b Bottleneck
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if b.Cause != CauseProvider || b.WindowSeconds != 60 || len(b.Evidence) == 0 {
		t.Errorf("verdict = %+v", b)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/diagnostics/verdict?window=soon", nil))
	if rec.Code != 400 {
		t.Errorf("bad window: status %d, want 400", rec.Code)
	}
}
