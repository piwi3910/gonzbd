package sabapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// limitControl is a controller that notes the calls a speed limit change makes.
type limitControl struct {
	*fakeControl
	mu        sync.Mutex
	manual    []string
	refreshed int
}

func (c *limitControl) ManualDim(d string) {
	c.mu.Lock()
	c.manual = append(c.manual, d)
	c.mu.Unlock()
}
func (c *limitControl) RefreshLimits() { c.mu.Lock(); c.refreshed++; c.mu.Unlock() }
func (c *limitControl) seen() ([]string, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.manual...), c.refreshed
}

// TestSABSpeedLimitIsUsenet covers GONZBD-251: mode=speedlimit sets and queue reports the limit of the
// Usenet group and nothing else. The global limit, the limits of the other protocols and their
// alternative values stay as they are, so the limit a client sets cannot hold back a torrent or a
// web file, and a limit set in gonzbd for them is not undone by it.
// Fails if: the value is stored as the global limit or as another protocol's, the queue reports a
// different limit than the one stored for Usenet, a percent is not a share of the line speed, a K or
// M suffix is not read as KiB or MiB per second, a bad value is accepted, the engine is not told, a
// key that may not change settings can set it, or a call without a limit changes the stored one.
func TestSABSpeedLimitIsUsenet(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	ctl := &limitControl{fakeControl: h.ctl}
	keys := apikeys.NewRepo(h.st)
	api := New(Options{
		Keys: keys, Categories: h.cats, Jobs: h.jobs, Settings: h.set, Control: ctl,
		LineSpeed: func() int64 { return 10_000_000 },
	})
	mux := http.NewServeMux()
	api.Routes(muxAdapter{mux})
	h.srv = httptest.NewServer(mux)
	t.Cleanup(h.srv.Close)

	// The limits of the other protocols and the global one, set in gonzbd.
	for target, n := range map[string]int64{
		settings.TargetGlobal: 90_000_000, settings.TargetDirect: 5_000_000, settings.TargetTorrent: 6_000_000, settings.TargetTorrentUp: 700_000,
	} {
		if err := h.set.SetTargetLimit(ctx, target, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.set.SetAltLimit(ctx, settings.TargetUsenet, 123); err != nil {
		t.Fatal(err)
	}
	others := func() settings.SpeedState {
		s, err := h.set.SpeedState(ctx)
		if err != nil {
			t.Fatal(err)
		}
		s.Limits.Usenet = 0
		return s
	}
	before := others()
	usenet := func() int64 {
		n, err := h.set.TargetLimit(ctx, settings.TargetUsenet)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	read := func() (string, string) {
		type reply struct {
			Queue struct {
				SpeedLimit    string `json:"speedlimit"`
				SpeedLimitAbs string `json:"speedlimit_abs"`
			} `json:"queue"`
		}
		q := decode[reply](t, h.call(vals("mode", "queue", "start", "0", "limit", "0")))
		return q.Queue.SpeedLimit, q.Queue.SpeedLimitAbs
	}
	if pct, abs := read(); pct != "0" || abs != "0" {
		t.Errorf("a queue without a Usenet limit reports %s / %s, want 0 / 0", pct, abs)
	}

	for _, c := range []struct {
		value string
		want  int64
		pct   string
	}{
		{"500K", 500 << 10, "5"},
		{"2m", 2 << 20, "21"},
		{"50", 5_000_000, "50"}, // a plain number is a percent of the line speed, as in SABnzbd
		{"0", 0, "0"},
	} {
		body := h.call(vals("mode", "speedlimit", "value", c.value))
		if !strings.Contains(string(body), `"status":true`) {
			t.Fatalf("speedlimit %q: %s", c.value, body)
		}
		if got := usenet(); got != c.want {
			t.Errorf("speedlimit %q stored a Usenet limit of %d, want %d", c.value, got, c.want)
		}
		if s := others(); s != before {
			t.Errorf("speedlimit %q changed more than the Usenet limit:\nbefore %+v\nafter  %+v", c.value, before, s)
		}
		if pct, abs := read(); abs != strconv.FormatInt(c.want, 10) || pct != c.pct {
			t.Errorf("speedlimit %q: the queue reports %s / %s, want %s / %s", c.value, pct, abs, c.pct, strconv.FormatInt(c.want, 10))
		}
	}
	if g, _ := h.set.BandwidthLimit(ctx); g != 90_000_000 {
		t.Errorf("the global limit = %d, want it untouched", g)
	}
	manual, refreshed := ctl.seen()
	if len(manual) != 4 || manual[0] != "bandwidth.usenet" || refreshed != 4 {
		t.Errorf("the schedule was told %v and the engine %d times, want the Usenet limit four times", manual, refreshed)
	}

	for _, bad := range []string{"fast", "150", "-5", "5X", "1e3M", ""} {
		if body := h.call(vals("mode", "speedlimit", "value", bad)); bad != "" && !strings.Contains(string(body), `"status":false`) {
			t.Errorf("speedlimit %q was accepted: %s", bad, body)
		}
	}
	if got := usenet(); got != 0 {
		t.Errorf("a refused value changed the Usenet limit to %d", got)
	}
	_ = h.call(vals("mode", "speedlimit", "value", "1M"))
	if body := h.call(vals("mode", "speedlimit")); !strings.Contains(string(body), `"status":false`) || usenet() != 1<<20 {
		t.Errorf("a call without a value must not change the limit: %s, %d", body, usenet())
	}

	// The key that only adds NZBs may not change it.
	if body := h.call(vals("mode", "speedlimit", "value", "9M", "apikey", h.nzb)); !strings.Contains(string(body), "error") || usenet() != 1<<20 {
		t.Errorf("the NZB key changed the speed limit: %s", body)
	}
}
