// Package metrics is gonzbd's telemetry: a small registry of counters,
// gauges and histograms, the JSON snapshot behind the Diagnostics view, the
// optional Prometheus text endpoint and the sampler that turns counters into
// rates once every few seconds.
//
// The model is pull-based. Hot paths (the engine, the NNTP pool) only add to
// atomic counters they already own; nothing is emitted per article or per
// buffer. Collectors read those counters when somebody asks (a scrape, the
// sampler tick), so the cost of telemetry scales with the number of readers,
// not with the download rate. Label sets are bounded: per server, per stage,
// per worker kind and per route class.
package metrics

import (
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Kind is the type of a metric family.
type Kind string

// Metric kinds, named as in the Prometheus text format.
const (
	KindCounter   Kind = "counter"
	KindGauge     Kind = "gauge"
	KindHistogram Kind = "histogram"
)

// Label is one name/value pair of a sample.
type Label struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Sample is one series of a family.
type Sample struct {
	Labels []Label `json:"labels,omitempty"`
	Value  float64 `json:"value"`
	// Hist is set for histogram families; Value is then the observation count.
	Hist *HistSnapshot `json:"histogram,omitempty"`
}

// Family is a named metric with its current samples.
type Family struct {
	Name    string   `json:"name"`
	Help    string   `json:"help"`
	Kind    Kind     `json:"type"`
	Samples []Sample `json:"samples"`
}

// Collector produces families when the registry is gathered. Implementations
// read their own counters; they must be cheap and must not block.
type Collector interface {
	Collect() []Family
}

// CollectorFunc adapts a function to a Collector.
type CollectorFunc func() []Family

// Collect implements Collector.
func (f CollectorFunc) Collect() []Family { return f() }

// Registry holds collectors and gathers them. The zero value is not usable;
// use NewRegistry.
type Registry struct {
	mu         sync.RWMutex
	collectors []Collector
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry { return &Registry{} }

// Register adds a collector. It may be called at any time.
func (r *Registry) Register(c Collector) {
	if c == nil {
		return
	}
	r.mu.Lock()
	r.collectors = append(r.collectors, c)
	r.mu.Unlock()
}

// Gather returns every family, sorted by name. A family name produced by
// several collectors is merged into one.
func (r *Registry) Gather() []Family {
	r.mu.RLock()
	cs := append([]Collector(nil), r.collectors...)
	r.mu.RUnlock()
	byName := map[string]*Family{}
	var names []string
	for _, c := range cs {
		for _, f := range c.Collect() {
			if cur, ok := byName[f.Name]; ok {
				cur.Samples = append(cur.Samples, f.Samples...)
				continue
			}
			f := f
			byName[f.Name] = &f
			names = append(names, f.Name)
		}
	}
	sort.Strings(names)
	out := make([]Family, 0, len(names))
	for _, n := range names {
		f := *byName[n]
		sort.SliceStable(f.Samples, func(i, j int) bool { return labelKey(f.Samples[i].Labels) < labelKey(f.Samples[j].Labels) })
		out = append(out, f)
	}
	return out
}

func labelKey(ls []Label) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(l.Name)
		b.WriteByte('=')
		b.WriteString(l.Value)
		b.WriteByte(0)
	}
	return b.String()
}

// Labels builds a label list from alternating names and values.
func Labels(kv ...string) []Label {
	ls := make([]Label, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		ls = append(ls, Label{Name: kv[i], Value: kv[i+1]})
	}
	return ls
}

// Counter builds a single-sample counter family.
func Counter(name, help string, v float64, labels ...Label) Family {
	return Family{Name: name, Help: help, Kind: KindCounter, Samples: []Sample{{Labels: labels, Value: v}}}
}

// Gauge builds a single-sample gauge family.
func Gauge(name, help string, v float64, labels ...Label) Family {
	return Family{Name: name, Help: help, Kind: KindGauge, Samples: []Sample{{Labels: labels, Value: v}}}
}

// HistogramFamily builds a single-sample histogram family.
func HistogramFamily(name, help string, h HistSnapshot, labels ...Label) Family {
	return Family{Name: name, Help: help, Kind: KindHistogram, Samples: []Sample{{Labels: labels, Value: float64(h.Count), Hist: &h}}}
}

// HistSnapshot is a point-in-time copy of a Hist. Counts[i] counts the
// observations in (Bounds[i-1], Bounds[i]] (not cumulative); the last element
// is the +Inf bucket, so len(Counts) == len(Bounds)+1.
type HistSnapshot struct {
	Bounds []float64 `json:"bounds"` // upper bounds in seconds
	Counts []uint64  `json:"counts"`
	Sum    float64   `json:"sum"` // seconds
	Count  uint64    `json:"count"`
}

// Mean returns the average observation in seconds, 0 when empty.
func (h HistSnapshot) Mean() float64 {
	if h.Count == 0 {
		return 0
	}
	return h.Sum / float64(h.Count)
}

// Hist is a lock-free duration histogram with fixed bounds. Observing costs
// three atomic adds.
type Hist struct {
	bounds []float64
	counts []atomic.Uint64
	sumNs  atomic.Int64
	count  atomic.Uint64
}

// Default duration bounds in seconds: 1 ms to 10 s.
var (
	// LatencyBounds suit network request latency.
	LatencyBounds = []float64{0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 10}
	// IOBounds suit storage writes: from 50 microseconds up.
	IOBounds = []float64{0.00005, 0.0001, 0.00025, 0.0005, 0.001, 0.0025, 0.005, 0.01, 0.025, 0.1, 0.5, 2.5}
	// StageBounds suit post-processing stages, which take seconds to hours.
	StageBounds = []float64{0.1, 0.5, 1, 5, 15, 60, 300, 900, 3600, 14400}
)

// NewHist returns a histogram with the given ascending upper bounds in seconds.
func NewHist(bounds []float64) *Hist {
	return &Hist{bounds: bounds, counts: make([]atomic.Uint64, len(bounds)+1)}
}

// Observe records one duration.
func (h *Hist) Observe(d time.Duration) {
	s := d.Seconds()
	i := 0
	for i < len(h.bounds) && s > h.bounds[i] {
		i++
	}
	h.counts[i].Add(1)
	h.sumNs.Add(int64(d))
	h.count.Add(1)
}

// Snapshot copies the histogram. The copy may be a few observations out of
// step between buckets and the totals; that is fine for telemetry.
func (h *Hist) Snapshot() HistSnapshot {
	s := HistSnapshot{
		Bounds: h.bounds,
		Counts: make([]uint64, len(h.counts)),
		Sum:    float64(h.sumNs.Load()) / 1e9,
		Count:  h.count.Load(),
	}
	for i := range h.counts {
		s.Counts[i] = h.counts[i].Load()
	}
	return s
}

// HistVec is a set of histograms keyed by one label value, with a hard cap on
// distinct values (further values share "other") so a bug cannot grow it
// without bound.
type HistVec struct {
	name, help, label string
	bounds            []float64
	max               int

	mu sync.RWMutex
	m  map[string]*Hist
}

// NewHistVec returns a vector of histograms named name, keyed by label.
func NewHistVec(name, help, label string, bounds []float64, maxValues int) *HistVec {
	return &HistVec{name: name, help: help, label: label, bounds: bounds, max: maxValues, m: map[string]*Hist{}}
}

// With returns the histogram for a label value.
func (v *HistVec) With(value string) *Hist {
	v.mu.RLock()
	h := v.m[value]
	v.mu.RUnlock()
	if h != nil {
		return h
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if h = v.m[value]; h != nil {
		return h
	}
	if len(v.m) >= v.max {
		value = "other"
		if h = v.m[value]; h != nil {
			return h
		}
	}
	h = NewHist(v.bounds)
	v.m[value] = h
	return h
}

// Collect implements Collector.
func (v *HistVec) Collect() []Family {
	v.mu.RLock()
	defer v.mu.RUnlock()
	f := Family{Name: v.name, Help: v.help, Kind: KindHistogram}
	for val, h := range v.m {
		s := h.Snapshot()
		f.Samples = append(f.Samples, Sample{Labels: []Label{{Name: v.label, Value: val}}, Value: float64(s.Count), Hist: &s})
	}
	if len(f.Samples) == 0 {
		return nil
	}
	return []Family{f}
}

// CounterVec counts events by one label value, bounded like HistVec.
type CounterVec struct {
	name, help, label string
	max               int

	mu sync.RWMutex
	m  map[string]*atomic.Uint64
}

// NewCounterVec returns a counter vector.
func NewCounterVec(name, help, label string, maxValues int) *CounterVec {
	return &CounterVec{name: name, help: help, label: label, max: maxValues, m: map[string]*atomic.Uint64{}}
}

// Inc adds one for value.
func (v *CounterVec) Inc(value string) {
	v.mu.RLock()
	c := v.m[value]
	v.mu.RUnlock()
	if c == nil {
		v.mu.Lock()
		if c = v.m[value]; c == nil {
			if len(v.m) >= v.max {
				value = "other"
			}
			if c = v.m[value]; c == nil {
				c = new(atomic.Uint64)
				v.m[value] = c
			}
		}
		v.mu.Unlock()
	}
	c.Add(1)
}

// Collect implements Collector.
func (v *CounterVec) Collect() []Family {
	v.mu.RLock()
	defer v.mu.RUnlock()
	if len(v.m) == 0 {
		return nil
	}
	f := Family{Name: v.name, Help: v.help, Kind: KindCounter}
	for val, c := range v.m {
		f.Samples = append(f.Samples, Sample{Labels: []Label{{Name: v.label, Value: val}}, Value: float64(c.Load())})
	}
	return []Family{f}
}

// Find returns the family called name.
func Find(fams []Family, name string) *Family {
	for i := range fams {
		if fams[i].Name == name {
			return &fams[i]
		}
	}
	return nil
}

// Value returns the value of the sample of family name whose labels include
// every given label (alternating names and values), and whether one exists.
func Value(fams []Family, name string, kv ...string) (float64, bool) {
	f := Find(fams, name)
	if f == nil {
		return 0, false
	}
	for _, s := range f.Samples {
		if hasLabels(s.Labels, kv) {
			return s.Value, true
		}
	}
	return 0, false
}

// Sum adds the values of every sample of family name matching the labels.
func Sum(fams []Family, name string, kv ...string) float64 {
	f := Find(fams, name)
	if f == nil {
		return 0
	}
	var t float64
	for _, s := range f.Samples {
		if hasLabels(s.Labels, kv) {
			t += s.Value
		}
	}
	return t
}

func hasLabels(ls []Label, kv []string) bool {
	for i := 0; i+1 < len(kv); i += 2 {
		ok := false
		for _, l := range ls {
			if l.Name == kv[i] && l.Value == kv[i+1] {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// Lookup evaluates a spec such as `gonzbd_articles_total{outcome="missing"}`
// (a family name with optional label matchers) against fams and returns the
// summed value of the matching samples (the observation count for
// histograms), and whether the family exists.
func Lookup(fams []Family, spec string) (float64, bool) {
	name, sel, _ := strings.Cut(spec, "{")
	var kv []string
	for _, m := range strings.Split(strings.TrimSuffix(sel, "}"), ",") {
		if k, v, ok := strings.Cut(m, "="); ok {
			kv = append(kv, strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"`))
		}
	}
	if Find(fams, name) == nil {
		return 0, false
	}
	return Sum(fams, name, kv...), true
}

// LabelValue returns the value of a sample's label.
func (s Sample) LabelValue(name string) string {
	for _, l := range s.Labels {
		if l.Name == name {
			return l.Value
		}
	}
	return ""
}
