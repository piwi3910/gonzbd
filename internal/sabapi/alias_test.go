package sabapi

import (
	"context"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
)

// TestCategoryAliases: GONZBD-187. The cat parameter of addfile and addurl
// resolves through category aliases (case-insensitive, "*" and "?"), an exact
// name beats an alias, and the NZB's category meta is used when cat matches
// nothing.
// Fails if cat is looked up by name only, or an alias wins over an exact name.
func TestCategoryAliases(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	for _, c := range []categories.Category{
		{Name: "tv", Dir: "tv", PostProcess: 3, Aliases: []string{"tv*", "5030"}},
		{Name: "movies", Dir: "movies", Priority: 2, PostProcess: 2, Aliases: []string{"20??"}},
	} {
		if err := h.cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	withMeta := strings.Replace(testNZB, "<file ", `<head><meta type="category">5030</meta></head><file `, 1)
	h.fetched["https://nzb.example/a"] = []byte(testNZB)
	for _, tc := range []struct {
		name, cat, body, want string
		url                   bool
	}{
		{"addfile alias", "TV-HD", testNZB, "tv", false},
		{"addfile id", "5030", testNZB, "tv", false},
		{"addfile question mark", "2040", testNZB, "movies", false},
		{"addfile exact", "movies", testNZB, "movies", false},
		{"addfile meta", "nope", withMeta, "tv", false},
		{"addfile no match", "nope", testNZB, "", false},
		{"addurl alias", "tvshows", testNZB, "tv", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			if tc.url {
				raw = h.call(vals("mode", "addurl", "name", "https://nzb.example/a", "cat", tc.cat, "nzbname", tc.name))
			} else {
				raw = h.upload("name", "Show.nzb", tc.body, vals("cat", tc.cat, "nzbname", tc.name))
			}
			got := decode[addResp](t, raw)
			if !got.Status || len(got.IDs) != 1 {
				t.Fatalf("response %+v", got)
			}
			j, err := h.jobs.Get(ctx, jobID(got.IDs[0]))
			if err != nil || j.Category != tc.want {
				t.Fatalf("job category %q, %v, want %q", j.Category, err, tc.want)
			}
		})
	}
}
