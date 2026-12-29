package engine

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntptest"
)

// fakeRanker is a dl.Ranker with fixed rates; a server without an entry has too
// little evidence.
type fakeRanker struct {
	on    bool
	rates map[string]float64
}

func (f fakeRanker) Enabled() bool { return f.on }
func (f fakeRanker) Score(id string, _ int64) (float64, bool) {
	r, ok := f.rates[id]
	return r, ok
}

// TestProviderRanking: GONZBD-204. With automatic ranking on, servers of the
// same priority tier and role are asked in the order of their measured success,
// and never in any other way: not across tiers, not across roles, and not at
// all while a server of the group has too little evidence.
// Fails if: a server with a better rate is passed over inside its group, a
// better rate in a lower tier or another role moves a server ahead, the ranking
// applies with a server lacking evidence, ties break by anything but the
// configured order, or the ranking is on while the setting is off.
func TestProviderRanking(t *testing.T) {
	dated := func() *segState { return &segState{file: &fileState{date: 1700000000}} }
	newRun := func(rk dl.Ranker, snap ...dl.Server) *jobRun {
		v := newEnv(t)
		e := v.engine(func(o *Options) { o.Ranking = rk })
		return &jobRun{e: e, snap: snap}
	}
	srv := func(id string, prio int, mod func(*dl.Server)) dl.Server {
		s := dl.Server{ID: id, Name: id, Priority: prio, Slots: 1}
		if mod != nil {
			mod(&s)
		}
		return s
	}
	cases := []struct {
		name       string
		rk         fakeRanker
		snap       []dl.Server
		want       string
		wantRanked bool
	}{
		{"best of the tier first", fakeRanker{true, map[string]float64{"a": 0.5, "b": 0.99}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, nil)}, "b", true},
		{"ranking off keeps the configured order", fakeRanker{false, map[string]float64{"a": 0.5, "b": 0.99}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, nil)}, "a", false},
		{"never crosses a priority tier", fakeRanker{true, map[string]float64{"a": 0.1, "b": 0.99}},
			[]dl.Server{srv("a", 0, nil), srv("b", 1, nil)}, "a", false},
		{"never crosses primary and fallback", fakeRanker{true, map[string]float64{"a": 0.1, "b": 0.99}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, func(s *dl.Server) { s.Fallback = true })}, "a", false},
		{"never crosses roles", fakeRanker{true, map[string]float64{"a": 0.1, "b": 0.99}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, func(s *dl.Server) { s.Required = true })}, "a", false},
		{"ranks within a role while another role shares the tier", fakeRanker{true, map[string]float64{"a": 0.1, "b": 0.99, "c": 0.5}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, nil), srv("c", 0, func(s *dl.Server) { s.Optional = true })}, "b", true},
		{"too few samples: configured order", fakeRanker{true, map[string]float64{"b": 0.99}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, nil)}, "a", false},
		{"a tie keeps the configured order", fakeRanker{true, map[string]float64{"a": 0.9, "b": 0.9, "c": 0.9}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, nil), srv("c", 0, nil)}, "a", true},
		{"three in a tier", fakeRanker{true, map[string]float64{"a": 0.7, "b": 0.8, "c": 0.9}},
			[]dl.Server{srv("a", 0, nil), srv("b", 0, nil), srv("c", 0, nil)}, "c", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRun(tc.rk, tc.snap...)
			j, ranked := r.preferred(dated(), 0, 0)
			if got := tc.snap[j].ID; got != tc.want || ranked != tc.wantRanked {
				t.Fatalf("preferred = %s (ranked %v), want %s (ranked %v)", got, ranked, tc.want, tc.wantRanked)
			}
		})
	}
	t.Run("no date: configured order", func(t *testing.T) {
		r := newRun(fakeRanker{true, map[string]float64{"a": 0.1, "b": 0.99}}, srv("a", 0, nil), srv("b", 0, nil))
		if j, ranked := r.preferred(&segState{file: &fileState{}}, 0, 0); j != 0 || ranked {
			t.Fatalf("an article without a date was ranked: %d %v", j, ranked)
		}
	})
	t.Run("a server that already failed the article is not preferred", func(t *testing.T) {
		r := newRun(fakeRanker{true, map[string]float64{"a": 0.5, "b": 0.99, "c": 0.7}}, srv("a", 0, nil), srv("b", 0, nil), srv("c", 0, nil))
		s := dated()
		s.tried = map[string]triedKind{"b": triedMissing}
		if j, _ := r.preferred(s, 0, 0); r.snap[j].ID != "c" {
			t.Fatalf("preferred %s, want c: b already failed it", r.snap[j].ID)
		}
	})

	t.Run("download", func(t *testing.T) {
		// Two servers of one tier both have everything; the ranking says b is
		// better and is never saturated, so only b is asked and the job completes.
		v := newEnv(t)
		rel := smallRelease(204)
		a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		v.servers.set(
			dl.Server{ID: "a", Name: "a", Slots: 24, Fetcher: newConnFetcher(t, a.Addr(), 24)},
			dl.Server{ID: "b", Name: "b", Slots: 24, Fetcher: newConnFetcher(t, b.Addr(), 24)},
		)
		j := v.submit("ranked", rel)
		rk := fakeRanker{true, map[string]float64{"a": 0.6, "b": 0.97}}
		v.start(v.engine(func(o *Options) { o.Ranking = rk }))
		if d := v.waitState(j.ID, 20*time.Second, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		if n := totalBodyRequests(a); n != 0 {
			t.Errorf("the lower ranked server was asked for %d articles", n)
		}
		if totalBodyRequests(b) == 0 {
			t.Error("the best ranked server was never asked")
		}
	})
}

// TestRankingKeepsAllConnectionsBusy: automatic ranking is a preference order,
// not a queue. Two servers of one priority tier, each with several connections,
// both deliver everything and answer after the same delay. With ranking on the
// better ranked server is preferred but a segment never waits for it while the
// other server has a free connection, so both servers' connections are used at
// once and the job takes about as long as with ranking off.
// Fails if: a segment waits for the best ranked server although the other has a
// free connection (the second server idles or is used far less than its
// connections allow), or ranking on makes the download take clearly longer
// than ranking off.
func TestRankingKeepsAllConnectionsBusy(t *testing.T) {
	const conns = 4
	run := func(t *testing.T, ranking bool) (took time.Duration, a, b *nntptest.Server) {
		v := newEnv(t)
		rel := slowRelease(2041, 1, 240)
		opt := nntptest.Options{Articles: rel.Articles, Latency: 20 * time.Millisecond}
		a, b = nntptest.NewServer(t, opt), nntptest.NewServer(t, opt)
		v.servers.set(
			dl.Server{ID: "a", Name: "a", Slots: conns, Fetcher: newConnFetcher(t, a.Addr(), conns)},
			dl.Server{ID: "b", Name: "b", Slots: conns, Fetcher: newConnFetcher(t, b.Addr(), conns)},
		)
		j := v.submit("busy", rel)
		rk := fakeRanker{ranking, map[string]float64{"a": 0.99, "b": 0.9}}
		eng := v.engine(func(o *Options) { o.Ranking = rk })
		start := time.Now()
		v.start(eng)
		if d := v.waitState(j.ID, 60*time.Second, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("state %s: %s", d.State, d.Explanation)
		}
		return time.Since(start), a, b
	}
	// One run is a wall-clock sample on a shared runner: a stall of the
	// process (an fsync, the scheduler) of a second turns 0.7 s into 1.5 s
	// with the connections of both servers in use all the same. A ranking that
	// makes segments wait for the best server is slower in every run, so the
	// comparison takes the faster of two runs without ranking and lets the run
	// with ranking try up to three times to come within the limit.
	off, _, _ := run(t, false)
	if again, _, _ := run(t, false); again < off {
		off = again
	}
	limit := off + off/4 + 200*time.Millisecond
	var on time.Duration
	var a, b *nntptest.Server
	for range 3 {
		on, a, b = run(t, true)
		if on <= limit {
			break
		}
	}
	if n := a.Stats().MaxConcurrentConns; n != conns {
		t.Errorf("ranked first server used at most %d connections at once, want %d", n, conns)
	}
	if n := b.Stats().MaxConcurrentConns; n != conns {
		t.Errorf("second server used at most %d connections at once, want %d (a segment waited for the first)", n, conns)
	}
	na, nb := totalBodyRequests(a), totalBodyRequests(b)
	if nb < na/4 {
		t.Errorf("second server fetched %d articles against %d: its free connections were left idle", nb, na)
	}
	if on > limit {
		t.Errorf("with ranking on the job took %v, ranking off took %v (limit %v)", on, off, limit)
	}
	t.Logf("ranking off %v, on %v; articles a=%d b=%d", off, on, na, nb)
}
