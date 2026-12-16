// Package apispec reads what the server needs from the OpenAPI document of the native API
// (api/openapi.yaml, GONZBD-ADR-18): which operations are deprecated, so that their responses
// carry a Deprecation header (RFC 9745) and, when the document names one, a Link to the
// successor.
//
// An operation is deprecated with `deprecated: true` and two extensions:
//
//	x-deprecated-since: "2026-12-14"   the day it was marked deprecated (required)
//	x-successor: /api/v1/integrations  where callers should go (optional)
//
// The header is `Deprecation: @<unix seconds of that day, UTC>`, the Date form of RFC 9745.
package apispec

import (
	"bytes"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Deprecation is one deprecated operation.
type Deprecation struct {
	Method    string // upper case
	Path      string // the path template, e.g. /api/v1/webhooks/{id}
	Since     time.Time
	Successor string // a path, or ""
}

type matcher struct {
	Deprecation
	segs     []string
	literals int
}

// Methods are the operation keys of a path item.
var methods = map[string]bool{"get": true, "put": true, "post": true, "patch": true, "delete": true, "head": true, "options": true}

// Operations returns every method and path of the document, as "METHOD /path".
func Operations(spec []byte) ([]string, error) {
	paths, err := parse(spec)
	if err != nil {
		return nil, err
	}
	var out []string
	for p, item := range paths {
		for m := range item {
			if methods[m] {
				out = append(out, strings.ToUpper(m)+" "+p)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

func parse(spec []byte) (map[string]map[string]any, error) {
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		return nil, fmt.Errorf("apispec: %w", err)
	}
	return doc.Paths, nil
}

// Deprecations lists the deprecated operations of the document. It fails when one lacks a valid
// x-deprecated-since date, so a deprecation cannot ship without its start.
//
// It does not build a model of the document: the file is half a megabyte and a YAML parse of it
// allocates about 9 MiB that the server holds as garbage until the next collection, for a result
// of a handful of operations. It reads the lines of the paths section by indentation instead
// (path items at two spaces, operations at four, their fields at six), which is the layout the
// document is written in; a test compares the result with a full YAML parse of the document.
func Deprecations(spec []byte) ([]Deprecation, error) {
	var out []Deprecation
	var path, method, since, successor string
	deprecated := false
	finish := func() error { // the operation read so far is complete
		defer func() { method, since, successor, deprecated = "", "", "", false }()
		if !deprecated {
			return nil
		}
		d := Deprecation{Method: strings.ToUpper(method), Path: path, Successor: successor}
		var err error
		if d.Since, err = time.Parse(time.DateOnly, since); err != nil {
			return fmt.Errorf("apispec: %s %s is deprecated but has no x-deprecated-since date (YYYY-MM-DD): %q", d.Method, path, since)
		}
		out = append(out, d)
		return nil
	}
	inPaths := false
	for len(spec) > 0 {
		var line []byte
		if i := bytes.IndexByte(spec, '\n'); i >= 0 {
			line, spec = spec[:i], spec[i+1:]
		} else {
			line, spec = spec, nil
		}
		indent := 0
		for indent < len(line) && line[indent] == ' ' {
			indent++
		}
		text := strings.TrimRight(string(line[indent:]), " \r")
		if text == "" || text[0] == '#' {
			continue
		}
		if indent <= 4 { // a new top-level key, path item or operation ends the one being read
			if err := finish(); err != nil {
				return nil, err
			}
		}
		switch {
		case indent == 0:
			inPaths = text == "paths:"
		case !inPaths:
		case indent == 2:
			path = unquote(strings.TrimSuffix(text, ":"))
		case indent == 4:
			if name := strings.TrimSuffix(text, ":"); name != text && methods[name] {
				method = name
			}
		case indent == 6 && method != "":
			key, val, _ := strings.Cut(text, ":")
			val = unquote(strings.TrimSpace(val))
			switch key {
			case "deprecated":
				deprecated = val == "true"
			case "x-deprecated-since":
				since = val
			case "x-successor":
				successor = val
			}
		}
	}
	if err := finish(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path+out[i].Method < out[j].Path+out[j].Method })
	return out, nil
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

// Middleware adds the Deprecation header (and the successor Link) to the responses of deprecated
// operations. base is the URL prefix gonzbd is served under. A document that cannot be read
// is an error at start, never a silent loss of the header.
func Middleware(spec []byte, base string) (func(http.Handler) http.Handler, error) {
	deps, err := Deprecations(spec)
	if err != nil {
		return nil, err
	}
	base = strings.TrimRight(base, "/")
	ms := make([]matcher, 0, len(deps))
	for _, d := range deps {
		m := matcher{Deprecation: d, segs: strings.Split(strings.Trim(d.Path, "/"), "/")}
		for _, s := range m.segs {
			if !strings.HasPrefix(s, "{") {
				m.literals++
			}
		}
		ms = append(ms, m)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if m, ok := find(ms, r.Method, strings.TrimPrefix(r.URL.Path, base)); ok {
				w.Header().Set("Deprecation", "@"+strconv.FormatInt(m.Since.Unix(), 10))
				if m.Successor != "" {
					w.Header().Add("Link", "<"+base+m.Successor+`>; rel="successor-version"`)
				}
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

// find returns the deprecated operation that matches the request, preferring the template with
// the most fixed segments (as the mux does: /webhooks/secrets before /webhooks/{id}).
func find(ms []matcher, method, path string) (matcher, bool) {
	if !strings.HasPrefix(path, "/api/") {
		return matcher{}, false
	}
	if method == http.MethodHead {
		method = http.MethodGet
	}
	segs := strings.Split(strings.Trim(path, "/"), "/")
	var best matcher
	found := false
	for _, m := range ms {
		if m.Method != method || len(m.segs) != len(segs) {
			continue
		}
		ok := true
		for i, s := range m.segs {
			if !strings.HasPrefix(s, "{") && s != segs[i] {
				ok = false
				break
			}
		}
		if ok && (!found || m.literals > best.literals) {
			best, found = m, true
		}
	}
	return best, found
}
