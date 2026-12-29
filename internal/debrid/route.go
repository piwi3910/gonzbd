package debrid

// Route is where a torrent goes (GONZBD-293).
type Route string

// The routes.
const (
	// RouteDebrid sends the torrent to the debrid service.
	RouteDebrid Route = "debrid"
	// RouteTorrent downloads it with Gonzo's own BitTorrent client, under the torrent network
	// settings and the kill switch.
	RouteTorrent Route = "torrent"
	// RouteRefuse does not add it; the submitter is told why.
	RouteRefuse Route = "refuse"
)

// Step is one entry of an ordered route list (GONZBD-293): a way to handle a torrent, tried in order
// until one applies. The routing settings hold such a list as a global default and per category;
// routing rules (GONZBD-294) add matching on top of the same list.
type Step string

// The steps.
const (
	// StepDebridCached sends the torrent to the service when the service has it cached.
	StepDebridCached Step = "debrid_cached"
	// StepTorrent downloads it with Gonzo's own BitTorrent client, whatever the cache says.
	StepTorrent Step = "torrent"
	// StepDebridUncached sends it to the service when the service does not have it cached (it will
	// fetch it itself, which can take hours).
	StepDebridUncached Step = "debrid_uncached"
	// StepRefuse ends the list: the torrent is not added. A list that is used up refuses too.
	StepRefuse Step = "refuse"
)

// DefaultRoutes is the list of a category that has none and whose default has none: cached or not, the
// torrent goes to the service, which is how torrents went before the cache check existed.
var DefaultRoutes = []Step{StepDebridCached, StepDebridUncached}

// ValidStep reports whether s is a step.
func ValidStep(s Step) bool {
	switch s {
	case StepDebridCached, StepTorrent, StepDebridUncached, StepRefuse:
		return true
	}
	return false
}

// Steps converts stored strings to steps.
func Steps(in []string) []Step {
	out := make([]Step, len(in))
	for i, s := range in {
		out[i] = Step(s)
	}
	return out
}

// walk returns the first step of list that handles a torrent in state cache (unknown counts as not
// cached), and whether the list was used up. A torrent step that cannot be taken is skipped and noted.
func walk(list []Step, cached, torrentAllowed bool) (step Step, skippedTorrent bool) {
	for _, st := range list {
		switch st {
		case StepDebridCached:
			if cached {
				return st, skippedTorrent
			}
		case StepDebridUncached:
			if !cached {
				return st, skippedTorrent
			}
		case StepTorrent:
			if torrentAllowed {
				return st, skippedTorrent
			}
			skippedTorrent = true
		case StepRefuse:
			return st, skippedTorrent
		}
	}
	return StepRefuse, skippedTorrent
}

// Why a route was taken: the stable codes a job records and the interface translates.
const (
	// ReasonCacheOff: the category asks no question, so the torrent goes to the service as before.
	ReasonCacheOff = "cache_off"
	// ReasonChosen: the download named the account itself, so nothing was checked.
	ReasonChosen = "chosen"
	// ReasonCached: the service has the torrent.
	ReasonCached = "cached"
	// ReasonNotCached: the service answered that it does not.
	ReasonNotCached = "not_cached"
	// ReasonNoCheck: the service has no cache check (see Service.CacheCheck).
	ReasonNoCheck = "no_check"
	// ReasonCheckFailed: the check did not answer in time or failed.
	ReasonCheckFailed = "check_failed"
	// ReasonNoHash: the torrent's info hash is not known, so there was nothing to ask about.
	ReasonNoHash = "no_hash"
	// ReasonTorrentUnavailable: the policy says to download it directly but this submission may not
	// start a BitTorrent download (a feed or the SABnzbd API, or a build without the client), so it
	// goes to the service as before.
	ReasonTorrentUnavailable = "torrent_unavailable"
)

// RouteInput is what Decide needs to know.
type RouteInput struct {
	Service Service
	// Checked says a cache check was made (or tried): a category whose policies are both PolicyDebrid
	// asks nothing.
	Checked bool
	// Chosen says the download named its account, so the policies do not apply.
	Chosen bool
	// Cache is the answer for the torrent; Why says what an unknown answer was: ReasonNoCheck,
	// ReasonCheckFailed or ReasonNoHash.
	Cache CacheState
	Why   string
	// Routes is the effective ordered list; UnknownRoutes is the list used when the check could not place
	// the torrent, empty to treat it as not cached.
	Routes, UnknownRoutes []Step
	// TorrentAllowed says this submission may be downloaded by the BitTorrent client.
	TorrentAllowed bool
}

// Decision is the route taken and why.
type Decision struct {
	Route Route
	// Code is one of the Reason constants.
	Code string
	// Cache is what the check said.
	Cache CacheState
	// Service is the service's name as its site writes it.
	Service string
	// Reason is the decision in words, for the log and the API.
	Reason string
}

// NeedsCheck reports whether a category's lists make a cache check worth a request: when a cached, an
// uncached and an unplaced torrent all go to the service, the answer would change nothing.
func NeedsCheck(routes, unknown []Step) bool {
	if len(routes) == 0 {
		routes = DefaultRoutes
	}
	for _, cached := range []bool{true, false} {
		if st, _ := walk(routes, cached, true); st != StepDebridCached && st != StepDebridUncached {
			return true
		}
	}
	if len(unknown) > 0 {
		st, _ := walk(unknown, false, true)
		return st != StepDebridUncached && st != StepDebridCached
	}
	return false
}

// Decide is the one place that picks the route of a torrent. Routing rules (GONZBD-294) extend it.
func Decide(in RouteInput) Decision {
	d := Decision{Cache: in.Cache, Service: in.Service.Label()}
	if d.Cache == "" {
		d.Cache = CacheUnknown
	}
	svc := d.Service
	switch {
	case in.Chosen:
		d.Route, d.Code, d.Cache = RouteDebrid, ReasonChosen, ""
		d.Reason = "sent to " + svc + ": the download names the account"
		return d
	case !in.Checked:
		d.Route, d.Code, d.Cache = RouteDebrid, ReasonCacheOff, ""
		d.Reason = "sent to " + svc + ": the category does not ask whether it is cached"
		return d
	}
	routes := in.Routes
	if len(routes) == 0 {
		routes = DefaultRoutes
	}
	code, what := ReasonCached, "cached at "+svc
	cached := in.Cache == CacheCached
	switch {
	case cached:
	case in.Cache == CacheNotCached:
		code, what = ReasonNotCached, "not cached at "+svc
	default:
		d.Cache, code = CacheUnknown, in.Why
		if len(in.UnknownRoutes) > 0 {
			routes = in.UnknownRoutes
		}
		switch code {
		case ReasonNoCheck:
			what = svc + " has no cache check"
		case ReasonNoHash:
			what = "the torrent has no info hash to check"
		default:
			code = ReasonCheckFailed
			what = "the cache check at " + svc + " failed"
		}
	}
	d.Code = code
	step, skipped := walk(routes, cached, in.TorrentAllowed)
	switch step {
	case StepTorrent:
		d.Route, d.Reason = RouteTorrent, what+": downloading it with the BitTorrent client"
	case StepDebridCached:
		d.Route, d.Reason = RouteDebrid, what+": sent there"
	case StepDebridUncached:
		d.Route, d.Reason = RouteDebrid, what+": sent to "+svc+" anyway"
	default:
		if skipped {
			// The list wanted the BitTorrent client and this download may not use it: the service takes it
			// as before, rather than the torrent being lost.
			d.Route, d.Code = RouteDebrid, ReasonTorrentUnavailable
			d.Reason = what + ": this download may not use the BitTorrent client, sent to " + svc + " instead"
			break
		}
		d.Route, d.Reason = RouteRefuse, what+": no route of the category's list takes it, so it was refused"
	}
	return d
}
