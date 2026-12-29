package intake

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/job"
)

// The routes an inspected item could take (GONZBD-315). PlanRoutes reads the routing policy the way
// a submission does (the category's route list, the routing rules, the torrent network path, the
// TorBox Usenet mode of the category) and lists the routes in the order they are tried, each with
// whether it is available now and why. It stores nothing and starts nothing. The only outside call
// is the cache question to a debrid service, made by AskCaches: one request per account for all of
// its torrents, under a time limit, and an answer that does not come in time is "unknown".

// The routes of an item.
const (
	// RouteUsenet: the own Usenet servers.
	RouteUsenet = "usenet"
	// RouteTorboxUsenet: TorBox's Usenet downloader (GONZBD-296).
	RouteTorboxUsenet = "torbox_usenet"
	// RouteDebridCached, RouteTorrent, RouteDebridUncached and RouteRefuse are the steps of a route
	// list (debrid.Step), under the same names.
	RouteDebridCached   = string(debrid.StepDebridCached)
	RouteTorrent        = string(debrid.StepTorrent)
	RouteDebridUncached = string(debrid.StepDebridUncached)
	RouteRefuse         = string(debrid.StepRefuse)
	// RouteDebrid: a routing rule sends a link to a hoster to a debrid account.
	RouteDebrid = "debrid"
	// RouteHTTP and RouteRemote: the direct download of a web file and of a remote file.
	RouteHTTP   = "http"
	RouteRemote = "remote"
)

// Reason codes of a route, besides the debrid.Reason* codes (cached, not_cached, no_check,
// check_failed, no_hash, torrent_unavailable, torrent_path_down, rule_direct, rule).
const (
	// ReasonAvailable: nothing stands in the way.
	ReasonAvailable = "available"
	// ReasonAlreadyCached: the uncached step does not apply, the service has the torrent.
	ReasonAlreadyCached = "already_cached"
	// ReasonListUsedUp: no step of the list takes the torrent, so it would be refused.
	ReasonListUsedUp = "list_used_up"
	// ReasonRefuse: the list ends with a refusal.
	ReasonRefuse = "refuse"
	// ReasonNoDebrid: no debrid account is set for the item, so it goes to the BitTorrent client.
	ReasonNoDebrid = "no_debrid_account"
	// ReasonTorboxFallback and ReasonTorboxAlways: the category's TorBox Usenet mode.
	ReasonTorboxFallback = "torbox_fallback"
	ReasonTorboxAlways   = "torbox_always"
	// ReasonOwnServers: the NZB is fetched from the own servers.
	ReasonOwnServers = "own_servers"
	// ReasonDirect: a web or remote file is downloaded directly.
	ReasonDirect = "direct"
)

// defaultRouteCacheWait bounds the cache question of an inspection.
const defaultRouteCacheWait = 5 * time.Second

// RouteReason is a reason code with its parameters, for the client to turn into text.
type RouteReason struct {
	Code   string
	Params map[string]string
}

// RouteOption is one route an item could take.
type RouteOption struct {
	Route string
	// Available says the route can be taken now. Selected marks the route a submission would take: the
	// first available one in the order given.
	Available, Selected bool
	Reason              RouteReason
	// Cache is cached, not_cached or unknown for a route that depends on the cache check, else "".
	Cache string
}

// RouteQuery describes an inspected item to PlanRoutes.
type RouteQuery struct {
	Kind job.Kind
	// Category is the category the item would be filed under: the one asked for, else the guess.
	Category string
	// Name helps to guess the category when Category is empty.
	Name string
	// InfoHash, Magnet (the item is a magnet link), Size (bytes, below 0 when unknown) and Trackers
	// (hosts) describe a torrent.
	InfoHash string
	Magnet   bool
	Size     int64
	Trackers []string
	// Link is the http(s) address of a web file, for the routing rules.
	Link string
}

// RoutePlan is the routes of one item, before the cache question is answered.
type RoutePlan struct {
	opts []RouteOption
	// torrent routing, when the plan needs the cache state
	torrent  bool
	list     []debrid.Step
	unknown  []debrid.Step
	acct     debrid.Account
	hash     string
	askable  bool // a cache question can be asked: the service has a check and the item a hash
	why      string
	cache    debrid.CacheState
	torrents bool // the own BitTorrent client may take it now
	torrWhy  RouteReason
	direct   bool // a rule sends it to no account
	ruleName string
}

// Options returns the routes. Until AskCaches has run, a route that needs the cache is "unknown".
func (p *RoutePlan) Options() []RouteOption {
	if !p.torrent {
		return p.opts
	}
	return p.torrentOptions()
}

// PlanRoutes lists the routes of an item that was inspected. It reads settings only.
func (s *Service) PlanRoutes(ctx context.Context, q RouteQuery) *RoutePlan {
	switch q.Kind {
	case job.KindNZB:
		return &RoutePlan{opts: s.nzbRoutes(ctx, q)}
	case job.KindTorrent:
		return s.planTorrent(ctx, q)
	case job.KindRemote:
		return &RoutePlan{opts: selectFirst([]RouteOption{{Route: RouteRemote, Available: true, Reason: RouteReason{Code: ReasonDirect}}})}
	case job.KindHTTP:
		return s.planLink(ctx, q)
	}
	return &RoutePlan{}
}

// selectFirst marks the first available route as the one taken.
func selectFirst(opts []RouteOption) []RouteOption {
	for i := range opts {
		if opts[i].Available {
			opts[i].Selected = true
			break
		}
	}
	return opts
}

// categoryOf resolves the category of an item: its settings, falling back to the default category.
func (s *Service) categoryOf(ctx context.Context, q RouteQuery) (string, categories.Category, error) {
	return s.resolveCategory(ctx, Submission{Category: q.Category, Name: q.Name}, nil)
}

func (s *Service) nzbRoutes(ctx context.Context, q RouteQuery) []RouteOption {
	own := RouteOption{Route: RouteUsenet, Available: true, Reason: RouteReason{Code: ReasonOwnServers}}
	_, cat, err := s.categoryOf(ctx, q)
	if err != nil {
		return selectFirst([]RouteOption{own})
	}
	mode := cat.TorboxUsenet
	if mode == "" && cat.Name != categories.Default && s.o.Categories != nil {
		if def, derr := s.o.Categories.Get(ctx, ""); derr == nil {
			mode = def.TorboxUsenet
		}
	}
	if (mode != job.TorboxFallback && mode != job.TorboxAlways) || !s.hasTorBox(ctx) {
		return selectFirst([]RouteOption{own})
	}
	tb := RouteOption{Route: RouteTorboxUsenet, Available: true, Reason: RouteReason{Code: ReasonTorboxFallback}}
	if mode == job.TorboxAlways {
		tb.Reason.Code = ReasonTorboxAlways
		return selectFirst([]RouteOption{tb})
	}
	return selectFirst([]RouteOption{own, tb})
}

// hasTorBox reports whether a TorBox account is set up.
func (s *Service) hasTorBox(ctx context.Context) bool {
	if s.o.DebridAccounts == nil {
		return false
	}
	list, err := s.o.DebridAccounts.List(ctx)
	if err != nil {
		return false
	}
	for _, a := range list {
		if a.Service == debrid.TorBox {
			return true
		}
	}
	return false
}

// plan reads the rules and the category of an item.
func (s *Service) routePlanFor(ctx context.Context, q RouteQuery, ruleKind string, hostLink string) (routePlan, bool) {
	name, cat, err := s.categoryOf(ctx, q)
	if err != nil {
		return routePlan{}, false
	}
	base := s.categoryRoute(ctx, cat)
	var rs debrid.RuleSet
	if s.o.DebridRules != nil {
		if rs, err = s.o.DebridRules.Get(ctx); err != nil {
			s.log.Warn("intake: cannot read the debrid routing rules, routing by category", "err", err)
		}
	}
	it := debrid.Item{Category: name, Size: -1, Kind: ruleKind, Trackers: q.Trackers}
	if q.Size > 0 {
		it.Size = q.Size
	}
	if h := debrid.HostOf(hostLink); h != "" {
		it.Indexers = []string{h}
	}
	return planRoute(rs, it, base), true
}

func (s *Service) planLink(ctx context.Context, q RouteQuery) *RoutePlan {
	direct := []RouteOption{{Route: RouteHTTP, Available: true, Reason: RouteReason{Code: ReasonDirect}}}
	sub := Submission{URL: q.Link, Kind: SubmitHTTP}
	if q.Link == "" || ruleKind(sub) != debrid.RuleKindHosterLink || s.o.DebridAccounts == nil {
		return &RoutePlan{opts: selectFirst(direct)}
	}
	plan, ok := s.routePlanFor(ctx, q, debrid.RuleKindHosterLink, q.Link)
	// Only a rule sends a link to a hoster to an account.
	if !ok || plan.Rule == nil || plan.Direct || plan.ID == "" || plan.ID == categories.DebridNone {
		return &RoutePlan{opts: selectFirst(direct)}
	}
	group := plan.Group
	if len(group) == 0 {
		group = []string{plan.ID}
	}
	id, err := s.pickDebrid(ctx, group)
	if err != nil || id == "" {
		return &RoutePlan{opts: selectFirst(direct)}
	}
	params := map[string]string{"rule": plan.Rule.Name}
	return &RoutePlan{opts: selectFirst([]RouteOption{
		{Route: RouteDebrid, Available: true, Reason: RouteReason{Code: debrid.ReasonRuleSent, Params: params}},
		{Route: RouteHTTP, Available: true, Reason: RouteReason{Code: ReasonDirect}},
	})}
}

// planTorrent lists the steps of the item's route list, as a submission would walk them.
func (s *Service) planTorrent(ctx context.Context, q RouteQuery) *RoutePlan {
	p := &RoutePlan{torrent: true, hash: strings.ToLower(q.InfoHash), cache: debrid.CacheUnknown}
	kind := debrid.RuleKindTorrentFile
	if q.Magnet {
		kind = debrid.RuleKindMagnet
	}
	pathDown := false
	if s.o.TorrentPathDown != nil {
		_, pathDown = s.o.TorrentPathDown()
	}
	switch {
	case !s.o.Torrents:
		p.torrWhy = RouteReason{Code: debrid.ReasonTorrentUnavailable}
	case pathDown:
		p.torrWhy = RouteReason{Code: debrid.ReasonTorrentPathDown}
	default:
		p.torrents, p.torrWhy = true, RouteReason{Code: ReasonAvailable}
	}
	plan, ok := s.routePlanFor(ctx, q, kind, "")
	if !ok {
		return p
	}
	if plan.Rule != nil {
		p.ruleName = plan.Rule.Name
	}
	if plan.Direct {
		p.direct = true
		return p
	}
	var group []string
	if plan.ID != "" && plan.ID != categories.DebridNone && s.o.DebridAccounts != nil {
		if group = plan.Group; len(group) == 0 {
			group = []string{plan.ID}
		}
	}
	if len(group) == 0 {
		return p
	}
	id, err := s.pickDebrid(ctx, group)
	if err != nil || id == "" {
		return p
	}
	acct, err := s.o.DebridAccounts.Get(ctx, id)
	if err != nil {
		return p
	}
	p.acct = acct
	p.list, p.unknown = plan.Routes, plan.Unknown
	if len(p.list) == 0 {
		p.list = debrid.DefaultRoutes
	}
	p.askable = p.hash != "" && acct.Service.CacheCheck()
	switch {
	case p.hash == "":
		p.why = debrid.ReasonNoHash
	case !acct.Service.CacheCheck():
		p.why = debrid.ReasonNoCheck
	default:
		p.why = debrid.ReasonCheckFailed // until a check answers
	}
	return p
}

// torrentOptions turns the plan's list and cache state into routes.
func (p *RoutePlan) torrentOptions() []RouteOption {
	own := RouteOption{Route: RouteTorrent, Available: p.torrents, Reason: p.torrWhy}
	if p.direct {
		own.Reason = RouteReason{Code: debrid.ReasonRuleDirect, Params: map[string]string{"rule": p.ruleName}}
		if !p.torrents {
			own.Reason.Code = p.torrWhy.Code
		}
		return selectFirst([]RouteOption{own})
	}
	if p.acct.ID == "" {
		// No debrid account: the BitTorrent client takes it, whatever the lists say.
		if p.torrents {
			own.Reason = RouteReason{Code: ReasonNoDebrid}
		}
		return selectFirst([]RouteOption{own})
	}
	svc := map[string]string{"service": p.acct.Service.Label()}
	cached := p.cache == debrid.CacheCached
	list := p.list
	if p.cache != debrid.CacheCached && p.cache != debrid.CacheNotCached && len(p.unknown) > 0 {
		list = p.unknown // the check could not place it: its own list
	}
	var opts []RouteOption
	for _, st := range list {
		o := RouteOption{Route: string(st)}
		switch st {
		case debrid.StepDebridCached:
			o.Available, o.Cache = cached, string(p.cache)
			o.Reason = p.cacheReason(svc)
		case debrid.StepDebridUncached:
			o.Available, o.Cache = !cached, string(p.cache)
			o.Reason = p.cacheReason(svc)
			if cached {
				o.Reason = RouteReason{Code: ReasonAlreadyCached, Params: svc}
			}
		case debrid.StepTorrent:
			o = own
		case debrid.StepRefuse:
			o.Available, o.Reason = true, RouteReason{Code: ReasonRefuse}
		default:
			continue
		}
		opts = append(opts, o)
	}
	opts = selectFirst(opts)
	for _, o := range opts {
		if o.Selected {
			return opts
		}
	}
	return append(opts, RouteOption{Route: RouteRefuse, Available: true, Selected: true, Reason: RouteReason{Code: ReasonListUsedUp}})
}

// cacheReason says what the cache check answered.
func (p *RoutePlan) cacheReason(svc map[string]string) RouteReason {
	switch p.cache {
	case debrid.CacheCached:
		return RouteReason{Code: debrid.ReasonCached, Params: svc}
	case debrid.CacheNotCached:
		return RouteReason{Code: debrid.ReasonNotCached, Params: svc}
	}
	return RouteReason{Code: p.why, Params: svc}
}

// AskCaches answers the cache question of every plan that needs it: one request per account, for all
// of its torrents together, and no longer than wait (a default of five seconds). A check that does not
// answer in time leaves the plan "unknown" with the reason check_failed; the plan never blocks longer.
func (s *Service) AskCaches(ctx context.Context, plans []*RoutePlan, wait time.Duration) {
	byAcct := map[string][]*RoutePlan{}
	for _, p := range plans {
		if p != nil && p.torrent && p.askable {
			byAcct[p.acct.ID] = append(byAcct[p.acct.ID], p)
		}
	}
	if len(byAcct) == 0 {
		return
	}
	if wait <= 0 {
		wait = defaultRouteCacheWait
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	type answer struct {
		states map[string]debrid.CacheState
		err    error
		done   chan struct{} // closed once states and err are set
	}
	answers := make(map[string]*answer, len(byAcct))
	for id, ps := range byAcct {
		a := &answer{done: make(chan struct{})}
		answers[id] = a
		hashes := make([]string, len(ps))
		for i, p := range ps {
			hashes[i] = p.hash
		}
		go func() {
			defer close(a.done)
			if s.o.DebridCache == nil {
				a.err = errors.New("no cache check is wired")
				return
			}
			a.states, a.err = s.o.DebridCache.Cached(ctx, id, hashes)
		}()
	}
	for _, a := range answers {
		select {
		case <-a.done:
		case <-ctx.Done():
		}
	}
	for id, ps := range byAcct {
		a := answers[id]
		select {
		case <-a.done:
		default:
			continue // too slow: its plans stay unknown (the goroutine ends with ctx)
		}
		for _, p := range ps {
			switch {
			case a.err == nil && (a.states[p.hash] == debrid.CacheCached || a.states[p.hash] == debrid.CacheNotCached):
				p.cache = a.states[p.hash]
			case errors.Is(a.err, debrid.ErrNoCacheCheck):
				p.why = debrid.ReasonNoCheck
			}
		}
	}
}
