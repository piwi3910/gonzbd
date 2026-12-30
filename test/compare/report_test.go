package compare

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/test/compare/results"
)

// minRuns is how many repetitions every scenario and client needs.
const minRuns = 3

// TestBenchmarkReportComplete (GONZBD-97.1, 97.3): the committed raw results
// cover every section 17 scenario for Gonzo, SABnzbd and NZBGet, each result
// carries its method, hardware and version metadata, and
// docs/benchmarks/README.md is exactly what the report generator makes of the
// raw data, so the published tables cannot drift from it.
func TestBenchmarkReportComplete(t *testing.T) {
	root := repoRoot(t)
	bench := filepath.Join(root, "docs", "benchmarks")
	dir, err := results.LatestDir(filepath.Join(bench, "results"))
	if err != nil || dir == "" {
		t.Fatalf("no raw results under docs/benchmarks/results/<date>/: %v", err)
	}
	runs, err := results.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range runs {
		if err := r.Validate(); err != nil {
			t.Errorf("%s: %v", r.File(), err)
		}
	}
	mainPage, err := results.MainPage(filepath.Join(bench, "results"))
	if err != nil {
		t.Fatal(err)
	}
	if missing := results.Missing(runs, mainPage.Omit...); len(missing) > 0 {
		t.Errorf("no result for scenario/client: %s", strings.Join(missing, ", "))
	}
	count := map[string]int{}
	for _, r := range runs {
		count[r.Scenario+"/"+r.Client]++
	}
	for _, s := range results.Scenarios {
		for _, c := range results.Clients {
			if n := count[s.ID+"/"+c]; n > 0 && n < minRuns {
				t.Errorf("%s/%s has %d run(s), want at least %d", s.ID, c, n, minRuns)
			}
		}
	}
	if len(results.Section17) == 0 {
		t.Fatal("no section 17 benchmarks defined")
	}
	for i, name := range results.Section17 {
		covered := false
		for _, s := range results.Scenarios {
			covered = covered || s.Section == i
		}
		if !covered {
			t.Errorf("section 17 benchmark %q has no scenario", name)
		}
	}

	readme, err := os.ReadFile(filepath.Join(bench, "README.md")) //nolint:gosec // repository file
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	notes, _ := os.ReadFile(filepath.Join(bench, "notes.md")) //nolint:gosec // repository file
	if want := results.RenderPage(runs, dir, string(notes), mainPage); !results.Same(string(readme), want) {
		t.Error("docs/benchmarks/README.md does not match the raw results; regenerate it with `go run ./test/compare/cmd/report`")
	}
	// the charts are drawn from the same raw data: the committed SVG files
	// are byte-identical to what the generator makes, and the README shows each
	charts := results.Charts(runs)
	if len(charts) == 0 {
		t.Error("the raw results produce no charts")
	}
	for _, ch := range charts {
		have, err := os.ReadFile(filepath.Join(bench, "charts", ch.File)) //nolint:gosec // repository file
		if err != nil {
			t.Errorf("chart %s: %v; regenerate with `go run ./test/compare/cmd/report`", ch.File, err)
			continue
		}
		if string(have) != ch.SVG {
			t.Errorf("docs/benchmarks/charts/%s does not match the raw results; regenerate with `go run ./test/compare/cmd/report`", ch.File)
		}
		if !strings.Contains(string(readme), "](charts/"+ch.File+")") {
			t.Errorf("docs/benchmarks/README.md does not embed charts/%s", ch.File)
		}
	}
	if files, _ := filepath.Glob(filepath.Join(bench, "charts", "*.svg")); len(files) != len(charts) {
		t.Errorf("docs/benchmarks/charts holds %d SVG files, the generator makes %d; remove the stale ones", len(files), len(charts))
	}
	for _, s := range results.Applicable(runs, mainPage.Omit...) {
		if !strings.Contains(string(readme), "`"+s.ID+"`") && !strings.Contains(string(readme), "id=\""+s.ID+"\"") {
			t.Errorf("report does not mention scenario %s", s.ID)
		}
	}
}

// TestSecondarySetsReported: every result set with a SET file (for example a
// run on real storage) is complete for the scenarios it did not omit, has its
// own page and charts that are exactly what the generator makes of the raw
// data, and is linked from README.md, which keeps reporting the main set.
func TestSecondarySetsReported(t *testing.T) {
	bench := filepath.Join(repoRoot(t), "docs", "benchmarks")
	dirs, sets, err := results.SecondarySets(filepath.Join(bench, "results"))
	if err != nil {
		t.Fatal(err)
	}
	readme, _ := os.ReadFile(filepath.Join(bench, "README.md")) //nolint:gosec // repository file
	mainDir, _ := results.LatestDir(filepath.Join(bench, "results"))
	for i, dir := range dirs {
		set := sets[i]
		if dir == mainDir {
			t.Errorf("%s is a secondary set but the main report is built from it", dir)
		}
		runs, err := results.LoadDir(dir)
		if err != nil || len(runs) == 0 {
			t.Errorf("%s: no runs: %v", dir, err)
			continue
		}
		for _, r := range runs {
			if err := r.Validate(); err != nil {
				t.Errorf("%s: %v", r.File(), err)
			}
		}
		if missing := results.Missing(runs, set.Omit...); len(missing) > 0 {
			t.Errorf("%s: no result for %s", dir, strings.Join(missing, ", "))
		}
		count := map[string]int{}
		for _, r := range runs {
			count[r.Scenario+"/"+r.Client]++
		}
		for k, n := range count {
			if n < minRuns {
				t.Errorf("%s: %s has %d run(s), want at least %d", dir, k, n, minRuns)
			}
		}
		page, err := os.ReadFile(filepath.Join(bench, set.Page)) //nolint:gosec // repository file
		if err != nil {
			t.Errorf("%s: %v", set.Page, err)
			continue
		}
		notes, _ := os.ReadFile(filepath.Join(bench, set.Notes)) //nolint:gosec // repository file
		p := results.SetPage(set)
		if want := results.RenderPage(runs, dir, string(notes), p); !results.Same(string(page), want) {
			t.Errorf("docs/benchmarks/%s does not match the raw results; regenerate it with `go run ./test/compare/cmd/report`", set.Page)
		}
		for _, ch := range results.Charts(runs) {
			have, err := os.ReadFile(filepath.Join(bench, p.ChartDir, ch.File)) //nolint:gosec // repository file
			if err != nil || string(have) != ch.SVG {
				t.Errorf("%s/%s is missing or does not match the raw results; regenerate with `go run ./test/compare/cmd/report`", p.ChartDir, ch.File)
			}
		}
		if !strings.Contains(string(readme), "]("+set.Page+")") {
			t.Errorf("docs/benchmarks/README.md does not link %s", set.Page)
		}
		for _, o := range set.Omit {
			if _, ok := count[o+"/gonzo"]; ok {
				t.Errorf("%s: scenario %s is listed as omitted but has results", dir, o)
			}
		}
	}
}

// TestSetFileIsSecondary: a directory with a SET file never counts as the
// newest main set, even when its name sorts last.
func TestSetFileIsSecondary(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"2026-01-01-main", "2026-02-01-other"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "2026-02-01-other", "SET"), []byte("page: other.md\nomit: a, b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := results.LatestDir(root)
	if err != nil || filepath.Base(got) != "2026-01-01-main" {
		t.Fatalf("LatestDir = %q, %v; want the directory without a SET file", got, err)
	}
	s, ok := results.ReadSet(filepath.Join(root, "2026-02-01-other"))
	if !ok || s.Page != "other.md" || s.Notes != "other-notes.md" || len(s.Omit) != 2 || s.Omit[1] != "b" {
		t.Fatalf("ReadSet = %+v, %v", s, ok)
	}
	if _, ok := results.ReadSet(filepath.Join(root, "2026-01-01-main")); ok {
		t.Fatal("a directory without a SET file read as a secondary set")
	}
}

// TestMissingResultsAreDetected: the completeness check actually fails when a
// client lacks a scenario or a run lacks its metadata.
func TestMissingResultsAreDetected(t *testing.T) {
	var runs []results.Run
	for _, s := range results.Scenarios {
		for _, c := range results.Clients {
			if s.ID == "healthy" && c == "nzbget" {
				continue
			}
			runs = append(runs, results.Run{Scenario: s.ID, Client: c, Run: 1})
		}
	}
	if got := results.Missing(runs); len(got) != 1 || got[0] != "healthy/nzbget" {
		t.Fatalf("Missing = %v, want [healthy/nzbget]", got)
	}
	if err := (results.Run{Scenario: "healthy", Client: "gonzo", Run: 1, Schema: results.SchemaVersion, Status: results.StatusOK}).Validate(); err == nil {
		t.Fatal("a run without method, hardware and version metadata validated")
	}
	good := results.Run{
		Schema: results.SchemaVersion, Scenario: "healthy", Client: "gonzo", Run: 1, Status: results.StatusOK,
		Method:     results.Method{Name: "m", Version: "v", Document: "d"},
		Hardware:   results.Hardware{Host: "h", CPUModel: "c", Cores: 1, RAMBytes: 1, Disk: "d", OS: "o"},
		Software:   results.Software{Docker: "d", FixturesImage: "f"},
		ClientInfo: results.ClientInfo{Version: "1", Image: "i", Digest: "d", Settings: map[string]string{"a": "b"}},
		Limits:     results.Limits{CPUs: 1, MemoryMiB: 1, Storage: "s"},
		Params:     results.Params{Seed: 1, Fingerprint: "f", Jobs: 1, Providers: []results.Provider{{Name: "p"}}},
		Load:       results.Load{Start: [3]float64{1, 1, 1}},
		StartedAt:  time.Now(), FinishedAt: time.Now(),
		Metrics: results.Metrics{WallSeconds: 1, DurableSeconds: 1.1, DownloadSeconds: 0.6}, Correctness: results.Correctness{Checked: 1},
	}
	if err := good.Validate(); err != nil {
		t.Fatalf("complete run rejected: %v", err)
	}
	bad := good
	bad.ClientInfo.Digest = ""
	if err := bad.Validate(); err == nil {
		t.Fatal("a run without the client digest validated")
	}
}

// ---- GONZBD-97.2: performance claims link to a measured run ----

// claimRE matches phrases that state or compare performance: comparatives,
// numeric rates, numeric "times" factors and resource comparisons.
var claimRE = regexp.MustCompile(`(?i)\b(faster|slower|fastest|slowest|quicker|speed-?ups?|outperform\w*|lighter|leaner)\b` +
	`|\b\d+(\.\d+)?\s?(x|×)\s+(faster|slower|less|more|fewer|lower|higher)\b` +
	`|\btimes\s+(as\s+)?(fast|slow|much|many|less|more)\b` +
	`|\b\d[\d.,]*\s?[KMG]i?B/s\b` +
	`|\b(less|lower|fewer|smaller|more|higher)\s+(cpu|memory|ram)\b` +
	`|\b(cpu|memory|ram)\b[^.\n]*\b\d+(\.\d+)?\s?%` +
	`|\bthroughput\b[^.\n]*\d|\d[^.\n]*\bthroughput\b`)

// benchLinkRE matches a link (or plain path) into the benchmark documentation.
var benchLinkRE = regexp.MustCompile(`(docs/)?benchmarks/`)

// inlineCodeRE matches a backtick code span, which names something rather than claims it.
var inlineCodeRE = regexp.MustCompile("`[^`]*`")

// whitelisted documents are measurements themselves (the spikes record what
// was measured and how) or the benchmark report.
func whitelisted(rel string) bool {
	return strings.HasPrefix(rel, "docs/spikes/") || strings.HasPrefix(rel, "docs/benchmarks/")
}

// unlinkedClaims returns the 1-based line numbers of claim phrases in text
// whose block (a paragraph, list item or table) holds no link to the
// benchmark documentation.
func unlinkedClaims(text string) []int {
	lines := strings.Split(text, "\n")
	var out []int
	start := 0
	flush := func(end int) {
		block := lines[start:end]
		hit := -1
		linked := false
		inFence := false
		for i, l := range block {
			if strings.HasPrefix(strings.TrimSpace(l), "```") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			// Inline code (a setting key such as `alt-speed-up`) is a name, not a claim.
			if hit < 0 && claimRE.MatchString(inlineCodeRE.ReplaceAllString(l, "")) {
				hit = start + i + 1
			}
			linked = linked || benchLinkRE.MatchString(l)
		}
		if hit > 0 && !linked {
			out = append(out, hit)
		}
	}
	for i, l := range lines {
		trim := strings.TrimSpace(l)
		newItem := strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") || strings.HasPrefix(trim, "#")
		if trim == "" || newItem {
			flush(i)
			start = i
			if trim == "" {
				start = i + 1
			}
		}
	}
	flush(len(lines))
	return out
}

// TestPerformanceClaimsLinked: every performance claim in README.md and the
// documents under docs/ links to the measured runs in docs/benchmarks/. The
// spike documents are measurements and the report is the measurement; both
// are exempt.
func TestPerformanceClaimsLinked(t *testing.T) {
	root := repoRoot(t)
	var files []string
	if _, err := os.Stat(filepath.Join(root, "README.md")); err == nil {
		files = append(files, "README.md")
	}
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".md") {
			rel, _ := filepath.Rel(root, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range files {
		if whitelisted(rel) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, rel)) //nolint:gosec // repository documents
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range unlinkedClaims(string(b)) {
			t.Errorf("%s:%d states a performance claim without a link to docs/benchmarks/ results", rel, n)
		}
	}
}

func TestUnlinkedClaimsScanner(t *testing.T) {
	cases := []struct {
		name, text string
		want       int
	}{
		{"plain", "Gonzo is faster than the rest.\n", 1},
		{"linked", "Gonzo is faster in [this run](docs/benchmarks/README.md#healthy).\n", 0},
		{"rate", "It reaches 900 MB/s.\n", 1},
		{"relative link", "It reaches 900 MB/s, see [the report](benchmarks/README.md).\n", 0},
		{"link in the next line of the same paragraph", "It is 3x faster\nthan before ([report](benchmarks/README.md)).\n", 0},
		{"other paragraph does not count", "It is slower.\n\nSee [report](benchmarks/README.md).\n", 1},
		{"list items are separate", "- faster\n- see [report](benchmarks/README.md)\n", 1},
		{"setting key in code is not a claim", "Maps `alt-speed-up` to the upload limit.\n", 0},
		{"claim outside the code span still counts", "`alt-speed-up` is faster.\n", 1},
		{"no claim", "Gonzo extracts RAR archives.\n", 0},
		{"memory comparison", "Uses less memory than SABnzbd.\n", 1},
		{"code fence ignored", "```\nfaster\n```\n", 0},
	}
	for _, c := range cases {
		if got := len(unlinkedClaims(c.text)); got != c.want {
			t.Errorf("%s: %d unlinked claims, want %d", c.name, got, c.want)
		}
	}
}

// TestMainSetFile: a SET file with "main: yes" keeps the directory the main
// report (README.md) and carries its title, intro and omitted scenarios.
func TestMainSetFile(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"2026-02-01-old", "2026-02-02-new"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	set := "main: yes\ntitle: T\nintro: I\nomit: a, b\n"
	if err := os.WriteFile(filepath.Join(root, "2026-02-02-new", "SET"), []byte(set), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := results.LatestDir(root)
	if err != nil || filepath.Base(got) != "2026-02-02-new" {
		t.Fatalf("LatestDir = %q, %v; want the main set directory", got, err)
	}
	if dirs, _, _ := results.SecondarySets(root); len(dirs) != 0 {
		t.Fatalf("a main set is listed as secondary: %v", dirs)
	}
	p, err := results.MainPage(root)
	if err != nil || p.Title != "T" || p.Intro != "I" || len(p.Omit) != 2 || len(p.Links) != 0 {
		t.Fatalf("MainPage = %+v, %v", p, err)
	}
}
