// Command matrix renders docs/compatibility-matrix.md from the results file
// that TestArrIntegration writes.
//
//	go run ./test/arr/cmd/matrix -in test/arr/out/results.json -out docs/compatibility-matrix.md
//
// A missing input renders the matrix with every supported mode as not
// exercised.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"github.com/piwi3910/gonzbd/test/arr/results"
)

func main() {
	in := flag.String("in", "test/arr/out/results.json", "results JSON written by TestArrIntegration")
	out := flag.String("out", "docs/compatibility-matrix.md", "matrix to write")
	flag.Parse()
	run, err := results.Load(*in)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "matrix:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, []byte(results.Render(run)), 0o644); err != nil { //nolint:gosec // documentation file
		fmt.Fprintln(os.Stderr, "matrix:", err)
		os.Exit(1)
	}
}
