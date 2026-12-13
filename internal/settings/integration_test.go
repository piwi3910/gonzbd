package settings

import (
	"strings"
	"testing"
)

func TestValidatePathMappings(t *testing.T) {
	// Fails if a relative, dotted, duplicated or root mapping is accepted, or an
	// accepted one keeps its trailing separator.
	ok, err := ValidatePathMappings([]PathMapping{{From: " /downloads/ ", To: "/data/usenet/"}, {From: "/a//b", To: `C:\media\`}, {From: "/n", To: `\\nas\share`}})
	if err != nil {
		t.Fatal(err)
	}
	want := []PathMapping{{"/downloads", "/data/usenet"}, {"/a/b", `C:\media`}, {"/n", `\\nas\share`}}
	for i := range want {
		if ok[i] != want[i] {
			t.Errorf("mapping %d = %+v, want %+v", i, ok[i], want[i])
		}
	}
	for name, in := range map[string][]PathMapping{
		"relative from":  {{"downloads", "/x"}},
		"relative to":    {{"/d", "x"}},
		"dot dot":        {{"/d/../e", "/x"}},
		"dot dot client": {{"/d", `C:\a\..\b`}},
		"empty":          {{"/d", ""}},
		"root":           {{"/", "/x"}},
		"twice":          {{"/d", "/x"}, {"/d/", "/y"}},
		"control":        {{"/d\x01e", "/x"}},
	} {
		if _, err := ValidatePathMappings(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	many := make([]PathMapping, MaxPathMappings+1)
	for i := range many {
		many[i] = PathMapping{"/" + strings.Repeat("a", i+1), "/x"}
	}
	if _, err := ValidatePathMappings(many); err == nil {
		t.Error("too many mappings accepted")
	}
}

func TestMapPath(t *testing.T) {
	// Fails if the longest prefix stops winning, a prefix matches in the middle of
	// a folder name, or the mapped path keeps the wrong separators.
	ms := []PathMapping{{"/downloads", "/data"}, {"/downloads/tv", "/tv"}, {"/win", `D:\x`}}
	for in, want := range map[string]string{
		"/downloads":          "/data",
		"/downloads/movies/a": "/data/movies/a",
		"/downloads/tv/a":     "/tv/a",
		"/downloads/tv":       "/tv",
		"/downloadsX/a":       "/downloadsX/a",
		"/other":              "/other",
		"/win/a/b":            `D:\x\a\b`,
		"":                    "",
	} {
		if got := MapPath(ms, in); got != want {
			t.Errorf("MapPath(%q) = %q, want %q", in, got, want)
		}
	}
}
