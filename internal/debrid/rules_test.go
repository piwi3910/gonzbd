package debrid_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/debrid"
)

// TestDebridRuleMatch (GONZBD-294): every condition of a rule must hold, a condition that is not set is
// not tested, a size bound needs a known size, trackers match by host and subdomain, and the first
// enabled rule wins.
func TestDebridRuleMatch(t *testing.T) {
	it := debrid.Item{Category: "TV", Size: 5 << 30, Indexers: []string{"NZBgeek", "indexer.example"}, Trackers: []string{"http://tracker.private.example:80/announce?passkey=x"}, Kind: debrid.RuleKindMagnet}
	for name, c := range map[string]struct {
		m    debrid.RuleMatch
		item debrid.Item
		want bool
	}{
		"empty matches everything":    {debrid.RuleMatch{}, it, true},
		"category, any case":          {debrid.RuleMatch{Categories: []string{"movies", "tv"}}, it, true},
		"other category":              {debrid.RuleMatch{Categories: []string{"movies"}}, it, false},
		"min size":                    {debrid.RuleMatch{MinSize: 5 << 30}, it, true},
		"min size too big":            {debrid.RuleMatch{MinSize: 6 << 30}, it, false},
		"max size":                    {debrid.RuleMatch{MaxSize: 5 << 30}, it, true},
		"max size too small":          {debrid.RuleMatch{MaxSize: 1 << 30}, it, false},
		"range":                       {debrid.RuleMatch{MinSize: 1 << 30, MaxSize: 10 << 30}, it, true},
		"unknown size vs a bound":     {debrid.RuleMatch{MinSize: 1}, debrid.Item{Size: -1}, false},
		"unknown size, no bound":      {debrid.RuleMatch{Categories: []string{"x"}}, debrid.Item{Category: "x", Size: -1}, true},
		"indexer name":                {debrid.RuleMatch{Indexers: []string{"nzbgeek"}}, it, true},
		"indexer host":                {debrid.RuleMatch{Indexers: []string{"indexer.example"}}, it, true},
		"other indexer":               {debrid.RuleMatch{Indexers: []string{"geek"}}, it, false},
		"tracker host":                {debrid.RuleMatch{Trackers: []string{"tracker.private.example"}}, it, true},
		"tracker parent domain":       {debrid.RuleMatch{Trackers: []string{"private.example"}}, it, true},
		"tracker as a url":            {debrid.RuleMatch{Trackers: []string{"https://private.example/x"}}, it, true},
		"tracker is not a substring":  {debrid.RuleMatch{Trackers: []string{"ivate.example"}}, it, false},
		"kind":                        {debrid.RuleMatch{Kinds: []string{debrid.RuleKindMagnet}}, it, true},
		"other kind":                  {debrid.RuleMatch{Kinds: []string{debrid.RuleKindTorrentFile}}, it, false},
		"all conditions, one failing": {debrid.RuleMatch{Categories: []string{"tv"}, Kinds: []string{debrid.RuleKindHosterLink}}, it, false},
	} {
		if got := c.m.Matches(c.item); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	rs := debrid.RuleSet{Rules: []debrid.Rule{
		{ID: "a", Enabled: false, Match: debrid.RuleMatch{}},
		{ID: "b", Enabled: true, Match: debrid.RuleMatch{Categories: []string{"movies"}}},
		{ID: "c", Enabled: true, Match: debrid.RuleMatch{Categories: []string{"tv"}}},
		{ID: "d", Enabled: true},
	}}
	if r, pos, ok := rs.First(it); !ok || r.ID != "c" || pos != 2 {
		t.Errorf("first match: %+v at %d", r, pos)
	}
	if _, _, ok := (debrid.RuleSet{}).First(it); ok {
		t.Error("an empty set matched")
	}
}

// TestDebridRuleLists: "only when cached" makes the list debrid_cached plus the fallback, which is the
// rule's own list or the category's without its debrid steps, or else the BitTorrent client.
func TestDebridRuleLists(t *testing.T) {
	const (
		dc, tor, du, ref = debrid.StepDebridCached, debrid.StepTorrent, debrid.StepDebridUncached, debrid.StepRefuse
	)
	eq := func(a, b []debrid.Step) bool {
		return strings.Join(stepStrings(a), ",") == strings.Join(stepStrings(b), ",")
	}
	for name, c := range map[string]struct {
		rule debrid.Rule
		cat  []debrid.Step
		want []debrid.Step
	}{
		"follows the category":        {debrid.Rule{}, []debrid.Step{dc, tor}, []debrid.Step{dc, tor}},
		"own list":                    {debrid.Rule{Routes: []string{"torrent"}}, []debrid.Step{dc, du}, []debrid.Step{tor}},
		"only cached, no lists":       {debrid.Rule{OnlyWhenCached: true}, nil, []debrid.Step{dc, tor}},
		"only cached, category list":  {debrid.Rule{OnlyWhenCached: true}, []debrid.Step{dc, ref, du}, []debrid.Step{dc, ref}},
		"only cached, the rule's own": {debrid.Rule{OnlyWhenCached: true, Routes: []string{"debrid_uncached", "refuse"}}, []debrid.Step{dc, tor}, []debrid.Step{dc, ref}},
	} {
		if got, _ := c.rule.Lists(c.cat, nil); !eq(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	if _, u := (debrid.Rule{OnlyWhenCached: true}).Lists(nil, []debrid.Step{du}); len(u) != 0 {
		t.Errorf("only when cached keeps the unknown list %v: an unplaced item counts as not cached", u)
	}
}

func stepStrings(in []debrid.Step) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = string(s)
	}
	return out
}

// TestDebridRulesNormalise: invalid rules are refused with the rule and the field named, a valid set
// gets ids, and the limits hold.
func TestDebridRulesNormalise(t *testing.T) {
	bad := map[string]debrid.Rule{
		"no name":      {Enabled: true},
		"bad kind":     {Name: "x", Match: debrid.RuleMatch{Kinds: []string{"nzb"}}},
		"bad range":    {Name: "x", Match: debrid.RuleMatch{MinSize: 10, MaxSize: 5}},
		"negative":     {Name: "x", Match: debrid.RuleMatch{MinSize: -1}},
		"bad step":     {Name: "x", Routes: []string{"sometimes"}},
		"bad wait":     {Name: "x", UncachedMaxWait: -5},
		"unknown acct": {Name: "x", Accounts: []string{"deb_nope"}},
	}
	for name, r := range bad {
		_, err := debrid.RuleSet{Rules: []debrid.Rule{r}}.Normalise(func(id string) bool { return id == "deb_ok" })
		if !errors.Is(err, debrid.ErrInvalidRules) {
			t.Errorf("%s: %v", name, err)
		}
	}
	out, err := debrid.RuleSet{Rules: []debrid.Rule{
		{Name: " a ", Enabled: true, Match: debrid.RuleMatch{Kinds: []string{"MAGNET"}, Trackers: []string{" ", "x.example"}}, Accounts: []string{"deb_ok", "deb_ok"}, Direct: false},
		{Name: "b", Direct: true, Accounts: []string{"deb_ok"}, OnlyWhenCached: true},
	}}.Normalise(func(id string) bool { return id == "deb_ok" })
	if err != nil {
		t.Fatal(err)
	}
	a, b := out.Rules[0], out.Rules[1]
	if a.Name != "a" || a.ID == "" || a.ID == b.ID || a.Match.Kinds[0] != "magnet" || len(a.Match.Trackers) != 1 || len(a.Accounts) != 1 {
		t.Errorf("rule a: %+v", a)
	}
	if len(b.Accounts) != 0 || b.OnlyWhenCached {
		t.Errorf("a direct rule keeps what it ignores: %+v", b)
	}
	many := debrid.RuleSet{}
	for i := 0; i <= debrid.MaxRules; i++ {
		many.Rules = append(many.Rules, debrid.Rule{Name: "r"})
	}
	if _, err := many.Normalise(nil); !errors.Is(err, debrid.ErrInvalidRules) {
		t.Errorf("too many rules: %v", err)
	}
}

type memKV map[string]string

func (m memKV) Get(_ context.Context, k string) (string, bool, error) {
	v, ok := m[k]
	return v, ok, nil
}
func (m memKV) Set(_ context.Context, k, v string) error { m[k] = v; return nil }

// TestDebridRulesStore: the rules are kept as one settings value and read back unchanged.
func TestDebridRulesStore(t *testing.T) {
	kv := memKV{}
	st := debrid.NewRules(kv)
	got, err := st.Get(context.Background())
	if err != nil || got.Rules == nil || len(got.Rules) != 0 {
		t.Fatalf("empty: %+v %v", got, err)
	}
	want := debrid.RuleSet{UncachedMaxWait: 60, Rules: []debrid.Rule{{ID: "rule_1", Name: "x", Enabled: true, OnlyWhenCached: true,
		Match: debrid.RuleMatch{Categories: []string{"tv"}, MinSize: 5, Trackers: []string{"a.example"}}, Accounts: []string{"deb_1"}, Routes: []string{"torrent"}, UncachedMaxWait: 30}}}
	if err := st.Put(context.Background(), want); err != nil {
		t.Fatal(err)
	}
	if _, ok := kv[debrid.RulesKey]; !ok {
		t.Fatal("the rules are not in the settings")
	}
	got, err = st.Get(context.Background())
	if err != nil || got.UncachedMaxWait != 60 || len(got.Rules) != 1 || got.Rules[0].Name != "x" || got.Rules[0].Match.MinSize != 5 || got.Rules[0].Match.Trackers[0] != "a.example" || got.Rules[0].Routes[0] != "torrent" || !got.Rules[0].OnlyWhenCached {
		t.Errorf("round trip: %+v %v", got, err)
	}
}
