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
	step, _, skippedTorrent = walkAt(list, cached, torrentAllowed)
	return step, skippedTorrent
}

// walkAt is walk that also says where in the list the step was found, -1 when the list was used up.
func walkAt(list []Step, cached, torrentAllowed bool) (step Step, at int, skippedTorrent bool) {
	for i, st := range list {
		switch st {
		case StepDebridCached:
			if cached {
				return st, i, skippedTorrent
			}
		case StepDebridUncached:
			if !cached {
				return st, i, skippedTorrent
			}
		case StepTorrent:
			if torrentAllowed {
				return st, i, skippedTorrent
			}
			skippedTorrent = true
		case StepRefuse:
			return st, i, skippedTorrent
		}
	}
	return StepRefuse, -1, skippedTorrent
}

// AfterUncached returns the steps of a route list behind its debrid_uncached step: where a job that waited
// too long for the service goes next (GONZBD-294). An empty list is DefaultRoutes.
func AfterUncached(routes []Step) []Step {
	if len(routes) == 0 {
		routes = DefaultRoutes
	}
	for i, st := range routes {
		if st == StepDebridUncached {
			return routes[i+1:]
		}
	}
	return nil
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
	// start a BitTorrent download (a feed or the SABnzbd API, or a build without the client), so the step
	// was skipped; a list with no later step that takes it refuses the download.
	ReasonTorrentUnavailable = "torrent_unavailable"
	// ReasonTorrentPathDown (GONZBD-294): the list has a torrent step but the torrent network path is down
	// (the kill switch holds torrents back), so the step was skipped and the next one was tried; when the
	// list had no other step that takes it the torrent is refused, as for ReasonTorrentUnavailable.
	ReasonTorrentPathDown = "torrent_path_down"
	// ReasonRuleDirect: a routing rule sends the download to no debrid account.
	ReasonRuleDirect = "rule_direct"
	// ReasonRuleSent: a routing rule sent a link to a debrid account; nothing was checked.
	ReasonRuleSent = "rule"
	// ReasonUncachedWaitExpired: the job waited at the service for an item that was not cached longer than
	// the limit, and moved on to the next step of its list.
	ReasonUncachedWaitExpired = "uncached_wait_expired"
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
	// TorrentPathDown says the torrent network path is down (the kill switch holds torrents back), so a
	// torrent step is skipped and the next step is tried (GONZBD-294).
	TorrentPathDown bool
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
	// Step is the step of the list that took the torrent, "" when none did (it was not checked, or the
	// download named its account); After are the steps behind it. A job sent to the service at a
	// debrid_uncached step keeps After, for when it has waited too long (GONZBD-294).
	Step  Step
	After []Step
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
	allowed := in.TorrentAllowed && !in.TorrentPathDown
	step, at, skipped := walkAt(routes, cached, allowed)
	if at >= 0 {
		d.Step, d.After = step, routes[at+1:]
	}
	pathDown := skipped && in.TorrentPathDown && in.TorrentAllowed
	switch step {
	case StepTorrent:
		d.Route, d.Reason = RouteTorrent, what+": downloading it with the BitTorrent client"
	case StepDebridCached:
		d.Route, d.Reason = RouteDebrid, what+": sent there"
	case StepDebridUncached:
		d.Route, d.Reason = RouteDebrid, what+": sent to "+svc+" anyway"
	default:
		if skipped {
			// The torrent step was skipped and no listed step after it takes the download: only the steps of
			// the list are used, so it is refused, with the reason the step was skipped.
			d.Route = RouteRefuse
			if pathDown {
				d.Code = ReasonTorrentPathDown
				d.Reason = what + ": the torrent network path is down and no later step of the list takes it, so it was refused"
			} else {
				d.Code = ReasonTorrentUnavailable
				d.Reason = what + ": this download may not use the BitTorrent client and no later step of the list takes it, so it was refused"
			}
			break
		}
		d.Route, d.Reason = RouteRefuse, what+": no route of the list takes it, so it was refused"
	}
	if pathDown && d.Route == RouteDebrid && d.Code != ReasonTorrentPathDown {
		// A later step took it: say that the torrent step was skipped, and why.
		d.Code = ReasonTorrentPathDown
		d.Reason += " (the torrent step was skipped: the torrent network path is down)"
	}
	return d
}
