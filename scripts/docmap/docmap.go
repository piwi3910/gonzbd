package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Map is docs/doc-map.yml: which code paths are described by which doc pages.
type Map struct {
	// Exempt are globs of changes that never need a docs update: tests, fixtures,
	// the changelog.
	Exempt []string `yaml:"exempt"`
	// Rules map code globs to the pages that describe them.
	Rules []Rule `yaml:"rules"`
	// Unmapped lists internal/ packages that no rule covers on purpose, with the reason.
	Unmapped map[string]string `yaml:"unmapped"`
}

// Rule says that a change to a file matching Code (and not Except) needs a change to
// one of Docs.
type Rule struct {
	Name   string   `yaml:"name"`
	Code   []string `yaml:"code"`
	Except []string `yaml:"except"`
	Docs   []string `yaml:"docs"`
}

// Load parses the map file.
func Load(data []byte) (*Map, error) {
	var m Map
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("doc map: %w", err)
	}
	for i, r := range m.Rules {
		if r.Name == "" || len(r.Code) == 0 || len(r.Docs) == 0 {
			return nil, fmt.Errorf("doc map: rule %d (%q) needs a name, code globs and docs", i, r.Name)
		}
	}
	return &m, nil
}

var globCache = map[string]*regexp.Regexp{}

// Match reports whether the slash-separated path matches the glob. `*` matches within one
// path element, `**` across elements, and `**/` also matches nothing, so `**/x` matches `x`.
func Match(glob, path string) bool {
	re, ok := globCache[glob]
	if !ok {
		var b strings.Builder
		b.WriteString("^")
		for i := 0; i < len(glob); i++ {
			switch c := glob[i]; {
			case c == '*' && strings.HasPrefix(glob[i:], "**/"):
				b.WriteString("(?:.*/)?")
				i += 2
			case c == '*' && strings.HasPrefix(glob[i:], "**"):
				b.WriteString(".*")
				i++
			case c == '*':
				b.WriteString("[^/]*")
			case c == '?':
				b.WriteString("[^/]")
			default:
				b.WriteString(regexp.QuoteMeta(string(c)))
			}
		}
		b.WriteString("$")
		re = regexp.MustCompile(b.String())
		globCache[glob] = re
	}
	return re.MatchString(path)
}

func matchAny(globs []string, path string) bool {
	for _, g := range globs {
		if Match(g, path) {
			return true
		}
	}
	return false
}

// Need is one rule that fired: the changed code files and the pages to update.
type Need struct {
	Rule      string
	Files     []string
	Docs      []string
	Satisfied bool
	// ChangedDoc is the doc page of the rule that is part of the change.
	ChangedDoc string
}

// Check computes, for the changed files, which rules fire and whether each is satisfied by
// a changed doc page of the same rule.
func (m *Map) Check(changed []string) []Need {
	set := map[string]bool{}
	for _, f := range changed {
		set[f] = true
	}
	var needs []Need
	for _, r := range m.Rules {
		n := Need{Rule: r.Name, Docs: r.Docs}
		for _, f := range changed {
			if matchAny(m.Exempt, f) || !matchAny(r.Code, f) || matchAny(r.Except, f) {
				continue
			}
			n.Files = append(n.Files, f)
		}
		if len(n.Files) == 0 {
			continue
		}
		sort.Strings(n.Files)
		for _, d := range r.Docs {
			if set[d] {
				n.Satisfied, n.ChangedDoc = true, d
				break
			}
		}
		needs = append(needs, n)
	}
	return needs
}

// waiver finds a `Docs: none — reason` line with a non-empty reason in a PR body.
var waiver = regexp.MustCompile(`(?im)^\s*Docs:\s*none\s*(?:—|–|--|-)\s*(\S.*?)\s*$`)

var comment = regexp.MustCompile(`(?s)<!--.*?-->`)

// Waiver returns the reason of the waiver line in the body, if there is one.
func Waiver(body string) (string, bool) {
	body = comment.ReplaceAllString(body, "") // the template's own example line is not a waiver
	m := waiver.FindStringSubmatch(body)
	if m == nil {
		return "", false
	}
	return m[1], true
}
