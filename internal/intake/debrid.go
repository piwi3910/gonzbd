package intake

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Debrid routing (GONZBD-227, GONZBD-ADR-19). A torrent, a magnet link or a hoster link goes to a
// debrid account instead of being refused when
//
//   - the submission names the account (Submission.Debrid): a torrent, a magnet link, a .torrent
//     file, or an http(s) link to a file hoster the service supports; or
//   - it is a torrent or magnet link and the category it is filed under (or, when the category says
//     nothing, the default category) sends torrents to an account (Category.DebridAccount).
//
// Without either, a torrent is downloaded by the torrent engine (torrent.go) when there is one, and refused
// with kind_not_supported when there is not.

// maxTorrentBytes caps a .torrent file sent to a service.
const maxTorrentBytes = 8 << 20

// debridRoute is where a submission goes at a debrid service: the account, whether the submission
// named it, and the policies of the category that decide what an uncached torrent does.
type debridRoute struct {
	ID string
	// Chosen says the submission named the account, so the category's policies do not apply.
	Chosen bool
	// Routes is the ordered list of routes of the category (its own, else the default category's, else
	// debrid.DefaultRoutes); Unknown is the list for a torrent the check cannot place, empty to treat it
	// as not cached. A matching routing rule may have replaced both (GONZBD-294).
	Routes, Unknown []debrid.Step
	// Group is the accounts the category names in priority order, ID being the one chosen from them
	// (GONZBD-295); a job fails over within it.
	Group []string
	// Rule is the routing rule that picked this route; nil when none matched. Direct says the rule sends
	// the download to no debrid account.
	Rule   *debrid.Rule
	Direct bool
	// Wait is how long, in seconds, a job sent to the service for an uncached item may wait for it; 0 is
	// as long as it takes.
	Wait int
}

// ruleItem describes sub for the routing rules: what it is, where it came from and, when a rule needs
// it, what the torrent says of its size and trackers.
func (s *Service) ruleItem(ctx context.Context, sub *Submission, category string, kind string, rs debrid.RuleSet) (debrid.Item, error) {
	it := debrid.Item{Category: category, Size: -1, Kind: kind}
	if sub.Size > 0 {
		it.Size = sub.Size
	}
	if n := strings.TrimSpace(sub.Indexer); n != "" {
		it.Indexers = append(it.Indexers, n)
	}
	raw := strings.TrimSpace(sub.URL)
	if raw != "" && !torrentmeta.LooksLikeMagnet(raw) {
		if h := debrid.HostOf(raw); h != "" {
			it.Indexers = append(it.Indexers, h)
		}
	}
	if kind != debrid.RuleKindHosterLink && rs.NeedsFacts() {
		ti, err := s.torrentInfo(ctx, sub)
		if err != nil {
			return it, err
		}
		if it.Size < 0 {
			it.Size = ti.Size
		}
		it.Trackers = ti.Trackers
	}
	return it, nil
}

// ruleKind says which kind of download a rule sees sub as; "" when no rule applies to it.
func ruleKind(sub Submission) string {
	switch {
	case sub.Remote != nil:
		return ""
	case DetectKind(sub) == job.KindTorrent:
		if torrentmeta.LooksLikeMagnet(strings.TrimSpace(sub.URL)) {
			return debrid.RuleKindMagnet
		}
		return debrid.RuleKindTorrentFile
	case sub.Kind == SubmitHTTP && debridable(sub) && len(sub.NZB) == 0 && !isMetalink(sub):
		return debrid.RuleKindHosterLink
	}
	return ""
}

// debridTarget returns the account sub goes to, "" when it goes to none. A submission that names an
// account the user may not use, or cannot go to debrid at all, is an InputError.
func (s *Service) debridTarget(ctx context.Context, sub *Submission) (debridRoute, error) {
	if s.o.DebridAccounts == nil {
		if sub.Debrid != "" {
			return debridRoute{}, &InputError{Title: "debrid is not available", Detail: "no debrid accounts can be used here"}
		}
		return debridRoute{}, nil
	}
	if id := strings.TrimSpace(sub.Debrid); id != "" {
		if _, scoped := owner.Scope(ctx); scoped {
			// The accounts are the admin's: a user's torrents go where their category sends them.
			return debridRoute{}, &InputError{Title: "debrid account not allowed", Detail: "an admin decides which debrid account fetches downloads: torrents follow the category's setting", Forbidden: true}
		}
		if _, err := s.o.DebridAccounts.Get(ctx, id); err != nil {
			if errors.Is(err, debrid.ErrAccountNotFound) {
				return debridRoute{}, &InputError{Title: "unknown debrid account", Detail: "the debrid account of the submission does not exist"}
			}
			return debridRoute{}, err
		}
		if !debridable(*sub) {
			return debridRoute{}, &InputError{Title: "not for a debrid service", Detail: "only a torrent, a magnet link or an http(s) link to a hoster can be sent to a debrid account"}
		}
		return debridRoute{ID: id, Chosen: true, Group: []string{id}}, nil
	}
	kind := ruleKind(*sub)
	if kind == "" {
		return debridRoute{}, nil
	}
	category, cat, err := s.resolveCategory(ctx, *sub, nil)
	if err != nil {
		return debridRoute{}, err
	}
	base := s.categoryRoute(ctx, cat)
	var rs debrid.RuleSet
	if s.o.DebridRules != nil {
		var rerr error
		if rs, rerr = s.o.DebridRules.Get(ctx); rerr != nil {
			s.log.Warn("intake: cannot read the debrid routing rules, routing by category", "err", rerr)
		}
	}
	it := debrid.Item{Category: category, Size: -1, Kind: kind}
	if len(rs.Rules) > 0 {
		if it, err = s.ruleItem(ctx, sub, category, kind, rs); err != nil {
			return debridRoute{}, err
		}
	}
	plan := planRoute(rs, it, base)
	if plan.Direct {
		return debridRoute{Rule: plan.Rule, Direct: true}, nil
	}
	if kind == debrid.RuleKindHosterLink && plan.Rule == nil {
		return debridRoute{}, nil // only a rule sends a link to a hoster to an account
	}
	if plan.ID == "" || plan.ID == categories.DebridNone {
		return debridRoute{}, nil
	}
	group := plan.Group
	if len(group) == 0 {
		group = []string{plan.ID}
	}
	id, err := s.pickDebrid(ctx, group)
	if err != nil || id == "" {
		return debridRoute{}, err // an empty id: every account of the group was removed, the route is gone
	}
	return debridRoute{ID: id, Group: group, Routes: plan.Routes, Unknown: plan.Unknown, Rule: plan.Rule, Wait: plan.Wait}, nil
}

// categoryRoute is what a category (or else the default category) says about debrid: the account, the
// group of accounts in priority order, and the two route lists.
func (s *Service) categoryRoute(ctx context.Context, cat categories.Category) routePlan {
	id, routes, unknown, group := cat.DebridAccount, cat.DebridRoutes, cat.DebridUnknownRoutes, cat.DebridAccounts
	if cat.Name != categories.Default && s.o.Categories != nil {
		if def, derr := s.o.Categories.Get(ctx, ""); derr == nil {
			if id == "" {
				id, group = def.DebridAccount, def.DebridAccounts
			}
			if len(routes) == 0 {
				routes = def.DebridRoutes
			}
			if len(unknown) == 0 {
				unknown = def.DebridUnknownRoutes
			}
		}
	}
	return routePlan{ID: id, Group: group, Routes: debrid.Steps(routes), Unknown: debrid.Steps(unknown)}
}

// routePlan is where a download goes at a debrid service before an account is picked: the account and
// the group it is picked from, the two route lists, and the routing rule that set them (GONZBD-294).
type routePlan struct {
	ID              string
	Group           []string
	Routes, Unknown []debrid.Step
	// Rule is the first rule that matched, nil when none did; Pos is its position in the rule set.
	Rule *debrid.Rule
	Pos  int
	// Direct says the rule sends the download to no account.
	Direct bool
	// Wait is the longest wait, in seconds, at a debrid_uncached step; 0 is no limit.
	Wait int
}

// planRoute lays the first matching rule over what the category says: a rule's account group and route
// list replace the category's when it has them, and what it leaves empty stays as the category had it.
func planRoute(rs debrid.RuleSet, it debrid.Item, base routePlan) routePlan {
	p := base
	p.Pos, p.Wait = -1, rs.UncachedMaxWait
	rule, pos, ok := rs.First(it)
	if !ok {
		return p
	}
	p.Rule, p.Pos = &rule, pos
	if rule.UncachedMaxWait > 0 {
		p.Wait = rule.UncachedMaxWait
	}
	if rule.Direct {
		p.Direct = true
		return p
	}
	if len(rule.Accounts) > 0 {
		p.ID, p.Group = rule.Accounts[0], rule.Accounts
	}
	p.Routes, p.Unknown = rule.Lists(base.Routes, base.Unknown)
	return p
}

// pickDebrid chooses the account of a group for a new job: the first healthy one with a free slot
// (GONZBD-295); when none is, the first that still exists, where the job waits or fails over. "" when
// none of the accounts exists.
func (s *Service) pickDebrid(ctx context.Context, group []string) (string, error) {
	if s.o.DebridPicker != nil {
		if a, _, err := s.o.DebridPicker.PickAccount(ctx, group); err == nil {
			return a.ID, nil
		} else if !errors.Is(err, debrid.ErrNoAccount) {
			return "", err
		}
	}
	for _, id := range group {
		if _, err := s.o.DebridAccounts.Get(ctx, id); err == nil {
			return id, nil
		} else if !errors.Is(err, debrid.ErrAccountNotFound) {
			return "", err
		}
	}
	return "", nil
}

// debridable reports whether a submission is something a debrid service takes.
func debridable(sub Submission) bool {
	if len(sub.NZB) > 0 {
		return strings.HasSuffix(strings.ToLower(sub.Filename), ".torrent") || looksLikeTorrent(sub.NZB)
	}
	raw := strings.TrimSpace(sub.URL)
	if strings.HasPrefix(strings.ToLower(raw), "magnet:") {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && (strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")) && u.Hostname() != ""
}

// checkKinds is CheckKinds that lets a submission through that goes to a debrid account, and records
// the account in the submission. A torrent that the category sends to an account is first routed
// (planRoutes): it may go to the BitTorrent client instead, or be refused.
func (s *Service) checkKinds(ctx context.Context, subs []Submission) error {
	errs := s.planRoutes(ctx, subs)
	for i := range subs {
		if errs[i] != nil {
			return errs[i]
		}
		if subs[i].Debrid != "" {
			continue
		}
		if err := checkKinds(subs[i:i+1], s.o.Torrents); err != nil {
			return err
		}
	}
	return nil
}

// prepareDebrid builds the job of a submission that goes to the debrid account acct. The magnet link,
// the .torrent file and the hoster link are kept as given (they may carry a passkey or a token) and
// the job shows a redacted source.
func (s *Service) prepareDebrid(ctx context.Context, sub Submission, acct string) (job.NewJob, error) {
	raw := strings.TrimSpace(sub.URL)
	src := job.DebridSource{AccountID: acct, Group: sub.DebridGroup, UncachedWait: sub.ruleWait, After: sub.ruleAfter}
	display, name := "", ""
	switch {
	case len(sub.NZB) > 0:
		if int64(len(sub.NZB)) > maxTorrentBytes {
			return job.NewJob{}, &InputError{Title: "torrent file too large", Detail: "limit is 8 MiB"}
		}
		src.Input, src.Torrent, display = job.DebridTorrent, sub.NZB, "torrent file"
		if sub.display != "" {
			display = sub.display
		}
		name = NameFromFilename(sub.Filename)
	case strings.HasPrefix(strings.ToLower(raw), "magnet:"):
		hash := job.MagnetHash(raw)
		if hash == "" {
			return job.NewJob{}, &InputError{Title: "invalid magnet link", Detail: "the magnet link has no info hash (xt=urn:btih:)"}
		}
		src.Input, src.Magnet, display = job.DebridMagnet, raw, "magnet:?xt=urn:btih:"+hash
		if u, err := url.Parse(raw); err == nil {
			name = u.Query().Get("dn")
		}
		if name == "" {
			name = hash
		}
	default:
		u, err := url.Parse(raw)
		if err != nil {
			return job.NewJob{}, &InputError{Title: "not a web address", Detail: "the address cannot be parsed"}
		}
		if strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
			body, fname, err := s.fetchTorrentFile(ctx, raw)
			if err != nil {
				return job.NewJob{}, err
			}
			if !looksLikeTorrent(body) {
				return job.NewJob{}, &InputError{Title: "not a torrent file", Detail: "the address did not answer a .torrent file"}
			}
			src.Input, src.Torrent, display = job.DebridTorrent, body, RedactURL(raw)
			name = NameFromFilename(fname)
		} else {
			src.Input, src.Magnet, display = job.DebridLink, raw, RedactURL(raw)
			name = httpName(u)
		}
	}
	category, dir, prio, pp, err := s.options(ctx, sub, nil)
	if err != nil {
		return job.NewJob{}, err
	}
	n := strings.TrimSpace(sub.Name)
	if n == "" {
		n = cleanName(name)
	}
	jn, pw := jobName(Submission{Name: n, Password: sub.Password})
	return job.NewJob{
		Name: jn, Category: category, Password: pw, Priority: prio, Kind: job.KindDebrid,
		OutputDir: dir, PostProcess: &pp, Source: display, NZBHash: job.DebridHash(src),
		StartPaused: sub.StartPaused, ViaAPI: sub.ViaAPI, Client: sub.Client, Origin: sub.Origin,
		Debrid: &src, Route: sub.route,
	}, nil
}

// cleanName makes a name from text of the outside: no control characters, at most 200 of them.
func cleanName(n string) string {
	n = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, n)
	n = strings.TrimSpace(n)
	for len(n) > 200 {
		_, size := utf8.DecodeLastRuneInString(n)
		n = n[:len(n)-size]
	}
	if n == "" {
		return "Debrid download"
	}
	return n
}

// CategoryDebridAccount returns the debrid account a category sends its torrents to: the category's
// own, else the default category's. The default category is used for an empty or unknown name. It
// returns "" when torrents go to no account (GONZBD-317 marks search results for it).
func (s *Service) CategoryDebridAccount(ctx context.Context, category string) string {
	if s.o.Categories == nil {
		return ""
	}
	_, cat, err := s.resolveCategory(ctx, Submission{Category: category}, nil)
	if err != nil {
		return ""
	}
	id := s.categoryRoute(ctx, cat).ID
	if id == categories.DebridNone {
		return ""
	}
	return id
}
