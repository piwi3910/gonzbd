package debrid_test

import (
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/debrid"
)

// TestDebridDecide: the one function that picks the route of a torrent walks the category's ordered list
// for every answer of the cache check, treats an unplaced torrent as uncached unless the category has a
// list for it, refuses when the list is used up, and falls back to the service when the BitTorrent
// client may not be used.
// Fails if the order of the list does not matter, an unknown answer takes the wrong list, a list that is
// used up still adds the torrent, or a torrent step that cannot be taken loses the torrent.
func TestDebridDecide(t *testing.T) {
	type want struct {
		route debrid.Route
		code  string
	}
	const (
		dc, tor, du, ref = debrid.StepDebridCached, debrid.StepTorrent, debrid.StepDebridUncached, debrid.StepRefuse
	)
	in := func(cache debrid.CacheState, why string, routes, unknown []debrid.Step) debrid.RouteInput {
		return debrid.RouteInput{Service: debrid.TorBox, Checked: true, Cache: cache, Why: why, Routes: routes, UnknownRoutes: unknown, TorrentAllowed: true}
	}
	noTorrent := in(debrid.CacheNotCached, "", []debrid.Step{dc, tor}, nil)
	noTorrent.TorrentAllowed = false
	down := func(cache debrid.CacheState, routes ...debrid.Step) debrid.RouteInput {
		i := in(cache, "", routes, nil)
		i.TorrentPathDown = true
		return i
	}
	unavail := in(debrid.CacheNotCached, "", []debrid.Step{tor, du}, nil)
	unavail.TorrentAllowed = false
	for name, c := range map[string]struct {
		in   debrid.RouteInput
		want want
	}{
		"cached, cached first":                      {in(debrid.CacheCached, "", []debrid.Step{dc, tor, du}, nil), want{debrid.RouteDebrid, debrid.ReasonCached}},
		"cached, torrent preferred":                 {in(debrid.CacheCached, "", []debrid.Step{tor, dc}, nil), want{debrid.RouteTorrent, debrid.ReasonCached}},
		"not cached, torrent after cached":          {in(debrid.CacheNotCached, "", []debrid.Step{dc, tor, du}, nil), want{debrid.RouteTorrent, debrid.ReasonNotCached}},
		"not cached, uncached before torrent":       {in(debrid.CacheNotCached, "", []debrid.Step{dc, du, tor}, nil), want{debrid.RouteDebrid, debrid.ReasonNotCached}},
		"not cached, list used up":                  {in(debrid.CacheNotCached, "", []debrid.Step{dc}, nil), want{debrid.RouteRefuse, debrid.ReasonNotCached}},
		"not cached, explicit refuse":               {in(debrid.CacheNotCached, "", []debrid.Step{dc, ref, du}, nil), want{debrid.RouteRefuse, debrid.ReasonNotCached}},
		"no list is the default":                    {in(debrid.CacheNotCached, "", nil, nil), want{debrid.RouteDebrid, debrid.ReasonNotCached}},
		"unknown is uncached without a list":        {in(debrid.CacheUnknown, debrid.ReasonNoCheck, []debrid.Step{dc, tor}, nil), want{debrid.RouteTorrent, debrid.ReasonNoCheck}},
		"unknown with its own list":                 {in(debrid.CacheUnknown, debrid.ReasonCheckFailed, []debrid.Step{dc, tor}, []debrid.Step{du}), want{debrid.RouteDebrid, debrid.ReasonCheckFailed}},
		"unknown, no hash, refuse":                  {in(debrid.CacheUnknown, debrid.ReasonNoHash, nil, []debrid.Step{ref}), want{debrid.RouteRefuse, debrid.ReasonNoHash}},
		"unknown without a reason is a failure":     {in(debrid.CacheUnknown, "", nil, []debrid.Step{ref}), want{debrid.RouteRefuse, debrid.ReasonCheckFailed}},
		"torrent step, client not allowed":          {noTorrent, want{debrid.RouteRefuse, debrid.ReasonTorrentUnavailable}},
		"path down, a later step takes it":          {down(debrid.CacheNotCached, tor, du), want{debrid.RouteDebrid, debrid.ReasonTorrentPathDown}},
		"path down, list used up":                   {down(debrid.CacheNotCached, dc, tor), want{debrid.RouteRefuse, debrid.ReasonTorrentPathDown}},
		"path down, cached is not affected":         {down(debrid.CacheCached, dc, tor), want{debrid.RouteDebrid, debrid.ReasonCached}},
		"path down, refuse after the step":          {down(debrid.CacheNotCached, tor, ref), want{debrid.RouteRefuse, debrid.ReasonTorrentPathDown}},
		"client not allowed, a later step takes it": {unavail, want{debrid.RouteDebrid, debrid.ReasonNotCached}},
		"no question asked":                         {debrid.RouteInput{Service: debrid.TorBox}, want{debrid.RouteDebrid, debrid.ReasonCacheOff}},
		"the account was named":                     {debrid.RouteInput{Service: debrid.TorBox, Chosen: true, Checked: true, Routes: []debrid.Step{ref}}, want{debrid.RouteDebrid, debrid.ReasonChosen}},
	} {
		t.Run(name, func(t *testing.T) {
			d := debrid.Decide(c.in)
			if d.Route != c.want.route || d.Code != c.want.code || d.Reason == "" || d.Service != "TorBox" {
				t.Errorf("got %+v, want %+v", d, c.want)
			}
			if strings.Contains(d.Reason, "magnet") {
				t.Errorf("the reason repeats the link: %q", d.Reason)
			}
		})
	}
	if debrid.NeedsCheck(nil, nil) || debrid.NeedsCheck([]debrid.Step{dc, du}, []debrid.Step{du}) || !debrid.NeedsCheck([]debrid.Step{dc, tor}, nil) || !debrid.NeedsCheck(nil, []debrid.Step{ref}) || !debrid.NeedsCheck([]debrid.Step{dc}, nil) {
		t.Error("NeedsCheck: a check is only worth a request when the answer changes the route")
	}
}
