// Package results holds what an Arr integration run records and how it is
// turned into docs/compatibility-matrix.md (GONZBD-64). The integration test
// writes a Run as JSON, `go run ./test/arr/cmd/matrix` renders it.
package results

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Check is one assertion of an app's flow.
type Check struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail,omitempty"`
}

// ModeStat counts the SABnzbd API requests of one mode seen in gonzbd's
// request log.
type ModeStat struct {
	Count  int `json:"count"`
	Errors int `json:"errors"` // responses other than 2xx
}

// App is the outcome for one application (Sonarr or Radarr).
type App struct {
	Name    string              `json:"name"` // "Sonarr" or "Radarr"
	Version string              `json:"version"`
	Image   string              `json:"image"`
	Checks  []Check             `json:"checks"`
	Modes   map[string]ModeStat `json:"modes"`
}

// Passed reports whether every check passed and at least one ran.
func (a *App) Passed() bool {
	if a == nil || len(a.Checks) == 0 {
		return false
	}
	for _, c := range a.Checks {
		if !c.Pass {
			return false
		}
	}
	return true
}

// Run is one execution of the integration suite.
type Run struct {
	Date           string `json:"date"` // RFC 3339, UTC
	GonzbdVersion  string `json:"gonzbd_version"`
	GonzbdRevision string `json:"gonzbd_revision,omitempty"`
	Sonarr         *App   `json:"sonarr,omitempty"`
	Radarr         *App   `json:"radarr,omitempty"`
}

// Load reads a Run from a JSON file.
func Load(path string) (Run, error) {
	var r Run
	b, err := os.ReadFile(path) //nolint:gosec // path is the tool's own argument
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// Save writes r as indented JSON.
func (r Run) Save(path string) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644) //nolint:gosec // CI artifact, not a secret
}

// ModeKey names a request in the matrix: the mode, plus the "name" operation
// for the modes SABnzbd multiplexes (queue and history delete).
func ModeKey(mode, name string) string {
	mode = strings.ToLower(mode)
	if (mode == "queue" || mode == "history") && name != "" {
		return mode + ":" + strings.ToLower(name)
	}
	return mode
}

// logLine is the subset of gonzbd's JSON "request" log record that matters.
type logLine struct {
	Msg    string `json:"msg"`
	Path   string `json:"path"`
	Query  string `json:"query"`
	Status int    `json:"status"`
}

// ParseModes counts SABnzbd API requests in gonzbd's JSON log output. A
// request is one to /api or /sabnzbd/api (under any base path) that carries a
// mode. Lines that are not JSON or not request records are ignored.
func ParseModes(log string) map[string]ModeStat {
	out := map[string]ModeStat{}
	for _, line := range strings.Split(log, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var l logLine
		if json.Unmarshal([]byte(line), &l) != nil || l.Msg != "request" {
			continue
		}
		if !strings.HasSuffix(l.Path, "/api") {
			continue
		}
		mode, name := queryValue(l.Query, "mode"), queryValue(l.Query, "name")
		if mode == "" {
			continue
		}
		k := ModeKey(mode, name)
		s := out[k]
		s.Count++
		if l.Status < 200 || l.Status > 299 {
			s.Errors++
		}
		out[k] = s
	}
	return out
}

func queryValue(raw, key string) string {
	for _, p := range strings.Split(raw, "&") {
		k, v, _ := strings.Cut(p, "=")
		if k == key {
			return v
		}
	}
	return ""
}

// SupportedModes lists the SABnzbd API modes gonzbd claims to support
// (gonzbd-spec.md section 11; docs/compatibility.md covers input formats, not
// the API). The matrix lists every one of them, exercised or not.
var SupportedModes = []string{
	"version", "get_config", "get_cats", "addfile", "addurl",
	"queue", "history", "pause", "resume", "priority",
	"queue:delete", "history:delete",
}

// allModes returns the supported modes (in their order) followed by any other
// observed modes (sorted).
func allModes(run Run) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range SupportedModes {
		seen[m] = true
		out = append(out, m)
	}
	var extra []string
	for _, a := range []*App{run.Sonarr, run.Radarr} {
		if a == nil {
			continue
		}
		for m := range a.Modes {
			if !seen[m] {
				seen[m] = true
				extra = append(extra, m)
			}
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// ParseQbitEndpoints counts the requests to the qBittorrent-compatible API (GONZBD-231) in gonzbd's
// JSON log output, by "METHOD /api/v2/..." with the base path cut off. Lines that are not request
// records are ignored.
func ParseQbitEndpoints(log string) map[string]ModeStat {
	out := map[string]ModeStat{}
	for _, line := range strings.Split(log, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var l struct {
			Msg    string `json:"msg"`
			Method string `json:"method"`
			Path   string `json:"path"`
			Status int    `json:"status"`
		}
		if json.Unmarshal([]byte(line), &l) != nil || l.Msg != "request" {
			continue
		}
		_, p, ok := strings.Cut(l.Path, "/api/v2/")
		if !ok {
			continue
		}
		k := l.Method + " /api/v2/" + p
		s := out[k]
		s.Count++
		if l.Status < 200 || l.Status > 299 {
			s.Errors++
		}
		out[k] = s
	}
	return out
}
