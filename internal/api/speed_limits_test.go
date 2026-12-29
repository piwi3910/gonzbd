package api

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/piwi3910/gonzo/internal/settings"
)

// dimControl is a controller that also takes the optional calls of the speed limits.
type dimControl struct {
	fakeControl
	dmu       sync.Mutex
	manual    []string
	refreshed int
}

func (c *dimControl) ManualDim(dim string) {
	c.dmu.Lock()
	defer c.dmu.Unlock()
	c.manual = append(c.manual, dim)
}

func (c *dimControl) RefreshLimits() {
	c.dmu.Lock()
	defer c.dmu.Unlock()
	c.refreshed++
}

func (c *dimControl) seen() ([]string, int) {
	c.dmu.Lock()
	defer c.dmu.Unlock()
	return slices.Clone(c.manual), c.refreshed
}

// TestSpeedLimitsAPI fails if the speed limits are not stored by GET and PUT /api/v1/settings/speed-limits,
// a change does not reach the engine (RefreshLimits) and the schedule (the switch changed by hand), a
// partial body changes more than it names, a negative limit or an empty body or an unknown field is
// accepted, GET /api/v1/status leaves out the speed document, or the effective limits ignore the
// alternative speeds or the cap of the global limit.
func TestSpeedLimitsAPI(t *testing.T) {
	e := newEnv(t, 1<<20)
	ctl := &dimControl{}
	e.api = New(Options{Jobs: e.jobs, Control: ctl, Settings: e.set})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)

	var got speedDTO
	e.json(t, "GET", "/api/v1/settings/speed-limits", "", 200, &got)
	if got.Limits != (speedValuesDTO{}) || got.Alt != (speedValuesDTO{}) || got.Effective != (speedValuesDTO{}) || got.AltActive {
		t.Fatalf("defaults = %+v, want no limit anywhere", got)
	}

	e.json(t, "PUT", "/api/v1/settings/speed-limits",
		`{"limits":{"global":10000,"usenet":4000,"direct":20000,"torrent":3000,"torrent_up":1500},"alt":{"global":2000,"torrent":500}}`, 200, &got)
	if got.Limits != (speedValuesDTO{Global: 10000, Usenet: 4000, Direct: 20000, Torrent: 3000, TorrentUp: 1500}) {
		t.Errorf("limits = %+v", got.Limits)
	}
	if want := (speedValuesDTO{Global: 10000, Usenet: 4000, Direct: 10000, HTTP: 10000, Remote: 10000, Debrid: 10000, Torrent: 3000, TorrentUp: 1500}); got.Effective != want {
		t.Errorf("effective = %+v, want %+v: the direct limit above the global one is brought down to it", got.Effective, want)
	}
	if got.AltActive || got.Alt.Global != 2000 || got.Alt.Torrent != 500 {
		t.Errorf("alt = %+v active %v", got.Alt, got.AltActive)
	}
	if n, _ := e.set.BandwidthLimit(context.Background()); n != 10000 {
		t.Errorf("the global limit = %d, want it stored as bandwidth_limit", n)
	}

	// A partial change keeps the rest; the alternative switch changes what applies.
	e.json(t, "PUT", "/api/v1/settings/speed-limits", `{"alt_active":true,"limits":{"usenet":0}}`, 200, &got)
	if got.Limits.Usenet != 0 || got.Limits.Torrent != 3000 || !got.AltActive {
		t.Errorf("after a partial put: %+v", got)
	}
	if want := (speedValuesDTO{Global: 2000, Usenet: 2000, Direct: 2000, HTTP: 2000, Remote: 2000, Debrid: 2000, Torrent: 500, TorrentUp: 1500}); got.Effective != want {
		t.Errorf("effective with the alternative speeds on = %+v, want %+v", got.Effective, want)
	}
	manual, refreshed := ctl.seen()
	for _, d := range []string{"bandwidth", "bandwidth.usenet", "bandwidth.direct", "bandwidth.torrent", "bandwidth.torrent_up", "altspeed"} {
		if !slices.Contains(manual, d) {
			t.Errorf("the schedule was not told that %s changed by hand: %v", d, manual)
		}
	}
	if refreshed != 2 {
		t.Errorf("the engine read the limits %d times, want once per change", refreshed)
	}

	// The status carries the same document for the header menu.
	var st statusDTO
	e.json(t, "GET", "/api/v1/status", "", 200, &st)
	if st.Speed != got || st.BandwidthLimit != 10000 {
		t.Errorf("status speed = %+v (limit %d), want %+v", st.Speed, st.BandwidthLimit, got)
	}

	for name, body := range map[string]string{
		"negative":      `{"limits":{"usenet":-1}}`,
		"negative alt":  `{"alt":{"direct":-5}}`,
		"empty":         `{}`,
		"unknown field": `{"limits":{"ftp":1}}`,
		"old name":      `{"http_bandwidth_limit":1}`,
	} {
		t.Run(name, func(t *testing.T) { e.json(t, "PUT", "/api/v1/settings/speed-limits", body, 400, nil) })
	}
	if s, _ := e.set.SpeedState(context.Background()); s.Limits.Usenet != 0 || s.Limits.Global != 10000 {
		t.Errorf("a refused body changed something: %+v", s)
	}
}

// TestSpeedLimitsPerProtocolRoundTrip fails if /api/v1/settings/speed-limits does not accept and
// return a normal and an alternative limit for each of usenet, torrent, debrid, http and remote
// (GONZBD-306), a limit of one protocol changes another, or the schedule is not told that the switch of
// each of them was changed by hand.
func TestSpeedLimitsPerProtocolRoundTrip(t *testing.T) {
	e := newEnv(t, 1<<20)
	ctl := &dimControl{}
	e.api = New(Options{Jobs: e.jobs, Control: ctl, Settings: e.set})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	var got speedDTO
	e.json(t, "PUT", "/api/v1/settings/speed-limits",
		`{"limits":{"usenet":1100,"torrent":1200,"debrid":1300,"http":1400,"remote":1500},"alt":{"debrid":130,"http":140,"remote":150}}`, 200, &got)
	want := speedValuesDTO{Usenet: 1100, Torrent: 1200, Debrid: 1300, HTTP: 1400, Remote: 1500}
	if got.Limits != want {
		t.Errorf("limits = %+v, want %+v", got.Limits, want)
	}
	if got.Alt != (speedValuesDTO{Debrid: 130, HTTP: 140, Remote: 150}) {
		t.Errorf("alt = %+v", got.Alt)
	}
	// Another limit changes only its own.
	e.json(t, "PUT", "/api/v1/settings/speed-limits", `{"limits":{"remote":0}}`, 200, nil)
	var again speedDTO
	e.json(t, "GET", "/api/v1/settings/speed-limits", "", 200, &again)
	want.Remote = 0
	if again.Limits != want {
		t.Errorf("after changing remote only: %+v, want %+v", again.Limits, want)
	}
	manual, _ := ctl.seen()
	for _, d := range []string{"bandwidth.usenet", "bandwidth.torrent", "bandwidth.debrid", "bandwidth.http", "bandwidth.remote"} {
		if !slices.Contains(manual, d) {
			t.Errorf("the schedule was not told that %s changed by hand: %v", d, manual)
		}
	}
}

// TestSpeedLimitsEffectivePerProtocol fails if the effective view of the speed limits leaves out the
// limit in force of a protocol or where it comes from: "manual" for one set by hand, "rule" for one a
// schedule rule set, "alt" while the alternative speeds replace it, the source of the limit over it
// for one brought down to it, "none" for no limit.
func TestSpeedLimitsEffectivePerProtocol(t *testing.T) {
	e := newEnv(t, 1<<20)
	e.api = New(Options{Jobs: e.jobs, Control: &dimControl{}, Settings: e.set})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	ctx := context.Background()
	var got speedDTO
	e.json(t, "PUT", "/api/v1/settings/speed-limits", `{"limits":{"global":9000,"http":4000,"remote":20000},"alt":{"debrid":700}}`, 200, &got)
	// A schedule rule sets the usenet limit and the torrent one.
	if err := e.set.SetTargetLimitFrom(ctx, settings.TargetUsenet, 6000, settings.LimitRule); err != nil {
		t.Fatal(err)
	}
	e.json(t, "GET", "/api/v1/settings/speed-limits", "", 200, &got)
	wantV := speedValuesDTO{Global: 9000, Usenet: 6000, Direct: 9000, HTTP: 4000, Remote: 9000, Debrid: 9000, Torrent: 9000}
	if got.Effective != wantV {
		t.Errorf("effective = %+v, want %+v", got.Effective, wantV)
	}
	wantS := speedSourcesDTO{Global: "manual", Usenet: "rule", Direct: "manual", HTTP: "manual", Remote: "manual", Debrid: "manual", Torrent: "manual", TorrentUp: "none"}
	if got.EffectiveSource != wantS {
		t.Errorf("effective_source = %+v, want %+v (a limit brought down to the global one names its source)", got.EffectiveSource, wantS)
	}
	e.json(t, "PUT", "/api/v1/settings/speed-limits", `{"alt_active":true}`, 200, &got)
	if got.Effective.Debrid != 700 || got.EffectiveSource.Debrid != "alt" || got.EffectiveSource.HTTP != "manual" {
		t.Errorf("with the alternative speeds on: %+v / %+v, want debrid 700 from alt and http still manual", got.Effective, got.EffectiveSource)
	}
	// A limit set by hand again replaces the rule as the source.
	e.json(t, "PUT", "/api/v1/settings/speed-limits", `{"limits":{"usenet":6000}}`, 200, &got)
	if got.EffectiveSource.Usenet != "manual" {
		t.Errorf("usenet source = %q after setting it by hand, want manual", got.EffectiveSource.Usenet)
	}
}
