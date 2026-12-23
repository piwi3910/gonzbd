package api

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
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
	if got != (speedDTO{}) {
		t.Fatalf("defaults = %+v, want no limit anywhere", got)
	}

	e.json(t, "PUT", "/api/v1/settings/speed-limits",
		`{"limits":{"global":10000,"usenet":4000,"direct":20000,"torrent":3000,"torrent_up":1500},"alt":{"global":2000,"torrent":500}}`, 200, &got)
	if got.Limits != (speedValuesDTO{Global: 10000, Usenet: 4000, Direct: 20000, Torrent: 3000, TorrentUp: 1500}) {
		t.Errorf("limits = %+v", got.Limits)
	}
	if want := (speedValuesDTO{Global: 10000, Usenet: 4000, Direct: 10000, Torrent: 3000, TorrentUp: 1500}); got.Effective != want {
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
	if want := (speedValuesDTO{Global: 2000, Usenet: 2000, Direct: 2000, Torrent: 500, TorrentUp: 1500}); got.Effective != want {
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
