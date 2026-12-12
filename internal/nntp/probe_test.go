package nntp

import (
	"context"
	"errors"
	"testing"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestPoolProbe: Probe tells present from missing articles with STAT on a
// connection of its own, and refuses instead of exceeding the pool's ceiling
// while every connection is busy.
// Fails if: a present article is reported missing or the reverse, a probe
// leaves a connection or a dial slot behind, or a probe at the ceiling waits.
func TestPoolProbe(t *testing.T) {
	arts, ids := testArticles(3)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1})
	got, err := p.Probe(context.Background(), []string{ids[0], "unknown@nowhere", ids[1]})
	if err != nil || len(got) != 3 || !got[0] || got[1] || !got[2] {
		t.Fatalf("%v %v", got, err)
	}
	p.mu.Lock()
	dialing := p.dialing
	p.mu.Unlock()
	if dialing != 0 {
		t.Fatalf("dial slots left behind: %d", dialing)
	}
	if _, err := p.Probe(context.Background(), []string{"bad id"}); err == nil {
		t.Fatal("an invalid id was probed")
	}

	// With the one connection busy downloading, a probe must not take a second.
	if _, err := p.Body(context.Background(), ids[0], nil); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	pc := p.conns[0]
	pc.inflight++
	p.mu.Unlock()
	if _, err := p.Probe(context.Background(), ids[:1]); !errors.Is(err, ErrNoSpareConnection) {
		t.Fatalf("probe at the ceiling: %v", err)
	}
	p.mu.Lock()
	pc.inflight--
	p.mu.Unlock()
}
