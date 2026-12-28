package intake

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
)

// TestCategoryAliases: GONZBD-187. A submission's category resolves by exact
// name, then by aliases in category order; failing that the NZB's category
// meta does; a name that matches nothing keeps today's behaviour (the label
// stays, with the default's options), and the Add download guess reads the
// indexer category through aliases.
// Fails if aliases are ignored for the submitted name, the NZB meta is not
// read, an exact name loses to an alias, an unknown name is rewritten, or a
// submitted name is overridden by the meta.
func TestCategoryAliases(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, nil)
	for _, c := range []categories.Category{
		{Name: "tv", Dir: "TV", Priority: 1, PostProcess: categories.PPUnpack, Aliases: []string{"tv*", "5030"}},
		{Name: "movies", Dir: "Movies", Priority: 2, PostProcess: categories.PPUnpack, Aliases: []string{"2???", "tv-special"}},
		{Name: "tvshows", Dir: "Shows", PostProcess: categories.PPUnpack},
	} {
		if err := e.cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	n := 0
	submit := func(cat, meta string) (string, int) {
		t.Helper()
		n++
		data := string(nzbXML("f.mkv", 1000, fmt.Sprintf("art%d@x", n)))
		if meta != "" {
			data = strings.Replace(data, "<file ", `<head><meta type="category">`+meta+`</meta></head><file `, 1)
		}
		ids, err := e.svc.Submit(ctx, Submission{NZB: []byte(data), Filename: fmt.Sprintf("Rel%d.nzb", n), Category: cat})
		if err != nil {
			t.Fatal(err)
		}
		j, err := e.jobs.Get(ctx, ids[0])
		if err != nil {
			t.Fatal(err)
		}
		return j.Category, j.Priority
	}
	for _, c := range []struct {
		cat, meta string
		want      string
		prio      int
	}{
		{"tv", "", "tv", 1},
		{"TV", "", "tv", 1},           // exact, any case
		{"tvhd", "", "tv", 1},         // alias tv*
		{"5030", "", "tv", 1},         // newznab id alias
		{"tvshows", "", "tvshows", 0}, // an exact name beats the alias tv* of an earlier category
		{"2040", "", "movies", 2},     // ???
		{"tv-special", "", "tv", 1},   // tv* is first in order, before movies' alias
		{"", "5030", "tv", 1},         // the NZB's category meta
		{"", "TV > HD", "tv", 1},      // tv* matches the whole meta value
		{"", "Games", "", 0},          // meta that matches nothing: default
		{"nothing", "5030", "tv", 1},  // the meta is tried when the submitted name matches nothing
		{"movies", "5030", "movies", 2},
		{"nothing", "", "nothing", 0}, // no match keeps the label, default options
		{"", "", "", 0},               // nothing at all: default
	} {
		got, prio := submit(c.cat, c.meta)
		if got != c.want || prio != c.prio {
			t.Errorf("category %q, meta %q: job in %q priority %d, want %q priority %d", c.cat, c.meta, got, prio, c.want, c.prio)
		}
	}

	// The Add download guess resolves the indexer category through aliases.
	if g := e.svc.GuessFor(ctx, "Some.Release", []string{"5030"}); g != "tv" {
		t.Errorf("GuessFor with indexer category 5030 = %q, want tv", g)
	}
	if g := e.svc.GuessFor(ctx, "Some.Release", []string{"Other"}); g != "" {
		t.Errorf("GuessFor with an unknown indexer category = %q, want none", g)
	}
}
