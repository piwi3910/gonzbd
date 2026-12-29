package backup

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/settings"
)

// GONZBD-294 (TestBackupIncludesDebridRules). The routing rules for debrid are part of the settings, so
// a backup carries them in its database snapshot and a restore brings them back: the order, the
// conditions, the accounts, the lists and the wait limits.
// Fails if the rules are left out of the snapshot, come back in another order, or lose a field.
func TestBackupIncludesDebridRules(t *testing.T) {
	ctx := context.Background()
	src := openStore(t, t.TempDir())
	want := debrid.RuleSet{UncachedMaxWait: 1800, Rules: []debrid.Rule{
		{ID: "rule_aaaa", Name: "Big packs", Enabled: true, OnlyWhenCached: true, Accounts: []string{"deb_1", "deb_2"}, Routes: []string{"torrent"}, UncachedMaxWait: 600,
			Match: debrid.RuleMatch{Categories: []string{"tv"}, MinSize: 20 << 30, Indexers: []string{"geek"}, Trackers: []string{"private.example"}, Kinds: []string{debrid.RuleKindMagnet}}},
		{ID: "rule_bbbb", Name: "Small", Direct: true, Match: debrid.RuleMatch{MaxSize: 1 << 20}},
	}}
	if err := debrid.NewRules(settings.New(src)).Put(ctx, want); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "r.tar.gz")
	if _, err := WriteFile(ctx, src, out, Options{Passphrase: fakePhrase}); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), DBFile)
	if _, _, err := ExtractAll(out, db); err != nil {
		t.Fatal(err)
	}
	got, err := debrid.NewRules(settings.New(openStore(t, filepath.Dir(db)))).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.UncachedMaxWait != 1800 || len(got.Rules) != 2 || got.Rules[0].ID != "rule_aaaa" || got.Rules[1].ID != "rule_bbbb" {
		t.Fatalf("the restored rules: %+v", got)
	}
	a := got.Rules[0]
	if !a.Enabled || !a.OnlyWhenCached || len(a.Accounts) != 2 || a.Accounts[1] != "deb_2" || a.Routes[0] != "torrent" || a.UncachedMaxWait != 600 ||
		a.Match.MinSize != 20<<30 || a.Match.Categories[0] != "tv" || a.Match.Indexers[0] != "geek" || a.Match.Trackers[0] != "private.example" || a.Match.Kinds[0] != "magnet" {
		t.Errorf("rule 1 lost a field: %+v", a)
	}
	if b := got.Rules[1]; !b.Direct || b.Match.MaxSize != 1<<20 || b.Enabled {
		t.Errorf("rule 2: %+v", b)
	}
}
