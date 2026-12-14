package main

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
)

// A rule is one entry of the plugin's list, words separated by spaces. A file is
// removed when every word of some rule matches it:
//
//	*.nfo                a glob; without "/" it is matched against the file's name,
//	                     with one against the path, in any folder ("sample/*")
//	ext:txt,url          the file's extension is one of these
//	smaller:100KB        the file is smaller than this
//	larger:20GB          the file is larger than this
//
// Names and extensions are compared without regard to case. A size is a number and
// B, KB, MB or GB; a kilobyte is 1024 bytes. A rule with no word is refused.
type rule struct {
	raw     string
	globs   []string
	exts    []string
	smaller int64 // -1: no bound
	larger  int64
}

func parseRule(s string) (rule, error) {
	r := rule{raw: s, smaller: -1, larger: -1}
	for _, w := range strings.Fields(s) {
		lw := strings.ToLower(w)
		switch {
		case strings.HasPrefix(lw, "ext:"):
			for _, e := range strings.Split(lw[4:], ",") {
				e = strings.TrimPrefix(strings.TrimSpace(e), ".")
				if e == "" {
					return rule{}, fmt.Errorf("%q: an empty extension", w)
				}
				r.exts = append(r.exts, e)
			}
		case strings.HasPrefix(lw, "smaller:"), strings.HasPrefix(lw, "larger:"):
			name, val, _ := strings.Cut(lw, ":")
			n, err := parseSize(val)
			if err != nil {
				return rule{}, fmt.Errorf("%q: %w", w, err)
			}
			if name == "smaller" {
				r.smaller = n
			} else {
				r.larger = n
			}
		default:
			if _, err := path.Match(lw, ""); err != nil {
				return rule{}, fmt.Errorf("%q: not a valid pattern", w)
			}
			r.globs = append(r.globs, lw)
		}
	}
	if len(r.globs) == 0 && len(r.exts) == 0 && r.smaller < 0 && r.larger < 0 {
		return rule{}, errors.New("a rule needs at least one word")
	}
	return r, nil
}

func parseSize(s string) (int64, error) {
	units := []struct {
		suffix string
		mult   int64
	}{{"gb", 1 << 30}, {"mb", 1 << 20}, {"kb", 1 << 10}, {"b", 1}}
	mult := int64(1)
	num := s
	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			mult, num = u.mult, strings.TrimSuffix(s, u.suffix)
			break
		}
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
	if err != nil || f < 0 || f > 1<<40 {
		return 0, errors.New("a size is a number and B, KB, MB or GB")
	}
	return int64(f * float64(mult)), nil
}

// globMatch matches pattern against p (both lower case): a pattern without a slash
// against the name, one with a slash against the path or any tail of it that starts
// after a folder.
func globMatch(pattern, p string) bool {
	if !strings.Contains(pattern, "/") {
		ok, _ := path.Match(pattern, path.Base(p))
		return ok
	}
	for {
		if ok, _ := path.Match(pattern, p); ok {
			return true
		}
		i := strings.Index(p, "/")
		if i < 0 {
			return false
		}
		p = p[i+1:]
	}
}

// matches reports whether the file p of the given size is one the rule names.
func (r rule) matches(p string, size int64) bool {
	lp := strings.ToLower(p)
	for _, g := range r.globs {
		if !globMatch(g, lp) {
			return false
		}
	}
	if len(r.exts) > 0 {
		ext := strings.TrimPrefix(path.Ext(lp), ".")
		found := false
		for _, e := range r.exts {
			found = found || e == ext
		}
		if !found {
			return false
		}
	}
	if r.smaller >= 0 && size >= r.smaller {
		return false
	}
	if r.larger >= 0 && size <= r.larger {
		return false
	}
	return true
}

// parseRules reads a list of rules. A rule that does not parse is returned in bad,
// with the reason, and never matches anything: a typo must not remove files.
func parseRules(list []string) (ok []rule, bad []string) {
	for _, s := range list {
		r, err := parseRule(s)
		if err != nil {
			bad = append(bad, fmt.Sprintf("%q ignored: %v", s, err))
			continue
		}
		ok = append(ok, r)
	}
	return ok, bad
}

type entry struct {
	path string
	size int64
}

// plan returns the paths to remove: the files some rule names and no keep rule
// protects, in path order.
func plan(files []entry, rules, keep []rule) []string {
	var out []string
	for _, f := range files {
		hit := false
		for _, r := range rules {
			if r.matches(f.path, f.size) {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		kept := false
		for _, k := range keep {
			if k.matches(f.path, f.size) {
				kept = true
				break
			}
		}
		if !kept {
			out = append(out, f.path)
		}
	}
	sort.Strings(out)
	return out
}

// emptiedDirs lists the folders the removed paths were in, deepest first, so that a
// folder that became empty goes before the one that held it.
func emptiedDirs(removed []string) []string {
	seen := map[string]bool{}
	var dirs []string
	for _, p := range removed {
		for d := path.Dir(p); d != "." && d != "/" && !seen[d]; d = path.Dir(d) {
			seen[d] = true
			dirs = append(dirs, d)
		}
	}
	sort.Slice(dirs, func(i, j int) bool {
		di, dj := strings.Count(dirs[i], "/"), strings.Count(dirs[j], "/")
		if di != dj {
			return di > dj
		}
		return dirs[i] < dirs[j]
	})
	return dirs
}
