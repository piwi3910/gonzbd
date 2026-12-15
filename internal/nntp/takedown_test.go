package nntp

import (
	"context"
	"errors"
	"testing"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestTakedown451IsMissing: a 451 ("451 0 <id>", how some providers answer an
// article they removed) is "article not found" like a 430: Unwrap says so, it
// is not transient, a pipelined connection survives it, and the pool's error
// counter (which feeds the tuner's back-off) does not count it.
// Fails if: a 451 maps to a plain failure, closes the connection, or counts
// as a server error.
func TestTakedown451IsMissing(t *testing.T) {
	arts, ids := testArticles(3)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Removed: map[string]bool{ids[1]: true}})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1})
	ctx := context.Background()
	for _, code := range []int{430, 423, 451, 411} {
		if err := error(&Error{Code: code}); !errors.Is(err, ErrArticleNotFound) || IsTransient(err) {
			t.Fatalf("%d: notfound=%v transient=%v", code, errors.Is(err, ErrArticleNotFound), IsTransient(err))
		}
	}
	_, err := p.Body(ctx, ids[1], nil)
	if !errors.Is(err, ErrArticleNotFound) || !IsRemoved(err) || IsTransient(err) {
		t.Fatalf("451 body: %v", err)
	}
	// The connection stays usable: the next article arrives on it.
	if _, err := p.Body(ctx, ids[0], nil); err != nil {
		t.Fatalf("after 451: %v", err)
	}
	if _, err := p.Body(ctx, ids[1], nil); !errors.Is(err, ErrArticleNotFound) {
		t.Fatalf("second 451: %v", err)
	}
	if n := p.errs.Load(); n != 0 {
		t.Fatalf("a takedown counted as %d server errors", n)
	}
	if got := s.Stats().Connections; got != 1 {
		t.Fatalf("a 451 reopened the connection: %d connections", got)
	}
}

// TestHealthCheck451: the probe behind the health check reports an article
// answered 451 as missing and goes on, instead of failing the whole probe.
// Fails if: a 451 aborts the probe with an error or counts as found.
func TestHealthCheck451(t *testing.T) {
	arts, ids := testArticles(3)
	s := nntptest.NewServer(t, nntptest.Options{Articles: arts, Removed: map[string]bool{ids[0]: true, ids[2]: true}})
	p := newTestPool(t, s, PoolOptions{MaxConns: 1})
	got, err := p.Probe(context.Background(), ids)
	if err != nil || len(got) != 3 || got[0] || !got[1] || got[2] {
		t.Fatalf("%v %v", got, err)
	}
}
