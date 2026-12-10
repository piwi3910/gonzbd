package settings

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/store"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return New(s)
}

func TestDefaultsAndPersistence(t *testing.T) {
	// Fails if the cancel policy default becomes "delete" or values stop surviving a reopen.
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "s.db")
	st := open(t, path)
	if p, _ := st.CancelPolicy(ctx); p != CancelRetain {
		t.Fatalf("default policy %q", p)
	}
	if b, _ := st.DownloadsPaused(ctx); b {
		t.Fatal("paused by default")
	}
	if err := st.SetDownloadsPaused(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := st.SetBandwidthLimit(ctx, 1234); err != nil {
		t.Fatal(err)
	}
	if err := st.SetCancelPolicy(ctx, CancelDelete); err != nil {
		t.Fatal(err)
	}
	if err := st.SetCancelPolicy(ctx, "bogus"); err == nil {
		t.Fatal("bogus policy accepted")
	}
	if err := st.SetBandwidthLimit(ctx, -1); err == nil {
		t.Fatal("negative limit accepted")
	}
	st2 := open(t, path)
	if b, _ := st2.DownloadsPaused(ctx); !b {
		t.Fatal("downloads_paused lost")
	}
	if pp, _ := st2.PostProcessingPaused(ctx); pp {
		t.Fatal("postprocessing_paused leaked from downloads_paused")
	}
	if n, _ := st2.BandwidthLimit(ctx); n != 1234 {
		t.Fatalf("limit %d", n)
	}
	if p, _ := st2.CancelPolicy(ctx); p != CancelDelete {
		t.Fatalf("policy %q", p)
	}
}
