package engine

import (
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/nzb"
)

// TestLayoutNamesNeverCollide: two files of one job never get the same
// on-disk name, also when a repeat's prefixed name or a different spelling of
// the case is taken, and the result depends only on the NZB's order.
// Fails if: two files share a name (the second overwrites the first).
func TestLayoutNamesNeverCollide(t *testing.T) {
	mk := func(name string) nzb.File {
		return nzb.File{Filename: name, Segments: []nzb.Segment{{Number: 1, Bytes: 1, MessageID: name}}}
	}
	doc := &nzb.NZB{Files: []nzb.File{mk("a.r00"), mk("a.r00"), mk("2.a.r00"), mk("A.R00"), mk("a.r00"), mk("b.nfo")}}
	var first []string
	for range 2 {
		seen := map[string]bool{}
		var names []string
		for _, lf := range Layout([]*nzb.NZB{doc}) {
			k := strings.ToLower(lf.Name)
			if seen[k] {
				t.Fatalf("name %q used twice in %v", lf.Name, names)
			}
			seen[k] = true
			names = append(names, lf.Name)
		}
		if len(names) != 6 {
			t.Fatalf("%d files, want 6: %v", len(names), names)
		}
		if first == nil {
			first = names
		} else if strings.Join(first, "|") != strings.Join(names, "|") {
			t.Fatalf("not deterministic: %v vs %v", first, names)
		}
	}
}
