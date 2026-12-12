package intake

import (
	"regexp"
	"strings"

	"github.com/piwi3910/gonzbd/internal/categories"
)

// patternRegexp turns a category match name into an expression over a
// normalised release name (see NormalizeName) padded with one space on each
// side: the name's words must appear whole and in order, "*" stands for any
// run of non-space characters. It returns nil for a pattern with no words.
func patternRegexp(pattern string) *regexp.Regexp {
	// NormalizeName turns the separators of release names into spaces and
	// lower-cases; "*" survives it.
	norm := NormalizeName(pattern)
	if strings.Trim(norm, "* ") == "" {
		return nil // no words, or only wildcards, which would match everything
	}
	words := strings.Fields(norm)
	parts := make([]string, len(words))
	for i, w := range words {
		segs := strings.Split(w, "*")
		for j, s := range segs {
			segs[j] = regexp.QuoteMeta(s)
		}
		parts[i] = strings.Join(segs, `\S*`)
	}
	re, err := regexp.Compile(`(?:^| )` + strings.Join(parts, " ") + `(?: |$)`)
	if err != nil {
		return nil
	}
	return re
}

// MatchCategory returns the first category, in the order they are given
// (their display and precedence order), one of whose match names occurs in
// the release name or in an indexer category; "" when none does. The Default
// category never matches.
func MatchCategory(name string, indexer []string, cats []categories.Category) string {
	hays := make([]string, 0, len(indexer)+1)
	for _, h := range append(append([]string{}, indexer...), name) {
		h = strings.NewReplacer(">", " ", "/", " ", ":", " ").Replace(h)
		if n := NormalizeName(h); n != "" {
			hays = append(hays, n)
		}
	}
	for _, c := range cats {
		if c.Name == categories.Default {
			continue
		}
		for _, p := range c.MatchPatterns {
			re := patternRegexp(p)
			if re == nil {
				continue
			}
			for _, h := range hays {
				if re.MatchString(h) {
					return c.Name
				}
			}
		}
	}
	return ""
}
