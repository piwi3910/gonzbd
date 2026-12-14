// Command cleanup is the first-party "Clean up the output" gonzbd plugin, written in
// Go and built to WebAssembly:
//
//	GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm .
//
// Just before a job's output is published it removes the files the user's rules
// name: by glob, extension and size. It works on the staged output only (the
// "files" capability), so the job's downloaded files are never touched and a retry
// still has everything; the host refuses any path that leaves that folder.
package main

import (
	"fmt"
	"strings"

	plugin "github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin"
)

func main() { plugin.Run(handle) }

// settings are the values of the plugin's form.
type settings struct {
	Rules, Keep     []string
	DryRun          bool
	RemoveEmptyDirs bool
}

func readSettings() (settings, error) {
	var out struct {
		Values map[string]any `json:"values"`
	}
	if err := plugin.Call("settings.get", nil, &out); err != nil {
		return settings{}, err
	}
	s := settings{RemoveEmptyDirs: true}
	list := func(k string) []string {
		var l []string
		if arr, ok := out.Values[k].([]any); ok {
			for _, v := range arr {
				if str, ok := v.(string); ok {
					l = append(l, str)
				}
			}
		}
		return l
	}
	s.Rules, s.Keep = list("rules"), list("keep")
	if b, ok := out.Values["dry_run"].(bool); ok {
		s.DryRun = b
	}
	if b, ok := out.Values["remove_empty_dirs"].(bool); ok {
		s.RemoveEmptyDirs = b
	}
	return s, nil
}

func handle(ev plugin.Event) (*plugin.Reply, error) {
	if ev.Type != "postprocess.before_publish" {
		return nil, nil
	}
	s, err := readSettings()
	if err != nil {
		return nil, fmt.Errorf("reading the settings: %w", err)
	}
	return nil, clean(s)
}

// clean lists the staged output, decides with plan and removes what it names.
func clean(s settings) error {
	rules, bad := parseRules(s.Rules)
	keep, badKeep := parseRules(s.Keep)
	for _, b := range append(bad, badKeep...) {
		_ = plugin.Log("warn", "rule "+b)
	}
	if len(rules) == 0 {
		return nil
	}
	listed, truncated, err := plugin.ListFiles()
	if err != nil {
		return fmt.Errorf("listing the output: %w", err)
	}
	if truncated {
		_ = plugin.Log("warn", "the output has more files than can be listed: only the first 5000 are checked")
	}
	files := make([]entry, len(listed))
	for i, f := range listed {
		files[i] = entry{path: f.Path, size: f.Size}
	}
	doomed := plan(files, rules, keep)
	if len(doomed) == 0 {
		return nil
	}
	if len(doomed) == len(files) {
		// Removing every file would leave nothing to publish, which is a job that fails.
		_ = plugin.Log("error", fmt.Sprintf("the rules name all %d files of the output: nothing was removed", len(files)))
		return nil
	}
	_ = plugin.Log("info", summary(s.DryRun, doomed))
	if s.DryRun {
		return nil
	}
	removed := 0
	for chunk := range chunks(doomed, 500) {
		n, _, _, err := plugin.RemoveFiles(chunk)
		removed += n
		if err != nil {
			return fmt.Errorf("removing files (%d removed): %w", removed, err)
		}
	}
	if s.RemoveEmptyDirs {
		for chunk := range chunks(emptiedDirs(doomed), 500) {
			if _, _, _, err := plugin.RemoveFiles(chunk); err != nil {
				return fmt.Errorf("removing empty folders: %w", err)
			}
		}
	}
	return nil
}

func summary(dry bool, doomed []string) string {
	verb := "removed"
	if dry {
		verb = "would remove (dry run)"
	}
	shown := doomed
	if len(shown) > 10 {
		shown = shown[:10]
	}
	more := ""
	if len(doomed) > len(shown) {
		more = fmt.Sprintf(" and %d more", len(doomed)-len(shown))
	}
	return fmt.Sprintf("%s %d files: %s%s", verb, len(doomed), strings.Join(shown, ", "), more)
}

func chunks(l []string, n int) func(func([]string) bool) {
	return func(yield func([]string) bool) {
		for len(l) > 0 {
			k := min(n, len(l))
			if !yield(l[:k]) {
				return
			}
			l = l[k:]
		}
	}
}
