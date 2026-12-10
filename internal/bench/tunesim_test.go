package bench

import "testing"

// simEnv is the reference environment of docs/spikes/memory-tuning.md:
// 3 MB/s per connection, a 120 MB/s link (knee at 40 connections) and a
// provider that accepts 30. The link halves at 300 s and the provider cap
// drops to 16 at 600 s.
func simEnv() SimEnv {
	return SimEnv{
		PerConn: 3, Link: 120, ProviderCap: 30, Noise: 0.08,
		Events: []SimEvent{{At: 300, Link: 45, ProviderCap: 30}, {At: 600, Link: 120, ProviderCap: 16}},
	}
}

func baseTuner() TunerParams {
	return TunerParams{
		Name: "proposed", Window: 5, Settle: 2, StepFrac: 0.1, MaxStep: 4, Hyst: 0.05, Hold: 6,
		ErrMax: 0.02, Decrease: 0.75, SlowStart: true, Start: 4, Ceiling: 50,
	}
}

// TestTunerStrategies prints the strategy comparison recorded in
// docs/spikes/memory-tuning.md (run with -v) and fails if the proposed
// strategy stops tracking the optimum or starts thrashing, or if it stops
// beating the naive alternatives it is justified against.
func TestTunerStrategies(t *testing.T) {
	env := simEnv()
	const secs, runs = 900, 30

	type variant struct {
		name string
		mod  func(*TunerParams)
	}
	variants := []variant{
		{"proposed", func(*TunerParams) {}},
		{"static at ceiling (50)", func(p *TunerParams) { p.Start, p.Window = 50, 1<<30 }},
		{"static 20", func(p *TunerParams) { p.Start, p.Window = 20, 1<<30 }},
		{"no slow start (+1 probes)", func(p *TunerParams) { p.SlowStart, p.StepFrac, p.MaxStep, p.Start = false, 0, 1, 1 }},
		{"step +1", func(p *TunerParams) { p.StepFrac, p.MaxStep = 0, 1 }},
		{"step 25%", func(p *TunerParams) { p.StepFrac, p.MaxStep = 0.25, 0 }},
		{"window 2 s", func(p *TunerParams) { p.Window = 2 }},
		{"window 10 s", func(p *TunerParams) { p.Window = 10 }},
		{"window 20 s", func(p *TunerParams) { p.Window = 20 }},
		{"hysteresis 0%", func(p *TunerParams) { p.Hyst = 0 }},
		{"hysteresis 2%", func(p *TunerParams) { p.Hyst = 0.02 }},
		{"hysteresis 10%", func(p *TunerParams) { p.Hyst = 0.10 }},
		{"hold 2 windows", func(p *TunerParams) { p.Hold = 2 }},
		{"hold 12 windows", func(p *TunerParams) { p.Hold = 12 }},
		{"no error backoff", func(p *TunerParams) { p.ErrMax = 2 }},
	}
	res := map[string]SimResult{}
	t.Logf("%-28s %9s %9s %9s %8s %9s %9s", "strategy", "of-opt", "conv-s", "changes", "excess", "err-s", "MB/s")
	for _, v := range variants {
		p := baseTuner()
		v.mod(&p)
		r := SimulateTuner(p, env, secs, runs)
		res[v.name] = r
		t.Logf("%-28s %8.1f%% %9.0f %9.1f %8.1f %9.1f %9.1f", v.name, r.OfOptimum*100, r.ConvergeSec, r.Changes, r.ExcessConns, r.ErrorSeconds, r.MeanGoodput)
	}
	prop := res["proposed"]
	if prop.OfOptimum < 0.85 {
		t.Errorf("proposed strategy reaches only %.1f%% of the optimum", prop.OfOptimum*100)
	}
	if prop.Changes > 120 {
		t.Errorf("proposed strategy changes connections %.0f times in %d s", prop.Changes, secs)
	}
	if res["static at ceiling (50)"].OfOptimum >= prop.OfOptimum {
		t.Errorf("tuner no longer beats a static ceiling above the provider cap: %.1f%% vs %.1f%%", prop.OfOptimum*100, res["static at ceiling (50)"].OfOptimum*100)
	}
	if res["no error backoff"].ErrorSeconds <= prop.ErrorSeconds {
		t.Errorf("error backoff no longer reduces error time: %.0f s with, %.0f s without", prop.ErrorSeconds, res["no error backoff"].ErrorSeconds)
	}
	if res["static at ceiling (50)"].ExcessConns <= prop.ExcessConns {
		t.Errorf("tuner no longer uses fewer excess connections than the static ceiling")
	}
}
