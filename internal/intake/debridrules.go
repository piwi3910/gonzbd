package intake

import (
	"context"
	"errors"
	"strings"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
)

// Testing the routing rules (GONZBD-294): the settings screen asks where a sample download would go,
// with the rules as they are saved or as they are being edited. Nothing is fetched or recorded.

// RuleSample describes a download the way the rules see it.
type RuleSample struct {
	Category string
	// Size in bytes; 0 or less is unknown.
	Size    int64
	Indexer string
	// Trackers are tracker addresses or host names.
	Trackers []string
	// Kind is one of debrid.RuleKinds.
	Kind string
}

// RuleOutcome is what happens to the sample for one answer of the cache check.
type RuleOutcome struct {
	// Cache is cached, not_cached or unknown.
	Cache string
	// Route is debrid, torrent or refuse; Code is the stable reason code.
	Route, Code string
	// Wait, in seconds, is how long the service may take for it when the route is debrid and the item
	// was not cached; 0 is as long as it takes.
	Wait int
}

// RuleTestResult is where a sample goes.
type RuleTestResult struct {
	// Rule is the first rule that matched, nil when none did; Position is its index in the list.
	Rule     *debrid.Rule
	Position int
	// Source says what decided: "rule", "category" (no rule matched, the category's setting applies) or
	// "none" (no debrid account is set, the download is not routed to debrid).
	Source string
	// Direct says the rule sends it to no account.
	Direct bool
	// Accounts is the group of accounts in priority order; Routes and UnknownRoutes the lists.
	Accounts      []string
	Routes        []string
	UnknownRoutes []string
	Outcomes      []RuleOutcome
	// Category is the category the sample was filed under.
	Category string
}

// TestDebridRules says where sample would go under rs, which defaults to the saved rules.
func (s *Service) TestDebridRules(ctx context.Context, sample RuleSample, rs *debrid.RuleSet) (RuleTestResult, error) {
	var set debrid.RuleSet
	switch {
	case rs != nil:
		set = *rs
	case s.o.DebridRules != nil:
		var err error
		if set, err = s.o.DebridRules.Get(ctx); err != nil {
			return RuleTestResult{}, err
		}
	}
	kind := strings.TrimSpace(sample.Kind)
	if kind == "" {
		kind = debrid.RuleKindMagnet
	}
	cat := categories.Category{}
	name := strings.TrimSpace(sample.Category)
	if s.o.Categories != nil {
		if list, err := s.o.Categories.List(ctx); err == nil {
			if c, ok := categories.Resolve(list, name); ok {
				cat, name = c, c.Name
			}
		}
		if cat.Name == "" {
			def, err := s.o.Categories.Get(ctx, "")
			if err != nil && !errors.Is(err, categories.ErrNotFound) {
				return RuleTestResult{}, err
			}
			cat = def
		}
	}
	it := debrid.Item{Category: name, Size: -1, Kind: kind, Trackers: sample.Trackers}
	if sample.Size > 0 {
		it.Size = sample.Size
	}
	if n := strings.TrimSpace(sample.Indexer); n != "" {
		it.Indexers = []string{n}
	}
	plan := planRoute(set, it, s.categoryRoute(ctx, cat))
	res := RuleTestResult{Position: plan.Pos, Rule: plan.Rule, Direct: plan.Direct, Accounts: []string{}, Routes: []string{}, UnknownRoutes: []string{}, Outcomes: []RuleOutcome{}, Category: name}
	switch {
	case plan.Rule != nil:
		res.Source = "rule"
	case plan.ID != "" && plan.ID != categories.DebridNone:
		res.Source = "category"
	default:
		res.Source = "none"
	}
	if plan.Direct {
		res.Outcomes = append(res.Outcomes, RuleOutcome{Route: string(debrid.RouteTorrent), Code: debrid.ReasonRuleDirect})
		return res, nil
	}
	if plan.ID == "" || plan.ID == categories.DebridNone {
		return res, nil // no account to send it to
	}
	res.Accounts = plan.Group
	if len(res.Accounts) == 0 {
		res.Accounts = []string{plan.ID}
	}
	for _, st := range plan.Routes {
		res.Routes = append(res.Routes, string(st))
	}
	for _, st := range plan.Unknown {
		res.UnknownRoutes = append(res.UnknownRoutes, string(st))
	}
	if kind == debrid.RuleKindHosterLink {
		if plan.Rule != nil {
			res.Outcomes = append(res.Outcomes, RuleOutcome{Route: string(debrid.RouteDebrid), Code: debrid.ReasonRuleSent})
		}
		return res, nil
	}
	pathDown := false
	if s.o.TorrentPathDown != nil {
		_, pathDown = s.o.TorrentPathDown()
	}
	if !debrid.NeedsCheck(plan.Routes, plan.Unknown) {
		// Nothing is asked: the service takes it, and the wait for an item it must fetch is bounded.
		res.Outcomes = append(res.Outcomes, RuleOutcome{Route: string(debrid.RouteDebrid), Code: debrid.ReasonCacheOff, Wait: plan.Wait})
		return res, nil
	}
	for _, c := range []struct {
		state debrid.CacheState
		why   string
	}{{debrid.CacheCached, ""}, {debrid.CacheNotCached, ""}, {debrid.CacheUnknown, debrid.ReasonNoCheck}} {
		d := debrid.Decide(debrid.RouteInput{Service: debrid.RealDebrid, Checked: true, Cache: c.state, Why: c.why,
			Routes: plan.Routes, UnknownRoutes: plan.Unknown, TorrentAllowed: s.o.Torrents, TorrentPathDown: pathDown})
		out := RuleOutcome{Cache: string(c.state), Route: string(d.Route), Code: d.Code}
		if d.Step == debrid.StepDebridUncached {
			out.Wait = plan.Wait
		}
		res.Outcomes = append(res.Outcomes, out)
	}
	return res, nil
}
