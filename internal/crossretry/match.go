package crossretry

import (
	"cmp"
	"math"
	"slices"

	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/intake"
)

// SizeTolerance is how far the size of a result may be from the failed download's, as a fraction of
// the larger of the two. An NZB carries repair files and a torrent does not, so equal sizes are not
// to be expected; a release 15% off is another release.
const SizeTolerance = 0.15

// Codes of a match that failed (Reject.Code). They are stable; the interface words them.
const (
	CodeTitleMismatch = "title_mismatch"
	CodeSizeMismatch  = "size_mismatch"
	CodeSizeUnknown   = "size_unknown"
	CodeKindMismatch  = "kind_mismatch"
)

// Wanted is the failed download a result is compared with.
type Wanted struct {
	Name  string
	Bytes int64
}

// Rejection says why a result is not the release.
func Rejection(w Wanted, r indexers.Result, target string) string {
	switch {
	case r.Kind != target:
		return CodeKindMismatch
	case w.Name == "" || intake.NormalizeName(r.Title) != intake.NormalizeName(w.Name):
		return CodeTitleMismatch
	case w.Bytes <= 0 || r.Size <= 0:
		return CodeSizeUnknown
	}
	big := math.Max(float64(w.Bytes), float64(r.Size))
	if math.Abs(float64(w.Bytes-r.Size)) > SizeTolerance*big {
		return CodeSizeMismatch
	}
	return ""
}

// Match is the outcome of comparing a search's results with a failed download.
type Match struct {
	// Best is the accepted result to add; nil when none was accepted.
	Best *indexers.Result
	// Rejected counts the results turned down by code.
	Rejected map[string]int
}

// Choose accepts the results that are the release (title, size within SizeTolerance, kind) and picks
// the best: the one the most others want (seeders or grabs), then the nearest in size, then the newest.
func Choose(w Wanted, results []indexers.Result, target string) Match {
	m := Match{Rejected: map[string]int{}}
	var ok []indexers.Result
	for _, r := range results {
		if code := Rejection(w, r, target); code != "" {
			m.Rejected[code]++
			continue
		}
		ok = append(ok, r)
	}
	if len(ok) == 0 {
		return m
	}
	pop := func(r indexers.Result) int {
		if r.Popularity == nil {
			return -1
		}
		return r.Popularity.Value
	}
	dist := func(r indexers.Result) int64 { return max(w.Bytes-r.Size, r.Size-w.Bytes) }
	age := func(r indexers.Result) int64 {
		if r.AgeSeconds == nil {
			return math.MaxInt64
		}
		return *r.AgeSeconds
	}
	slices.SortStableFunc(ok, func(a, b indexers.Result) int {
		return cmp.Or(cmp.Compare(pop(b), pop(a)), cmp.Compare(dist(a), dist(b)), cmp.Compare(age(a), age(b)))
	})
	m.Best = &ok[0]
	return m
}
