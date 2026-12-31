package nntp

import (
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
)

// fakeClock is a clock tests advance by hand.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *fakeClock { return &fakeClock{t: time.Unix(1_700_000_000, 0)} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

// gate is a TCP front for a test server that can be switched off: while off it
// hangs up on every connection at once, as an endpoint that is down does.
type gate struct {
	ln     net.Listener
	target string
	on     atomic.Bool
}

func newGate(t *testing.T, target string) *gate {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	g := &gate{ln: ln, target: target}
	g.on.Store(true)
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			if !g.on.Load() {
				_ = c.Close()
				continue
			}
			up, err := net.Dial("tcp", g.target)
			if err != nil {
				_ = c.Close()
				continue
			}
			go func() { _, _ = io.Copy(up, c); _ = up.Close() }()
			go func() { _, _ = io.Copy(c, up); _ = c.Close() }()
		}
	}()
	return g
}

func (g *gate) endpoint(id, label string) Endpoint {
	host, port, _ := net.SplitHostPort(g.ln.Addr().String())
	p, _ := strconv.Atoi(port)
	return Endpoint{ID: id, Label: label, Host: host, Port: p}
}

func serverEndpoint(s *nntptest.Server, id, label string) Endpoint {
	host, port, _ := net.SplitHostPort(s.Addr())
	p, _ := strconv.Atoi(port)
	return Endpoint{ID: id, Label: label, Host: host, Port: p}
}

func baseCfg() Config {
	return Config{DialTimeout: 2 * time.Second, IOTimeout: 2 * time.Second}
}

func bodiesOf(s *nntptest.Server) int {
	n := 0
	for _, c := range s.Stats().BodyRequests {
		n += c
	}
	return n
}

func fetchN(t *testing.T, set *EndpointSet, ids []string, n int) {
	t.Helper()
	for i := range n {
		if _, err := set.Body(context.Background(), ids[i%len(ids)], nil); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
	}
}

func idsOf(rel nntptest.Release) []string {
	var ids []string
	for id := range rel.Articles {
		ids = append(ids, id)
	}
	return ids
}

func twoServers(t *testing.T, o nntptest.Options) (a, b *nntptest.Server, ids []string) {
	t.Helper()
	rel := nntptest.GenerateRelease(21, nntptest.ReleaseSpec{Name: "r", ArticleSize: 4000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 60_000}}})
	o.Articles = rel.Articles
	return nntptest.NewServer(t, o), nntptest.NewServer(t, o), idsOf(rel)
}

// TestEndpointFailover: GONZBD-247. In failover mode every request goes to the
// most preferred healthy endpoint; when it fails the requests move to the next
// without an error reaching the caller, and the failed endpoint gets no more
// until it is probed.
// Fails if: a request fails while another endpoint is healthy, the failed
// endpoint keeps getting requests, or the healthy one is not used.
func TestEndpointFailover(t *testing.T) {
	a, b, ids := twoServers(t, nntptest.Options{})
	ga := newGate(t, a.Addr())
	clk := newClock()
	var events []EndpointEvent
	var mu sync.Mutex
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 2, PipelineDepth: 1, Now: clk.Now,
		Endpoints: []Endpoint{ga.endpoint("a", "US"), serverEndpoint(b, "b", "EU")},
		OnEvent:   func(e EndpointEvent) { mu.Lock(); events = append(events, e); mu.Unlock() },
	})
	defer func() { _ = set.Close() }()

	fetchN(t, set, ids, 6)
	if bodiesOf(a) != 6 || bodiesOf(b) != 0 {
		t.Fatalf("healthy: a got %d, b got %d, want all 6 on the preferred endpoint", bodiesOf(a), bodiesOf(b))
	}

	ga.on.Store(false)
	a.DropConns()
	// The old connections die; requests meet the failure and move on.
	fetchN(t, set, ids, 20)
	st := set.Endpoints()
	if st[0].Healthy || !st[1].Healthy {
		t.Fatalf("health = %v / %v, want the preferred endpoint down", st[0].Healthy, st[1].Healthy)
	}
	if !st[1].Using || st[0].Using {
		t.Fatalf("using = %v / %v, want the second endpoint", st[0].Using, st[1].Using)
	}
	before := bodiesOf(b)
	fetchN(t, set, ids, 10)
	if got := bodiesOf(b) - before; got != 10 {
		t.Fatalf("second endpoint got %d of the next 10 requests, want all", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(events) != 1 || !events[0].Down || events[0].Endpoint.ID != "a" || events[0].Using.ID != "b" {
		t.Fatalf("events = %+v, want one: a down, using b", events)
	}
}

// TestEndpointFailoverAuth: a refused login or a bad certificate takes the
// endpoint out at once, not after a streak of failures.
func TestEndpointFailoverAuth(t *testing.T) {
	_, b, ids := twoServers(t, nntptest.Options{Username: "u", Password: "p"})
	// Endpoint a is a plain server that rejects the credentials of the set.
	bad := nntptest.NewServer(t, nntptest.Options{Username: "other", Password: "x"})
	cfg := baseCfg()
	cfg.Username, cfg.Password = "u", "p"
	set := NewEndpointSet(EndpointOptions{
		Base: cfg, MaxConns: 2, PipelineDepth: 1,
		Endpoints: []Endpoint{serverEndpoint(bad, "a", "US"), serverEndpoint(b, "b", "EU")},
	})
	defer func() { _ = set.Close() }()
	fetchN(t, set, ids, 1)
	if st := set.Endpoints(); st[0].Healthy {
		t.Fatalf("an endpoint that refuses the login is still healthy: %+v", st[0])
	}
}

// TestEndpointFailback: GONZBD-247. A preferred endpoint that failed gets its
// traffic back once probes on it keep succeeding, and not before.
// Fails if: traffic returns after a single good probe, or never returns.
func TestEndpointFailback(t *testing.T) {
	a, b, ids := twoServers(t, nntptest.Options{})
	ga := newGate(t, a.Addr())
	clk := newClock()
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 2, PipelineDepth: 1, Now: clk.Now,
		Endpoints: []Endpoint{ga.endpoint("a", "US"), serverEndpoint(b, "b", "EU")},
	})
	defer func() { _ = set.Close() }()
	ctx := context.Background()

	ga.on.Store(false)
	fetchN(t, set, ids, 6)
	if set.Endpoints()[0].Healthy {
		t.Fatal("endpoint a should be down")
	}

	// Still failing: probes fail and the endpoint stays out.
	for range 5 {
		clk.Advance(DefaultProbeMax)
		set.Tick(ctx)
	}
	if set.Endpoints()[0].Healthy {
		t.Fatal("a probe that fails brought the endpoint back")
	}

	ga.on.Store(true)
	// One good probe is not enough, nor is a good probe a moment before another.
	clk.Advance(DefaultProbeMax)
	set.Tick(ctx)
	if set.Endpoints()[0].Healthy {
		t.Fatal("one successful probe brought the endpoint back")
	}
	for i := 0; i < 2; i++ {
		clk.Advance(DefaultProbeEvery)
		set.Tick(ctx)
	}
	if set.Endpoints()[0].Healthy {
		t.Fatal("three probes within half a minute brought the endpoint back before the probe period passed")
	}
	// The probe period passes: back.
	clk.Advance(DefaultFailbackAfter)
	set.Tick(ctx)
	if !set.Endpoints()[0].Healthy {
		t.Fatalf("the endpoint is still down after probes succeeded over the whole period: %+v", set.Endpoints()[0])
	}
	before := bodiesOf(a)
	fetchN(t, set, ids, 8)
	if got := bodiesOf(a) - before; got != 8 {
		t.Fatalf("preferred endpoint got %d of 8 requests after failback, want all", got)
	}
}

// TestEndpointNoFlap: GONZBD-247. An endpoint that goes in and out does not
// take the traffic back and forth: a failing probe restarts the count, and one
// that came back and failed again must prove itself for longer.
// Fails if: an alternating endpoint is brought back, or a flapping endpoint
// is brought back by the same probes that suffice for a stable one.
func TestEndpointNoFlap(t *testing.T) {
	clk := newClock()
	var okNext atomic.Bool
	var ups, downs atomic.Int32
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 2, PipelineDepth: 1, Now: clk.Now,
		Endpoints: []Endpoint{{ID: "a", Host: "a.invalid", Port: 119}, {ID: "b", Host: "b.invalid", Port: 119}},
		Probe: func(context.Context, Config) error {
			if okNext.Load() {
				return nil
			}
			return errors.New("connection refused")
		},
		OnEvent: func(e EndpointEvent) {
			if e.Down {
				downs.Add(1)
			} else {
				ups.Add(1)
			}
		},
	})
	defer func() { _ = set.Close() }()
	ctx := context.Background()
	failA := func() {
		ep := set.eps[0]
		for range DefaultDownAfter {
			set.failure(ep, errors.New("connection reset"))
		}
	}
	probeEvery := func(n int, ok func(i int) bool) {
		for i := range n {
			okNext.Store(ok(i))
			clk.Advance(DefaultProbeMax) // far past the back-off: a probe is due every tick
			set.Tick(ctx)
		}
	}

	failA()
	// Alternating good and bad probes for a long time: never back.
	probeEvery(40, func(i int) bool { return i%2 == 0 })
	if set.Endpoints()[0].Healthy {
		t.Fatal("an endpoint whose probes alternate between good and bad was brought back")
	}

	// A stable recovery: three good probes across the period suffice.
	clk.Advance(DefaultProbeMax)
	okNext.Store(true)
	stable := func(n int) {
		for range n {
			clk.Advance(DefaultFailbackAfter / 2)
			set.Tick(ctx)
		}
	}
	stable(3)
	if !set.Endpoints()[0].Healthy {
		t.Fatalf("stable probes did not bring the endpoint back: %+v", set.Endpoints()[0])
	}

	// It fails again at once: it flapped, so the same probes are not enough.
	clk.Advance(time.Minute)
	failA()
	if set.Endpoints()[0].Flaps != 1 {
		t.Fatalf("flaps = %d, want 1", set.Endpoints()[0].Flaps)
	}
	okNext.Store(true)
	stable(3)
	if set.Endpoints()[0].Healthy {
		t.Fatal("a flapping endpoint came back on the probes that suffice for a stable one")
	}
	stable(6)
	if !set.Endpoints()[0].Healthy {
		t.Fatalf("a flapping endpoint never came back on longer proof: %+v", set.Endpoints()[0])
	}
	if ups.Load() != 2 || downs.Load() != 2 {
		t.Fatalf("transitions: %d up and %d down, want 2 each", ups.Load(), downs.Load())
	}
}

// TestEndpointLoadBalance: GONZBD-247. In balance mode the requests are spread
// over the healthy endpoints; an unhealthy one gets none until a probe on it
// succeeds.
// Fails if: one endpoint gets everything while both are healthy, a down
// endpoint keeps getting requests, or it stays out after it recovered.
func TestEndpointLoadBalance(t *testing.T) {
	a, b, ids := twoServers(t, nntptest.Options{Latency: 2 * time.Millisecond})
	gb := newGate(t, b.Addr())
	clk := newClock()
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 8, PipelineDepth: 1, Now: clk.Now, Mode: ModeBalance,
		Endpoints: []Endpoint{serverEndpoint(a, "a", "US"), gb.endpoint("b", "EU")},
	})
	defer func() { _ = set.Close() }()
	ctx := context.Background()

	run := func(n int, tolerate bool) {
		t.Helper()
		var wg sync.WaitGroup
		errs := make(chan error, n)
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := set.Body(ctx, ids[i%len(ids)], nil); err != nil {
					errs <- err
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if !tolerate {
				t.Fatal(err)
			}
		}
	}
	run(80, false)
	if bodiesOf(a) < 15 || bodiesOf(b) < 15 {
		t.Fatalf("a got %d, b got %d: both healthy endpoints should carry a share", bodiesOf(a), bodiesOf(b))
	}

	gb.on.Store(false)
	b.DropConns()
	run(60, true) // requests on b's dropped connections fail; the failures take b out
	if set.Endpoints()[1].Healthy {
		t.Fatalf("b is still healthy after its connections failed: %+v", set.Endpoints()[1])
	}
	bBefore, aBefore := bodiesOf(b), bodiesOf(a)
	run(40, false)
	if bodiesOf(b) != bBefore || bodiesOf(a)-aBefore != 40 {
		t.Fatalf("the down endpoint got %d requests, the healthy one %d of 40", bodiesOf(b)-bBefore, bodiesOf(a)-aBefore)
	}

	gb.on.Store(true)
	for range 6 {
		clk.Advance(DefaultFailbackAfter)
		set.Tick(ctx)
	}
	if !set.Endpoints()[1].Healthy {
		t.Fatal("b stayed out after its probes succeeded")
	}
	bBefore = bodiesOf(b)
	run(80, false)
	if bodiesOf(b)-bBefore < 10 {
		t.Fatalf("b got %d of 80 requests after it came back", bodiesOf(b)-bBefore)
	}
}

// TestEndpointsNeverExceedCeiling: GONZBD-247. The connections of all endpoints
// together never exceed the server's ceiling, at any moment, also while the
// order changes under load and while the limit is lowered. The test servers
// share a gauge, so the figure is the most connections open across both.
// Fails if: the two servers ever hold more connections than the ceiling.
func TestEndpointsNeverExceedCeiling(t *testing.T) {
	const ceiling = 4
	for _, mode := range []string{ModeFailover, ModeBalance} {
		t.Run(mode, func(t *testing.T) {
			var g nntptest.Gauge
			a, b, ids := twoServers(t, nntptest.Options{Gauge: &g, Latency: time.Millisecond})
			clk := newClock()
			set := NewEndpointSet(EndpointOptions{
				Base: baseCfg(), MaxConns: ceiling, PipelineDepth: 2, Now: clk.Now, Mode: mode,
				IdleTimeout: 50 * time.Millisecond,
				Endpoints:   []Endpoint{serverEndpoint(a, "a", "US"), serverEndpoint(b, "b", "EU")},
			})
			defer func() { _ = set.Close() }()
			ctx, cancel := context.WithCancel(context.Background())
			var wg sync.WaitGroup
			var failed atomic.Int32
			for w := range 12 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := w; ctx.Err() == nil; i++ {
						if _, err := set.Body(ctx, ids[i%len(ids)], nil); err != nil && ctx.Err() == nil {
							failed.Add(1)
						}
					}
				}()
			}
			order := [][]string{{"b", "a"}, {"a", "b"}, {"b", "a"}, {"a", "b"}}
			for i, o := range order {
				time.Sleep(60 * time.Millisecond)
				set.SetOrder(o)
				if i == 2 {
					set.SetLimit(2)
				}
				if i == 3 {
					set.SetLimit(0)
				}
				clk.Advance(time.Minute)
				set.Tick(ctx)
			}
			time.Sleep(60 * time.Millisecond)
			cancel()
			wg.Wait()
			if failed.Load() != 0 {
				t.Fatalf("%d requests failed during the switches", failed.Load())
			}
			if m := g.Max(); m > ceiling {
				t.Fatalf("%d connections were open across both endpoints at once, ceiling %d", m, ceiling)
			}
			if bodiesOf(a) == 0 || bodiesOf(b) == 0 {
				t.Fatalf("a got %d, b got %d: the switches never moved traffic", bodiesOf(a), bodiesOf(b))
			}
		})
	}
}

// TestEndpointsShareAccountAllowance: GONZBD-247. A server with endpoints sits
// inside its provider account's allowance: together with another server on the
// account it never holds more connections than the account allows.
// Fails if: the endpoints of one server and a sibling server together exceed
// the account allowance.
func TestEndpointsShareAccountAllowance(t *testing.T) {
	var g nntptest.Gauge
	a, b, ids := twoServers(t, nntptest.Options{Gauge: &g, Latency: time.Millisecond})
	const allowance = 5
	acc := NewAccountLimiter(allowance)
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 4, PipelineDepth: 1, Account: acc, Mode: ModeBalance, IdleTimeout: 50 * time.Millisecond,
		Endpoints: []Endpoint{serverEndpoint(a, "a", ""), serverEndpoint(b, "b", "")},
	})
	defer func() { _ = set.Close() }()
	// A sibling server entry of the same account, one endpoint, asked for
	// the same articles from the first server's data.
	sib := NewPool(cfgFor(t, a), PoolOptions{MaxConns: 4, PipelineDepth: 1, Account: acc, IdleTimeout: 50 * time.Millisecond})
	defer func() { _ = sib.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for w := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := w; ctx.Err() == nil; i++ {
				if w%2 == 0 {
					_, _ = set.Body(ctx, ids[i%len(ids)], nil)
				} else {
					_, _ = sib.Body(ctx, ids[i%len(ids)], nil)
				}
			}
		}()
	}
	time.Sleep(600 * time.Millisecond)
	cancel()
	wg.Wait()
	if m := g.Max(); m > allowance {
		t.Fatalf("%d connections open at once, the account allows %d", m, allowance)
	}
	if acc.Used() > allowance {
		t.Fatalf("limiter shows %d in use, allowance %d", acc.Used(), allowance)
	}
}

// TestEndpointMissingNotRetried: GONZBD-247. An article one endpoint says is
// missing is not asked on another endpoint of the same server (same account,
// same spool), unless the endpoints are marked as different spools.
// Fails if: the second endpoint is asked about an article the first denied, or
// is not asked when the endpoints are different spools.
func TestEndpointMissingNotRetried(t *testing.T) {
	rel := nntptest.GenerateRelease(22, nntptest.ReleaseSpec{Name: "r", ArticleSize: 4000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 9000}}})
	id := idsOf(rel)[0]
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: map[string]bool{id: true}})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	for _, distinct := range []bool{false, true} {
		set := NewEndpointSet(EndpointOptions{
			Base: baseCfg(), MaxConns: 2, PipelineDepth: 1, DistinctSpools: distinct,
			Endpoints: []Endpoint{serverEndpoint(a, "a", "US"), serverEndpoint(b, "b", "EU")},
		})
		before := b.Stats().BodyRequests[id]
		_, err := set.Body(context.Background(), id, nil)
		asked := b.Stats().BodyRequests[id] - before
		_ = set.Close()
		if !distinct {
			if !errors.Is(err, ErrArticleNotFound) || asked != 0 {
				t.Fatalf("same spool: err = %v, second endpoint asked %d times, want not found and 0", err, asked)
			}
			if EndpointOf(err) != "a" {
				t.Fatalf("the error names endpoint %q, want a", EndpointOf(err))
			}
			continue
		}
		if err != nil || asked != 1 {
			t.Fatalf("different spools: err = %v, second endpoint asked %d times, want it served by the second", err, asked)
		}
	}
}

// TestEndpointsLearnedCapIsServerWide: a provider that answers 502 above N
// connections counts them across every endpoint of the account, so the cap
// learned from one endpoint holds for the combined connections of all, in
// balance mode and across a failover switch.
// Fails if: after learning, the endpoints together open more than N, or keep
// dialing into refusals (more than a few the provider's lag in reading our
// own closes explains), or requests fail.
func TestEndpointsLearnedCapIsServerWide(t *testing.T) {
	const provider = 5
	for _, mode := range []string{ModeBalance, ModeFailover} {
		t.Run(mode, func(t *testing.T) {
			g := &nntptest.Gauge{Limit: provider}
			a, b, ids := twoServers(t, nntptest.Options{Gauge: g, Latency: time.Millisecond})
			set := NewEndpointSet(EndpointOptions{
				Base: baseCfg(), MaxConns: 12, PipelineDepth: 1, Mode: mode, IdleTimeout: 50 * time.Millisecond,
				Endpoints: []Endpoint{serverEndpoint(a, "a", "US"), serverEndpoint(b, "b", "EU")},
			})
			defer func() { _ = set.Close() }()
			ctx, cancel := context.WithCancel(context.Background())
			var wg sync.WaitGroup
			var failed atomic.Int32
			for w := range 16 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := w; ctx.Err() == nil; i++ {
						if _, err := set.Body(ctx, ids[i%len(ids)], nil); err != nil && ctx.Err() == nil {
							failed.Add(1)
						}
					}
				}()
			}
			// Each refusal lowers the cap to the lowest count seen; it settles on
			// the provider's limit.
			deadline := time.Now().Add(5 * time.Second)
			for set.lim.Cap() != provider && time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
			}
			time.Sleep(100 * time.Millisecond)
			learned := g.Refused()
			if learned == 0 {
				t.Fatal("the provider never refused a connection: the test did not reach its limit")
			}
			// The provider reads our idle closes a moment after we make them and
			// counts them till then, so on a slow machine a refusal can step the
			// cap one below the limit; that heals by probing and is no failure.
			// A cap above the limit, or far below it, is one.
			if c := set.lim.Cap(); c > provider || c < provider-1 {
				t.Fatalf("learned cap = %d, want %d (or one below) for the whole server", c, provider)
			}
			// A switch under load, twice: the new endpoint must not dial
			// beyond what the provider allows in total.
			for range 2 {
				set.SetOrder([]string{"b", "a"})
				time.Sleep(150 * time.Millisecond)
				set.SetOrder([]string{"a", "b"})
				time.Sleep(150 * time.Millisecond)
			}
			cancel()
			wg.Wait()
			if failed.Load() != 0 {
				t.Fatalf("%d requests failed", failed.Load())
			}
			if m := g.Max(); m > provider {
				t.Fatalf("%d connections open across both endpoints, the provider allows %d", m, provider)
			}
			// A redial right after one of our idle closes can meet the provider
			// still counting the closed connection, so a few refusals are
			// unavoidable; dialing beyond the cap refuses dozens within the run.
			const refusalsFromOurCloses = 10
			if extra := g.Refused() - learned; extra > refusalsFromOurCloses {
				t.Fatalf("%d more refusals after the cap was learned: the endpoints kept dialing beyond it", extra)
			}
		})
	}
}

// flapSet is a set of two endpoints driven by hand: failures are fed to
// failure(), probes answer as okProbe says, the clock is fake.
func flapSet(t *testing.T, clk *fakeClock, group *FaultGroup, okProbe *atomic.Bool, evs *[]EndpointEvent) *EndpointSet {
	t.Helper()
	var mu sync.Mutex
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 2, PipelineDepth: 1, Now: clk.Now, Group: group,
		Endpoints: []Endpoint{{ID: "a", Host: "a.invalid", Port: 443}, {ID: "b", Host: "b.invalid", Port: 563}},
		Probe: func(context.Context, Config) error {
			if okProbe != nil && okProbe.Load() {
				return nil
			}
			return errors.New("timeout")
		},
		OnEvent: func(e EndpointEvent) { mu.Lock(); *evs = append(*evs, e); mu.Unlock() },
	})
	t.Cleanup(func() { _ = set.Close() })
	return set
}

// TestEndpointSingleTimeoutDoesNotFailOver: one i/o timeout, or two within the
// window, leaves the endpoint in rotation; three in a row within the window
// take it out, and failures spread over more than the window do not add up.
// Fails if: a single timeout marks the endpoint down.
func TestEndpointSingleTimeoutDoesNotFailOver(t *testing.T) {
	clk := newClock()
	var evs []EndpointEvent
	set := flapSet(t, clk, nil, nil, &evs)
	a := set.eps[0]
	to := errors.New("read tcp: i/o timeout")
	set.failure(a, to)
	set.failure(a, to)
	if !set.Endpoints()[0].Healthy || len(evs) != 0 {
		t.Fatal("two timeouts marked the endpoint down")
	}
	clk.Advance(DefaultFailWindow + time.Second) // the old ones are forgotten
	set.failure(a, to)
	set.failure(a, to)
	if !set.Endpoints()[0].Healthy {
		t.Fatal("failures spread over more than the window added up")
	}
	set.answered(a) // a success ends the streak
	set.failure(a, to)
	set.failure(a, to)
	if !set.Endpoints()[0].Healthy {
		t.Fatal("a success did not end the failure streak")
	}
	set.failure(a, to)
	if st := set.Endpoints(); st[0].Healthy || len(evs) != 1 || !evs[0].Down {
		t.Fatalf("three failures in a row did not take the endpoint down: %+v, %d events", st[0], len(evs))
	}
}

// TestEndpointSimultaneousFailureDoesNotFlap: when every endpoint of a server,
// or every server, fails at the same moment the cause is local; nothing goes
// down and no event is emitted.
// Fails if: an endpoint goes down while the other fails too, or while another
// server fails as well.
func TestEndpointSimultaneousFailureDoesNotFlap(t *testing.T) {
	to := errors.New("read tcp: i/o timeout")
	t.Run("all endpoints of one server", func(t *testing.T) {
		clk := newClock()
		var evs []EndpointEvent
		set := flapSet(t, clk, nil, nil, &evs)
		for range 10 {
			set.failure(set.eps[1], to)
			set.failure(set.eps[0], to)
			clk.Advance(time.Second)
		}
		st := set.Endpoints()
		if !st[0].Healthy || !st[1].Healthy || len(evs) != 0 {
			t.Fatalf("health = %v/%v with %d events, want both up and none", st[0].Healthy, st[1].Healthy, len(evs))
		}
	})
	t.Run("all servers", func(t *testing.T) {
		clk := newClock()
		g := NewFaultGroup()
		var e1, e2 []EndpointEvent
		s1 := flapSet(t, clk, g, nil, &e1)
		s2 := flapSet(t, clk, g, nil, &e2)
		for range 5 {
			s1.failure(s1.eps[0], to)
			s2.failure(s2.eps[0], to)
			clk.Advance(time.Second)
		}
		if !s1.Endpoints()[0].Healthy || !s2.Endpoints()[0].Healthy || len(e1)+len(e2) != 0 {
			t.Fatal("endpoints went down while every server failed at once")
		}
	})
	t.Run("one server alone still fails over", func(t *testing.T) {
		clk := newClock()
		g := NewFaultGroup()
		var e1, e2 []EndpointEvent
		s1 := flapSet(t, clk, g, nil, &e1)
		_ = flapSet(t, clk, g, nil, &e2)
		for range 3 {
			s1.failure(s1.eps[0], to)
		}
		if s1.Endpoints()[0].Healthy {
			t.Fatal("a failing endpoint on a server whose others are fine stayed up")
		}
	})
}

// TestEndpointRecoveryNeedsSustainedSuccess: one answered request does not
// bring a down endpoint back; probes that keep succeeding for the failback
// time do.
// Fails if: a single answered request or a single good probe ends the spell.
func TestEndpointRecoveryNeedsSustainedSuccess(t *testing.T) {
	clk := newClock()
	var ok atomic.Bool
	var evs []EndpointEvent
	set := flapSet(t, clk, nil, &ok, &evs)
	a := set.eps[0]
	for range DefaultDownAfter {
		set.failure(a, errors.New("timeout"))
	}
	if set.Endpoints()[0].Healthy {
		t.Fatal("endpoint should be down")
	}
	set.answered(a)
	if set.Endpoints()[0].Healthy {
		t.Fatal("one answered request brought the endpoint back")
	}
	ok.Store(true)
	ctx := context.Background()
	clk.Advance(DefaultProbeEvery)
	set.Tick(ctx)
	clk.Advance(DefaultProbeEvery)
	set.Tick(ctx)
	if set.Endpoints()[0].Healthy {
		t.Fatal("two good probes within the failback time brought the endpoint back")
	}
	clk.Advance(DefaultFailbackAfter)
	set.Tick(ctx)
	if !set.Endpoints()[0].Healthy {
		t.Fatalf("sustained probes did not bring it back: %+v", set.Endpoints()[0])
	}
}

// TestEndpointEventsRateLimited: an endpoint that goes down and up again and
// again gives one down/up pair per EventEvery; the next pair after it says how
// many transitions it skipped.
// Fails if: every transition is reported, or the count is lost.
func TestEndpointEventsRateLimited(t *testing.T) {
	clk := newClock()
	var ok atomic.Bool
	var evs []EndpointEvent
	set := flapSet(t, clk, nil, &ok, &evs)
	set.o.EventEvery = time.Hour // the cycles below take most of an hour of fake time
	a := set.eps[0]
	ctx := context.Background()
	cycle := func() {
		for range DefaultDownAfter {
			set.failure(a, errors.New("timeout"))
		}
		ok.Store(true)
		for range 12 { // enough ticks for the probes to bring it back
			clk.Advance(DefaultFailbackAfter)
			set.Tick(ctx)
		}
		ok.Store(false)
	}
	for range 4 {
		cycle()
	}
	if len(evs) != 2 || !evs[0].Down || evs[1].Down {
		t.Fatalf("events after 4 cycles = %d (%+v), want one down/up pair", len(evs), evs)
	}
	clk.Advance(time.Hour)
	cycle()
	if len(evs) != 4 || !evs[2].Down || evs[2].Suppressed != 6 {
		t.Fatalf("events = %d, suppressed = %d, want the second pair to carry 6 skipped transitions", len(evs), evs[2].Suppressed)
	}
}

// TestEndpointDownOutlastingRateLimitIsReported: a down entry held back by the
// rate limit is reported at the end of the window while the endpoint is still
// down, and not when it came back meanwhile.
// Fails if: a long down state stays silent after the window.
func TestEndpointDownOutlastingRateLimitIsReported(t *testing.T) {
	clk := newClock()
	var ok atomic.Bool
	var evs []EndpointEvent
	set := flapSet(t, clk, nil, &ok, &evs)
	set.o.EventEvery = time.Hour
	a := set.eps[0]
	ctx := context.Background()
	down := func() {
		for range DefaultDownAfter {
			set.failure(a, errors.New("timeout"))
		}
	}
	down() // reported
	ok.Store(true)
	for range 12 {
		clk.Advance(DefaultFailbackAfter)
		set.Tick(ctx)
	}
	ok.Store(false)
	down() // held back: 20 minutes after the last entry
	n := len(evs)
	clk.Advance(30 * time.Minute)
	set.Tick(ctx)
	if len(evs) != n {
		t.Fatalf("reported inside the window: %+v", evs[n:])
	}
	clk.Advance(30 * time.Minute)
	set.Tick(ctx)
	if len(evs) != n+1 || !evs[n].Down || evs[n].Suppressed == 0 {
		t.Fatalf("events after the window = %+v, want one down summary with a count", evs[n:])
	}
	clk.Advance(2 * time.Hour)
	set.Tick(ctx)
	if len(evs) != n+1 {
		t.Fatal("the summary was repeated")
	}
}

// TestEndpointSetProbe: a server with several endpoints can be probed with
// STAT like a single pool, on an endpoint that is up.
// Fails if: the set has no Probe (the health check then skipped such a server
// and every forecast said no sample was available), a present article is
// reported missing, or the probe goes to the endpoint that is down.
func TestEndpointSetProbe(t *testing.T) {
	a, b, ids := twoServers(t, nntptest.Options{})
	set := NewEndpointSet(EndpointOptions{
		Base: baseCfg(), MaxConns: 2, PipelineDepth: 1,
		Endpoints: []Endpoint{serverEndpoint(a, "a", "US"), serverEndpoint(b, "b", "EU")},
	})
	defer func() { _ = set.Close() }()
	got, err := set.Probe(context.Background(), []string{ids[0], "unknown@nowhere"})
	if err != nil || len(got) != 2 || !got[0] || got[1] {
		t.Fatalf("probe: %v %v", got, err)
	}
	set.mu.Lock()
	set.eps[0].down = true
	set.mu.Unlock()
	before := a.Stats().Connections
	got, err = set.Probe(context.Background(), ids[:1])
	if err != nil || len(got) != 1 || !got[0] {
		t.Fatalf("probe with the first endpoint down: %v %v", got, err)
	}
	if a.Stats().Connections != before {
		t.Error("the probe went to the endpoint that is down")
	}
}
