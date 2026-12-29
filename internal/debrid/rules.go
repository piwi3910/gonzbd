package debrid

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Routing rules (GONZBD-294). An ordered list of rules sits on top of the category settings of
// GONZBD-293 and GONZBD-295: the first enabled rule whose conditions all hold for a download supplies
// its route list (the same steps as a category's), its group of accounts, or says "direct" (no debrid
// account at all). What a rule leaves empty follows the category, then the default category: the
// category setting stays the fallback, and a download no rule matches is routed as it was before.

// The kinds of download a rule can match.
const (
	// RuleKindTorrentFile is a .torrent file or the address of one.
	RuleKindTorrentFile = "torrent_file"
	// RuleKindMagnet is a magnet link.
	RuleKindMagnet = "magnet"
	// RuleKindHosterLink is an http(s) link submitted as a web file, which a debrid account can fetch
	// from a file hoster.
	RuleKindHosterLink = "hoster_link"
)

// RuleKinds lists the kinds a rule may match.
var RuleKinds = []string{RuleKindTorrentFile, RuleKindMagnet, RuleKindHosterLink}

// Limits of a rule set, so a settings page cannot grow without bound.
const (
	MaxRules        = 100
	maxRuleValues   = 50
	maxRuleText     = 200
	maxWaitSeconds  = 30 * 24 * 3600
	maxRuleRoutes   = 8
	maxRuleAccounts = 8
)

// RuleMatch is the conditions of a rule; every condition that is set must hold. An empty list or a
// zero size is not a condition.
type RuleMatch struct {
	// Categories are category names (the category the download is filed under, after the aliases are
	// resolved); a name matches without regard to case.
	Categories []string `json:"categories"`
	// MinSize and MaxSize bound the size in bytes of what is downloaded, 0 for no bound. A download whose
	// size is not known does not match a rule that bounds the size.
	MinSize int64 `json:"min_size"`
	MaxSize int64 `json:"max_size"`
	// Indexers are names of the indexer or feed a download came from, or the host of its address.
	Indexers []string `json:"indexers"`
	// Trackers are host names; a download matches when one of its trackers is the host or a subdomain.
	Trackers []string `json:"trackers"`
	// Kinds are RuleKindTorrentFile, RuleKindMagnet or RuleKindHosterLink.
	Kinds []string `json:"kinds"`
}

// Rule is one routing rule.
type Rule struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Enabled bool      `json:"enabled"`
	Match   RuleMatch `json:"match"`
	// OnlyWhenCached makes the rule's list [debrid_cached] followed by the fallback: the service is used
	// only for what it has cached (the cache check of GONZBD-293 decides), anything else follows the
	// fallback, which is Routes without its debrid steps, or else the category's list without its debrid
	// steps, or else the BitTorrent client.
	OnlyWhenCached bool `json:"only_when_cached"`
	// Direct sends the download to no debrid account: a torrent goes to the BitTorrent client, a link is
	// downloaded as a web file. Accounts, Routes and OnlyWhenCached are ignored.
	Direct bool `json:"direct"`
	// Accounts is the group of accounts of the rule in priority order (GONZBD-295); empty follows the
	// category's group.
	Accounts []string `json:"accounts"`
	// Routes is the ordered list of steps of the rule (debrid_cached, torrent, debrid_uncached, refuse);
	// empty follows the category's list.
	Routes []string `json:"routes"`
	// UncachedMaxWait is how long, in seconds, a job sent to the service at a debrid_uncached step waits
	// for it before the job moves to the next step of its list; 0 follows the default of the rule set.
	UncachedMaxWait int `json:"uncached_max_wait"`
}

// RuleSet is the settings of the routing rules.
type RuleSet struct {
	Rules []Rule `json:"rules"`
	// UncachedMaxWait is the default wait, in seconds, at a debrid_uncached step for a rule that sets
	// none, and for a download no rule matched; 0 waits as long as the service takes.
	UncachedMaxWait int `json:"uncached_max_wait"`
}

// Item is what a rule is tested against.
type Item struct {
	// Category is the category the download is filed under.
	Category string
	// Size is the size in bytes, -1 when it is not known.
	Size int64
	// Indexers are the names the download is known by as coming from an indexer or feed, and the host of
	// its address.
	Indexers []string
	// Trackers are tracker addresses or host names.
	Trackers []string
	// Kind is one of RuleKinds.
	Kind string
}

// Matches reports whether every condition of m holds for it.
func (m RuleMatch) Matches(it Item) bool {
	if len(m.Categories) > 0 && !anyEqual(m.Categories, []string{it.Category}) {
		return false
	}
	if m.MinSize > 0 && (it.Size < 0 || it.Size < m.MinSize) {
		return false
	}
	if m.MaxSize > 0 && (it.Size < 0 || it.Size > m.MaxSize) {
		return false
	}
	if len(m.Indexers) > 0 && !anyEqual(m.Indexers, it.Indexers) {
		return false
	}
	if len(m.Trackers) > 0 && !anyHost(m.Trackers, it.Trackers) {
		return false
	}
	if len(m.Kinds) > 0 && !anyEqual(m.Kinds, []string{it.Kind}) {
		return false
	}
	return true
}

// NeedsFacts reports whether matching m needs what only the torrent itself tells: its size or its
// trackers.
func (m RuleMatch) NeedsFacts() bool {
	return m.MinSize > 0 || m.MaxSize > 0 || len(m.Trackers) > 0
}

func anyEqual(want, have []string) bool {
	for _, w := range want {
		for _, h := range have {
			if strings.EqualFold(strings.TrimSpace(w), strings.TrimSpace(h)) {
				return true
			}
		}
	}
	return false
}

// HostOf returns the lower-case host of a tracker or indexer address, or the text itself for a bare
// host name.
func HostOf(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			return strings.ToLower(u.Hostname())
		}
	}
	if i := strings.IndexAny(s, "/?"); i >= 0 {
		s = s[:i]
	}
	if h, _, ok := strings.Cut(s, ":"); ok && !strings.Contains(h, "]") {
		s = h
	}
	return strings.ToLower(strings.Trim(s, "[]"))
}

func anyHost(want, have []string) bool {
	for _, w := range want {
		wh := HostOf(w)
		if wh == "" {
			continue
		}
		for _, h := range have {
			hh := HostOf(h)
			if hh == wh || strings.HasSuffix(hh, "."+wh) {
				return true
			}
		}
	}
	return false
}

// First returns the first enabled rule that matches it, and its position.
func (rs RuleSet) First(it Item) (Rule, int, bool) {
	for i, r := range rs.Rules {
		if r.Enabled && r.Match.Matches(it) {
			return r, i, true
		}
	}
	return Rule{}, -1, false
}

// NeedsFacts reports whether an enabled rule's conditions need the torrent's size or trackers.
func (rs RuleSet) NeedsFacts() bool {
	for _, r := range rs.Rules {
		if r.Enabled && r.Match.NeedsFacts() {
			return true
		}
	}
	return false
}

// ErrInvalidRules wraps the refusal of a rule set.
var ErrInvalidRules = errors.New("debrid: invalid routing rules")

func invalidRule(i int, field, msg string) error {
	return fmt.Errorf("%w: rule %d %s: %s", ErrInvalidRules, i+1, field, msg)
}

// Normalise checks rs and returns it cleaned: values trimmed and empty ones dropped, kinds and steps
// checked, ids made for rules that have none. known says whether an account id exists (nil skips that
// check).
func (rs RuleSet) Normalise(known func(id string) bool) (RuleSet, error) {
	if len(rs.Rules) > MaxRules {
		return rs, fmt.Errorf("%w: at most %d rules", ErrInvalidRules, MaxRules)
	}
	if rs.UncachedMaxWait < 0 || rs.UncachedMaxWait > maxWaitSeconds {
		return rs, fmt.Errorf("%w: uncached_max_wait must be between 0 and %d seconds", ErrInvalidRules, maxWaitSeconds)
	}
	out := RuleSet{Rules: make([]Rule, 0, len(rs.Rules)), UncachedMaxWait: rs.UncachedMaxWait}
	seen := map[string]bool{}
	for i, r := range rs.Rules {
		r.Name = strings.TrimSpace(r.Name)
		if r.Name == "" || len(r.Name) > maxRuleText {
			return rs, invalidRule(i, "name", "a name of 1 to 200 characters is needed")
		}
		var err error
		m := &r.Match
		if m.Categories, err = cleanList(m.Categories); err != nil {
			return rs, invalidRule(i, "categories", err.Error())
		}
		if m.Indexers, err = cleanList(m.Indexers); err != nil {
			return rs, invalidRule(i, "indexers", err.Error())
		}
		if m.Trackers, err = cleanList(m.Trackers); err != nil {
			return rs, invalidRule(i, "trackers", err.Error())
		}
		if m.Kinds, err = cleanList(m.Kinds); err != nil {
			return rs, invalidRule(i, "kinds", err.Error())
		}
		for j, k := range m.Kinds {
			k = strings.ToLower(k)
			if k != RuleKindTorrentFile && k != RuleKindMagnet && k != RuleKindHosterLink {
				return rs, invalidRule(i, "kinds", "use torrent_file, magnet or hoster_link")
			}
			m.Kinds[j] = k
		}
		if m.MinSize < 0 || m.MaxSize < 0 || (m.MaxSize > 0 && m.MinSize > m.MaxSize) {
			return rs, invalidRule(i, "size", "the smallest size must not be above the largest, and neither can be negative")
		}
		if r.UncachedMaxWait < 0 || r.UncachedMaxWait > maxWaitSeconds {
			return rs, invalidRule(i, "uncached_max_wait", fmt.Sprintf("between 0 and %d seconds", maxWaitSeconds))
		}
		if len(r.Routes) > maxRuleRoutes {
			return rs, invalidRule(i, "routes", fmt.Sprintf("at most %d steps", maxRuleRoutes))
		}
		for _, st := range r.Routes {
			if !ValidStep(Step(st)) {
				return rs, invalidRule(i, "routes", "use debrid_cached, torrent, debrid_uncached or refuse")
			}
		}
		if r.Routes == nil {
			r.Routes = []string{}
		}
		if len(r.Accounts) > maxRuleAccounts {
			return rs, invalidRule(i, "accounts", fmt.Sprintf("at most %d accounts", maxRuleAccounts))
		}
		accts := make([]string, 0, len(r.Accounts))
		dup := map[string]bool{}
		for _, a := range r.Accounts {
			a = strings.TrimSpace(a)
			if a == "" || dup[a] {
				continue
			}
			if known != nil && !known(a) {
				return rs, invalidRule(i, "accounts", "unknown debrid account "+a)
			}
			dup[a] = true
			accts = append(accts, a)
		}
		r.Accounts = accts
		if r.Direct {
			r.Accounts, r.Routes, r.OnlyWhenCached = []string{}, []string{}, false
		}
		if r.ID == "" {
			var b [6]byte
			_, _ = rand.Read(b[:])
			r.ID = "rule_" + hex.EncodeToString(b[:])
		}
		if len(r.ID) > 40 || seen[r.ID] {
			return rs, invalidRule(i, "id", "must be unique and at most 40 characters")
		}
		seen[r.ID] = true
		out.Rules = append(out.Rules, r)
	}
	return out, nil
}

func cleanList(in []string) ([]string, error) {
	if len(in) > maxRuleValues {
		return nil, fmt.Errorf("at most %d values", maxRuleValues)
	}
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if len(v) > maxRuleText {
			return nil, errors.New("a value is longer than 200 characters")
		}
		out = append(out, v)
	}
	return out, nil
}

// KV is the key/value store the rules are kept in (the settings store).
type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

// RulesKey is the settings key that holds the routing rules; the settings are part of every backup.
const RulesKey = "debrid_rules"

// Rules reads and writes the routing rules.
type Rules struct{ kv KV }

// NewRules returns the rule store over kv.
func NewRules(kv KV) *Rules { return &Rules{kv: kv} }

// Get returns the rules; none are set by default.
func (r *Rules) Get(ctx context.Context) (RuleSet, error) {
	raw, ok, err := r.kv.Get(ctx, RulesKey)
	if err != nil || !ok || raw == "" {
		return RuleSet{Rules: []Rule{}}, err
	}
	var rs RuleSet
	if err := json.Unmarshal([]byte(raw), &rs); err != nil {
		return RuleSet{Rules: []Rule{}}, fmt.Errorf("debrid: read routing rules: %w", err)
	}
	if rs.Rules == nil {
		rs.Rules = []Rule{}
	}
	return rs, nil
}

// Put stores rs, which must be valid (see Normalise).
func (r *Rules) Put(ctx context.Context, rs RuleSet) error {
	b, err := json.Marshal(rs)
	if err != nil {
		return err
	}
	return r.kv.Set(ctx, RulesKey, string(b))
}

// Lists returns the route list and the list for a torrent the cache check cannot place that a download
// matched by r follows, given the lists its category (or else the default category) holds. Without
// OnlyWhenCached the rule's own list wins when it has one; with it the list is debrid_cached followed
// by the fallback, and an unplaced torrent counts as not cached.
func (r Rule) Lists(category, categoryUnknown []Step) (routes, unknown []Step) {
	routes, unknown = category, categoryUnknown
	if len(r.Routes) > 0 {
		routes = Steps(r.Routes)
	}
	if !r.OnlyWhenCached {
		return routes, unknown
	}
	fallback := make([]Step, 0, len(routes))
	for _, st := range routes {
		if st != StepDebridCached && st != StepDebridUncached {
			fallback = append(fallback, st)
		}
	}
	if len(fallback) == 0 {
		fallback = []Step{StepTorrent}
	}
	return append([]Step{StepDebridCached}, fallback...), nil
}
