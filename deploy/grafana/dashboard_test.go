package grafana

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestGrafanaDashboardMetricsExist (GONZBD-150): the dashboard that ships in
// the repo is valid Grafana JSON and every gonzbd_ metric its queries use is
// one /metrics exposes, with histogram series (_bucket, _sum, _count) only on
// histograms and a bare name only on counters and gauges.
// Fails if: a panel queries a metric that was renamed or never existed, a
// histogram is queried without its _bucket suffix, or a gauge is queried with
// one.
func TestGrafanaDashboardMetricsExist(t *testing.T) {
	var dash struct {
		Title  string `json:"title"`
		UID    string `json:"uid"`
		Panels []struct {
			Title   string `json:"title"`
			Targets []struct {
				Expr string `json:"expr"`
			} `json:"targets"`
		} `json:"panels"`
	}
	if err := json.Unmarshal(Dashboard, &dash); err != nil {
		t.Fatalf("dashboard is not JSON: %v", err)
	}
	if dash.Title == "" || dash.UID == "" || len(dash.Panels) < 10 {
		t.Fatalf("dashboard looks empty: title %q uid %q panels %d", dash.Title, dash.UID, len(dash.Panels))
	}

	names, hist := metricNames(t)
	lit := regexp.MustCompile(`gonzbd_[a-z0-9_]+`)
	used := 0
	for _, p := range dash.Panels {
		if len(p.Targets) == 0 {
			t.Errorf("panel %q has no query", p.Title)
		}
		for _, tg := range p.Targets {
			for _, tok := range lit.FindAllString(tg.Expr, -1) {
				used++
				base, suffixed := tok, false
				for _, s := range []string{"_bucket", "_sum", "_count"} {
					if b, ok := strings.CutSuffix(tok, s); ok && hist[b] {
						base, suffixed = b, true
					}
				}
				switch {
				case !names[base]:
					t.Errorf("panel %q queries %s, which /metrics does not expose", p.Title, tok)
				case hist[base] && !suffixed:
					t.Errorf("panel %q queries the histogram %s without _bucket, _sum or _count", p.Title, tok)
				}
			}
		}
	}
	if used < 20 {
		t.Errorf("only %d metric references found; is the dashboard using the metrics?", used)
	}
}

// metricNames reads the metric names the code defines (the Name constants of
// internal/metrics) and which of them are histograms.
func metricNames(t *testing.T) (names, hist map[string]bool) {
	t.Helper()
	root := filepath.Join("..", "..", "internal", "metrics") // includes collect/
	consts := map[string]string{}                            // constant -> metric name
	decl := regexp.MustCompile(`(Name\w+)\s*=\s*"(gonzbd_[a-z0-9_]+)"`)
	use := regexp.MustCompile(`(?:HistogramFamily|NewHistVec|NewHistogram)\((?:metrics\.)?(Name\w+)|fam\((?:metrics\.)?(Name\w+),[^\n]*KindHistogram`)
	var histConsts []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		b, err := os.ReadFile(path) //nolint:gosec // repository source
		if err != nil {
			return err
		}
		for _, m := range decl.FindAllStringSubmatch(string(b), -1) {
			consts[m[1]] = m[2]
		}
		for _, m := range use.FindAllStringSubmatch(string(b), -1) {
			histConsts = append(histConsts, m[1]+m[2])
		}
		return nil
	})
	if err != nil || len(consts) < 40 {
		t.Fatalf("could not read the metric names: %v (%d found)", err, len(consts))
	}
	names, hist = map[string]bool{}, map[string]bool{}
	for _, n := range consts {
		names[n] = true
	}
	for _, c := range histConsts {
		if n, ok := consts[c]; ok {
			hist[n] = true
		}
	}
	if len(hist) < 6 {
		t.Fatalf("found only %d histograms; the source scan is broken", len(hist))
	}
	return names, hist
}
