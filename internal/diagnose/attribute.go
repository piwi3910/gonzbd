package diagnose

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
)

// Efficiency bounds of the provider/network split (see splitNetwork).
const (
	scaleClear = 0.75 // at or above: the rate grew with the connections
	scaleFlat  = 0.40 // at or below: more connections did not help
)

type ceiling struct {
	cause   string
	label   string
	samples []float64 // decoded bytes per second
	est     Estimate
}

func scaled(x []float64, k float64) []float64 {
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = v * k
	}
	return out
}

// attribute names the bottleneck. All rates are compared in decoded bytes per
// second (the network figure is multiplied by the decoded/encoded ratio of the
// fetched articles).
//
// Rule: the lowest of the three measured ceilings is the candidate. If an
// download is active its observed rate is the reference, otherwise the
// configured target is. When the candidate is at least Headroom times the
// reference nothing measured limits the reference rate (cause none);
// otherwise the candidate is the cause. Confidence is the share of bootstrap
// resamples (each ceiling resampled from its own windows) in which the same
// conclusion holds, reduced when there are few windows or the provider/network
// split is ambiguous.
func attribute(o Options, m Measurements, observed []float64) (Verdict, []Evidence) {
	k := m.Decode.DecodedPerRaw
	if k <= 0 {
		k = 1
	}
	cs := []ceiling{
		{cause: CauseNetwork, label: "provider/network", samples: scaled(m.Network.RawBytesPerSec.x, k)},
		{cause: CauseDecode, label: "decode", samples: m.Decode.MultiCore.x},
		{cause: CauseStorage, label: "storage", samples: m.Storage.BytesPerSec.x},
	}
	minN := math.MaxInt
	for i := range cs {
		cs[i].est = estimate(cs[i].samples)
		minN = min(minN, len(cs[i].samples))
	}
	ref, refName := o.Target, "target"
	if len(observed) >= o.MinSamples && mean(observed) > 0 {
		ref, refName = mean(observed), "observed"
	}

	order := []int{0, 1, 2}
	for i := range order {
		for j := i + 1; j < len(order); j++ {
			if cs[order[j]].est.Mean < cs[order[i]].est.Mean {
				order[i], order[j] = order[j], order[i]
			}
		}
	}
	first, second := cs[order[0]], cs[order[1]]
	isNone := first.est.Mean >= ref*o.Headroom

	// Joint bootstrap: how often does the conclusion hold?
	rng := rand.New(rand.NewPCG(11, 13)) //nolint:gosec // reproducible bootstrap, not security
	hold := 0
	for range bootstrapIters {
		lo, loI := math.Inf(1), -1
		for i := range cs {
			if v := resampleMean(cs[i].samples, rng); v < lo {
				lo, loI = v, i
			}
		}
		if (isNone && lo >= ref*o.Headroom) || (!isNone && loI == order[0] && lo < ref*o.Headroom) {
			hold++
		}
	}
	conf := float64(hold) / bootstrapIters

	v := Verdict{}
	var notes []string
	switch {
	case isNone:
		v.Cause = CauseNone
		notes = append(notes, fmt.Sprintf("The lowest measured ceiling (%s, %s) is above the %s rate (%s) by the %.0f%% headroom required, so none of the three parts measured here limits it.",
			first.label, rate(first.est.Mean), refName, rate(ref), (o.Headroom-1)*100))
		if refName == "observed" {
			notes = append(notes, "If the download is still slow, the cause is outside what this run measures (the job's articles, a speed limit, post-processing or the indexer).")
		}
	default:
		v.Cause = first.cause
		notes = append(notes, fmt.Sprintf("%s is the lowest of the three ceilings: %s (95%% interval %s to %s, %d windows), against %s for the next (%s), a margin of %.1fx.",
			capital(first.label), rate(first.est.Mean), rate(first.est.CILow), rate(first.est.CIHigh), first.est.Samples,
			rate(second.est.Mean), second.label, ratio(second.est.Mean, first.est.Mean)))
		if first.cause == CauseNetwork {
			cause, f, note := splitNetwork(m.Network)
			v.Cause = cause
			conf *= f
			notes = append(notes, note)
		}
	}
	if minN < 2*o.MinSamples {
		conf = min(conf, 0.7)
		notes = append(notes, fmt.Sprintf("Only %d sample windows underlie the weakest measurement; confidence is capped at 0.70.", minN))
	}
	if refName == "target" && !isNone {
		notes = append(notes, fmt.Sprintf("No download was active, so the %s target was used as the reference rather than an observed rate.", rate(ref)))
	}
	notes = append(notes, "The provider/network path, the decoder and the storage were measured one after the other, not together, on short runs; contention between them in a real download is not captured, and the figures describe this moment only.")
	v.Confidence = math.Round(conf*100) / 100
	v.Uncertainty = fmt.Sprintf("P(conclusion holds) = %.2f over %d bootstrap resamples. %s", v.Confidence, bootstrapIters, strings.Join(notes, " "))
	return v, evidence(o, m, cs, ref, refName)
}

// splitNetwork decides between provider and network for a limit found on the
// provider/network path, from whether the rate grew with the connections:
// a rate that scales with the connection count points at a per-connection or
// connection-count limit on the provider side; a rate that stays flat points
// at a shared link. A provider-wide bandwidth cap looks like a flat rate and
// is reported as network; that ambiguity is stated.
func splitNetwork(n *NetworkMeasurement) (cause string, factor float64, note string) {
	sc := n.Scaling
	if sc == nil {
		return CauseProvider, 0.6, "With a single connection the run cannot tell a provider limit from a network limit; it is reported as provider with reduced confidence."
	}
	switch {
	case sc.Efficiency >= scaleClear:
		return CauseProvider, 1, fmt.Sprintf("The rate grew from %s with %d connections to %s with %d (scaling efficiency %.2f), so adding connections still helps: a per-connection or connection-count limit, which is the provider's. A provider-wide bandwidth cap would not look like this.",
			rate(sc.HalfRate), sc.HalfWorkers, rate(sc.FullRate), sc.FullWorkers, sc.Efficiency)
	case sc.Efficiency <= scaleFlat:
		return CauseNetwork, 1, fmt.Sprintf("The rate did not grow with the connections (%s with %d, %s with %d; scaling efficiency %.2f), which points at a saturated link. A provider-side aggregate bandwidth cap would look the same and cannot be told apart from here.",
			rate(sc.HalfRate), sc.HalfWorkers, rate(sc.FullRate), sc.FullWorkers, sc.Efficiency)
	}
	cause = CauseNetwork
	if sc.Efficiency >= (scaleClear+scaleFlat)/2 {
		cause = CauseProvider
	}
	return cause, 0.6, fmt.Sprintf("The rate grew only partly with the connections (%s with %d, %s with %d; scaling efficiency %.2f), so provider and network cannot be separated cleanly; %s is the closer fit.",
		rate(sc.HalfRate), sc.HalfWorkers, rate(sc.FullRate), sc.FullWorkers, sc.Efficiency, cause)
}

func evidence(o Options, m Measurements, cs []ceiling, ref float64, refName string) []Evidence {
	var ev []Evidence
	n := m.Network
	ev = append(ev, Evidence{"network_throughput", n.RawBytesPerSec.Mean, "bytes/s", fmt.Sprintf("raw article bytes from %d server(s), 95%% interval %s to %s", len(n.Servers), rate(n.RawBytesPerSec.CILow), rate(n.RawBytesPerSec.CIHigh))})
	if n.Scaling != nil {
		ev = append(ev, Evidence{"connection_scaling_efficiency", n.Scaling.Efficiency, "ratio", fmt.Sprintf("%d to %d connections", n.Scaling.HalfWorkers, n.Scaling.FullWorkers)})
	}
	for _, s := range n.Servers {
		ev = append(ev,
			Evidence{"article_latency_p50:" + s.Name, s.LatencyP50Ms, "ms", fmt.Sprintf("%d articles, %d missing, %d errors", s.Articles, s.Missing, s.Errors)},
			Evidence{"article_latency_p95:" + s.Name, s.LatencyP95Ms, "ms", ""})
	}
	d := m.Decode
	ev = append(ev,
		Evidence{"decode_single_core", d.SingleCoreBusyR, "bytes/s", "decoded bytes per second of decoder time on one thread"},
		Evidence{"decode_multi_core", d.MultiCore.Mean, "bytes/s", fmt.Sprintf("%d goroutines, 95%% interval %s to %s", d.Cores, rate(d.MultiCore.CILow), rate(d.MultiCore.CIHigh))})
	if d.Synthetic {
		ev[len(ev)-1].Note += "; synthetic articles (none fetched decoded)"
	}
	s := m.Storage
	ev = append(ev,
		Evidence{"storage_write_sync", s.BytesPerSec.Mean, "bytes/s", fmt.Sprintf("sequential write with periodic fsync in %s, 95%% interval %s to %s", s.Dir, rate(s.BytesPerSec.CILow), rate(s.BytesPerSec.CIHigh))},
		Evidence{"storage_sync_p95", s.SyncP95Ms, "ms", fmt.Sprintf("fsync latency, median %.1f ms", s.SyncP50Ms)})
	ev = append(ev, Evidence{"reference_rate", ref, "bytes/s", refName + " rate the ceilings were compared with"})
	for _, c := range cs {
		ev = append(ev, Evidence{"ceiling_" + c.cause, c.est.Mean, "bytes/s", "comparable ceiling in decoded bytes/s"})
	}
	return ev
}

func rate(bps float64) string {
	switch {
	case bps >= 1e9:
		return fmt.Sprintf("%.2f GB/s", bps/1e9)
	case bps >= 1e6:
		return fmt.Sprintf("%.1f MB/s", bps/1e6)
	case bps >= 1e3:
		return fmt.Sprintf("%.1f kB/s", bps/1e3)
	}
	return fmt.Sprintf("%.0f B/s", bps)
}

func ratio(a, b float64) float64 {
	if b <= 0 {
		return math.Inf(1)
	}
	return a / b
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
