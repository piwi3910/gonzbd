package settings

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// TestProtocolLimits covers the limit model of GONZBD-251: a global limit over the groups Usenet,
// direct (web files, remote files, debrid) and BitTorrent download, a BitTorrent upload limit, and an
// alternative value of each that applies while the alternative speeds are on.
// Fails if: a source kind lands in another group, the global limit leaks into a group's stored limit,
// a group limit above the global one is effective (or an unlimited group escapes a global limit), the
// upload limit is capped by the download limit, the alternative values apply while the mode is off or
// do not replace the normal ones while it is on, an unknown target or a negative limit is accepted, or
// a value is lost over a reopen.
func TestProtocolLimits(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "s.db")
	st := open(t, path)

	for kind, want := range map[job.Kind]string{
		job.KindNZB: TargetUsenet, job.KindHTTP: TargetHTTP, job.KindRemote: TargetRemote,
		job.KindDebrid: TargetDebrid, job.KindTorrent: TargetTorrent,
	} {
		if got := KindTarget(kind); got != want {
			t.Errorf("KindTarget(%s) = %q, want %q", kind, got, want)
		}
	}

	s, err := st.SpeedState(ctx)
	if err != nil || s.Effective() != (SpeedLimits{}) || s.AltActive {
		t.Fatalf("a new installation has limits: %+v, %v", s, err)
	}

	set := func(target string, n int64) {
		t.Helper()
		if err := st.SetTargetLimit(ctx, target, n); err != nil {
			t.Fatalf("SetTargetLimit(%s, %d): %v", target, n, err)
		}
	}
	set(TargetUsenet, 8000)
	set(TargetDirect, 3000)
	set(TargetTorrent, 2000)
	set(TargetTorrentUp, 900)
	if n, _ := st.BandwidthLimit(ctx); n != 0 {
		t.Errorf("setting the groups changed the global limit to %d", n)
	}
	s, _ = st.SpeedState(ctx)
	if got, want := s.Effective(), (SpeedLimits{Usenet: 8000, Direct: 3000, HTTP: 3000, Remote: 3000, Debrid: 3000, Torrent: 2000, TorrentUp: 900}); got != want {
		t.Errorf("effective without a global limit = %+v, want %+v", got, want)
	}

	// A global limit caps every group: above it a group is brought down to it, and an unlimited one
	// is limited by it. The upload is not a download and stays.
	set(TargetGlobal, 5000)
	set(TargetDirect, 0)
	s, _ = st.SpeedState(ctx)
	if got, want := s.Effective(), (SpeedLimits{Global: 5000, Usenet: 5000, Direct: 5000, HTTP: 5000, Remote: 5000, Debrid: 5000, Torrent: 2000, TorrentUp: 900}); got != want {
		t.Errorf("effective under a global limit = %+v, want %+v", got, want)
	}
	if n, _ := st.TargetLimit(ctx, TargetUsenet); n != 8000 {
		t.Errorf("stored usenet limit = %d, want 8000 kept as set", n)
	}

	// The alternative values apply only while the mode is on, and only the ones that are set.
	if err := st.SetAltLimit(ctx, TargetGlobal, 4000); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAltLimit(ctx, TargetTorrent, 500); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAltLimit(ctx, TargetTorrentUp, 100); err != nil {
		t.Fatal(err)
	}
	s, _ = st.SpeedState(ctx)
	if got := s.Effective(); got.Global != 5000 || got.Torrent != 2000 {
		t.Errorf("alternative values applied while the mode is off: %+v", got)
	}
	if err := st.SetAltSpeed(ctx, true); err != nil {
		t.Fatal(err)
	}
	s, _ = st.SpeedState(ctx)
	if got, want := s.Effective(), (SpeedLimits{Global: 4000, Usenet: 4000, Direct: 4000, HTTP: 4000, Remote: 4000, Debrid: 4000, Torrent: 500, TorrentUp: 100}); got != want {
		t.Errorf("effective in the alternative mode = %+v, want %+v", got, want)
	}
	if !s.AltActive {
		t.Error("AltActive = false after switching the mode on")
	}

	if err := st.SetTargetLimit(ctx, "ftp", 1); err == nil {
		t.Error("an unknown target was accepted")
	}
	if err := st.SetTargetLimit(ctx, TargetDirect, -1); err == nil {
		t.Error("a negative limit was accepted")
	}
	if err := st.SetAltLimit(ctx, TargetUsenet, -1); err == nil {
		t.Error("a negative alternative limit was accepted")
	}

	// A source kind reads and writes the limit of its own protocol.
	if err := st.SetProtocolBandwidthLimit(ctx, job.KindRemote, 1234); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.ProtocolBandwidthLimit(ctx, job.KindDebrid); n != 0 {
		t.Errorf("debrid limit = %d, want its own (none): setting the remote limit must not touch it", n)
	}
	if n, _ := st.TargetLimit(ctx, TargetRemote); n != 1234 {
		t.Errorf("remote limit = %d, want 1234", n)
	}

	s, _ = open(t, path).SpeedState(ctx)
	if s.Limits.Torrent != 2000 || s.Alt.Torrent != 500 || !s.AltActive {
		t.Errorf("state after a reopen = %+v", s)
	}
}
