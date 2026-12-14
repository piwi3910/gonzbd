package categories

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// TestCategoryAliases: GONZBD-187. A submitted or NZB-meta category name
// resolves to a category by exact name first, then by the first category in
// order with a matching alias; "*" and "?" are wildcards, matching ignores
// case, and a name that matches nothing does not resolve.
// Fails if an alias beats an exact name, the category order is ignored, a
// wildcard form is wrong, the Default category takes aliases, or aliases do
// not persist.
func TestCategoryAliases(t *testing.T) {
	cats := []Category{
		{Name: Default, Aliases: []string{"anything"}},
		{Name: "tv", Aliases: []string{"tv*", "5030", "5040", "Series ?"}},
		{Name: "movies", Aliases: []string{"movie*", "2???", "*film*", "tv-movies"}},
		{Name: "5030"},
	}
	for _, c := range []struct {
		names []string
		want  string // "" = does not resolve
	}{
		{[]string{"tv"}, "tv"},
		{[]string{"TV"}, "tv"},      // exact, case-insensitive
		{[]string{"TV > HD"}, "tv"}, // tv* matches the whole value
		{[]string{"tvshows"}, "tv"},
		{[]string{"TVSHOWS"}, "tv"},
		{[]string{"5030"}, "5030"}, // an exact name beats an alias of tv
		{[]string{"5040"}, "tv"},   // numeric newznab id
		{[]string{"Series 1"}, "tv"},
		{[]string{"Series 10"}, ""}, // ? is one character, not two
		{[]string{"Series "}, ""},   // ... and not none
		{[]string{"2040"}, "movies"},
		{[]string{"20400"}, ""}, // anchored at both ends
		{[]string{"The Film Noir"}, "movies"},
		{[]string{"tv-movies"}, "tv"}, // both match: tv is first in order
		{[]string{"nothing"}, ""},
		{[]string{"anything"}, ""}, // the Default category takes no aliases
		{[]string{"*"}, Default},   // the Default's own name
		{[]string{"", "  "}, ""},
		{[]string{"nothing", "5040"}, "tv"},    // the next name is tried
		{[]string{"movies", "5040"}, "movies"}, // the first name that resolves wins
	} {
		got, ok := Resolve(cats, c.names...)
		if c.want == "" {
			if ok {
				t.Errorf("Resolve(%q) = %q, want no match", c.names, got.Name)
			}
			continue
		}
		if !ok || got.Name != c.want {
			t.Errorf("Resolve(%q) = %q, %v, want %q", c.names, got.Name, ok, c.want)
		}
	}

	for _, c := range []struct {
		pattern, name string
		want          bool
	}{
		{"*", "", true}, {"*", "abc", true}, {"a*c", "abc", true}, {"a*c", "ac", true},
		{"a*c", "abd", false}, {"a?c", "ac", false}, {"a?c", "abc", true}, {"a**c", "axyc", true},
		{"*a*b*", "xxaxxbxx", true}, {"*a*b*", "xxbxxaxx", false}, {"", "", true}, {"", "a", false},
		{"é?", "éü", true}, // one character, not one byte
	} {
		if got := WildMatch(c.pattern, c.name); got != c.want {
			t.Errorf("WildMatch(%q, %q) = %v, want %v", c.pattern, c.name, got, c.want)
		}
	}

	// Aliases persist, are trimmed and de-duplicated, and are validated.
	r := open(t)
	ctx := context.Background()
	if err := r.Put(ctx, Category{Name: "tv", PostProcess: 3, Aliases: []string{" tv* ", "TV*", "5030"}}); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, "tv")
	if err != nil || !reflect.DeepEqual(got.Aliases, []string{"tv*", "5030"}) {
		t.Fatalf("stored aliases %q, %v", got.Aliases, err)
	}
	if d, _ := r.Get(ctx, ""); d.Aliases == nil {
		t.Error("the Default category has nil aliases, want an empty list")
	}
	for _, bad := range [][]string{{""}, {"a,b"}, {strings.Repeat("a", 101)}, make([]string, 51)} {
		if err := r.Put(ctx, Category{Name: "bad", Aliases: bad}); err == nil {
			t.Errorf("aliases %q were accepted", bad)
		}
	}
}
