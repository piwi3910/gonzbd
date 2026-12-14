package main

import (
	"slices"
	"testing"
)

func mustRules(t *testing.T, list ...string) []rule {
	t.Helper()
	rs, bad := parseRules(list)
	if len(bad) > 0 {
		t.Fatalf("rules refused: %v", bad)
	}
	return rs
}

// TestRulesMatch fails if a word of a rule is ignored: every word has to hold for a file to go.
func TestRulesMatch(t *testing.T) {
	files := []entry{
		{"Show.S01E01.mkv", 4 << 30},
		{"Show.S01E01.NFO", 2 << 10},
		{"readme.txt", 100},
		{"Sample/sample.mkv", 50 << 20},
		{"extras/Sample/clip.mkv", 5 << 20},
		{"cover.jpg", 40 << 10},
		{"poster.jpg", 3 << 20},
		{"a/b/thumbs.db", 10},
	}
	cases := []struct {
		rules []string
		want  []string
	}{
		{[]string{"*.nfo"}, []string{"Show.S01E01.NFO"}},
		{[]string{"ext:txt,.NFO"}, []string{"Show.S01E01.NFO", "readme.txt"}},
		{[]string{"*.jpg smaller:100KB"}, []string{"cover.jpg"}},
		{[]string{"*.jpg larger:1MB"}, []string{"poster.jpg"}},
		{[]string{"sample/*"}, []string{"Sample/sample.mkv", "extras/Sample/clip.mkv"}},
		{[]string{"thumbs.db"}, []string{"a/b/thumbs.db"}},
		{[]string{"a/b/*"}, []string{"a/b/thumbs.db"}},
		{[]string{"smaller:1KB"}, []string{"a/b/thumbs.db", "readme.txt"}},
		{[]string{"larger:3GB"}, []string{"Show.S01E01.mkv"}},
		{[]string{"*.nfo", "ext:txt"}, []string{"Show.S01E01.NFO", "readme.txt"}},
	}
	for _, c := range cases {
		got := plan(files, mustRules(t, c.rules...), nil)
		want := slices.Clone(c.want)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%v removes %v, want %v", c.rules, got, want)
		}
	}
	// A keep rule wins over a remove rule.
	got := plan(files, mustRules(t, "*"), mustRules(t, "ext:mkv"))
	if slices.Contains(got, "Show.S01E01.mkv") || !slices.Contains(got, "cover.jpg") {
		t.Errorf("keep rule: removed %v", got)
	}
}

// TestRulesRefuseWhatTheyCannotRead fails if a typo turns into a rule that removes files.
func TestRulesRefuseWhatTheyCannotRead(t *testing.T) {
	for _, bad := range []string{"", "   ", "smaller:abc", "larger:-3MB", "ext:", "[", "smaller:"} {
		rs, badOnes := parseRules([]string{bad})
		if len(rs) != 0 || len(badOnes) != 1 {
			t.Errorf("%q was accepted: %v %v", bad, rs, badOnes)
		}
	}
}

func TestEmptiedDirs(t *testing.T) {
	got := emptiedDirs([]string{"a/b/c/x.txt", "a/y.txt", "top.txt"})
	want := []string{"a/b/c", "a/b", "a"}
	if !slices.Equal(got, want) {
		t.Errorf("emptiedDirs = %v, want %v", got, want)
	}
}
