package categories

import "strings"

// WildMatch reports whether name matches pattern, case-insensitively: "*"
// stands for any run of characters (also none) and "?" for exactly one
// character, any other character for itself.
func WildMatch(pattern, name string) bool {
	p, n := []rune(strings.ToLower(pattern)), []rune(strings.ToLower(name))
	pi, ni, star, mark := 0, 0, -1, 0
	for ni < len(n) {
		switch {
		case pi < len(p) && (p[pi] == '?' || p[pi] == n[ni]) && p[pi] != '*':
			pi++
			ni++
		case pi < len(p) && p[pi] == '*':
			star, mark = pi, ni
			pi++
		case star >= 0:
			pi, mark = star+1, mark+1
			ni = mark
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

// Resolve maps the category names a submission carries to a configured
// category. names are tried in order (the name the caller submitted first,
// then the NZB's category meta); for each name, in this precedence:
//
//  1. a category whose Name equals it (case-insensitive);
//  2. the first category, in the order of cats, one of whose Aliases matches
//     it (see WildMatch).
//
// The first name that resolves wins. ok is false when no name does; the
// caller then falls back as it did before aliases. Blank names are skipped
// and the Default category is neither a target of aliases nor matched by them.
func Resolve(cats []Category, names ...string) (Category, bool) {
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		for _, c := range cats {
			if strings.EqualFold(c.Name, name) {
				return c, true
			}
		}
		for _, c := range cats {
			if c.Name == Default {
				continue
			}
			for _, a := range c.Aliases {
				if a = strings.TrimSpace(a); a != "" && WildMatch(a, name) {
					return c, true
				}
			}
		}
	}
	return Category{}, false
}
