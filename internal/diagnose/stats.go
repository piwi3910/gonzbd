package diagnose

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

// bootstrapIters is the number of resamples behind every interval and
// probability this package reports.
const bootstrapIters = 1000

// Estimate is a mean with a 95% percentile-bootstrap interval over the
// per-window samples it was computed from.
type Estimate struct {
	Mean    float64   `json:"bytes_per_sec"`
	CILow   float64   `json:"ci_low"`
	CIHigh  float64   `json:"ci_high"`
	Samples int       `json:"samples"`
	x       []float64 // the samples behind it, for the joint bootstrap
}

func mean(x []float64) float64 {
	if len(x) == 0 {
		return 0
	}
	var s float64
	for _, v := range x {
		s += v
	}
	return s / float64(len(x))
}

func resampleMean(x []float64, rng *rand.Rand) float64 {
	var s float64
	for range x {
		s += x[rng.IntN(len(x))]
	}
	return s / float64(len(x))
}

// estimate computes the mean and bootstrap interval of samples. The
// generator is seeded, so the same samples always give the same interval.
func estimate(x []float64) Estimate {
	e := Estimate{Mean: mean(x), Samples: len(x), x: x}
	if len(x) < 2 {
		e.CILow, e.CIHigh = e.Mean, e.Mean
		return e
	}
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // reproducible bootstrap, not security
	m := make([]float64, bootstrapIters)
	for i := range m {
		m[i] = resampleMean(x, rng)
	}
	slices.Sort(m)
	e.CILow = m[int(0.025*bootstrapIters)]
	e.CIHigh = m[int(0.975*bootstrapIters)]
	return e
}

func percentile(d []time.Duration, p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	s := slices.Clone(d)
	slices.Sort(s)
	return s[min(len(s)-1, max(0, int(math.Ceil(p*float64(len(s))))-1))]
}

// event is bytes completed at a moment.
type event struct {
	at time.Time
	n  int64
}

// eventLog records completions from concurrent workers.
type eventLog struct {
	mu sync.Mutex
	ev []event
}

// maxEvents bounds the log; completions beyond it are coalesced into the
// last event so a very fast phase cannot grow memory.
const maxEvents = 200000

func (l *eventLog) add(at time.Time, n int64) {
	l.mu.Lock()
	if len(l.ev) >= maxEvents {
		l.ev[len(l.ev)-1].n += n
	} else {
		l.ev = append(l.ev, event{at, n})
	}
	l.mu.Unlock()
}

func (l *eventLog) len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.ev)
}

// bounds returns the earliest and latest event times (zero when none).
func (l *eventLog) bounds() (first, last time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, e := range l.ev {
		if first.IsZero() || e.at.Before(first) {
			first = e.at
		}
		if e.at.After(last) {
			last = e.at
		}
	}
	return first, last
}

// rates splits [start, end] into bins equal windows and returns the bytes per
// second of each. When start is the zero time the window starts at the first
// event, whose bytes are then excluded (the work that opened the window, such
// as the first connection set-up, is not steady state).
func (l *eventLog) rates(start, end time.Time, bins int) []float64 {
	l.mu.Lock()
	ev := slices.Clone(l.ev)
	l.mu.Unlock()
	slices.SortFunc(ev, func(a, b event) int { return a.at.Compare(b.at) })
	if start.IsZero() {
		if len(ev) == 0 {
			return nil
		}
		start = ev[0].at
		ev = ev[1:]
	}
	span := end.Sub(start)
	if bins < 1 || span <= 0 {
		return nil
	}
	width := span / time.Duration(bins)
	if width <= 0 {
		return nil
	}
	out := make([]float64, bins)
	for _, e := range ev {
		if e.at.Before(start) || e.at.After(end) {
			continue
		}
		i := min(int(e.at.Sub(start)/width), bins-1)
		out[i] += float64(e.n)
	}
	for i := range out {
		out[i] /= width.Seconds()
	}
	return out
}

// binsFor is how many equal windows a phase of this span is divided into.
func binsFor(span, interval time.Duration) int {
	if interval <= 0 {
		return 0
	}
	return min(int(span/interval), 120)
}
