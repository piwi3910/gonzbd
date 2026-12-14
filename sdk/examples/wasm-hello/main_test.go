package main

import (
	"testing"

	plugin "github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin"
)

// TestDecide fails if the rule misses a PROPER or REPACK name, touches another
// name, or lowers a priority that is already high.
func TestDecide(t *testing.T) {
	for name, want := range map[string]bool{
		"Show.S01E01.PROPER.1080p": true,
		"show.s01e01.repack":       true,
		"Show.S01E01.1080p":        false,
	} {
		r := decide(plugin.Job{Name: name})
		if got := r != nil && r.Change != nil && r.Change.Priority != nil && *r.Change.Priority == 1; got != want {
			t.Errorf("%s: change = %v, want %v", name, got, want)
		}
	}
	if decide(plugin.Job{Name: "x.PROPER", Priority: 2}) != nil {
		t.Error("a job that is already above high priority was changed")
	}
}
