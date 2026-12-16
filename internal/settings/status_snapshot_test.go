package settings

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
)

func TestStatusSnapshotPairsLimitWithItsSource(t *testing.T) {
	// Fails if the status view reads the bandwidth limit and its source in separate queries, so a write
	// between them pairs a rule source with the previous limit.
	ctx := context.Background()
	st := open(t, filepath.Join(t.TempDir(), "s.db"))
	if err := st.SetBandwidthLimitFrom(ctx, 1_000_000, LimitManual); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			n, src := int64(1_000_000), LimitManual
			if i%2 == 1 {
				n, src = 2_000_000, LimitRule
			}
			if err := st.SetBandwidthLimitFrom(ctx, n, src); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	defer func() { close(stop); wg.Wait() }()
	for range 2000 {
		v, err := st.StatusSnapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		n, err := v.BandwidthLimit(ctx)
		if err != nil {
			t.Fatal(err)
		}
		src, err := v.LimitSource(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if (src == LimitRule) != (n == 2_000_000) {
			t.Fatalf("limit %d with source %q", n, src)
		}
	}
}
