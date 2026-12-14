package intake

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Kinds of release ParseName tells apart. They are the types a sorter can be
// limited to (GONZBD-191).
const (
	KindTV      = "tv"      // an episode, or a whole season ("Show S01")
	KindDate    = "date"    // an episode named by its air date
	KindMovie   = "movie"   // a title with a year or a quality tag
	KindUnknown = "unknown" // neither
)

// Parsed is what ParseName reads from a job or file name: the details a sorter
// puts into a path. Unlike Release it keeps the title as written, so a sorted
// folder is called "Some Show" and not "some show".
type Parsed struct {
	Kind string
	// Title is the show or movie title as written, separators read as spaces;
	// empty when the name has none.
	Title string
	// Season is 0 when the name gives none; Episodes is empty for a season pack
	// and holds several numbers for "S01E01E02" and "S01E01-03".
	Season   int
	Episodes []int
	// SeasonPack says the name is a whole season or several episodes of one season.
	SeasonPack bool
	// Year is 0 when the name has none; Month and Day are set for Kind date.
	Year, Month, Day int
	// EpisodeTitle is the words between the episode and the quality tags.
	EpisodeTitle string
	// Resolution is "2160p", "1080p", "720p"... or "".
	Resolution string
	// Proper is true for a PROPER, REPACK, RERIP or REAL release.
	Proper bool
}

// The patterns share their shape with the smart duplicate ones above (SxxEyy, NxNN, a date,
// a year); they run on the name with its case kept.
var (
	rnEpisode  = regexp.MustCompile(`(?i)\bs(\d{1,2}) ?e(\d{1,3})|\b(\d{1,2})x(\d{2,3})\b`)
	rnMoreEp   = regexp.MustCompile(`(?i)^(?:[ -]?e(\d{1,3})|-(\d{1,3}))\b`)
	rnSeason   = regexp.MustCompile(`(?i)\bs(\d{1,2})\b|\bseason ?(\d{1,2})\b`)
	rnDateY    = regexp.MustCompile(`\b((?:19|20)\d\d)[ -](0[1-9]|1[0-2])[ -](0[1-9]|[12]\d|3[01])\b`)
	rnDateD    = regexp.MustCompile(`\b(0[1-9]|[12]\d|3[01]) (0[1-9]|1[0-2]) ((?:19|20)\d\d)\b`)
	rnYear     = regexp.MustCompile(`\b(19\d\d|20\d\d)\b`)
	rnTrailYr  = regexp.MustCompile(`[ -]+\(?((?:19|20)\d\d)\)?$`)
	rnQuality  = regexp.MustCompile(`(?i)\b(2160p|1440p|1080[pi]|720p|576p|540p|480p|4k|uhd|hdtv|pdtv|dsr|web ?dl|webrip|web|blu ?ray|bdrip|brrip|dvdrip|dvd|hdrip|remux|x ?26[45]|h ?26[45]|hevc|avc|xvid|divx|amzn|nf|dsnp|hmax|atvp)\b`)
	rnResol    = regexp.MustCompile(`(?i)\b(2160p|1440p|1080[pi]|720p|576p|540p|480p|4k|uhd)\b`)
	rnProper   = regexp.MustCompile(`(?i)\b(proper|repack|rerip|real)\b`)
	rnSpaces   = regexp.MustCompile(`\s+`)
	rnNameJunk = strings.NewReplacer("(", " ", ")", " ", "[", " ", "]", " ", "{", " ", "}", " ", ".", " ", "_", " ", "+", " ")
)

// ParseName reads a job or file name for a sorter: the title, season and
// episode numbers or the air date, the year, the episode title and the
// resolution. It tells an episode, a dated episode, a movie and anything else
// apart the way ParseRelease does, so both agree on what a name is.
func ParseName(name string) Parsed {
	n, _ := job.SplitNamePassword(strings.TrimSpace(name))
	n = NameFromFilename(n)
	if n == "untitled" {
		return Parsed{Kind: KindUnknown}
	}
	n = strings.TrimSpace(rnSpaces.ReplaceAllString(rnNameJunk.Replace(n), " "))
	p := Parsed{Kind: KindUnknown, Proper: rnProper.MatchString(n)}
	if m := rnResol.FindString(n); m != "" {
		p.Resolution = strings.ToLower(m)
		if p.Resolution == "4k" || p.Resolution == "uhd" {
			p.Resolution = "2160p"
		}
	}
	if m := rnEpisode.FindStringSubmatchIndex(n); m != nil {
		if title := cleanTitle(n[:m[0]]); title != "" {
			var season, ep int
			if m[2] >= 0 {
				season, _ = strconv.Atoi(n[m[2]:m[3]])
				ep, _ = strconv.Atoi(n[m[4]:m[5]])
			} else {
				season, _ = strconv.Atoi(n[m[6]:m[7]])
				ep, _ = strconv.Atoi(n[m[8]:m[9]])
			}
			p.Kind, p.Season, p.Episodes = KindTV, season, []int{ep}
			rest := n[m[1]:]
			p.Episodes, rest = moreEpisodes(p.Episodes, rest)
			p.SeasonPack = len(p.Episodes) > 1
			p.Title, p.Year = splitTrailingYear(title)
			if p.Year == 0 {
				p.Year = firstYear(rest)
			}
			p.EpisodeTitle = episodeTitle(rest)
			return p
		}
	}
	for _, re := range []*regexp.Regexp{rnDateY, rnDateD} {
		m := re.FindStringSubmatchIndex(n)
		if m == nil {
			continue
		}
		title := cleanTitle(n[:m[0]])
		if title == "" {
			continue
		}
		g := func(i int) int { v, _ := strconv.Atoi(n[m[2*i]:m[2*i+1]]); return v }
		p.Kind, p.Title = KindDate, title
		if re == rnDateY {
			p.Year, p.Month, p.Day = g(1), g(2), g(3)
		} else {
			p.Day, p.Month, p.Year = g(1), g(2), g(3)
		}
		p.EpisodeTitle = episodeTitle(n[m[1]:])
		return p
	}
	if m := rnSeason.FindStringSubmatchIndex(n); m != nil {
		if title := cleanTitle(n[:m[0]]); title != "" {
			s := ""
			if m[2] >= 0 {
				s = n[m[2]:m[3]]
			} else {
				s = n[m[4]:m[5]]
			}
			p.Kind, p.SeasonPack = KindTV, true
			p.Season, _ = strconv.Atoi(s)
			p.Title, p.Year = splitTrailingYear(title)
			if p.Year == 0 {
				p.Year = firstYear(n[m[1]:])
			}
			return p
		}
	}
	for _, m := range rnYear.FindAllStringSubmatchIndex(n, -1) {
		title := cleanTitle(n[:m[0]])
		if title == "" {
			continue // the title itself is a year ("2012 2009"): look for the next one
		}
		p.Kind, p.Title = KindMovie, title
		p.Year, _ = strconv.Atoi(n[m[2]:m[3]])
		return p
	}
	if m := rnQuality.FindStringIndex(n); m != nil {
		if title := cleanTitle(n[:m[0]]); title != "" {
			p.Kind, p.Title = KindMovie, title
		}
	}
	return p
}

// EpisodesIn reads the episode numbers out of a file name ("Show.S01E02.mkv", "1x03",
// "S01E01-E03"); it needs no title. It returns nil when the name has no episode.
func EpisodesIn(name string) []int {
	n := strings.TrimSpace(rnSpaces.ReplaceAllString(rnNameJunk.Replace(name), " "))
	m := rnEpisode.FindStringSubmatchIndex(n)
	if m == nil {
		return nil
	}
	var ep int
	if m[2] >= 0 {
		ep, _ = strconv.Atoi(n[m[4]:m[5]])
	} else {
		ep, _ = strconv.Atoi(n[m[8]:m[9]])
	}
	eps, _ := moreEpisodes([]int{ep}, n[m[1]:])
	return eps
}

// moreEpisodes reads the episodes that follow the first one ("E02", "-E03", "-03") and
// expands a range ("E01-E03" is 1, 2, 3).
func moreEpisodes(eps []int, rest string) ([]int, string) {
	for {
		m := rnMoreEp.FindStringSubmatchIndex(rest)
		if m == nil {
			return eps, rest
		}
		s := ""
		if m[2] >= 0 {
			s = rest[m[2]:m[3]]
		} else {
			s = rest[m[4]:m[5]]
		}
		n, _ := strconv.Atoi(s)
		dash := strings.Contains(rest[:m[1]], "-")
		last := eps[len(eps)-1]
		if dash && n > last && n-last <= 50 {
			for i := last + 1; i <= n; i++ {
				eps = append(eps, i)
			}
		} else if n != last {
			eps = append(eps, n)
		}
		rest = rest[m[1]:]
	}
}

// cleanTitle trims the separators around a title and a PROPER or REPACK tag after it.
func cleanTitle(s string) string {
	return strings.TrimFunc(stripProper(strings.TrimFunc(s, trimmable)), trimmable)
}

func trimmable(r rune) bool { return unicode.IsSpace(r) || r == '-' }

var rnTrailProper = regexp.MustCompile(`(?i)(?:^|[ -]+)(?:proper|repack|rerip|real)$`)

// stripProper removes PROPER, REPACK, RERIP and REAL tags at the end of s.
func stripProper(s string) string {
	for {
		t := strings.TrimFunc(s, trimmable)
		u := rnTrailProper.ReplaceAllString(t, "")
		if u == t {
			return t
		}
		s = u
	}
}

// splitTrailingYear moves a year at the end of a series title ("Show 2019") out of it.
func splitTrailingYear(title string) (string, int) {
	if m := rnTrailYr.FindStringSubmatchIndex(title); m != nil && m[0] > 0 {
		y, _ := strconv.Atoi(title[m[2]:m[3]])
		return cleanTitle(title[:m[0]]), y
	}
	return title, 0
}

func firstYear(s string) int {
	// Only a year before the quality tags belongs to the title.
	if m := rnQuality.FindStringIndex(s); m != nil {
		s = s[:m[0]]
	}
	if m := rnYear.FindString(s); m != "" {
		y, _ := strconv.Atoi(m)
		return y
	}
	return 0
}

// episodeTitle is what stands between the episode and the first quality tag; it
// is empty when no tag marks where the title ends.
func episodeTitle(rest string) string {
	m := rnQuality.FindStringIndex(rest)
	if m == nil {
		return ""
	}
	t := cleanTitle(stripProper(rest[:m[0]]))
	if t == "" || strings.IndexFunc(t, unicode.IsLetter) < 0 {
		return ""
	}
	if y := rnYear.FindString(t); y != "" && y == t {
		return ""
	}
	return t
}
