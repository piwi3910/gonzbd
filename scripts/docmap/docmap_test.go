package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	cases := []struct {
		glob, path string
		want       bool
	}{
		{"internal/config/**", "internal/config/config.go", true},
		{"internal/config/**", "internal/config/sub/x.go", true},
		{"internal/config/**", "internal/configx/x.go", false},
		{"internal/config/**", "internal/config", false},
		{"**/*_test.go", "internal/config/config_test.go", true},
		{"**/*_test.go", "config_test.go", true},
		{"**/*_test.go", "internal/config/config.go", false},
		{"web/src/*.tsx", "web/src/App.tsx", true},
		{"web/src/*.tsx", "web/src/queue/Row.tsx", false},
		{"api/openapi.yaml", "api/openapi.yaml", true},
		{"api/openapi.yaml", "api/openapiXyaml", false},
		{"Dockerfile", "Dockerfile", true},
		{"scripts/?.sh", "scripts/a.sh", true},
		{"scripts/?.sh", "scripts/ab.sh", false},
	}
	for _, c := range cases {
		if got := Match(c.glob, c.path); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.glob, c.path, got, c.want)
		}
	}
}

const testMap = `
exempt: ["**/*_test.go", "CHANGELOG.md"]
rules:
  - name: config
    code: [internal/config/**, web/src/settings/**]
    except: [web/src/settings/legacy/**]
    docs: [docs/configuration.md, docs/usage.md]
  - name: api
    code: [internal/api/**]
    docs: [docs/api.md]
`

func mustLoad(t *testing.T) *Map {
	t.Helper()
	m, err := Load([]byte(testMap))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCheckFlagsMissingDocs(t *testing.T) {
	needs := mustLoad(t).Check([]string{"internal/config/a.go", "internal/api/b.go", "docs/api.md"})
	if len(needs) != 2 {
		t.Fatalf("needs = %+v", needs)
	}
	if needs[0].Rule != "config" || needs[0].Satisfied {
		t.Errorf("config must be unsatisfied: %+v", needs[0])
	}
	if needs[1].Rule != "api" || !needs[1].Satisfied || needs[1].ChangedDoc != "docs/api.md" {
		t.Errorf("api must be satisfied by docs/api.md: %+v", needs[1])
	}
}

func TestCheckAnyMappedDocSatisfies(t *testing.T) {
	needs := mustLoad(t).Check([]string{"web/src/settings/Pane.tsx", "docs/usage.md"})
	if len(needs) != 1 || !needs[0].Satisfied {
		t.Fatalf("needs = %+v", needs)
	}
}

func TestCheckRulesAreIndependent(t *testing.T) {
	// the API page does not answer for the configuration rule
	needs := mustLoad(t).Check([]string{"internal/config/a.go", "docs/api.md"})
	if len(needs) != 1 || needs[0].Satisfied {
		t.Fatalf("needs = %+v", needs)
	}
}

func TestCheckExemptAndExcept(t *testing.T) {
	m := mustLoad(t)
	for _, f := range []string{
		"internal/config/config_test.go", // test only
		"CHANGELOG.md",                   // changelog only
		"web/src/settings/legacy/x.tsx",  // except
		"internal/unmapped/x.go",         // no rule
		"docs/api.md",                    // a doc is not code
	} {
		if needs := m.Check([]string{f}); len(needs) != 0 {
			t.Errorf("%s fired %+v", f, needs)
		}
	}
}

func TestWaiver(t *testing.T) {
	yes := map[string]string{
		"## Docs\n\nDocs: none — internal refactor, no behaviour change\n": "internal refactor, no behaviour change",
		"Docs: none - typo in a log line":                                  "typo in a log line",
		"docs: NONE -- tooling only\r\n":                                   "tooling only",
		"  Docs: none – dependency bump":                                   "dependency bump",
	}
	for body, reason := range yes {
		got, ok := Waiver(body)
		if !ok || got != reason {
			t.Errorf("Waiver(%q) = %q, %v; want %q", body, got, ok, reason)
		}
	}
	for _, body := range []string{
		"", "Docs: none", "Docs: none —", "Docs: none —   ", "Docs: updated usage.md",
		"<!-- Docs: none — reason -->", "We said Docs: none — reason inline",
	} {
		if r, ok := Waiver(body); ok {
			t.Errorf("Waiver(%q) = %q, want no waiver", body, r)
		}
	}
}

func TestWaiverIgnoresTheTemplate(t *testing.T) {
	data, err := os.ReadFile("../../.github/PULL_REQUEST_TEMPLATE.md")
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := Waiver(string(data)); ok {
		t.Errorf("the untouched template waives the check: %q", r)
	}
}

func TestLoadRejectsBadRule(t *testing.T) {
	if _, err := Load([]byte("rules:\n  - name: x\n    code: [a]\n")); err == nil {
		t.Error("a rule without docs must be rejected")
	}
	if _, err := Load([]byte("rulez: []\n")); err == nil {
		t.Error("an unknown key must be rejected")
	}
}

// repoFiles lists the files git knows, from the repository root.
func repoFiles(t *testing.T) (string, []string) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "ls-files")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("git is not available: %v", err)
	}
	return root, strings.Fields(string(out))
}

// TestRealMapIsCurrent keeps docs/doc-map.yml honest: every page exists, every code glob
// matches a file and every internal/ package is mapped or explicitly unmapped.
func TestRealMapIsCurrent(t *testing.T) {
	root, files := repoFiles(t)
	data, err := os.ReadFile(filepath.Join(root, "docs", "doc-map.yml")) //nolint:gosec // repository file
	if err != nil {
		t.Fatal(err)
	}
	m, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range m.Rules {
		for _, d := range r.Docs {
			if _, err := os.Stat(filepath.Join(root, d)); err != nil {
				t.Errorf("rule %q: doc page %s does not exist", r.Name, d)
			}
		}
		for _, g := range r.Code {
			found := false
			for _, f := range files {
				found = found || Match(g, f)
			}
			if !found {
				t.Errorf("rule %q: code glob %q matches no file", r.Name, g)
			}
		}
	}
	covered := func(pkg string) bool {
		for _, r := range m.Rules {
			if matchAny(r.Code, "internal/"+pkg+"/x.go") {
				return true
			}
		}
		_, ok := m.Unmapped[pkg]
		return ok
	}
	entries, err := os.ReadDir(filepath.Join(root, "internal"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() && !covered(e.Name()) {
			t.Errorf("internal/%s is in no doc-map rule: map it to its page or list it under unmapped with a reason", e.Name())
		}
	}
	for pkg, why := range m.Unmapped {
		if why == "" {
			t.Errorf("unmapped %s needs a reason", pkg)
		}
	}
}
