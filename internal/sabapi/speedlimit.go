package sabapi

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// The speed limit of the SABnzbd API (GONZBD-251). SABnzbd has one speed limit, and gonzbd has one per
// protocol under a global limit. mode=speedlimit sets, and the queue's speedlimit and speedlimit_abs
// report, the limit of the Usenet group, which is what SABnzbd's downloader is: the global limit and
// the limits of web files, remote files, debrid and BitTorrent are not reachable through this API and
// stay as they are. Sonarr and Radarr never call it.

// usenetLimits is the part of the settings the speed limit needs; *settings.Store has it.
type usenetLimits interface {
	TargetLimit(ctx context.Context, target string) (int64, error)
	SetTargetLimit(ctx context.Context, target string, n int64) error
}

// parseSpeedLimit reads SABnzbd's value: 0 or empty for none, a number with K, M or G for KiB, MiB or
// GiB per second, a plain number for a percent of the line speed.
func parseSpeedLimit(v string, line int64) (int64, error) {
	v = strings.TrimSpace(v)
	if v == "" || v == "0" {
		return 0, nil
	}
	unit := int64(0)
	switch last := v[len(v)-1]; last {
	case 'k', 'K':
		unit = 1 << 10
	case 'm', 'M':
		unit = 1 << 20
	case 'g', 'G':
		unit = 1 << 30
	}
	num := v
	if unit != 0 {
		num = strings.TrimSpace(v[:len(v)-1])
	}
	for _, c := range num {
		if (c < '0' || c > '9') && c != '.' {
			return 0, fmt.Errorf("not a speed: %q", v)
		}
	}
	f, err := strconv.ParseFloat(num, 64)
	if err != nil || f < 0 || math.IsInf(f, 0) {
		return 0, fmt.Errorf("not a speed: %q", v)
	}
	if unit != 0 {
		if f*float64(unit) > 1<<50 {
			return 0, fmt.Errorf("too fast to be a limit: %q", v)
		}
		return int64(f * float64(unit)), nil
	}
	if f > 100 {
		return 0, fmt.Errorf("a percent is 0 to 100: %q", v)
	}
	if line <= 0 {
		return 0, fmt.Errorf("a percent needs a measured line speed; give the limit as 500K or 2M")
	}
	return max(int64(f*float64(line)/100), 1), nil
}

// speedLimit serves mode=speedlimit&value=...
func (a *API) speedLimit(w http.ResponseWriter, r *http.Request) {
	lim, have := a.o.Settings.(usenetLimits)
	if !have {
		writeErr(w, "not implemented")
		return
	}
	if _, given := r.Form["value"]; !given {
		writeErr(w, "no value")
		return
	}
	var line int64
	if a.o.LineSpeed != nil {
		line = a.o.LineSpeed()
	}
	n, err := parseSpeedLimit(r.FormValue("value"), line)
	if err != nil {
		writeErr(w, err.Error())
		return
	}
	ctx := r.Context()
	if err := lim.SetTargetLimit(ctx, settings.TargetUsenet, n); err != nil {
		a.fail(w, err)
		return
	}
	if m, is := a.o.Control.(interface{ ManualDim(string) }); is {
		m.ManualDim(schedule.DimProtocolLimit(settings.TargetUsenet))
	}
	if rl, is := a.o.Control.(interface{ RefreshLimits() }); is {
		rl.RefreshLimits()
	}
	ok(w)
}

// addSpeedLimit puts the Usenet limit in the queue answer: speedlimit as a percent of the line
// speed (0 without a limit or a measured line speed) and speedlimit_abs in bytes per second.
func (a *API) addSpeedLimit(ctx context.Context, q reply) {
	lim, have := a.o.Settings.(usenetLimits)
	if !have {
		return
	}
	n, err := lim.TargetLimit(ctx, settings.TargetUsenet)
	if err != nil {
		return
	}
	pct := int64(0)
	if a.o.LineSpeed != nil {
		if line := a.o.LineSpeed(); line > 0 && n > 0 {
			pct = int64(math.Round(float64(n) * 100 / float64(line)))
		}
	}
	q["speedlimit"] = strconv.FormatInt(pct, 10)
	q["speedlimit_abs"] = strconv.FormatInt(n, 10)
}
