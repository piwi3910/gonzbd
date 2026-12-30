package intake

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Cache check before debrid (GONZBD-293). A torrent that a category sends to a debrid account is first
// looked up at the service, when the category's route list asks for it: the list is walked in order
// (debrid_cached, torrent, debrid_uncached, refuse) for a cached or an uncached torrent, and one the
// check could not place (the service has no cache check, the check failed or timed out, the torrent has
// no info hash) follows its own list, or is treated as not cached. The check is one bounded request, so a submission never waits for a slow service,
// and every outcome but "refuse" is a job. The route and the reason are recorded with the job.

// CodeDebridRefused is the machine code (InputError.Code) of a torrent a category's policy refused
// because the service does not have it cached, or could not say.
const CodeDebridRefused = "debrid_cache_refused"

// defaultCacheTimeout bounds a cache check.
const defaultCacheTimeout = 15 * time.Second

// DebridCache asks a debrid account's service which torrents it has cached; debrid.Manager does.
type DebridCache interface {
	Cached(ctx context.Context, accountID string, hashes []string) (map[string]debrid.CacheState, error)
}

// RouteEvent says which route a torrent took and why. JobID is empty for a torrent that was refused.
type RouteEvent struct {
	JobID   string
	Name    string
	Route   job.Route
	Refused bool
}

// fetchTorrentFile downloads the .torrent file at raw.
func (s *Service) fetchTorrentFile(ctx context.Context, raw string) ([]byte, string, error) {
	body, fname, err := s.FetchNZB(ctx, raw)
	if err != nil {
		return nil, "", &InputError{Title: "cannot fetch the torrent file", Detail: err.Error()}
	}
	return body, fname, nil
}

// torrentInfo is what a torrent submission says about itself: its info hash ("" when none can be read),
// its size in bytes (-1 when unknown) and the hosts of its trackers. The addresses of the trackers can
// carry a passkey, so only their hosts are kept.
type torrentInfo struct {
	Hash     string
	Size     int64
	Trackers []string
}

// torrentHash returns the info hash of a torrent submission, "" when it has none that can be read (the
// job's preparation reports a broken magnet link or file).
func (s *Service) torrentHash(ctx context.Context, sub *Submission) (string, error) {
	ti, err := s.torrentInfo(ctx, sub)
	return ti.Hash, err
}

// torrentInfo reads a torrent submission once. An address of a .torrent file is fetched here and the
// submission carries the file from then on.
func (s *Service) torrentInfo(ctx context.Context, sub *Submission) (torrentInfo, error) {
	if sub.info != nil {
		return *sub.info, nil
	}
	ti := torrentInfo{Size: -1}
	raw := strings.TrimSpace(sub.URL)
	switch {
	case len(sub.NZB) > 0:
	case torrentmeta.LooksLikeMagnet(raw):
		m, err := torrentmeta.ParseMagnet(raw)
		if err != nil {
			sub.info = &ti
			return ti, nil
		}
		ti.Hash = strings.ToLower(m.InfoHash)
		for _, t := range m.Trackers {
			ti.Trackers = append(ti.Trackers, debrid.HostOf(t))
		}
		if u, err := url.Parse(raw); err == nil {
			if n, err := strconv.ParseInt(u.Query().Get("xl"), 10, 64); err == nil && n > 0 {
				ti.Size = n
			}
		}
		sub.info = &ti
		return ti, nil
	default:
		u, err := url.Parse(raw)
		if err != nil || !strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
			return ti, nil
		}
		body, fname, err := s.fetchTorrentFile(ctx, raw)
		if err != nil {
			return ti, err
		}
		sub.NZB, sub.Filename, sub.URL, sub.display = body, fname, "", RedactURL(raw)
	}
	mi, sum, err := torrentmeta.ParseTorrent(sub.NZB, s.o.TorrentLimits)
	if err != nil {
		sub.info = &ti
		return ti, nil
	}
	ti.Hash, ti.Size = strings.ToLower(sum.InfoHash), sum.Total
	for _, tier := range mi.UpvertedAnnounceList() {
		for _, t := range tier {
			ti.Trackers = append(ti.Trackers, debrid.HostOf(t))
		}
	}
	sub.info = &ti
	return ti, nil
}

type cacheAsk struct {
	i    int
	rt   debridRoute
	acct debrid.Account
	hash string
}

type cacheAnswer struct {
	states map[string]debrid.CacheState
	err    error
}

// planRoutes decides, for every submission that goes to a debrid account, where it goes. It sets Debrid
// of a submission that goes to the service, clears it for one that goes to the BitTorrent client, and
// records the decision in route. A submission that is refused, or cannot be read, has its error in the
// result. This is the one place the route of a torrent is decided (debrid.Decide); routing rules extend it.
func (s *Service) planRoutes(ctx context.Context, subs []Submission) []error {
	errs := make([]error, len(subs))
	var asks []cacheAsk
	for i := range subs {
		if subs[i].route != nil {
			continue // routed already: ExpandArchives checks the kinds of a batch that SubmitReport checks again
		}
		rt, err := s.debridTarget(ctx, &subs[i])
		if err != nil {
			errs[i] = err
			continue
		}
		if rt.Direct {
			// A rule sends it to no account: a torrent goes to the BitTorrent client, a link is a web file.
			if DetectKind(subs[i]) == job.KindTorrent && s.o.Torrents && torrentRoute(subs[i]) && subs[i].Remote == nil {
				subs[i].route = withRule(&job.Route{Route: string(debrid.RouteTorrent), Code: debrid.ReasonRuleDirect,
					Reason: "downloaded with the BitTorrent client"}, rt.Rule)
			}
			continue
		}
		if rt.ID == "" {
			continue
		}
		subs[i].Debrid, subs[i].DebridGroup = rt.ID, rt.Group
		acct, err := s.o.DebridAccounts.Get(ctx, rt.ID)
		if err != nil {
			errs[i] = err
			continue
		}
		if DetectKind(subs[i]) != job.KindTorrent {
			if rt.Rule != nil { // a link to a hoster: nothing to route, the rule is what sent it
				d := debrid.Decide(debrid.RouteInput{Service: acct.Service, Chosen: true})
				d.Code, d.Cache, d.Reason = debrid.ReasonRuleSent, "", "sent to "+d.Service+" by a routing rule"
				subs[i].route = withRule(routeOf(d), rt.Rule)
			}
			continue
		}
		switch {
		case rt.Chosen:
			subs[i].route = routeOf(debrid.Decide(debrid.RouteInput{Service: acct.Service, Chosen: true}))
		case !debrid.NeedsCheck(rt.Routes, rt.Unknown):
			// Nothing is asked: the service takes it, and when it has to fetch it the wait is bounded.
			subs[i].route = withRule(routeOf(debrid.Decide(debrid.RouteInput{Service: acct.Service})), rt.Rule)
			if after := debrid.AfterUncached(rt.Routes); rt.Wait > 0 {
				subs[i].ruleWait, subs[i].ruleAfter = rt.Wait, stepStrings(after)
			}
		default:
			hash, err := s.torrentHash(ctx, &subs[i])
			if err != nil {
				errs[i] = err
				continue
			}
			asks = append(asks, cacheAsk{i: i, rt: rt, acct: acct, hash: hash})
		}
	}
	answers := s.askCaches(ctx, asks)
	pathDown := false
	if s.o.TorrentPathDown != nil {
		_, pathDown = s.o.TorrentPathDown()
	}
	for _, a := range asks {
		in := debrid.RouteInput{
			Service: a.acct.Service, Checked: true, Routes: a.rt.Routes, UnknownRoutes: a.rt.Unknown,
			TorrentAllowed:  s.o.Torrents && torrentRoute(subs[a.i]) && subs[a.i].Remote == nil,
			TorrentPathDown: pathDown,
			Cache:           debrid.CacheUnknown,
		}
		ans := answers[a.rt.ID]
		switch {
		case a.hash == "":
			in.Why = debrid.ReasonNoHash
		case !a.acct.Service.CacheCheck():
			in.Why = debrid.ReasonNoCheck
		case ans.err != nil:
			in.Why = debrid.ReasonCheckFailed
			if errors.Is(ans.err, debrid.ErrNoCacheCheck) {
				in.Why = debrid.ReasonNoCheck
			}
		case ans.states[a.hash] == debrid.CacheCached || ans.states[a.hash] == debrid.CacheNotCached:
			in.Cache = ans.states[a.hash]
		default:
			in.Why = debrid.ReasonCheckFailed
		}
		if s.o.OnCacheCheck != nil {
			s.o.OnCacheCheck(ctx, a.rt.ID, string(in.Cache))
		}
		d := debrid.Decide(in)
		s.log.Info("intake: debrid route", "service", string(a.acct.Service), "route", string(d.Route), "reason", d.Code)
		rec := withRule(routeOf(d), a.rt.Rule)
		switch d.Route {
		case debrid.RouteRefuse:
			ev := RouteEvent{Name: submissionName(subs[a.i]), Route: *rec, Refused: true}
			if s.o.OnRoute != nil {
				s.o.OnRoute(ctx, ev)
			}
			errs[a.i] = &InputError{Title: "torrent not added", Detail: d.Reason, Code: CodeDebridRefused}
		case debrid.RouteTorrent:
			subs[a.i].Debrid, subs[a.i].route = "", rec
		default:
			subs[a.i].route = rec
			if d.Step == debrid.StepDebridUncached && a.rt.Wait > 0 {
				subs[a.i].ruleWait, subs[a.i].ruleAfter = a.rt.Wait, stepStrings(d.After)
			}
		}
	}
	return errs
}

// askCaches asks each account's service once about all of its torrents. A service without a cache
// check is not asked.
func (s *Service) askCaches(ctx context.Context, asks []cacheAsk) map[string]cacheAnswer {
	byAcct := map[string][]string{}
	for _, a := range asks {
		if a.hash != "" && a.acct.Service.CacheCheck() {
			byAcct[a.rt.ID] = append(byAcct[a.rt.ID], a.hash)
		}
	}
	out := map[string]cacheAnswer{}
	for id, hashes := range byAcct {
		if s.o.DebridCache == nil {
			out[id] = cacheAnswer{err: errors.New("no cache check is wired")}
			continue
		}
		timeout := s.o.CacheTimeout
		if timeout <= 0 {
			timeout = defaultCacheTimeout
		}
		cctx, cancel := context.WithTimeout(ctx, timeout)
		states, err := s.o.DebridCache.Cached(cctx, id, hashes)
		cancel()
		if err != nil {
			s.log.Warn("intake: debrid cache check failed", "err", err)
		}
		out[id] = cacheAnswer{states: states, err: err}
	}
	return out
}

// withRule records the routing rule that picked a route (GONZBD-294) and says so in the reason.
func withRule(r *job.Route, rule *debrid.Rule) *job.Route {
	if rule == nil {
		return r
	}
	r.RuleID, r.RuleName = rule.ID, rule.Name
	r.Reason += " (routing rule " + strconv.Quote(rule.Name) + ")"
	return r
}

func stepStrings(in []debrid.Step) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = string(s)
	}
	return out
}

func routeOf(d debrid.Decision) *job.Route {
	return &job.Route{Route: string(d.Route), Cache: string(d.Cache), Code: d.Code, Reason: d.Reason, Service: d.Service}
}

// announceRoute tells OnRoute about the route of a job that was recorded.
func (s *Service) announceRoute(ctx context.Context, j job.Job, r *job.Route) {
	if r == nil || s.o.OnRoute == nil || j.ID == "" {
		return
	}
	s.o.OnRoute(ctx, RouteEvent{JobID: j.ID, Name: j.Name, Route: *r})
}

// submissionName is a name for a torrent that has no job, for the activity log.
func submissionName(sub Submission) string {
	if n := strings.TrimSpace(sub.Name); n != "" {
		return cleanName(n)
	}
	if raw := strings.TrimSpace(sub.URL); torrentmeta.LooksLikeMagnet(raw) {
		if m, err := torrentmeta.ParseMagnet(raw); err == nil {
			if n := torrentmeta.MagnetName(m); n != "" {
				return cleanName(n)
			}
		}
	}
	if sub.Filename != "" {
		return cleanName(NameFromFilename(sub.Filename))
	}
	return "torrent"
}
