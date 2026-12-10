package bench

import (
	"math"
	"math/rand/v2"
)

// This file is the simulation behind the adaptive-tuner proposal of
// docs/spikes/memory-tuning.md (GONZBD-22, input to GONZBD-77). It models a
// provider as per-connection speed, a link capacity and a hidden connection
// cap, and runs candidate tuning strategies against it. It is a model, not a
// measurement: the shape of the curve (goodput rises linearly with
// connections, flattens at the link, errors appear past the provider cap) is
// what the measured runs in the document support.

// TunerParams is one candidate strategy for the connection tuner.
type TunerParams struct {
	Name      string
	Window    int     // seconds of goodput averaged per decision
	Settle    int     // seconds ignored after a change while connections ramp
	StepFrac  float64 // probe step as a fraction of current connections (min 1)
	MaxStep   int     // upper bound of a probe step (0 = none)
	Hyst      float64 // relative goodput gain a probe must show to be kept
	Hold      int     // windows to hold after a rejected probe before probing again
	ErrMax    float64 // error rate above which the tuner backs off
	Decrease  float64 // multiplicative decrease on errors
	SlowStart bool    // double connections until the gain drops below Hyst
	Start     int     // initial connections
	Ceiling   int     // configured connection ceiling
}

// SimEnv is the simulated provider and link.
type SimEnv struct {
	PerConn     float64 // MB/s one connection can carry
	Link        float64 // MB/s the link carries
	ProviderCap int     // connections the provider accepts
	Noise       float64 // relative standard deviation of the per-second goodput
	Events      []SimEvent
}

// SimEvent changes the environment at second At.
type SimEvent struct {
	At          int
	Link        float64
	ProviderCap int
}

// SimResult summarises one simulated run.
type SimResult struct {
	MeanGoodput   float64 // MB/s over the whole run
	OfOptimum     float64 // MeanGoodput / mean of the optimal goodput
	ConvergeSec   float64 // mean seconds to first reach 90% of the optimum
	Changes       float64 // mean connection-count changes per run
	ExcessConns   float64 // mean connections above the smallest count that gives the optimum
	ErrorSeconds  float64 // mean seconds with the error rate above 1%
	FinalConnsAvg float64
}

func (e SimEnv) at(t int) (link float64, cap int) {
	link, cap = e.Link, e.ProviderCap
	for _, ev := range e.Events {
		if t >= ev.At {
			link, cap = ev.Link, ev.ProviderCap
		}
	}
	return link, cap
}

// optimum returns the best goodput and the fewest connections reaching it.
func (e SimEnv) optimum(t int) (float64, int) {
	link, cap := e.at(t)
	best := math.Min(float64(cap)*e.PerConn, link)
	return best, int(math.Ceil(best/e.PerConn - 1e-9))
}

// sample returns the goodput and error rate of one second with n connections.
func (e SimEnv) sample(t, n int, rng *rand.Rand) (g, errRate float64) {
	link, cap := e.at(t)
	eff := min(n, cap)
	g = math.Min(float64(eff)*e.PerConn, link)
	if n > cap {
		errRate = float64(n-cap) / float64(n)
		g *= 1 - 0.5*errRate // rejected dials and failed articles cost time
	}
	g *= 1 + e.Noise*rng.NormFloat64()
	return max(g, 0), errRate
}

// SimulateTuner runs strategy p against env for seconds, averaged over runs
// seeds, and returns the summary.
func SimulateTuner(p TunerParams, env SimEnv, seconds, runs int) SimResult {
	var agg SimResult
	for seed := range runs {
		r := simulateOnce(p, env, seconds, uint64(seed)+1) //nolint:gosec // small non-negative
		agg.MeanGoodput += r.MeanGoodput
		agg.OfOptimum += r.OfOptimum
		agg.ConvergeSec += r.ConvergeSec
		agg.Changes += r.Changes
		agg.ExcessConns += r.ExcessConns
		agg.ErrorSeconds += r.ErrorSeconds
		agg.FinalConnsAvg += r.FinalConnsAvg
	}
	f := float64(runs)
	agg.MeanGoodput /= f
	agg.OfOptimum /= f
	agg.ConvergeSec /= f
	agg.Changes /= f
	agg.ExcessConns /= f
	agg.ErrorSeconds /= f
	agg.FinalConnsAvg /= f
	return agg
}

type phase int

const (
	slowStart phase = iota
	probing
	holding
)

func simulateOnce(p TunerParams, env SimEnv, seconds int, seed uint64) SimResult {
	rng := rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15)) //nolint:gosec // deterministic simulation noise
	n := max(1, min(p.Start, p.Ceiling))
	ph := probing
	if p.SlowStart {
		ph = slowStart
	}
	var (
		sum, optSum, excess, errSecs   float64
		changes, holdLeft, sinceChange int
		winSum, winErr                 float64
		winN                           int
		lastG                          float64
		prevN                          = n
		converged                      = -1
	)
	change := func(to int) {
		to = max(1, min(to, p.Ceiling))
		if to != n {
			changes++
		}
		prevN, n = n, to
		sinceChange, winSum, winErr, winN = 0, 0, 0, 0
	}
	for t := range seconds {
		g, er := env.sample(t, n, rng)
		opt, optN := env.optimum(t)
		sum += g
		optSum += opt
		excess += float64(max(0, n-optN))
		if er > 0.01 {
			errSecs++
		}
		if converged < 0 && g >= 0.9*opt {
			converged = t
		}
		// Environment events invalidate what the tuner learned; a real
		// tuner sees this as goodput dropping well under lastG while
		// holding, handled below.
		sinceChange++
		if sinceChange <= p.Settle {
			continue
		}
		winSum += g
		winErr += er
		winN++
		if winN < p.Window {
			continue
		}
		avg, errAvg := winSum/float64(winN), winErr/float64(winN)
		winSum, winErr, winN = 0, 0, 0

		switch {
		case errAvg > p.ErrMax:
			change(int(float64(n) * p.Decrease))
			lastG, ph, holdLeft = 0, holding, p.Hold
		case ph == slowStart:
			if lastG == 0 || avg >= lastG*(1+p.Hyst) {
				lastG = avg
				change(n * 2)
				if n == p.Ceiling && prevN == n {
					ph, holdLeft = holding, p.Hold
				}
			} else {
				change(prevN)
				ph, holdLeft = holding, p.Hold
			}
		case ph == probing:
			if lastG == 0 || avg >= lastG*(1+p.Hyst) {
				lastG = avg
				change(n + step(p, n))
				if n == prevN { // ceiling
					ph, holdLeft = holding, p.Hold
				}
			} else {
				change(prevN)
				ph, holdLeft = holding, p.Hold
			}
		case ph == holding:
			// A held level that no longer delivers what it did means the
			// environment changed: relearn from the current point.
			if lastG > 0 && avg < lastG*(1-3*p.Hyst-0.05) {
				lastG, ph = 0, probing
				break
			}
			lastG = math.Max(lastG*0.9, avg)
			if holdLeft--; holdLeft <= 0 {
				ph = probing
				change(n + step(p, n))
				if n == prevN {
					ph, holdLeft = holding, p.Hold
				}
			}
		}
	}
	r := SimResult{
		MeanGoodput: sum / float64(seconds), OfOptimum: sum / optSum,
		ConvergeSec: float64(seconds), Changes: float64(changes),
		ExcessConns: excess / float64(seconds), ErrorSeconds: errSecs, FinalConnsAvg: float64(n),
	}
	if converged >= 0 {
		r.ConvergeSec = float64(converged)
	}
	return r
}

func step(p TunerParams, n int) int {
	s := max(1, int(math.Round(float64(n)*p.StepFrac)))
	if p.MaxStep > 0 {
		s = min(s, p.MaxStep)
	}
	return s
}
