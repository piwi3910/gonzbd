package linespeed

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/store"
)

// feed runs seconds of downloading at rate bytes a second through the tracker.
func feed(tr *Tracker, counter *int64, seconds int, rate, limit int64) {
	for range seconds {
		*counter += rate
		tr.Sample(context.Background(), *counter, limit)
	}
}

func openRepo(t *testing.T) *Repo {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewRepo(st)
}

// Fails if the figure is set by a burst or by idle or limited windows, needs
// more than half a minute of downloading, is lost across a restart, or the
// percent of it is worked out from anything but the measured speed.
func TestLineSpeedMeasured(t *testing.T) {
	ctx := context.Background()
	repo := openRepo(t)
	var moved []int64
	tr, err := New(ctx, Options{Repo: repo, OnChange: func(f Figure) { moved = append(moved, f.BytesPerSec) }})
	if err != nil {
		t.Fatal(err)
	}
	if bps, ok := tr.Resolve(50); ok || bps != 0 {
		t.Fatalf("Resolve before any measurement = %d, %v; a percent limit must do nothing", bps, ok)
	}
	const mb = 1_000_000
	var counter int64
	tr.Sample(ctx, counter, 0) // the first reading sets the baseline

	// Idle: no sample, no figure.
	feed(tr, &counter, 60, 0, 0)
	if f := tr.Figure(); f.Measured {
		t.Fatalf("idle gave a figure: %+v", f)
	}
	// Two sustained windows are not enough; the third gives the first figure.
	feed(tr, &counter, 20, 80*mb, 0)
	if tr.Figure().Measured {
		t.Fatal("a figure after two windows")
	}
	feed(tr, &counter, 10, 80*mb, 0)
	if got := tr.Figure().BytesPerSec; got != 80*mb {
		t.Fatalf("figure %d, want 80 MB/s", got)
	}
	// One 10 s burst at 300 MB/s among sustained windows does not set the figure:
	// the percentile ignores it.
	feed(tr, &counter, 10*10, 80*mb, 0)
	feed(tr, &counter, 10, 300*mb, 0)
	feed(tr, &counter, 10*10, 80*mb, 0)
	if got := tr.Figure().BytesPerSec; got < 79*mb || got > 85*mb {
		t.Fatalf("figure %d after a burst, want about 80 MB/s", got)
	}
	// Windows at a bandwidth limit say nothing about the line: ten minutes at a
	// 5 MB/s limit leave the figure where it was.
	was := tr.Figure().BytesPerSec
	feed(tr, &counter, 600, 5*mb, 5*mb)
	if got := tr.Figure().BytesPerSec; got != was {
		t.Fatalf("limited windows moved the figure: %d -> %d", was, got)
	}
	if bps, ok := tr.Resolve(40); !ok || bps != was*40/100 {
		t.Fatalf("Resolve(40) = %d, %v, want 40%% of %d", bps, ok, was)
	}
	if len(moved) == 0 {
		t.Fatal("OnChange never ran")
	}

	// A restart keeps the figure.
	tr2, err := New(ctx, Options{Repo: repo})
	if err != nil {
		t.Fatal(err)
	}
	if got := tr2.Figure(); !got.Measured || got.BytesPerSec != was {
		t.Fatalf("after a restart %+v, want %d", got, was)
	}
}

// Fails if the estimate is not the high percentile of the samples.
func TestEstimateIsAHighPercentile(t *testing.T) {
	s := []float64{10, 11, 12, 13, 14, 15, 16, 17, 18, 100}
	if got := Estimate(s); got != 18 {
		t.Fatalf("Estimate = %v, want 18 (P90 of ten samples; the burst is ignored)", got)
	}
	if Estimate(nil) != 0 {
		t.Fatal("Estimate of nothing must be 0")
	}
}
