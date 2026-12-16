// Package sabimport imports the configuration (and only the configuration)
// of a SABnzbd installation from an uploaded sabnzbd.ini: servers,
// credentials, API keys, categories, bandwidth and paths. The import is a
// preview first, applies only on explicit request, keeps a rollback copy of
// what it replaced, never reads or runs imported scripts and never keeps the
// uploaded file.
package sabimport

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// maxIniSize bounds how much of an upload is parsed.
const maxIniSize = 2 << 20

// maxDepth is the deepest section nesting the parser follows.
const maxDepth = 6

// ErrNotSabIni is returned when the input has no [misc] or [servers] section
// and so cannot be a sabnzbd.ini.
var ErrNotSabIni = errors.New("sabimport: this does not look like a sabnzbd.ini (no [misc] or [servers] section)")

// Value is one parsed setting. ConfigObj stores a comma separated value as a
// list; Str then holds the items joined with ",".
type Value struct {
	Str    string
	List   []string
	IsList bool
}

// Section is one (possibly nested) ConfigObj section.
type Section struct {
	Name     string
	Keys     []string // in file order
	Values   map[string]Value
	Children []*Section // in file order
}

func newSection(name string) *Section {
	return &Section{Name: name, Values: map[string]Value{}}
}

// Child returns the direct sub-section called name, or nil.
func (s *Section) Child(name string) *Section {
	if s == nil {
		return nil
	}
	for _, c := range s.Children {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// Get returns the value of key and whether it is present.
func (s *Section) Get(key string) (string, bool) {
	if s == nil {
		return "", false
	}
	v, ok := s.Values[key]
	return v.Str, ok
}

func (s *Section) set(key string, v Value) {
	if _, ok := s.Values[key]; !ok {
		s.Keys = append(s.Keys, key)
	}
	s.Values[key] = v
}

// Parsed is a parsed sabnzbd.ini.
type Parsed struct {
	Root *Section
	// Warnings name lines the parser could not understand; the rest of the
	// file is still used.
	Warnings []string
}

var sectionRe = lazyre.New(`^(\[+)\s*(.*?)\s*(\]+)\s*(?:#.*)?$`)

// Parse reads a ConfigObj style INI (the format SABnzbd writes): nested
// [sections], comments, quoted values, comma lists and triple-quoted
// multiline values. It never fails on a single odd line; those become
// warnings. It fails only on unreadable input or when the file has neither a
// [misc] nor a [servers] section.
func Parse(r io.Reader) (*Parsed, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxIniSize+1))
	if err != nil {
		return nil, fmt.Errorf("sabimport: read: %w", err)
	}
	if len(data) > maxIniSize {
		return nil, fmt.Errorf("sabimport: the file is larger than %d MiB", maxIniSize>>20)
	}
	p := &Parsed{Root: newSection("")}
	sc := bufio.NewScanner(strings.NewReader(strings.TrimPrefix(string(data), "\xef\xbb\xbf")))
	sc.Buffer(make([]byte, 64<<10), maxIniSize)
	stack := []*Section{p.Root}
	skip := false // inside a section that could not be placed
	n := 0
	warn := func(format string, a ...any) {
		if len(p.Warnings) < 50 {
			p.Warnings = append(p.Warnings, fmt.Sprintf("line %d: ", n)+fmt.Sprintf(format, a...))
		}
	}
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			m := sectionRe.FindStringSubmatch(line)
			if m == nil || len(m[1]) != len(m[3]) || m[2] == "" {
				warn("section header not understood")
				skip = true
				continue
			}
			depth := len(m[1])
			name := unquote(m[2])
			if depth > maxDepth || depth > len(stack) {
				warn("section %q is nested too deeply or has no parent", name)
				skip = true
				continue
			}
			stack = stack[:depth]
			parent := stack[depth-1]
			c := parent.Child(name)
			if c == nil {
				c = newSection(name)
				parent.Children = append(parent.Children, c)
			}
			stack = append(stack, c)
			skip = false
			continue
		}
		key, rest, ok := splitKey(line)
		if !ok {
			warn("not a setting")
			continue
		}
		v, err := parseValue(rest, sc, &n)
		if err != nil {
			warn("%v", err)
		}
		if !skip {
			stack[len(stack)-1].set(key, v)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("sabimport: read: %w", err)
	}
	if p.Root.Child("misc") == nil && p.Root.Child("servers") == nil {
		return nil, ErrNotSabIni
	}
	return p, nil
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

// splitKey splits "key = value" at the first '=' outside quotes.
func splitKey(line string) (key, rest string, ok bool) {
	if line[0] == '"' || line[0] == '\'' {
		end := strings.IndexByte(line[1:], line[0])
		if end < 0 {
			return "", "", false
		}
		key = line[1 : end+1]
		tail := strings.TrimSpace(line[end+2:])
		if !strings.HasPrefix(tail, "=") {
			return "", "", false
		}
		return key, strings.TrimSpace(tail[1:]), key != ""
	}
	i := strings.IndexByte(line, '=')
	if i <= 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:i])
	return key, strings.TrimSpace(line[i+1:]), key != ""
}

// parseValue parses the right-hand side of a setting, reading further lines
// for a triple-quoted value.
func parseValue(rest string, sc *bufio.Scanner, n *int) (Value, error) {
	var items []string
	isList := false
	var perr error
	for {
		rest = strings.TrimLeft(rest, " \t")
		switch {
		case rest == "" || rest[0] == '#':
			return finish(items, isList), perr
		case rest[0] == ',':
			isList = true
			rest = rest[1:]
			continue
		case strings.HasPrefix(rest, `"""`) || strings.HasPrefix(rest, `'''`):
			q := rest[:3]
			body := rest[3:]
			var sb strings.Builder
			for {
				if end := strings.Index(body, q); end >= 0 {
					sb.WriteString(body[:end])
					rest = body[end+3:]
					break
				}
				sb.WriteString(body)
				if !sc.Scan() {
					perr = errors.New("unterminated multiline value")
					rest = ""
					break
				}
				*n++
				sb.WriteByte('\n')
				body = sc.Text()
			}
			items = append(items, sb.String())
		case rest[0] == '"' || rest[0] == '\'':
			end := strings.IndexByte(rest[1:], rest[0])
			if end < 0 {
				perr = errors.New("unterminated quote")
				items = append(items, rest[1:])
				rest = ""
			} else {
				items = append(items, rest[1:end+1])
				rest = rest[end+2:]
			}
		default:
			end := strings.IndexAny(rest, ",#")
			if end < 0 {
				end = len(rest)
			}
			items = append(items, strings.TrimSpace(rest[:end]))
			rest = rest[end:]
		}
		rest = strings.TrimLeft(rest, " \t")
		if rest != "" && rest[0] != ',' && rest[0] != '#' {
			perr = errors.New("unexpected text after a quoted value")
			return finish(items, isList), perr
		}
	}
}

func finish(items []string, isList bool) Value {
	if !isList {
		if len(items) == 0 {
			return Value{}
		}
		return Value{Str: items[0]}
	}
	return Value{Str: strings.Join(items, ","), List: items, IsList: true}
}
