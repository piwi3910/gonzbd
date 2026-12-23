package metrics

import (
	"errors"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// The series keeps the telemetry for the charts of the Dashboard, Servers and
// Diagnostics views in three tiers, like a round-robin database. It is fed by
// the sampler (the two-second digest), which is averaged into ten-second slots
// (tier 0, SeriesSlots of them: 24 hours). When a minute is complete its six
// slots are averaged into one tier-1 slot (7 days) and when ten minutes are
// complete their ten tier-1 slots into one tier-2 slot (31 days). Ten seconds
// keeps a one-hour chart at 360 points before downsampling; a finer slot would
// only multiply the memory without adding anything a chart can show. Every
// channel is a mean in every tier (rates, gauges, CPU, latency): a peak is not
// kept, a chart of a month shows the level of a ten-minute stretch. The
// buffers are allocated once (per server on its first sample), so a sample
// tick allocates nothing.
const (
	// SeriesInterval is the width of one tier-0 slot.
	SeriesInterval = 10 * time.Second
	// SeriesSlots is how many tier-0 slots the ring holds: 24 hours.
	SeriesSlots = 8640
	// SeriesWindow is the longest window a query may ask for: 31 days.
	SeriesWindow = 31 * 24 * time.Hour

	slotSeconds = int64(SeriesInterval / time.Second)
)

// tierSpec describes one tier: the width of a slot and, for the tiers above
// the first, how many slots of the tier below make one of its slots.
type tierSpec struct {
	seconds int64 // width of a slot
	slots   int   // slots the ring holds
	per     int64 // slots of the finer tier per slot of this one (0 for tier 0)
}

const numTiers = 3

// tierSpecs are the three tiers: 10 s for 24 h, 1 min for 7 d, 10 min for 31 d.
var tierSpecs = [numTiers]tierSpec{
	{seconds: slotSeconds, slots: SeriesSlots},
	{seconds: 60, slots: 7 * 24 * 60, per: 6},
	{seconds: 600, slots: 31 * 24 * 6, per: 10},
}

// Channels of the global ring.
const (
	chNetwork = iota
	chDecoded
	chConns
	chCPU
	chMemory
	chBacklog
	chWorkerCPU
	// Byte counters: the bytes of the slot, summed (not averaged) in every tier.
	chNetBytes
	chDecBytes
	globalChannels
	globalSumFrom = chNetBytes
)

// Channels of a per-server ring.
const (
	schNetwork = iota
	schDecoded
	schConns
	schLatency
	schNetBytes
	schDecBytes
	serverChannels
	serverSumFrom = schNetBytes
)

// Channels of a per-protocol ring (GONZBD-223): the traffic of one source kind, the sum of the
// downloaders of that protocol. Usenet is protocol "nzb", the sum of the servers.
const (
	pchNetwork = iota
	pchDecoded
	pchNetBytes
	pchDecBytes
	protocolChannels
	protocolSumFrom = pchNetBytes
)

// ring is a fixed-size ring of float32 channels indexed by slot number. Slots
// that were skipped hold NaN.
type ring struct {
	k, n  int
	sumAt int       // channels from here on are byte counters: summed, not averaged
	data  []float32 // channel-major: data[c*n + slot%n]
	slot  int64     // newest slot written, -1 when empty
	saved int64     // newest slot written to the database, -1 when none
	acc   []float64 // running sums of the slot being filled
	cnt   float64
}

func newRing(k, n, sumAt int) *ring {
	r := &ring{k: k, n: n, sumAt: sumAt, data: make([]float32, k*n), slot: -1, saved: -1, acc: make([]float64, k)}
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
		if c >= r.sumAt {
			r.data[c*r.n+idx] = float32(r.acc[c])
			continue
		}
		r.data[c*r.n+idx] = float32(r.acc[c] / r.cnt)
	}
}

// put stores a finished slot's values, filling the slots skipped since the
// previous one with NaN. Slots older than the newest are dropped.
func (r *ring) put(slot int64, vals []float32) {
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
	}
	idx := int(((slot % n) + n) % n)
	for c := 0; c < r.k; c++ {
		r.data[c*r.n+idx] = vals[c]
	}
}

// at returns channel c of slot, NaN when the slot is outside the ring.
func (r *ring) at(c int, slot int64) float32 {
	n := int64(r.n)
	if r.slot < 0 || slot > r.slot || slot <= r.slot-n || slot < 0 {
		return float32(math.NaN())
	}
	return r.data[c*r.n+int(slot%n)]
}

// tiered is one scope (the global one or a server) in the three tiers.
type tiered struct {
	r [numTiers]*ring
}

func newTiered(k, slots, sumAt int) *tiered {
	t := &tiered{}
	for i := range t.r {
		n := tierSpecs[i].slots
		if i == 0 {
			n = slots
		}
		t.r[i] = newRing(k, n, sumAt)
	}
	return t
}

// roll computes the finished slots of tier i (1 or 2) from the tier below: a
// mean over the slots that hold a value, NaN when none does. The first call
// on an empty tier backfills from everything the tier below holds. It
// allocates nothing.
func (t *tiered) roll(i int) {
	fine, coarse, per := t.r[i-1], t.r[i], tierSpecs[i].per
	if fine.slot < 0 {
		return
	}
	cur := fine.slot / per // the slot still being filled is not finished
	from := coarse.slot + 1
	if coarse.slot < 0 {
		from = (fine.slot - int64(fine.n) + 1) / per
	}
	from = max(from, cur-int64(coarse.n), 0)
	var vals [globalChannels]float32
	for c := from; c < cur; c++ {
		for ch := 0; ch < coarse.k; ch++ {
			vals[ch] = fine.fold(ch, c*per, c*per+per-1)
		}
		coarse.put(c, vals[:coarse.k])
	}
}

// value is the mean of channel ch over slots lo..hi of tier i. A slot the
// roll has not finished yet (the newest one) is taken from the tier below.
func (t *tiered) value(i, ch int, lo, hi int64) float32 {
	sum := ch >= t.r[i].sumAt
	r := t.r[i]
	var acc float64
	var cnt int
	for s := lo; s <= hi; s++ {
		var v float32
		if i > 0 && s > r.slot {
			per := tierSpecs[i].per
			v = t.value(i-1, ch, s*per, s*per+per-1)
		} else {
			v = r.at(ch, s)
		}
		if v == v {
			acc += float64(v)
			cnt++
		}
	}
	if cnt == 0 {
		return float32(math.NaN())
	}
	if sum {
		return float32(acc)
	}
	return float32(acc / float64(cnt))
}

// fold is the sum of a byte-counter channel and the mean of any other over
// slots lo..hi; NaN when none of them holds a value.
func (r *ring) fold(c int, lo, hi int64) float32 {
	if c < r.sumAt {
		return r.mean(c, lo, hi)
	}
	var acc float64
	var cnt int
	for s := lo; s <= hi; s++ {
		if v := r.at(c, s); v == v {
			acc += float64(v)
			cnt++
		}
	}
	if cnt == 0 {
		return float32(math.NaN())
	}
	return float32(acc)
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
	slots   int // tier-0 slots
	global  *tiered
	servers map[string]*tiered
	// protocols holds the traffic per protocol; a protocol appears when a sample first reports it.
	protocols map[string]*tiered
}

// NewSeries returns a series holding SeriesSlots slots.
func NewSeries() *Series { return newSeries(SeriesSlots) }

func newSeries(slots int) *Series {
	return &Series{slots: slots, global: newTiered(globalChannels, slots, globalSumFrom), servers: map[string]*tiered{}, protocols: map[string]*tiered{}}
}

// Bytes is the memory the global scope and each server's scope hold, over all
// three tiers.
func (s *Series) Bytes() (global, perServer int) {
	n := s.slots
	for i := 1; i < numTiers; i++ {
		n += tierSpecs[i].slots
	}
	return globalChannels * n * 4, serverChannels * n * 4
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
		chNetBytes: sum.NetworkBytesPerSec * sum.IntervalSeconds, chDecBytes: sum.DecodedBytesPerSec * sum.IntervalSeconds,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.global.r[0].add(slot, g[:])
	s.global.roll(1)
	s.global.roll(2)
	for i := range sum.Servers {
		sv := &sum.Servers[i]
		r := s.servers[sv.ID]
		if r == nil {
			r = newTiered(serverChannels, s.slots, serverSumFrom)
			s.servers[sv.ID] = r
		}
		v := [serverChannels]float64{
			schNetwork: sv.NetworkBytesPerSec, schDecoded: sv.DecodedBytesPerSec, schConns: sv.ActiveConns, schLatency: sv.LatencyMs,
			schNetBytes: sv.NetworkBytesPerSec * sum.IntervalSeconds, schDecBytes: sv.DecodedBytesPerSec * sum.IntervalSeconds,
		}
		r.r[0].add(slot, v[:])
		r.roll(1)
		r.roll(2)
	}
	for i := range sum.Protocols {
		pr := &sum.Protocols[i]
		r := s.protocols[pr.Protocol]
		if r == nil {
			r = newTiered(protocolChannels, s.slots, protocolSumFrom)
			s.protocols[pr.Protocol] = r
		}
		v := [protocolChannels]float64{
			pchNetwork: pr.NetworkBytesPerSec, pchDecoded: pr.DecodedBytesPerSec,
			pchNetBytes: pr.NetworkBytesPerSec * sum.IntervalSeconds, pchDecBytes: pr.DecodedBytesPerSec * sum.IntervalSeconds,
		}
		r.r[0].add(slot, v[:])
		r.roll(1)
		r.roll(2)
	}
	// Forget servers that were removed: nothing written for the longest window.
	for id, r := range s.servers {
		if slot-r.r[0].slot >= int64(SeriesWindow/SeriesInterval) {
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

	// Bytes of each bucket (a sum of the slots, not a rate times the step) and
	// their totals over the window; a bucket with no samples is null and counts
	// as zero in the totals. Decoded bytes are what was actually downloaded.
	DecodedBytes      Floats  `json:"decoded_bytes,omitempty"`
	NetworkBytes      Floats  `json:"network_bytes,omitempty"`
	DecodedBytesTotal float64 `json:"decoded_bytes_total"`
	NetworkBytesTotal float64 `json:"network_bytes_total"`
}

func (f Floats) sum() float64 {
	var t float64
	for _, v := range f {
		if v == v {
			t += float64(v)
		}
	}
	return t
}

// ServerBytes is the downloaded volume of one server over a window.
type ServerBytes struct {
	ID           string  `json:"id"`
	DecodedBytes Floats  `json:"decoded_bytes"`
	NetworkBytes Floats  `json:"network_bytes"`
	DecodedTotal float64 `json:"decoded_bytes_total"`
	NetworkTotal float64 `json:"network_bytes_total"`
}

// BytesResult is the body of GET /api/v1/metrics/series/servers: the volume of
// every server per bucket, plus the global figures to compare with.
type BytesResult struct {
	Start             time.Time     `json:"start"`
	WindowSeconds     int           `json:"window_seconds"`
	StepSeconds       int           `json:"step_seconds"`
	IntervalSeconds   int           `json:"sample_interval_seconds"`
	Points            int           `json:"points"`
	Servers           []ServerBytes `json:"servers"`
	DecodedBytes      Floats        `json:"decoded_bytes"`
	NetworkBytes      Floats        `json:"network_bytes"`
	DecodedBytesTotal float64       `json:"decoded_bytes_total"`
	NetworkBytesTotal float64       `json:"network_bytes_total"`
}

// Series errors.
var (
	ErrUnknownServer = errors.New("metrics: no series for that server")
	ErrBadWindow     = errors.New("metrics: window must be between the step and 31d")
)

// Query downsamples the last window to buckets of step. The finest tier that
// covers the window answers: ten-second slots up to 24 h, one-minute ones up
// to 7 d, ten-minute ones up to 31 d; step is rounded up to a multiple of that
// tier's slot. server selects a per-server series; "" the global one.
func (s *Series) Query(window, step time.Duration, server string) (SeriesResult, error) {
	if window > SeriesWindow {
		return SeriesResult{}, ErrBadWindow
	}
	tier, step, per, nb, err := queryPlan(window, step)
	if err != nil {
		return SeriesResult{}, err
	}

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
		IntervalSeconds: int(tierSpecs[tier].seconds), Points: nb, Server: server,
	}
	newest := s.global.r[0].slot // buckets end at the newest slot
	if newest < 0 {
		newest = time.Now().Unix() / slotSeconds
	}
	end := newest * slotSeconds / tierSpecs[tier].seconds
	first := end - int64(nb)*per + 1
	res.Start = time.Unix(first*tierSpecs[tier].seconds, 0).UTC()
	col := func(c int) Floats {
		out := make(Floats, nb)
		for j := range out {
			lo := first + int64(j)*per
			out[j] = r.value(tier, c, lo, lo+per-1)
		}
		return out
	}
	if server != "" {
		res.NetworkBytesPerSec, res.DecodedBytesPerSec = col(schNetwork), col(schDecoded)
		res.Connections, res.LatencyMs = col(schConns), col(schLatency)
		res.NetworkBytes, res.DecodedBytes = col(schNetBytes), col(schDecBytes)
		res.NetworkBytesTotal, res.DecodedBytesTotal = res.NetworkBytes.sum(), res.DecodedBytes.sum()
		return res, nil
	}
	res.NetworkBytesPerSec, res.DecodedBytesPerSec, res.Connections = col(chNetwork), col(chDecoded), col(chConns)
	res.CPUPercent, res.MemoryBytes, res.WriteBacklogBytes = col(chCPU), col(chMemory), col(chBacklog)
	res.WorkerCPUPercent = col(chWorkerCPU)
	res.NetworkBytes, res.DecodedBytes = col(chNetBytes), col(chDecBytes)
	res.NetworkBytesTotal, res.DecodedBytesTotal = res.NetworkBytes.sum(), res.DecodedBytes.sum()
	return res, nil
}

// queryPlan picks the tier that answers a window and works out the step and the number of buckets.
func queryPlan(window, step time.Duration) (tier int, rounded time.Duration, per int64, nb int, err error) {
	for tier < numTiers-1 && window > time.Duration(tierSpecs[tier].slots)*time.Duration(tierSpecs[tier].seconds)*time.Second {
		tier++
	}
	width := time.Duration(tierSpecs[tier].seconds) * time.Second
	step = max(step, width)
	step = (step + width - 1) / width * width
	if window < step {
		return 0, 0, 0, 0, ErrBadWindow
	}
	return tier, step, int64(step / width), int((window + step - 1) / step), nil
}

// QueryServers returns the bytes of every server per bucket over the window,
// with the same tier choice and bucketing as Query.
func (s *Series) QueryServers(window, step time.Duration) (BytesResult, error) {
	g, err := s.Query(window, step, "")
	if err != nil {
		return BytesResult{}, err
	}
	out := BytesResult{
		Start: g.Start, WindowSeconds: g.WindowSeconds, StepSeconds: g.StepSeconds, IntervalSeconds: g.IntervalSeconds, Points: g.Points,
		DecodedBytes: g.DecodedBytes, NetworkBytes: g.NetworkBytes, DecodedBytesTotal: g.DecodedBytesTotal, NetworkBytesTotal: g.NetworkBytesTotal,
		Servers: []ServerBytes{},
	}
	s.mu.RLock()
	ids := make([]string, 0, len(s.servers))
	for id := range s.servers {
		ids = append(ids, id)
	}
	s.mu.RUnlock()
	sort.Strings(ids)
	for _, id := range ids {
		v, err := s.Query(window, step, id)
		if err != nil {
			continue // dropped meanwhile
		}
		out.Servers = append(out.Servers, ServerBytes{ID: id, DecodedBytes: v.DecodedBytes, NetworkBytes: v.NetworkBytes, DecodedTotal: v.DecodedBytesTotal, NetworkTotal: v.NetworkBytesTotal})
	}
	return out, nil
}

// ProtocolBytes is the traffic of one protocol over a window.
type ProtocolBytes struct {
	Protocol           string  `json:"protocol"`
	NetworkBytesPerSec Floats  `json:"network_bytes_per_sec"`
	DecodedBytesPerSec Floats  `json:"decoded_bytes_per_sec"`
	DecodedBytes       Floats  `json:"decoded_bytes"`
	NetworkBytes       Floats  `json:"network_bytes"`
	DecodedTotal       float64 `json:"decoded_bytes_total"`
	NetworkTotal       float64 `json:"network_bytes_total"`
}

// ProtocolsResult is the body of GET /api/v1/metrics/series/protocols: the speed and the volume of every
// protocol per bucket. The global figures of /api/v1/metrics/series are the sum of the protocols.
type ProtocolsResult struct {
	Start           time.Time       `json:"start"`
	WindowSeconds   int             `json:"window_seconds"`
	StepSeconds     int             `json:"step_seconds"`
	IntervalSeconds int             `json:"sample_interval_seconds"`
	Points          int             `json:"points"`
	Protocols       []ProtocolBytes `json:"protocols"`
}

// QueryProtocols returns the speed and the bytes of every protocol per bucket over the window, with the
// same tier choice and bucketing as Query. Protocols are listed in alphabetical order; nzb is listed
// even before the first sample, with empty columns.
func (s *Series) QueryProtocols(window, step time.Duration) (ProtocolsResult, error) {
	if window > SeriesWindow {
		return ProtocolsResult{}, ErrBadWindow
	}
	tier, step, per, nb, err := queryPlan(window, step)
	if err != nil {
		return ProtocolsResult{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := ProtocolsResult{
		WindowSeconds: int(window / time.Second), StepSeconds: int(step / time.Second),
		IntervalSeconds: int(tierSpecs[tier].seconds), Points: nb, Protocols: []ProtocolBytes{},
	}
	newest := s.global.r[0].slot
	if newest < 0 {
		newest = time.Now().Unix() / slotSeconds
	}
	end := newest * slotSeconds / tierSpecs[tier].seconds
	first := end - int64(nb)*per + 1
	res.Start = time.Unix(first*tierSpecs[tier].seconds, 0).UTC()
	names := make([]string, 0, len(s.protocols)+1)
	for name := range s.protocols {
		names = append(names, name)
	}
	if _, ok := s.protocols[string(job.KindNZB)]; !ok {
		names = append(names, string(job.KindNZB))
	}
	sort.Strings(names)
	for _, name := range names {
		r := s.protocols[name]
		col := func(c int) Floats {
			out := make(Floats, nb)
			for j := range out {
				lo := first + int64(j)*per
				if r == nil {
					out[j] = float32(math.NaN())
					continue
				}
				out[j] = r.value(tier, c, lo, lo+per-1)
			}
			return out
		}
		pb := ProtocolBytes{
			Protocol:           name,
			NetworkBytesPerSec: col(pchNetwork), DecodedBytesPerSec: col(pchDecoded),
			NetworkBytes: col(pchNetBytes), DecodedBytes: col(pchDecBytes),
		}
		pb.NetworkTotal, pb.DecodedTotal = pb.NetworkBytes.sum(), pb.DecodedBytes.sum()
		res.Protocols = append(res.Protocols, pb)
	}
	return res, nil
}
