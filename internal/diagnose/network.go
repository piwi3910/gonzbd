package diagnose

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntp"
)

// requestTimeout bounds one article fetch.
const requestTimeout = 20 * time.Second

// serverAcc counts what one server delivered.
type serverAcc struct {
	srv      dl.Server
	workers  int
	bytes    atomic.Int64
	articles atomic.Int64
	missing  atomic.Int64
	errs     atomic.Int64

	mu      sync.Mutex
	lat     []time.Duration
	lastErr string
}

const maxLatencySamples = 4096

func (a *serverAcc) recordLatency(d time.Duration) {
	a.mu.Lock()
	if len(a.lat) < maxLatencySamples {
		a.lat = append(a.lat, d)
	}
	a.mu.Unlock()
}

func (a *serverAcc) fail(err error) {
	a.errs.Add(1)
	a.mu.Lock()
	a.lastErr = err.Error()
	a.mu.Unlock()
}

// netPhase is the outcome of fetching for a while with a number of workers.
type netPhase struct {
	events  eventLog
	workers int
	start   time.Time
	end     time.Time
	capped  bool
}

// fetchRun is the state shared by the network sub-phases.
type fetchRun struct {
	ids    []string
	next   atomic.Int64 // next id to fetch, across servers and phases
	accs   []*serverAcc
	retain struct {
		mu     sync.Mutex
		bodies [][]byte
		bytes  int
	}
}

func (f *fetchRun) keep(body []byte) {
	f.retain.mu.Lock()
	defer f.retain.mu.Unlock()
	if f.retain.bytes+len(body) > retainBytes {
		return
	}
	f.retain.bytes += len(body)
	f.retain.bodies = append(f.retain.bodies, append([]byte(nil), body...))
}

// phase fetches with frac of every server's workers until dur has passed or
// budget bytes were fetched.
func (f *fetchRun) phase(ctx context.Context, frac float64, dur time.Duration, budget int64, keep bool) *netPhase {
	p := &netPhase{start: time.Now()}
	pctx, cancel := context.WithTimeout(ctx, dur)
	defer cancel()
	var got atomic.Int64
	var wg sync.WaitGroup
	for _, a := range f.accs {
		n := max(1, int(float64(a.workers)*frac+0.5))
		p.workers += n
		for range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				f.worker(pctx, a, &p.events, &got, budget, keep, cancel)
			}()
		}
	}
	wg.Wait()
	p.end = time.Now()
	p.capped = got.Load() >= budget
	return p
}

func (f *fetchRun) worker(ctx context.Context, a *serverAcc, log *eventLog, got *atomic.Int64, budget int64, keep bool, stop context.CancelFunc) {
	var buf []byte
	consecutive := 0
	for ctx.Err() == nil {
		if got.Load() >= budget {
			stop()
			return
		}
		id := f.ids[int((f.next.Add(1)-1)%int64(len(f.ids)))]
		rctx, cancel := context.WithTimeout(ctx, requestTimeout)
		t0 := time.Now()
		body, err := a.srv.Fetcher.Body(rctx, id, buf[:0])
		cancel()
		now := time.Now()
		switch {
		case err == nil:
			consecutive = 0
			buf = body
			n := int64(len(body))
			a.bytes.Add(n)
			a.articles.Add(1)
			a.recordLatency(now.Sub(t0))
			got.Add(n)
			log.add(now, n)
			if keep {
				f.keep(body)
			}
		case ctx.Err() != nil:
			return
		case errors.Is(err, nntp.ErrArticleNotFound):
			consecutive = 0
			a.missing.Add(1)
		default:
			a.fail(err)
			consecutive++
			if consecutive >= 10 && a.articles.Load() == 0 {
				return // this server is not reachable; stop hammering it
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
	}
}

// probeNetwork fetches real articles from every server, first with half and
// then with all of the connection slots, and returns the bodies it kept. A
// non-empty reason means the measurement is insufficient.
func (r *Runner) probeNetwork(ctx context.Context, srvs []dl.Server, ids []string, from string, dur time.Duration) (*NetworkMeasurement, [][]byte, string) {
	o := r.o
	began := time.Now()
	f := &fetchRun{ids: ids}
	for _, s := range srvs {
		f.accs = append(f.accs, &serverAcc{srv: s, workers: min(max(s.Slots, 1), maxWorkers)})
	}
	netBudget := o.MaxBytes / 2
	half := dur / 2
	nm := &NetworkMeasurement{ArticleSource: from}
	total := 0
	for _, a := range f.accs {
		total += a.workers
	}
	var sc *Scaling
	var halfRate float64
	if total >= 2 {
		hp := f.phase(ctx, 0.5, half, netBudget/3, false)
		if hr, ok := hp.rate(); ok {
			halfRate = hr
			sc = &Scaling{HalfWorkers: hp.workers, HalfRate: hr}
		}
	}
	fp := f.phase(ctx, 1, half, netBudget/3*2, true)
	nm.Capped = fp.capped
	samples, ok := r.samples(fp)
	elapsed := time.Since(began)

	for _, a := range f.accs {
		a.mu.Lock()
		lat := append([]time.Duration(nil), a.lat...)
		sm := ServerMeasurement{
			ID: a.srv.ID, Name: a.srv.Name, Connections: a.workers,
			Articles: int(a.articles.Load()), Missing: int(a.missing.Load()), Errors: int(a.errs.Load()),
			LatencyP50Ms: ms(percentile(lat, 0.5)), LatencyP95Ms: ms(percentile(lat, 0.95)),
			LastError: a.lastErr, BytesReceived: a.bytes.Load(),
		}
		a.mu.Unlock()
		if secs := elapsed.Seconds(); secs > 0 {
			sm.BytesPerSec = float64(sm.BytesReceived) / secs
		}
		nm.Servers = append(nm.Servers, sm)
		nm.Articles += sm.Articles
		nm.Bytes += sm.BytesReceived
	}
	f.retain.mu.Lock()
	bodies := f.retain.bodies
	f.retain.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nm, nil, "the run was cancelled."
	}
	var missing, errs, arts int
	var lastErr string
	for _, s := range nm.Servers {
		missing += s.Missing
		errs += s.Errors
		arts += s.Articles
		if s.LastError != "" {
			lastErr = s.LastError
		}
	}
	if arts == 0 {
		switch {
		case missing > 0 && errs == 0:
			return nm, nil, fmt.Sprintf("none of the %d sampled articles exist on the configured servers (expired or never posted there).", missing)
		case errs > 0:
			return nm, nil, "no provider was reachable (" + lastErr + ")."
		}
		return nm, nil, "no article could be fetched within the time budget."
	}
	if !ok {
		return nm, nil, fmt.Sprintf("the network probe produced too few samples (%d articles in %s; at least %d articles and %d sample windows are needed).",
			fp.eventCount(), fp.end.Sub(fp.start).Round(time.Millisecond), o.MinArticles, o.MinSamples)
	}
	nm.RawBytesPerSec = estimate(samples)
	if sc != nil {
		sc.FullWorkers, sc.FullRate = fp.workers, mean(samples)
		if sc.HalfRate > 0 && sc.HalfWorkers > 0 {
			sc.Efficiency = (sc.FullRate / sc.HalfRate) / (float64(sc.FullWorkers) / float64(sc.HalfWorkers))
		}
		if halfRate > 0 && fp.workers > sc.HalfWorkers {
			nm.Scaling = sc
		}
	}
	return nm, bodies, ""
}

// rate is the mean rate of a phase from its first completion to its last,
// excluding the first article (connection set-up). It needs a few articles
// only: it feeds the scaling comparison, not the confidence interval.
func (p *netPhase) rate() (float64, bool) {
	first, last := p.events.bounds()
	if p.events.len() < 4 || !last.After(first) {
		return 0, false
	}
	p.events.mu.Lock()
	var n int64
	for _, e := range p.events.ev {
		if !e.at.Equal(first) {
			n += e.n
		}
	}
	p.events.mu.Unlock()
	return float64(n) / last.Sub(first).Seconds(), true
}

func (p *netPhase) eventCount() int { return p.events.len() }

// samples bins a network phase into rate samples, reporting whether there are
// enough of them. A phase that ended on the byte bound is binned into a fixed
// number of windows over the time it actually took.
func (r *Runner) samples(p *netPhase) ([]float64, bool) {
	o := r.o
	first, last := p.events.bounds()
	if first.IsZero() || p.events.len() < o.MinArticles {
		return nil, false
	}
	var bins int
	if p.capped {
		bins = min(max(o.MinSamples*2, 10), p.events.len()-1)
	} else {
		bins = binsFor(last.Sub(first), o.SampleInterval)
	}
	if bins < o.MinSamples {
		return nil, false
	}
	return p.events.rates(time.Time{}, last, bins), true
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
