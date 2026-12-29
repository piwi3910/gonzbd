package settings

import (
	"context"
	"testing"
)

// TestSpeedLimitsMigrationKeepsStored fails if a setup saved before GONZBD-306 (a global, usenet,
// direct and torrent limit, an alternative direct limit, no limit of its own for web files, remote
// files or debrid) behaves differently after the upgrade: web, remote and debrid downloads must still
// be held to the stored direct limit, every stored value must read back as it was, and nothing
// stored may appear as a limit of the new targets.
func TestSpeedLimitsMigrationKeepsStored(t *testing.T) {
	ctx := context.Background()
	st := open(t, t.TempDir()+"/s.db")
	for k, v := range map[string]string{
		"bandwidth_limit": "9000", "bandwidth_limit.usenet": "8000", "bandwidth_limit.direct": "3000",
		"bandwidth_limit.torrent": "2000", "bandwidth_limit.torrent_up": "900", "bandwidth_alt.direct": "1000",
		"limit_source": "rule",
	} {
		if err := st.Set(ctx, k, v); err != nil {
			t.Fatal(err)
		}
	}
	s, err := st.SpeedState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := (SpeedLimits{Global: 9000, Usenet: 8000, Direct: 3000, Torrent: 2000, TorrentUp: 900}); s.Limits != want {
		t.Errorf("stored limits = %+v, want %+v", s.Limits, want)
	}
	if s.Alt != (SpeedLimits{Direct: 1000}) {
		t.Errorf("stored alternative limits = %+v, want only direct 1000", s.Alt)
	}
	if got, want := s.Effective(), (SpeedLimits{Global: 9000, Usenet: 8000, Direct: 3000, HTTP: 3000, Remote: 3000, Debrid: 3000, Torrent: 2000, TorrentUp: 900}); got != want {
		t.Errorf("effective = %+v, want %+v: the three protocols keep sharing the direct limit", got, want)
	}
	src := s.EffectiveSources()
	if src[TargetGlobal] != SourceRule || src[TargetDirect] != SourceManual || src[TargetHTTP] != SourceManual {
		t.Errorf("sources = %v, want global rule (limit_source), direct and http manual", src)
	}
	if err := st.SetAltSpeed(ctx, true); err != nil {
		t.Fatal(err)
	}
	s, _ = st.SpeedState(ctx)
	if got := s.Effective(); got.Direct != 1000 || got.HTTP != 1000 || got.Remote != 1000 || got.Debrid != 1000 {
		t.Errorf("effective with the alternative speeds on = %+v, want the alternative direct limit on all three", got)
	}
}

// TestProtocolLimitNeverExceedsGlobal fails if a protocol limit, normal or alternative, above the
// global limit in force is effective (it is brought down to it, as for every group before), a web,
// remote or debrid limit above the direct limit is effective, or the stored value is changed by the
// cap.
func TestProtocolLimitNeverExceedsGlobal(t *testing.T) {
	ctx := context.Background()
	st := open(t, t.TempDir()+"/s.db")
	set := func(target string, n int64) {
		t.Helper()
		if err := st.SetTargetLimit(ctx, target, n); err != nil {
			t.Fatal(err)
		}
	}
	set(TargetGlobal, 5000)
	set(TargetHTTP, 9000)
	set(TargetRemote, 4000)
	set(TargetDebrid, 0)
	set(TargetUsenet, 7000)
	s, _ := st.SpeedState(ctx)
	if got, want := s.Effective(), (SpeedLimits{Global: 5000, Usenet: 5000, Direct: 5000, HTTP: 5000, Remote: 4000, Debrid: 5000, Torrent: 5000}); got != want {
		t.Errorf("effective = %+v, want %+v", got, want)
	}
	if n, _ := st.TargetLimit(ctx, TargetHTTP); n != 9000 {
		t.Errorf("the stored web limit = %d, want 9000 kept as set", n)
	}

	set(TargetDirect, 3000)
	s, _ = st.SpeedState(ctx)
	if got := s.Effective(); got.HTTP != 3000 || got.Remote != 3000 || got.Debrid != 3000 {
		t.Errorf("under a direct limit of 3000: %+v, want no protocol above it", got)
	}

	if err := st.SetAltLimit(ctx, TargetHTTP, 8000); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAltSpeed(ctx, true); err != nil {
		t.Fatal(err)
	}
	s, _ = st.SpeedState(ctx)
	if got := s.Effective(); got.HTTP != 3000 {
		t.Errorf("an alternative web limit above the global and direct limits is effective: %d", got.HTTP)
	}
}
