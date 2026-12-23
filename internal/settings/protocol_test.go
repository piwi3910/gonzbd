package settings

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestBandwidthLimitPerProtocol fails if the Usenet limit stops being the existing global bandwidth
// limit (GONZBD-223: today's behaviour does not change), if another protocol's limit leaks into it or
// into the global limit, or if an unknown protocol or a negative limit is accepted.
func TestBandwidthLimitPerProtocol(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "s.db")
	st := open(t, path)

	if n, err := st.ProtocolBandwidthLimit(ctx, job.KindNZB); err != nil || n != 0 {
		t.Fatalf("default nzb limit = %d, %v", n, err)
	}
	if err := st.SetBandwidthLimit(ctx, 5000); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.ProtocolBandwidthLimit(ctx, job.KindNZB); n != 5000 {
		t.Errorf("nzb limit = %d, want the global limit 5000", n)
	}
	if n, _ := st.ProtocolBandwidthLimit(ctx, job.KindTorrent); n != 0 {
		t.Errorf("torrent limit = %d, want none until it is set", n)
	}
	if err := st.SetProtocolBandwidthLimit(ctx, job.KindTorrent, 700); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.BandwidthLimit(ctx); n != 5000 {
		t.Errorf("global limit = %d after setting the torrent limit, want 5000", n)
	}
	if err := st.SetProtocolBandwidthLimit(ctx, job.KindNZB, 6000); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.BandwidthLimit(ctx); n != 6000 {
		t.Errorf("global limit = %d after setting the nzb limit, want 6000 (they are one)", n)
	}
	all, err := st.ProtocolBandwidthLimits(ctx)
	if err != nil || len(all) != len(job.AllKinds) || all[job.KindNZB] != 6000 || all[job.KindTorrent] != 700 || all[job.KindHTTP] != 0 {
		t.Errorf("limits = %v, %v", all, err)
	}
	if err := st.SetProtocolBandwidthLimit(ctx, "ftp", 1); err == nil {
		t.Error("an unknown protocol was accepted")
	}
	if err := st.SetProtocolBandwidthLimit(ctx, job.KindHTTP, -1); err == nil {
		t.Error("a negative limit was accepted")
	}
	if n, _ := open(t, path).ProtocolBandwidthLimit(ctx, job.KindTorrent); n != 700 {
		t.Errorf("torrent limit after a reopen = %d", n)
	}
}
