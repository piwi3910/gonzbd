package intake

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Release is what smart duplicate detection (GONZBD-181) reads from a release
// name: which movie or episode it is, and whether it is a PROPER or REPACK.
// Quality, source and group are not part of it, so a 720p and a 1080p copy of
// the same episode are the same release.
type Release struct {
	// Key identifies the movie, episode or air date: the same key means the
	// same release. Empty when the name says neither.
	Key string
	// Detail is the key as a person reads it ("Some Show S02E05", "Dune (2021)").
	Detail string
	// Proper is true for a PROPER, REPACK, RERIP or REAL release: a corrected
	// copy of a release, which is let through once.
	Proper bool
}

var (
	reSmartEpisode = regexp.MustCompile(`\bs(\d{1,2}) ?e(\d{1,3})(?: ?e\d{1,3})*\b|\b(\d{1,2})x(\d{2,3})\b`)
	reSmartDate    = regexp.MustCompile(`\b((?:19|20)\d\d) (0[1-9]|1[0-2]) (0[1-9]|[12]\d|3[01])\b`)
	reSmartYear    = regexp.MustCompile(`\b(19\d\d|20\d\d)\b`)
	reSmartProper  = regexp.MustCompile(`\b(proper|repack|rerip|real proper|real repack)\b`)
	reTrailYear    = regexp.MustCompile(` (19\d\d|20\d\d)$`)
)

// brackets are read as spaces: "Dune (2021)" and "Dune.2021" are the same title.
var brackets = strings.NewReplacer("(", " ", ")", " ", "[", " ", "]", " ", "{", " ", "}", " ")

// ParseRelease reads a job or file name. A name that is neither a movie with a
// year nor an episode (series, season and episode, or air date) has no key and
// is never a smart duplicate of anything.
func ParseRelease(name string) Release {
	n := NormalizeName(brackets.Replace(name))
	r := Release{Proper: reSmartProper.MatchString(n)}
	if m := reSmartEpisode.FindStringSubmatchIndex(n); m != nil {
		title := strings.TrimSpace(n[:m[0]])
		title = strings.TrimSpace(reTrailYear.ReplaceAllString(title, ""))
		if title == "" {
			return r
		}
		var season, ep int
		if m[2] >= 0 {
			season, _ = strconv.Atoi(n[m[2]:m[3]])
			ep, _ = strconv.Atoi(n[m[4]:m[5]])
		} else {
			season, _ = strconv.Atoi(n[m[6]:m[7]])
			ep, _ = strconv.Atoi(n[m[8]:m[9]])
		}
		r.Key = fmt.Sprintf("tv|%s|s%02de%02d", title, season, ep)
		r.Detail = fmt.Sprintf("%s S%02dE%02d", titleCase(title), season, ep)
		return r
	}
	if m := reSmartDate.FindStringSubmatchIndex(n); m != nil {
		if title := strings.TrimSpace(n[:m[0]]); title != "" {
			y, mo, d := n[m[2]:m[3]], n[m[4]:m[5]], n[m[6]:m[7]]
			r.Key = fmt.Sprintf("tv|%s|%s-%s-%s", title, y, mo, d)
			r.Detail = fmt.Sprintf("%s %s-%s-%s", titleCase(title), y, mo, d)
			return r
		}
	}
	for _, m := range reSmartYear.FindAllStringSubmatchIndex(n, -1) {
		title := strings.TrimSpace(n[:m[0]])
		if title == "" {
			continue // the title itself is a year ("2012 2009"): look for the next one
		}
		year := n[m[2]:m[3]]
		r.Key = "movie|" + title + "|" + year
		r.Detail = titleCase(title) + " (" + year + ")"
		return r
	}
	return r
}

func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
