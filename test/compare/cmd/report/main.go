// Command report turns the raw results of the comparative benchmark
// (test/compare, GONZBD-97) into docs/benchmarks/README.md.
//
//	go run ./test/compare/cmd/report            # write docs/benchmarks/README.md
//	go run ./test/compare/cmd/report -check     # fail if the file differs from the raw data
//
// It reads the newest dated directory under docs/benchmarks/results (or -dir)
// and the hand-written observations in docs/benchmarks/notes.md. It also writes
// the charts of the report, as static SVG, to <root>/charts/.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

func main() {
	root := flag.String("root", "docs/benchmarks", "benchmark documentation directory")
	dir := flag.String("dir", "", "results directory (default: the newest under <root>/results)")
	check := flag.Bool("check", false, "compare with the existing report instead of writing it")
	flag.Parse()
	if err := run(*root, *dir, *check); err != nil {
		fmt.Fprintln(os.Stderr, "report:", err)
		os.Exit(1)
	}
}

func run(root, dir string, check bool) error {
	if dir == "" {
		d, err := results.LatestDir(filepath.Join(root, "results"))
		if err != nil {
			return err
		}
		if d == "" {
			return fmt.Errorf("no results under %s", filepath.Join(root, "results"))
		}
		dir = d
	}
	runs, err := results.LoadDir(dir)
	if err != nil {
		return err
	}
	if len(runs) == 0 {
		return fmt.Errorf("no runs in %s", dir)
	}
	notes, _ := os.ReadFile(filepath.Join(root, "notes.md")) //nolint:gosec // documentation path
	out := results.Render(runs, dir, string(notes))
	path := filepath.Join(root, "README.md")
	charts := results.Charts(runs)
	chartDir := filepath.Join(root, "charts")
	if check {
		for _, ch := range charts {
			have, err := os.ReadFile(filepath.Join(chartDir, ch.File)) //nolint:gosec // documentation path
			if err != nil {
				return err
			}
			if string(have) != ch.SVG {
				return fmt.Errorf("%s does not match the raw data in %s; run `go run ./test/compare/cmd/report`", filepath.Join(chartDir, ch.File), dir)
			}
		}
		have, err := os.ReadFile(path) //nolint:gosec // documentation path
		if err != nil {
			return err
		}
		if !results.Same(string(have), out) {
			return fmt.Errorf("%s does not match the raw data in %s; run `go run ./test/compare/cmd/report`", path, dir)
		}
		return nil
	}
	if missing := results.Missing(runs); len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "report: warning: no result for %v\n", missing)
	}
	if err := os.MkdirAll(chartDir, 0o755); err != nil { //nolint:gosec // published documentation
		return err
	}
	for _, ch := range charts {
		if err := os.WriteFile(filepath.Join(chartDir, ch.File), []byte(ch.SVG), 0o644); err != nil { //nolint:gosec // published documentation
			return err
		}
	}
	return os.WriteFile(path, []byte(out), 0o644) //nolint:gosec // published documentation
}
