package intake

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
)

// TestMatchCategory: GONZBD-137. A category's match names decide where a
// release goes, first category in the order wins, only whole words match, "*"
// is a wildcard, indexer categories count, and the default never matches.
// Fails if a part of a word matches, the order is ignored, separators are not
// read as spaces, or a malformed pattern matches everything.
func TestMatchCategory(t *testing.T) {
	cats := []categories.Category{
		{Name: categories.Default, MatchPatterns: []string{"anything"}},
		{Name: "software", MatchPatterns: []string{"iso", "DVD", "x86_64"}},
		{Name: "games", MatchPatterns: []string{"iso", "repack*"}},
		{Name: "docs", MatchPatterns: []string{"user manual", "***", " "}},
	}
	for _, c := range []struct {
		name    string
		indexer []string
		want    string
	}{
		{"Some.Distro.2024.ISO", nil, "software"},
		{"Some.Distro.2024.x86_64.nzb", nil, "software"},
		{"Fancy_Game-REPACKED-2024", nil, "games"},
		{"Fancy.Game.iso", nil, "software"}, // both match: software is first
		{"Isolated.Island", nil, ""},        // "iso" is not a whole word here
		{"Nothing.Special", nil, ""},
		{"Nothing.Special", []string{"Software > DVD"}, "software"},
		{"The.User.Manual.Vol1", nil, "docs"},
		{"the user-manual", nil, "docs"},
		{"user", nil, ""},
		{"anything", nil, ""}, // the default category never matches
	} {
		if got := MatchCategory(c.name, c.indexer, cats); got != c.want {
			t.Errorf("MatchCategory(%q, %v) = %q, want %q", c.name, c.indexer, got, c.want)
		}
	}
}
