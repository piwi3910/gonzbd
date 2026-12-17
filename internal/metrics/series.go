package metrics

import (
	"errors"
	"math"
	"strconv"
	"sync"
	"time"
)

// The series ring buffer keeps a day of telemetry in memory for the charts
// of the Dashboard, Servers and Diagnostics views. It is fed by the sampler
// (the two-second digest), averages those samples into ten-second slots and
// holds SeriesSlots of them: 24 hours. Ten seconds keeps a one-hour chart at
// 360 points before downsampling and a day at 8640 slots; a finer slot would
// only multiply the memory without adding anything a chart can show, and a
// coarser one would smear short stalls. The buffers are allocated once (per
// server on its first sample), so a sample tick allocates nothing.
const (
	// SeriesInterval is the width of one slot.
	SeriesInterval = 10 * time.Second
	// SeriesSlots is how many slots the ring holds: 24 hours.
	SeriesSlots = 8640
	// SeriesWindow is the longest window a query may ask for.
	SeriesWindow = SeriesInterval * SeriesSlots

	slotSeconds = int64(SeriesInterval / time.Second)
)

// Channels of the global ring.
const (
	chNetwork = iota
	chDecoded
	chConns
	chCPU
	chMemory
	chBacklog
	chWorkerCPU
	globalChannels
)

// Channels of a per-server ring.
const (
	schNetwork = iota
	schDecoded
	schConns
	schLatency
	serverChannels
)

// ring is a fixed-size ring of float32 channels indexed by slot number. Slots
// that were skipped hold NaN.
type ring struct {
	k, n  int
	data  []float32 // channel-major: data[c*n + slot%n]
	slot  int64     // newest slot written, -1 when empty
	saved int64     // newest slot written to the database, -1 when none
	acc   []float64 // running sums of the slot being filled
	cnt   float64
}

func newRing(k, n int) *ring {
	r := &ring{k: k, n: n, data: make([]float32, k*n), slot: -1, saved: -1, acc: make([]float64, k)}
	nan := float32(math.NaN())
	for i := range r.data {
		r.data[i] = nan
	}
	return r
}

// add folds one sample into slot; a sample for an older slot is dropped.
func (r *ring) add(slot int64, vals []float64) {
	if slot < r.slot {
		return
	}
	n := int64(r.n)
	if slot != r.slot {
		nan := float32(math.NaN())
		from := r.slot + 1
		if r.slot < 0 || slot-r.slot >= n {
			from = slot - n + 1
		}
		for s := from; s <= slot; s++ {
			i := int(((s % n) + n) % n)
			for c := 0; c < r.k; c++ {
				r.data[c*r.n+i] = nan
			}
		}
		r.slot = slot
		clear(r.acc)
		r.cnt = 0
	}
	idx := int(((slot % n) + n) % n)
	r.cnt++
	for c := 0; c < r.k; c++ {
		r.acc[c] += vals[c]
		r.data[c*r.n+idx] = float32(r.acc[c] / r.cnt)
	}
}

// mean returns the mean of channel c over slots lo..hi, or NaN when none of
// them holds a value.
func (r *ring) mean(c int, lo, hi int64) float32 {
	if r.slot < 0 {
		return float32(math.NaN())
	}
	n := int64(r.n)
	lo = max(lo, r.slot-n+1)
	hi = min(hi, r.slot)
	var sum float64
	var cnt int
	for s := lo; s <= hi; s++ {
		if v := r.data[c*r.n+int(((s%n)+n)%n)]; v == v { // not NaN
			sum += float64(v)
			cnt++
		}
	}
	if cnt == 0 {
		return float32(math.NaN())
	}
	return float32(sum / float64(cnt))
}

// Series is the in-memory history of the telemetry. The zero value is not
// usable; use NewSeries.
type Series struct {
	mu      sync.RWMutex
	slots   int
	global  *ring
	servers map[string]*ring
}

// NewSeries returns a series holding SeriesSlots slots.
func NewSeries() *Series { return newSeries(SeriesSlots) }

func newSeries(slots int) *Series {
	return &Series{slots: slots, global: newRing(globalChannels, slots), servers: map[string]*ring{}}
}

// Bytes is the memory the global ring and each server's ring hold.
func (s *Series) Bytes() (global, perServer int) {
	return globalChannels * s.slots * 4, serverChannels * s.slots * 4
}

// Observe folds a sampler Summary into the current slot. It allocates only
// when a server is seen for the first time.
func (s *Series) Observe(sum *Summary) {
	slot := sum.Time.Unix() / slotSeconds
	var conns float64
	for i := range sum.Servers {
		conns += sum.Servers[i].ActiveConns
	}
	g := [globalChannels]float64{
		chNetwork: sum.NetworkBytesPerSec, chDecoded: sum.DecodedBytesPerSec, chConns: conns,
		chCPU: sum.Process.CPUPercent, chMemory: sum.Process.ResidentBytes, chBacklog: sum.Local.WriteBacklogBytes, chWorkerCPU: sum.Process.WorkerCPUPercent,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.global.add(slot, g[:])
	for i := range sum.Servers {
		sv := &sum.Servers[i]
		r := s.servers[sv.ID]
		if r == nil {
			r = newRing(serverChannels, s.slots)
			s.servers[sv.ID] = r
		}
		v := [serverChannels]float64{
			schNetwork: sv.NetworkBytesPerSec, schDecoded: sv.DecodedBytesPerSec, schConns: sv.ActiveConns, schLatency: sv.LatencyMs,
		}
		r.add(slot, v[:])
	}
	// Forget servers that were removed: nothing written for a whole window.
	for id, r := range s.servers {
		if slot-r.slot >= int64(s.slots) {
			delete(s.servers, id)
		}
	}
}

// Floats is a series of values; NaN (a gap) is written as null.
type Floats []float32

// MarshalJSON implements json.Marshaler.
func (f Floats) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, len(f)*8+2)
	b = append(b, '[')
	for i, v := range f {
		if i > 0 {
			b = append(b, ',')
		}
		if v != v || math.IsInf(float64(v), 0) {
			b = append(b, "null"...)
			continue
		}
		b = strconv.AppendFloat(b, float64(v), 'f', -1, 32)
	}
	return append(b, ']'), nil
}

// SeriesResult is the body of GET /api/v1/metrics/series. The columns are
// parallel arrays of Points values, one per Step starting at Start; a gap
// (the process was not sampling) is null. Without Server the global columns
// are set, with it the server's.
type SeriesResult struct {
	Start           time.Time `json:"start"`
	WindowSeconds   int       `json:"window_seconds"`
	StepSeconds     int       `json:"step_seconds"`
	IntervalSeconds int       `json:"sample_interval_seconds"`
	Points          int       `json:"points"`
	Server          string    `json:"server,omitempty"`

	NetworkBytesPerSec Floats `json:"network_bytes_per_sec"`
	DecodedBytesPerSec Floats `json:"decoded_bytes_per_sec"`
	Connections        Floats `json:"connections"`

	CPUPercent        Floats `json:"cpu_percent,omitempty"`
	WorkerCPUPercent  Floats `json:"worker_cpu_percent,omitempty"`
	MemoryBytes       Floats `json:"memory_bytes,omitempty"`
	WriteBacklogBytes Floats `json:"write_backlog_bytes,omitempty"`

	LatencyMs Floats `json:"latency_ms,omitempty"`
}

// Series errors.
var (
	ErrUnknownServer = errors.New("metrics: no series for that server")
	ErrBadWindow     = errors.New("metrics: window must be between the step and 24h")
)

// Query downsamples the last window to buckets of step (rounded up to a
// multiple of SeriesInterval). server selects a per-server series; "" the
// global one.
func (s *Series) Query(window, step time.Duration, server string) (SeriesResult, error) {
	step = max(step, SeriesInterval)
	step = (step + SeriesInterval - 1) / SeriesInterval * SeriesInterval
	if window < step || window > SeriesInterval*time.Duration(s.slots) {
		return SeriesResult{}, ErrBadWindow
	}
	per := int64(step / SeriesInterval) // slots per bucket
	nb := int((window + step - 1) / step)

	s.mu.RLock()
	defer s.mu.RUnlock()
	r := s.global
	if server != "" {
		if r = s.servers[server]; r == nil {
			return SeriesResult{}, ErrUnknownServer
		}
	}
	res := SeriesResult{
		WindowSeconds: int(window / time.Second), StepSeconds: int(step / time.Second),
		IntervalSeconds: int(slotSeconds), Points: nb, Server: server,
	}
	end := s.global.slot // buckets end at the newest slot
	if end < 0 {
		end = time.Now().Unix() / slotSeconds
	}
	first := end - int64(nb)*per + 1
	res.Start = time.Unix(first*slotSeconds, 0).UTC()
	col := func(c int) Floats {
		out := make(Floats, nb)
		for j := range out {
			lo := first + int64(j)*per
			out[j] = r.mean(c, lo, lo+per-1)
		}
		return out
	}
	if server != "" {
		res.NetworkBytesPerSec, res.DecodedBytesPerSec = col(schNetwork), col(schDecoded)
		res.Connections, res.LatencyMs = col(schConns), col(schLatency)
		return res, nil
	}
	res.NetworkBytesPerSec, res.DecodedBytesPerSec, res.Connections = col(chNetwork), col(chDecoded), col(chConns)
	res.CPUPercent, res.MemoryBytes, res.WriteBacklogBytes = col(chCPU), col(chMemory), col(chBacklog)
	res.WorkerCPUPercent = col(chWorkerCPU)
	return res, nil
}
