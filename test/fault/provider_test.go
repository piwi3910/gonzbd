package fault

import (
	"strings"
	"testing"
	"time"
)

// (e) the provider goes away in the middle of a download and comes back: the
// engine retries with backoff, the job never fails and completes with
// byte-identical output.
func faultOutageRecovers(t *testing.T) {
	t.Parallel()
	e := plain("Provider.Outage", 51, 1, 3_000_000, 30_000)
	srv, _ := news(t, 20*time.Millisecond, e.rel)
	total := len(e.rel.Articles)
	px := newProxy(t, srv.Addr())
	s := newSite(t)
	p := s.start()
	p.c.addServer(px.addr, "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	waitFor(t, "download to be under way", 30*time.Second, func() bool { return bodyRequests(srv) >= total/4 })
	px.down()
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if j, err := p.c.job(id); err != nil || j.State == "failed" {
			t.Fatalf("job failed during a short provider outage: %v %s", err, j.Explanation)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if bodyRequests(srv) >= total {
		t.Fatalf("download finished before the outage (%d of %d)", bodyRequests(srv), total)
	}
	px.up()
	p.c.awaitCompleted(id, 60*time.Second)
	verifyOutput(t, s.complete(), e)
}

// fallbackBudget is a third of the ~16 s the outage subtest took before the
// down-server cool-off.
const fallbackBudget = 5 * time.Second

// (e) the primary is down for good while a fallback server is configured:
// the fallback serves every article and the job completes.
func faultFallbackServes(t *testing.T) {
	t.Parallel()
	e := plain("Fallback.Serves", 52, 1, 300_000, 30_000)
	primary, _ := news(t, 0, e.rel)
	fallback, _ := news(t, 0, e.rel)
	px := newProxy(t, primary.Addr())
	px.down()
	s := newSite(t)
	p := s.start()
	p.c.addServer(px.addr, "primary", "primary", 0)
	p.c.addServer(fallback.Addr(), "fallback", "fallback", 1)
	t0 := time.Now()
	id := p.c.submit(e.name, e.rel.NZB)

	p.c.awaitCompleted(id, 90*time.Second)
	took := time.Since(t0)
	verifyOutput(t, s.complete(), e)
	// Before GONZBD-107 every article spent its retries (with backoff) on the
	// dead primary: about 16 s for these 10 articles. A server with
	// consecutive connection failures is now skipped.
	t.Logf("time to fall back and finish %d articles with the primary down: %v (was ~16s before the down-server cool-off)", len(e.rel.Articles), took)
	if took > fallbackBudget {
		t.Errorf("fallback took %v, want under %v (a third of the former 16 s)", took, fallbackBudget)
	}
	// Every article of this release came from the fallback. Other ids may show
	// up too: a parallel test whose proxy is down keeps dialling its old port,
	// which the operating system can hand to this test's fallback server.
	served := fallback.Stats().BodyRequests
	for id := range e.rel.Articles {
		if served[id] == 0 {
			t.Errorf("fallback never served article %s", id)
		}
	}
	// Count only this release's articles: the primary is reachable only through
	// the downed proxy, but a parallel test whose proxy is down keeps dialling
	// its old port, which the operating system can hand to this test's primary
	// server, and that test's requests (other message ids) land in these stats.
	seen := primary.Stats().BodyRequests
	for id := range e.rel.Articles {
		if n := seen[id]; n != 0 {
			t.Errorf("the downed primary saw %d requests for article %s", n, id)
		}
	}
}

// (e) the only provider never comes back: after the retry policy the job
// fails with an explanation (it is not stuck), and gonzbd stays up.
func faultPermanentOutage(t *testing.T) {
	t.Parallel()
	e := plain("Permanent.Outage", 53, 1, 300_000, 30_000)
	srv, _ := news(t, 0, e.rel)
	px := newProxy(t, srv.Addr())
	px.down()
	s := newSite(t)
	p := s.start()
	p.c.addServer(px.addr, "news", "primary", 0)
	id := p.c.submit(e.name, e.rel.NZB)

	var j jobView
	waitFor(t, "job to fail", 90*time.Second, func() bool {
		var err error
		if j, err = p.c.job(id); err != nil {
			t.Fatal(err)
		}
		return j.State == "failed"
	})
	if !strings.Contains(j.Explanation, "could not be fetched") && !strings.Contains(j.Explanation, "missing") {
		t.Errorf("explanation %q does not say the articles could not be fetched", j.Explanation)
	}
	if !p.running() {
		t.Fatal("gonzbd died during the outage")
	}
	if code := p.c.do("GET", "/api/v1/queue", "", nil, nil); code != 200 {
		t.Errorf("API unusable after the failure: %d", code)
	}
	emptyDir(t, s.complete(), "failed job must publish nothing")
}
