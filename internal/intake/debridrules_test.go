package intake

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// ruleEnv is a cacheEnv with a second account and the routing rules wired in.
type ruleEnv struct {
	*cacheEnv
	second debrid.Account
	rules  *debrid.Rules
	down   bool
}

func newRuleEnv(t *testing.T, svc debrid.Service) *ruleEnv {
	t.Helper()
	re := &ruleEnv{cacheEnv: newCacheEnv(t, svc, true)}
	var err error
	if re.second, err = re.svc.o.DebridAccounts.Create(context.Background(), debrid.Account{Name: "second", Service: svc, Token: debridtest.Token}); err != nil {
		t.Fatal(err)
	}
	re.rules = debrid.NewRules(settings.New(re.st))
	re.svc.o.DebridRules = re.rules
	re.svc.o.TorrentPathDown = func() (string, bool) { return "the VPN is down", re.down }
	return re
}

func (re *ruleEnv) put(t *testing.T, rs debrid.RuleSet) {
	t.Helper()
	rs, err := rs.Normalise(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := re.rules.Put(context.Background(), rs); err != nil {
		t.Fatal(err)
	}
}

// send submits a download as the qBittorrent API does and returns the job and its route.
func (re *ruleEnv) send(t *testing.T, sub Submission) (job.Job, job.Route) {
	t.Helper()
	sub.AllowDuplicate = true
	if sub.Kind == "" {
		sub.Kind = SubmitTorrent
	}
	ids, err := re.svc.Submit(context.Background(), sub)
	if err != nil {
		t.Fatal(err)
	}
	j, err := re.jobs.Get(context.Background(), ids[0])
	if err != nil {
		t.Fatal(err)
	}
	rt, _, _ := re.jobs.Route(context.Background(), j.ID)
	return j, rt
}

func (re *ruleEnv) account(j job.Job) string {
	src, err := re.jobs.DebridSource(context.Background(), j.ID)
	if err != nil {
		return ""
	}
	return src.AccountID
}

func magnetWith(hash, extra string) string { return "magnet:?xt=urn:btih:" + hash + "&dn=Show" + extra }

// TestDebridRoutingRules (GONZBD-294): the rules match on the category, a size range, the indexer, a
// tracker and the kind of download; the first matching rule wins; a download that matches none follows
// its category's account, or none; the job records the rule that picked its route.
// Fails if a field is not matched (or matches too much), a later rule beats an earlier one, a download
// no rule matches does not follow the category, a disabled rule still applies, or the rule is not
// recorded with the job.
func TestDebridRoutingRules(t *testing.T) {
	re := newRuleEnv(t, debrid.TorBox)
	ctx := context.Background()
	second := []string{re.second.ID}
	// The category sends everything to the first account, with no question asked.
	re.category(t, "", "")
	re.put(t, debrid.RuleSet{Rules: []debrid.Rule{
		{Name: "off", Enabled: false, Match: debrid.RuleMatch{Categories: []string{"tv"}}, Accounts: second},
		{Name: "movies", Enabled: true, Match: debrid.RuleMatch{Categories: []string{"MOVIES"}}, Accounts: second},
		{Name: "big", Enabled: true, Match: debrid.RuleMatch{MinSize: 10 << 30}, Accounts: second},
		{Name: "small", Enabled: true, Match: debrid.RuleMatch{MaxSize: 1 << 20}, Direct: true},
		{Name: "indexer", Enabled: true, Match: debrid.RuleMatch{Indexers: []string{"NZBgeek"}}, Direct: true},
		{Name: "tracker", Enabled: true, Match: debrid.RuleMatch{Trackers: []string{"private.example"}}, Accounts: second},
		{Name: "file", Enabled: true, Match: debrid.RuleMatch{Kinds: []string{debrid.RuleKindTorrentFile}}, Direct: true},
		{Name: "shadowed", Enabled: true, Match: debrid.RuleMatch{Categories: []string{"movies"}}, Direct: true},
	}})
	if err := re.cats.Put(ctx, categories.Category{Name: "movies", Dir: "movies", PostProcess: 3}); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		sub      Submission
		rule     string // the rule recorded, "" for none
		account  string // the debrid account, "" for a BitTorrent job
		wantKind job.Kind
	}{
		"no rule matches":          {Submission{URL: magnetWith(strings.Repeat("1", 40), ""), Category: "tv"}, "", re.acct.ID, job.KindDebrid},
		"a disabled rule is inert": {Submission{URL: magnetWith(strings.Repeat("2", 40), "&xl=100000000"), Category: "tv"}, "", re.acct.ID, job.KindDebrid},
		"category":                 {Submission{URL: magnetWith(strings.Repeat("3", 40), "&xl=100000000"), Category: "movies"}, "movies", re.second.ID, job.KindDebrid},
		"first match wins":         {Submission{URL: magnetWith(strings.Repeat("4", 40), "&xl=100000000"), Category: "Movies"}, "movies", re.second.ID, job.KindDebrid},
		"size at least":            {Submission{URL: magnetWith(strings.Repeat("5", 40), "&xl=11811160064"), Category: "tv"}, "big", re.second.ID, job.KindDebrid},
		"size below the minimum":   {Submission{URL: magnetWith(strings.Repeat("6", 40), "&xl=9663676416"), Category: "tv"}, "", re.acct.ID, job.KindDebrid},
		"size at most":             {Submission{URL: magnetWith(strings.Repeat("7", 40), "&xl=500000"), Category: "tv"}, "small", "", job.KindTorrent},
		"unknown size is no match": {Submission{URL: magnetWith(strings.Repeat("8", 40), ""), Category: "tv"}, "", re.acct.ID, job.KindDebrid},
		"size from the indexer":    {Submission{URL: magnetWith(strings.Repeat("9", 40), ""), Category: "tv", Size: 20 << 30}, "big", re.second.ID, job.KindDebrid},
		"indexer":                  {Submission{URL: magnetWith(strings.Repeat("a", 40), ""), Category: "tv", Indexer: "nzbgeek"}, "indexer", "", job.KindTorrent},
		"other indexer":            {Submission{URL: magnetWith(strings.Repeat("b", 40), ""), Category: "tv", Indexer: "other"}, "", re.acct.ID, job.KindDebrid},
		"tracker, subdomain":       {Submission{URL: magnetWith(strings.Repeat("c", 40), "&tr=http%3A%2F%2Ftracker.private.example%3A80%2Fannounce%3Fpasskey%3DSECRET"), Category: "tv"}, "tracker", re.second.ID, job.KindDebrid},
		"other tracker":            {Submission{URL: magnetWith(strings.Repeat("d", 40), "&tr=http%3A%2F%2Fprivate.example.org%2Fannounce"), Category: "tv"}, "", re.acct.ID, job.KindDebrid},
	} {
		t.Run(name, func(t *testing.T) {
			j, rt := re.send(t, c.sub)
			if j.Kind != c.wantKind || re.account(j) != c.account || rt.RuleName != c.rule {
				t.Errorf("kind %s account %q rule %q (id %q), want %s %q %q", j.Kind, re.account(j), rt.RuleName, rt.RuleID, c.wantKind, c.account, c.rule)
			}
			if c.rule != "" && (rt.RuleID == "" || !strings.Contains(rt.Reason, c.rule)) {
				t.Errorf("the route does not say which rule picked it: %+v", rt)
			}
			if strings.Contains(rt.Reason, "SECRET") {
				t.Errorf("the reason carries a passkey: %q", rt.Reason)
			}
		})
	}

	// A .torrent file matches the kind, and its size and trackers come from the file.
	ti := []byte("d8:announce31:http://tracker.private.example/4:infod6:lengthi5000000e4:name1:x12:piece lengthi16384e6:pieces20:aaaaaaaaaaaaaaaaaaaaee")
	j, rt := re.send(t, Submission{NZB: ti, Filename: "x.torrent", Category: "tv"})
	if rt.RuleName != "tracker" || re.account(j) != re.second.ID {
		t.Errorf("a .torrent file: kind %s account %q route %+v", j.Kind, re.account(j), rt)
	}

	// A category with no account and no rule match: the torrent goes to the BitTorrent client.
	if err := re.cats.Put(ctx, categories.Category{Name: "tv", Dir: "tv", PostProcess: 3, DebridAccount: categories.DebridNone}); err != nil {
		t.Fatal(err)
	}
	j, rt = re.send(t, Submission{URL: magnetWith(strings.Repeat("e", 40), ""), Category: "tv"})
	if j.Kind != job.KindTorrent || rt.RuleName != "" {
		t.Errorf("no account and no rule: kind %s route %+v", j.Kind, rt)
	}
	// ... but a rule can still give it one.
	j, rt = re.send(t, Submission{URL: magnetWith(strings.Repeat("f", 40), "&xl=11811160064"), Category: "tv"})
	if j.Kind != job.KindDebrid || re.account(j) != re.second.ID || rt.RuleName != "big" {
		t.Errorf("a rule gives an account to a category that has none: kind %s route %+v", j.Kind, rt)
	}

	// A link to a hoster goes to debrid only when a rule says so.
	re.put(t, debrid.RuleSet{Rules: []debrid.Rule{{Name: "hosters", Enabled: true, Match: debrid.RuleMatch{Kinds: []string{debrid.RuleKindHosterLink}}, Accounts: second}}})
	j, rt = re.send(t, Submission{URL: "https://hoster.example/f/1", Kind: SubmitHTTP, Category: "tv"})
	src, err := re.jobs.DebridSource(ctx, j.ID)
	if err != nil || j.Kind != job.KindDebrid || src.Input != job.DebridLink || src.AccountID != re.second.ID || rt.RuleName != "hosters" || rt.Code != debrid.ReasonRuleSent {
		t.Errorf("a hoster link: kind %s %+v %v route %+v", j.Kind, src, err, rt)
	}
	re.put(t, debrid.RuleSet{})
	j, _ = re.send(t, Submission{URL: "https://hoster.example/f/1", Kind: SubmitHTTP, Category: "tv"})
	if j.Kind != job.KindHTTP {
		t.Errorf("a link no rule matches is a web file, got %s", j.Kind)
	}
}

// TestDebridRuleOnlyWhenCached (GONZBD-294): a rule with "only when cached" uses the cache check of
// GONZBD-293 (one request) and sends the download to the service only when the service has it; anything
// else follows the fallback (here the BitTorrent client), including a download the check cannot place.
// Fails if the rule skips the check, sends an uncached download to the service, asks twice, or does not
// record the rule and the cache answer.
func TestDebridRuleOnlyWhenCached(t *testing.T) {
	for _, svc := range []debrid.Service{debrid.Premiumize, debrid.TorBox} {
		t.Run(string(svc), func(t *testing.T) {
			re := newRuleEnv(t, svc)
			// The category would send an uncached torrent to the service anyway.
			re.category(t, "debrid", "")
			re.put(t, debrid.RuleSet{Rules: []debrid.Rule{{Name: "cached only", Enabled: true, OnlyWhenCached: true,
				Match: debrid.RuleMatch{Categories: []string{"tv"}}, Accounts: []string{re.second.ID}}}})
			ce := re.cacheEnv
			j, rt := re.send(t, Submission{URL: cacheMagnet(hashCached), Category: "tv"})
			if j.Kind != job.KindDebrid || re.account(j) != re.second.ID || rt.Cache != "cached" || rt.RuleName != "cached only" || ce.checks() != 1 {
				t.Errorf("cached: kind %s account %q route %+v, %d checks", j.Kind, re.account(j), rt, ce.checks())
			}
			j, rt = re.send(t, Submission{URL: cacheMagnet(hashUncached), Category: "tv"})
			if j.Kind != job.KindTorrent || rt.Route != "torrent" || rt.Cache != "not_cached" || rt.RuleName != "cached only" || ce.checks() != 2 {
				t.Errorf("not cached: kind %s route %+v, %d checks", j.Kind, rt, ce.checks())
			}
			ce.fake.SetCacheFail(true)
			j, rt = re.send(t, Submission{URL: cacheMagnet(hashCached), Category: "tv"})
			if j.Kind != job.KindTorrent || rt.Cache != "unknown" {
				t.Errorf("unplaced: kind %s route %+v", j.Kind, rt)
			}
			// The rule's own fallback: refuse.
			ce.fake.SetCacheFail(false)
			re.put(t, debrid.RuleSet{Rules: []debrid.Rule{{Name: "strict", Enabled: true, OnlyWhenCached: true, Routes: []string{"refuse"}, Match: debrid.RuleMatch{Categories: []string{"tv"}}}}})
			if _, err := re.svc.Submit(context.Background(), Submission{URL: cacheMagnet(hashUncached), Category: "tv", Kind: SubmitTorrent, AllowDuplicate: true}); err == nil || !strings.Contains(err.Error(), "refused") {
				t.Errorf("an uncached torrent under a strict rule: %v", err)
			}
		})
	}
}

// TestTorrentStepSkippedWhileKillSwitchDown (GONZBD-294): while the torrent network path is down (the
// kill switch holds torrents back) the torrent step of a route list is skipped, the next step is tried
// and the reason is recorded; with the path up the same list takes the torrent step. A cached torrent
// is not affected, and a list with no step after it that takes the torrent (or an explicit refuse)
// refuses it with the reason, as an unavailable BitTorrent client does (torrent_unavailable).
// Fails if the list sends the torrent to the client while its path is down, loses the torrent, or does
// not say why the step was skipped.
func TestTorrentStepSkippedWhileKillSwitchDown(t *testing.T) {
	re := newRuleEnv(t, debrid.TorBox)
	ctx := context.Background()
	put := func(routes ...string) {
		if err := re.cats.Put(ctx, categories.Category{Name: "tv", Dir: "tv", PostProcess: 3, DebridAccount: re.acct.ID, DebridRoutes: routes}); err != nil {
			t.Fatal(err)
		}
	}
	put("debrid_cached", "torrent", "debrid_uncached")
	j, rt := re.send(t, Submission{URL: cacheMagnet(hashUncached), Category: "tv"})
	if j.Kind != job.KindTorrent || rt.Code != debrid.ReasonNotCached {
		t.Fatalf("path up: kind %s route %+v", j.Kind, rt)
	}
	re.down = true
	j, rt = re.send(t, Submission{URL: cacheMagnet(hashUncached), Category: "tv"})
	if j.Kind != job.KindDebrid || rt.Route != "debrid" || rt.Code != debrid.ReasonTorrentPathDown || rt.Cache != "not_cached" || !strings.Contains(rt.Reason, "path is down") {
		t.Errorf("path down, a later step takes it: kind %s route %+v", j.Kind, rt)
	}
	j, rt = re.send(t, Submission{URL: cacheMagnet(hashCached), Category: "tv"})
	if j.Kind != job.KindDebrid || rt.Code != debrid.ReasonCached {
		t.Errorf("path down, cached: kind %s route %+v", j.Kind, rt)
	}
	put("debrid_cached", "torrent")
	_, err := re.svc.Submit(ctx, Submission{URL: cacheMagnet(hashUncached), Category: "tv", Kind: SubmitTorrent, AllowDuplicate: true})
	var in *InputError
	if !errors.As(err, &in) || in.Code != CodeDebridRefused || !strings.Contains(in.Detail, "path is down") {
		t.Errorf("path down, nothing after the torrent step is refused with the reason: %v", err)
	}
	put("torrent", "refuse", "debrid_uncached")
	if _, err = re.svc.Submit(ctx, Submission{URL: cacheMagnet(hashUncached), Category: "tv", Kind: SubmitTorrent, AllowDuplicate: true}); !errors.As(err, &in) || in.Code != CodeDebridRefused {
		t.Errorf("path down, an explicit refuse after the torrent step: %v", err)
	}
	// A rule's list behaves the same.
	re.put(t, debrid.RuleSet{Rules: []debrid.Rule{{Name: "vpn", Enabled: true, Routes: []string{"torrent", "debrid_uncached"}}}})
	j, rt = re.send(t, Submission{URL: cacheMagnet(hashUncached), Category: "tv"})
	if j.Kind != job.KindDebrid || rt.Code != debrid.ReasonTorrentPathDown || rt.RuleName != "vpn" {
		t.Errorf("a rule's list with the path down: kind %s route %+v", j.Kind, rt)
	}
	re.down = false
	j, rt = re.send(t, Submission{URL: cacheMagnet(hashUncached), Category: "tv"})
	if j.Kind != job.KindTorrent || rt.RuleName != "vpn" {
		t.Errorf("a rule's list with the path up: kind %s route %+v", j.Kind, rt)
	}
}

// TestDebridRuleUncachedWait: a job sent to the service at a debrid_uncached step carries the wait limit
// of its rule (else the default of the rules) and the steps that follow, so the engine can move it on.
func TestDebridRuleUncachedWait(t *testing.T) {
	re := newRuleEnv(t, debrid.TorBox)
	re.category(t, "debrid", "")
	re.put(t, debrid.RuleSet{UncachedMaxWait: 600, Rules: []debrid.Rule{
		{Name: "slow", Enabled: true, Match: debrid.RuleMatch{Indexers: []string{"slow"}}, Routes: []string{"debrid_cached", "debrid_uncached", "torrent"}, UncachedMaxWait: 90},
	}})
	j, _ := re.send(t, Submission{URL: cacheMagnet(hashUncached), Category: "tv", Indexer: "slow"})
	src, _ := re.jobs.DebridSource(context.Background(), j.ID)
	if src.UncachedWait != 90 || len(src.After) != 1 || src.After[0] != "torrent" {
		t.Errorf("rule wait: %+v", src)
	}
	j, _ = re.send(t, Submission{URL: cacheMagnet(hashUncached), Category: "tv"})
	src, _ = re.jobs.DebridSource(context.Background(), j.ID)
	if src.UncachedWait != 600 {
		t.Errorf("default wait: %+v", src)
	}
}

// TestDebridRulesSample: the sample test of the settings screen says which rule matches, what the lists
// are and where the download goes for every answer of the cache check, without a request to the service.
func TestDebridRulesSample(t *testing.T) {
	re := newRuleEnv(t, debrid.TorBox)
	re.category(t, "debrid", "")
	rs := debrid.RuleSet{Rules: []debrid.Rule{{Name: "cached only", Enabled: true, OnlyWhenCached: true, Match: debrid.RuleMatch{MinSize: 1 << 30}, Accounts: []string{re.second.ID}}}}
	res, err := re.svc.TestDebridRules(context.Background(), RuleSample{Category: "tv", Size: 2 << 30, Kind: debrid.RuleKindMagnet}, &rs)
	if err != nil {
		t.Fatal(err)
	}
	if res.Rule == nil || res.Rule.Name != "cached only" || res.Position != 0 || res.Source != "rule" || len(res.Accounts) != 1 || res.Accounts[0] != re.second.ID || len(res.Outcomes) != 3 {
		t.Fatalf("%+v", res)
	}
	got := map[string]string{}
	for _, o := range res.Outcomes {
		got[o.Cache] = o.Route
	}
	if got["cached"] != "debrid" || got["not_cached"] != "torrent" || got["unknown"] != "torrent" {
		t.Errorf("outcomes %v", got)
	}
	res, _ = re.svc.TestDebridRules(context.Background(), RuleSample{Category: "tv", Size: 5, Kind: debrid.RuleKindMagnet}, &rs)
	if res.Rule != nil || res.Source != "category" || res.Position != -1 {
		t.Errorf("no match: %+v", res)
	}
	if n := len(re.fake.CallList()); n != 0 {
		t.Errorf("the sample test made %d requests", n)
	}
}
