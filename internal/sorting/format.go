package sorting

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// Name a job is sorted by: what the format strings read.
type Name struct {
	// Job is the job's name, "%dn".
	Job string
	intake.Parsed
}

// NewName parses a job name.
func NewName(name string) Name {
	clean, _ := job.SplitNamePassword(strings.TrimSpace(name))
	return Name{Job: intake.NameFromFilename(clean), Parsed: intake.ParseName(name)}
}

var (
	reEndsInFile = lazyre.New(`(?i)(?:\.%ext|%fn)\}?$`)
	reLower      = lazyre.New(`\{([^{]*)\}`)
	reDots       = lazyre.New(`\.{2,}`)
	reUnders     = lazyre.New(`_{2,}`)
)

// Words kept lower case and upper case in a title-cased name (sabnzbd/sorting.py).
var (
	lowercaseWords = []string{"the", "of", "and", "at", "vs", "a", "an", "but", "nor", "for", "on", "so", "yet", "with"}
	uppercaseWords = []string{"III", "II", "IV"}
)

// replaceAfter are tidied after the tokens are replaced, in this order, each one over the whole path.
var replaceAfter = [][2]string{{"()", ""}, {"..", "."}, {"__", "_"}, {"  ", " "}, {" .%ext", ".%ext"}}

// Rendered is a format string filled in for one job.
type Rendered struct {
	// Dir is the folder elements below the category's folder, never "." or "..".
	Dir []string
	// RenameFiles is true when the format ends in a file name; FileSet is that name without its
	// extension and may still hold %fn, %ext and the multi-part %1.
	RenameFiles bool
	FileSet     string
	// SeasonPack is true when the job is a season (or several episodes of one) and the file name
	// has an episode token; PackSet is the file name with the episode tokens left to fill per file.
	SeasonPack bool
	PackSet    string
}

// Render fills in the format for a job name. It reads the tokens of SABnzbd's sorters
// (sabnzbd/sorting.py): %sn %s.n %s_n, %title %.title %_title (and the older %t, %sN),
// %y %year, %decade %0decade, %s %0s, %e %0e, %en %e.n %e_n, %m %0m, %d %0d, %r, %dn, %fn,
// %ext and {text} for lower case. The result stays below the category's folder: absolute
// formats lose their leading slash and ".." elements are dropped.
func Render(format string, n Name) Rendered {
	format = strings.TrimSpace(strings.ReplaceAll(format, `\`, "/"))
	var r Rendered
	if format == "" {
		return r
	}
	set := format
	if reEndsInFile.MatchString(set) {
		r.RenameFiles = true
		if i := strings.LastIndex(set, ".%ext"); i >= 0 && strings.TrimRight(set[i+5:], "}") == "" {
			set = set[:i] + set[i+5:]
		}
	}
	pack := n.Kind == intake.KindTV && n.SeasonPack && n.Season > 0 && r.RenameFiles
	if pack {
		name := set[strings.LastIndex(set, "/")+1:]
		pack = strings.Contains(name, "%e") || strings.Contains(name, "%0e")
	}
	vals := values(n)
	full := finish(subst(set, append(append([]kv(nil), vals...), episodeValues(n)...)))
	elems := elements(full)
	if r.RenameFiles {
		if len(elems) == 0 || strings.Trim(full[strings.LastIndex(full, "/")+1:], " \t_") == "" {
			// The file name came out empty (a token without a value): there is nothing to
			// rename to, the files only move.
			r.RenameFiles = false
		} else {
			r.FileSet = elems[len(elems)-1]
			elems = elems[:len(elems)-1]
		}
	}
	r.Dir = elems
	if pack && r.RenameFiles {
		last := set[strings.LastIndex(set, "/")+1:]
		if es := elements(tidy(subst(last, vals))); len(es) > 0 {
			r.SeasonPack, r.PackSet = true, es[len(es)-1]
		}
	}
	return r
}

type kv struct{ key, val string }

// subst replaces the tokens of mapping in path. The first token that fits wins, so the
// order of mapping matters ("%sn" before "%s"); "%ext" is never taken for "%e".
func subst(path string, mapping []kv) string {
	var b strings.Builder
	for n := 0; n < len(path); {
		if path[n] == '%' && !strings.HasPrefix(path[n:], "%ext") {
			hit := false
			for _, m := range mapping {
				if strings.HasPrefix(path[n:], m.key) {
					b.WriteString(m.val)
					n += len(m.key)
					hit = true
					break
				}
			}
			if hit {
				continue
			}
		}
		b.WriteByte(path[n])
		n++
	}
	return b.String()
}

// finish tidies a substituted path and applies {lower case}.
func finish(p string) string { return lowerBraces(tidy(p)) }

// tidy is finish without the lower case: a season pack's file name keeps its braces until
// each file has its episode and name filled in.
func tidy(p string) string {
	for _, r := range replaceAfter {
		p = strings.ReplaceAll(p, r[0], r[1])
	}
	return p
}

// lowerBraces lower-cases what is inside {} and drops the braces.
func lowerBraces(p string) string {
	for {
		m := reLower.FindStringSubmatchIndex(p)
		if m == nil {
			break
		}
		p = p[:m[0]] + strings.ToLower(p[m[2]:m[3]]) + p[m[1]:]
	}
	return strings.NewReplacer("{", "", "}", "").Replace(p)
}

// elements splits a path into folder elements: spaces and underscores are trimmed from each,
// empty, "." and ".." elements go (nothing can climb out of the category's folder) and every
// element is made a name the file systems accept.
func elements(p string) []string {
	var out []string
	for _, e := range strings.Split(p, "/") {
		e = strings.Trim(e, " \t_")
		if e == "" || e == "." || e == ".." {
			continue
		}
		if e = storage.SafeName(e, ""); e != "" {
			out = append(out, e)
		}
	}
	return out
}

// clean makes a token's value one path element's worth of text.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r < 0x20 || r == 0x7f, r == '/', r == '\\', r == ':', r == '*', r == '?', r == '"', r == '<', r == '>', r == '|':
			return '_'
		}
		return r
	}, s)
}

func values(n Name) []kv {
	title, dots, unders := titles(n, false)
	ttitle, tdots, tunders := titles(n, true)
	en, edots, eunders := epNames(n)
	year, decade, decade4 := "", "", ""
	if n.Year > 0 {
		year = strconv.Itoa(n.Year)
		decade, decade4 = year[2:3]+"0", year[:3]+"0"
	}
	season, season2 := "", ""
	if n.Season > 0 && n.Kind == intake.KindTV {
		season, season2 = strconv.Itoa(n.Season), pad(n.Season)
	}
	month, month2, day, day2 := "", "", "", ""
	if n.Kind == intake.KindDate {
		month, month2, day, day2 = strconv.Itoa(n.Month), pad(n.Month), strconv.Itoa(n.Day), pad(n.Day)
	}
	desc := ""
	if n.Kind == intake.KindDate {
		desc = en // SABnzbd keeps %desc for dated episodes only
	}
	c := clean
	return []kv{
		{"%title", c(title)}, {"%.title", c(dots)}, {"%_title", c(unders)},
		{"%t", c(title)}, {"%.t", c(dots)}, {"%_t", c(unders)},
		{"%sN", c(title)}, {"%s.N", c(dots)}, {"%s_N", c(unders)},
		{"%sn", c(ttitle)}, {"%s.n", c(tdots)}, {"%s_n", c(tunders)},
		{"%dn", c(n.Job)},
		{"%r", n.Resolution},
		{"%year", year}, {"%y", year},
		{"%decade", decade}, {"%0decade", decade4},
		{"%en", c(en)}, {"%e.n", c(edots)}, {"%e_n", c(eunders)},
		{"%desc", c(desc)},
		{"%s", season}, {"%0s", season2},
		{"%m", month}, {"%0m", month2},
		{"%d", day}, {"%0d", day2},
	}
}

// episodeValues are the episode tokens; they come last so "%e" does not swallow "%en".
func episodeValues(n Name) []kv {
	e, e2 := EpisodeText(n.Episodes)
	return []kv{{"%e", e}, {"%0e", e2}}
}

// EpisodeText writes episode numbers "1" and "01", several as "1-2-3" and "01-02-03".
func EpisodeText(eps []int) (plain, padded string) {
	var a, b []string
	for _, e := range eps {
		a, b = append(a, strconv.Itoa(e)), append(b, pad(e))
	}
	return strings.Join(a, "-"), strings.Join(b, "-")
}

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// titles are the show or movie title as written (%title), with dots (%.title) and with
// underscores (%_title); titled makes the first the way SABnzbd's %sn does.
func titles(n Name, titled bool) (plain, dots, unders string) {
	t := n.Title
	if t == "" {
		t = strings.Trim(strings.NewReplacer(".", " ", "_", " ").Replace(n.Job), " \t._-")
	}
	if titled {
		t = titleCase(t)
	}
	dots = strings.TrimRight(reDots.ReplaceAllString(strings.NewReplacer(" - ", "-", " ", ".", "_", ".", "(", ".", ")", ".").Replace(t), "."), ".")
	unders = strings.TrimRight(reUnders.ReplaceAllString(strings.NewReplacer(" ", "_", ".", "_").Replace(t), "_"), "_")
	return t, dots, unders
}

// epNames are the episode title with spaces, dots and underscores.
func epNames(n Name) (plain, dots, unders string) {
	e := strings.Trim(n.EpisodeTitle, "- _.")
	if strings.Contains(e, ".") && !strings.Contains(e, " ") {
		e = strings.ReplaceAll(e, ".", " ")
	}
	return strings.ReplaceAll(e, "_", " "), strings.NewReplacer(" - ", "-", " ", ".").Replace(e), strings.ReplaceAll(e, " ", "_")
}

// titleCase capitalises each word the way SABnzbd does: Python's title(), then "'s", the
// small words and the roman numerals fixed up, and the first letter always a capital.
func titleCase(s string) string {
	var b strings.Builder
	prevLetter := false
	for _, r := range s {
		if unicode.IsLetter(r) {
			if prevLetter {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(unicode.ToUpper(r))
			}
			prevLetter = true
		} else {
			b.WriteRune(r)
			prevLetter = false
		}
	}
	t := strings.ReplaceAll(b.String(), "'S", "'s")
	words := splitWords(t)
	for i, w := range words {
		if i == 0 || !isWord(w) {
			continue
		}
		for _, l := range lowercaseWords {
			if strings.EqualFold(w, l) {
				words[i] = l
			}
		}
		for _, u := range uppercaseWords {
			if strings.EqualFold(w, u) {
				words[i] = u
			}
		}
	}
	t = strings.Join(words, "")
	if t != "" {
		r := []rune(t)
		r[0] = unicode.ToUpper(r[0])
		t = string(r)
	}
	return t
}

func isWord(w string) bool {
	r := []rune(w)[0]
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// splitWords cuts s into runs of word characters and runs of anything else, so joining them gives s.
func splitWords(s string) []string {
	var out []string
	var cur []rune
	was := false
	for i, r := range s {
		w := unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
		if i > 0 && w != was {
			out = append(out, string(cur))
			cur = cur[:0]
		}
		cur, was = append(cur, r), w
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}
