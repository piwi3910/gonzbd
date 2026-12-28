// Command namecheck fails when the product's old name appears in the repository outside
// a short, explicit allowlist. The product was renamed to Gonzo; the old name must not
// creep back into code, docs, workflows or fixtures.
//
//	go run ./scripts/namecheck           scan the tracked files of the repository
//
// The check is case-insensitive and also looks at file names. Every file that may keep
// the old name is listed in allowedPaths with the reason; the backlog ids of the
// project tracker (GONZBD-123, GONZBD-ADR-4) are the only inline exception. Exit status
// 1 means a hit outside the allowlist.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

// oldName is built in two parts so that this file does not match itself.
const oldName = "gonzb" + "d"

// allowedPaths are the files and folders (a trailing slash means a folder) that may
// keep the old name, each with the reason. Keep this list short.
var allowedPaths = []struct{ path, why string }{
	{"CHANGELOG.md", "past releases and the rename entry describe what was shipped under the old name"},
	{"docs/benchmarks/", "reports and raw data of past benchmark runs, kept as measured"},
	{"docs/upgrading-to-gonzo.md", "the upgrade guide names the old names it replaces"},
	{"cmd/gonzod/oldenv.go", "reports the environment variables of the old prefix that are set, and ignores them"},
	{"cmd/gonzod/oldenv_test.go", "tests that report"},
	{".procoder/", "the maintainers' tooling and backlog configuration, not part of the product"},
	// Temporary: a change to an npm manifest runs the dependency scan of the commit gate over
	// the whole repository, and it is blocked by an advisory in web-ext's dev tooling (domutils,
	// CVSS 7.5) that has no compatible fix yet. Remove these four entries, and rename the
	// packages, when it clears.
	{"web/package.json", "package name, see above"},
	{"web/package-lock.json", "package name, see above"},
	{"extension/package.json", "package name and description, see above"},
	{"extension/package-lock.json", "package name, see above"},
}

// backlogID matches the ids of the project tracker, whose project key is the old name.
var backlogID = regexp.MustCompile(`(?i)` + oldName + `-(?:ADR-)?(?:\d+|\*)`)

type hit struct {
	file string
	line int // 0 for a file name
	text string
}

func allowed(path string) bool {
	for _, a := range allowedPaths {
		if path == a.path || (strings.HasSuffix(a.path, "/") && strings.HasPrefix(path, a.path)) {
			return true
		}
	}
	return false
}

// scan returns the hits in one file's content, ignoring backlog ids.
func scan(path string, content []byte) []hit {
	var hits []hit
	if strings.Contains(strings.ToLower(path), oldName) {
		hits = append(hits, hit{file: path, text: "file name"})
	}
	if bytes.IndexByte(content, 0) >= 0 { // binary
		return hits
	}
	for i, l := range strings.Split(string(content), "\n") {
		if strings.Contains(strings.ToLower(backlogID.ReplaceAllString(l, "")), oldName) {
			hits = append(hits, hit{file: path, line: i + 1, text: strings.TrimSpace(l)})
		}
	}
	return hits
}

func trackedFiles() ([]string, error) {
	out, err := exec.Command("git", "ls-files", "-z").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	sort.Strings(files)
	return files, nil
}

func main() {
	files, err := trackedFiles()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var hits []hit
	for _, f := range files {
		if allowed(f) {
			continue
		}
		content, err := os.ReadFile(f) //nolint:gosec // tracked repository file
		if err != nil {
			if os.IsNotExist(err) { // deleted in the working tree
				continue
			}
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		hits = append(hits, scan(f, content)...)
	}
	for _, h := range hits {
		if h.line == 0 {
			fmt.Printf("%s: the %s carries the old name\n", h.file, h.text)
			continue
		}
		t := h.text
		if len(t) > 160 {
			t = t[:160] + "..."
		}
		fmt.Printf("%s:%d: %s\n", h.file, h.line, t)
	}
	if len(hits) > 0 {
		fmt.Printf("\nnamecheck: %d occurrence(s) of the old product name outside the allowlist (scripts/namecheck/main.go)\n", len(hits))
		os.Exit(1)
	}
	fmt.Printf("namecheck: ok (%d tracked files, %d allowlisted paths)\n", len(files), len(allowedPaths))
}
