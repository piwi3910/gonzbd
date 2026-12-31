package jobview

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/nzb"
)

// Prober checks which articles a server has without downloading them
// (*nntp.Pool implements it with STAT). found[i] answers ids[i]; on an error
// found is the answered prefix.
type Prober interface {
	Probe(ctx context.Context, ids []string) (found []bool, err error)
}

// Health check bounds: articles sampled per server and the time the whole
// check may take.
const (
	SampleSize     = 40
	HealthDeadline = 25 * time.Second
)

// Verdicts of a health check.
const (
	VerdictHealthy    = "healthy"
	VerdictRepairable = "repairable"
	VerdictLikelyFail = "likely_to_fail"
	VerdictUnknown    = "unknown"
)

// ServerProbe is the outcome of probing one server.
type ServerProbe struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Sampled int    `json:"sampled"`
	Present int    `json:"present"`
	Missing int    `json:"missing"`
	// Error says why the server could not be probed (empty when it could).
	Error string `json:"error,omitempty"`
}

// Healthcheck is the response of POST /jobs/{id}/healthcheck.
type Healthcheck struct {
	JobID string `json:"job_id"`
	// Sampled is how many articles were picked, evenly across the job's data
	// files, and each eligible server was asked about all of them.
	Sampled int           `json:"sampled"`
	Servers []ServerProbe `json:"servers"`
	// PredictedCompleteness is the share of sampled articles at least one
	// server has, 0..1; null when no server could be probed.
	PredictedCompleteness *float64 `json:"predicted_completeness"`
	// PredictedMissing scales the sample's missing share to the job's data articles.
	PredictedMissing int `json:"predicted_missing"`
	// Par2Blocks counts the recovery blocks the NZB offers, and Par2Coverage
	// is those blocks divided by the predicted missing articles (one block per
	// article), 1 when nothing is predicted missing.
	Par2Blocks   int     `json:"par2_blocks"`
	Par2Coverage float64 `json:"par2_coverage"`
	// Par2Unknown says the NZB has recovery volumes whose names do not give
	// their block count, and no name does: the blocks offered are unknown, not
	// zero.
	Par2Unknown bool `json:"par2_unknown,omitempty"`
	// DataArticles is how many data articles (not PAR2) the NZB has, and
	// Posted the date of its articles: the median over its data articles, null
	// when the NZB gives no dates (GONZBD-203).
	DataArticles int        `json:"data_articles"`
	Posted       *time.Time `json:"posted"`
	Verdict      string     `json:"verdict"`
	Detail       string     `json:"detail"`
}

// ErrNoProbe is returned when the service cannot reach any server.
var ErrNoProbe = errors.New("jobview: no server to probe")

// SampleSpec says how many articles a health check samples. The zero value
// is SampleSize articles; otherwise Rate of the data articles, at least Min.
type SampleSpec struct {
	Rate float64
	Min  int
	// Count, when set, is the number of articles to sample (the check before
	// a job exists uses a few); Rate and Min are then ignored.
	Count int
	// NoProbe reads the NZB (its PAR2 blocks, data articles and post date)
	// without asking any server: nothing is sampled.
	NoProbe bool
}

func (sp SampleSpec) size(data int) int {
	if sp.Count > 0 {
		return sp.Count
	}
	if sp.Rate <= 0 {
		return SampleSize
	}
	return max(int(sp.Rate*float64(data)+0.999), sp.Min, 1)
}

// sample picks message ids evenly across the data articles of the NZB, as
// many as the spec asks for, and reports the recovery blocks and the count
// of data articles.
func sample(docs []*nzb.NZB, spec SampleSpec) (ids []string, blocks, data int, unknown bool, posted []int64) {
	var all []string
	for _, lf := range engine.Layout(docs) {
		if lf.Index || lf.Volume {
			blocks += lf.Blocks
			unknown = unknown || lf.UnknownBlocks
			continue
		}
		for _, sg := range lf.File.Segments {
			all = append(all, sg.MessageID)
		}
		if d := lf.File.Date; d > 0 {
			for range lf.File.Segments {
				posted = append(posted, d)
			}
		}
	}
	data = len(all)
	n := spec.size(data)
	if data <= n {
		return all, blocks, data, unknown && blocks == 0, posted
	}
	for i := range n {
		ids = append(ids, all[i*data/n])
	}
	return ids, blocks, data, unknown && blocks == 0, posted
}

// medianTime is the middle of the post dates, the zero time without any.
func medianTime(posted []int64) *time.Time {
	if len(posted) == 0 {
		return nil
	}
	sort.Slice(posted, func(a, b int) bool { return posted[a] < posted[b] })
	t := time.Unix(posted[len(posted)/2], 0).UTC()
	return &t
}

// Healthcheck samples articles of the job's data files and asks each eligible
// server (STAT) whether it has them, then predicts how complete the download
// will be and whether PAR2 can cover the rest.
func (s *Service) Healthcheck(ctx context.Context, j job.Job) (Healthcheck, error) {
	return s.HealthcheckSample(ctx, j, SampleSpec{})
}

// HealthcheckSample is Healthcheck with a chosen sample size (the intake
// check samples a share of the articles, see SampleSpec).
func (s *Service) HealthcheckSample(ctx context.Context, j job.Job, spec SampleSpec) (Healthcheck, error) {
	hc := Healthcheck{JobID: j.ID, Servers: []ServerProbe{}}
	if s.o.Servers == nil {
		return hc, ErrNoProbe
	}
	raw, err := s.o.Jobs.NZB(ctx, j.ID)
	if err != nil {
		return hc, err
	}
	if len(raw) == 0 {
		return hc, errors.New("the job has no NZB yet")
	}
	docs, err := nzb.OpenBytes(j.ID+".nzb", raw)
	if err != nil {
		return hc, err
	}
	return s.probeDocs(ctx, hc, docs, spec, HealthDeadline)
}

// Bounds of the check run on an NZB before it is a job (GONZBD-158): a few
// articles per NZB and a short deadline, so the Add download dialog answers fast
// and a hundred files do not hold the servers.
const (
	PreSubmitSample   = 12
	PreSubmitDeadline = 8 * time.Second
)

// HealthcheckNZB is the health check for an NZB that is not a job yet: the
// same sampling and verdicts as Healthcheck, over the NZB as uploaded
// (name only picks the container format), with PreSubmitSample articles and
// PreSubmitDeadline. It stops when ctx ends. Nothing is stored.
func (s *Service) HealthcheckNZB(ctx context.Context, name string, raw []byte) (Healthcheck, error) {
	hc := Healthcheck{Servers: []ServerProbe{}}
	if s.o.Servers == nil {
		return hc, ErrNoProbe
	}
	docs, err := nzb.OpenBytes(name, raw)
	if err != nil {
		return hc, err
	}
	return s.probeDocs(ctx, hc, docs, SampleSpec{Count: PreSubmitSample}, PreSubmitDeadline)
}

// probeDocs samples docs, asks every eligible server about the sample (STAT)
// within deadline and fills in hc.
func (s *Service) probeDocs(ctx context.Context, hc Healthcheck, docs []*nzb.NZB, spec SampleSpec, deadline time.Duration) (Healthcheck, error) {
	ids, blocks, data, unknown, posted := sample(docs, spec)
	if spec.NoProbe {
		ids = nil
	}
	hc.Sampled, hc.Par2Blocks, hc.DataArticles, hc.Posted = len(ids), blocks, data, medianTime(posted)
	hc.Par2Unknown = unknown
	names := s.serverNames()
	ctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	type result struct {
		probe ServerProbe
		found []bool
	}
	var wg sync.WaitGroup
	var results []result
	var mu sync.Mutex
	for _, sv := range s.o.Servers.Eligible() {
		p, ok := sv.Fetcher.(Prober)
		if !ok || len(ids) == 0 {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			found, err := probeWithRetry(ctx, p, ids)
			r := result{probe: ServerProbe{ID: sv.ID, Name: names[sv.ID], Sampled: len(found)}, found: found}
			if r.probe.Name == "" {
				r.probe.Name = sv.Name
			}
			for _, f := range found {
				if f {
					r.probe.Present++
				} else {
					r.probe.Missing++
				}
			}
			switch {
			case err == nil:
			case errors.Is(err, nntp.ErrNoSpareConnection):
				r.probe.Error = "no spare connection while downloading"
			case errors.Is(err, context.DeadlineExceeded):
				r.probe.Error = "timed out"
			default:
				r.probe.Error = "could not be checked"
			}
			mu.Lock()
			results = append(results, r)
			mu.Unlock()
		}()
	}
	wg.Wait()
	have := make([]bool, len(ids))
	asked := make([]bool, len(ids))
	for _, r := range results {
		hc.Servers = append(hc.Servers, r.probe)
		for i, f := range r.found {
			asked[i] = true
			have[i] = have[i] || f
		}
	}
	sortProbes(hc.Servers)
	n, ok := 0, 0
	for i := range ids {
		if asked[i] {
			n++
			if have[i] {
				ok++
			}
		}
	}
	if n == 0 {
		hc.Verdict, hc.Par2Coverage = VerdictUnknown, 0
		hc.Detail = "No server could be checked right now."
		if spec.NoProbe {
			hc.Detail = "No article was sampled."
		}
		return hc, nil
	}
	c := float64(ok) / float64(n)
	hc.PredictedCompleteness = &c
	hc.PredictedMissing = int(float64(data)*(1-c) + 0.5)
	hc.Par2Coverage = 1
	if hc.PredictedMissing > 0 {
		hc.Par2Coverage = float64(blocks) / float64(hc.PredictedMissing)
	}
	switch {
	case ok == n:
		hc.Verdict, hc.Detail = VerdictHealthy, "Every sampled article is on at least one server."
	case hc.Par2Coverage >= 1:
		hc.Verdict, hc.Detail = VerdictRepairable, "Some articles are missing everywhere, but the PAR2 blocks should cover them."
	default:
		hc.Verdict, hc.Detail = VerdictLikelyFail, "More articles look missing than the PAR2 blocks can rebuild."
	}
	return hc, nil
}

// spareRetryEvery is how long a probe waits before asking again when the
// server has no spare connection.
const spareRetryEvery = 400 * time.Millisecond

// probeWithRetry probes, and while the server has no spare connection (every
// one is busy downloading, as on a queue that is running) asks again until the
// check's deadline instead of giving up at the first refusal: a refused probe
// left every job added during a download with no sample at all.
func probeWithRetry(ctx context.Context, p Prober, ids []string) ([]bool, error) {
	for {
		found, err := p.Probe(ctx, ids)
		if !errors.Is(err, nntp.ErrNoSpareConnection) || len(found) > 0 {
			return found, err
		}
		select {
		case <-ctx.Done():
			return found, err
		case <-time.After(spareRetryEvery):
		}
	}
}

func sortProbes(ps []ServerProbe) {
	sort.Slice(ps, func(a, b int) bool { return ps[a].Name < ps[b].Name })
}
