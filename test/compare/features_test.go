package compare

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// featureFile is docs/features.yml: every shipped feature family, the page that documents it
// and the phrase the front pages carry for it.
type featureFile struct {
	Features []struct {
		Name     string   `yaml:"name"`
		Doc      string   `yaml:"doc"`
		Keywords []string `yaml:"keywords"`
		Mention  string   `yaml:"mention"`
		Readme   bool     `yaml:"readme"`
	} `yaml:"features"`
}

// TestFeatureFamilies keeps the front pages and the feature pages from drifting from what
// ships: every family in docs/features.yml has an existing page that carries its keywords,
// docs/index.md names it and, when the family is marked readme, README.md does too.
// Matching is case-insensitive and ignores nothing else; flip `readme` to true in
// docs/features.yml when the README gains a family, so it cannot lose it again.
func TestFeatureFamilies(t *testing.T) {
	root := repoRoot(t)
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // repository file
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		return strings.ToLower(string(b))
	}
	var ff featureFile
	dec := yaml.NewDecoder(strings.NewReader(read("docs/features.yml")))
	dec.KnownFields(true)
	if err := dec.Decode(&ff); err != nil {
		t.Fatalf("docs/features.yml: %v", err)
	}
	if len(ff.Features) == 0 {
		t.Fatal("docs/features.yml lists no feature family")
	}
	index, readme := read("docs/index.md"), read("README.md")
	seen := map[string]bool{}
	for _, f := range ff.Features {
		if f.Name == "" || f.Doc == "" || len(f.Keywords) == 0 || f.Mention == "" {
			t.Errorf("feature %q needs a name, doc, keywords and mention", f.Name)
			continue
		}
		if seen[f.Name] {
			t.Errorf("feature %q is listed twice", f.Name)
		}
		seen[f.Name] = true
		page := read(f.Doc)
		for _, k := range f.Keywords {
			if !strings.Contains(page, strings.ToLower(k)) {
				t.Errorf("%s: %s does not mention %q", f.Name, f.Doc, k)
			}
		}
		mention := strings.ToLower(f.Mention)
		if !strings.Contains(index, mention) {
			t.Errorf("%s: docs/index.md does not mention %q", f.Name, f.Mention)
		}
		if f.Readme && !strings.Contains(readme, mention) {
			t.Errorf("%s: README.md does not mention %q", f.Name, f.Mention)
		}
	}
}
