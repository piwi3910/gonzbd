// Command report turns the raw results of the comparative benchmark
// (test/compare, GONZBD-97) into docs/benchmarks/README.md.
//
//	go run ./test/compare/cmd/report            # write docs/benchmarks/README.md
//	go run ./test/compare/cmd/report -check     # fail if the file differs from the raw data
//
// It reads the newest dated directory under docs/benchmarks/results (or -dir)
// and the hand-written observations in docs/benchmarks/notes.md.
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
	if check {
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
	return os.WriteFile(path, []byte(out), 0o644) //nolint:gosec // published documentation
}
