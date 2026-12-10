// Command gonzbd is the gonzbd Usenet downloader. The same binary also runs
// its post-processing worker modes (see GONZBD-ADR-3).
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/piwi3910/gonzbd/internal/buildinfo"
)

const usage = `usage: gonzbd <command> [flags]

commands:
  serve     run the downloader, web UI and APIs
  repair    PAR2 repair worker (started by gonzbd itself)
  extract   archive extraction worker (started by gonzbd itself)
  bench     benchmark the download engine against synthetic servers
  version   print the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, buildinfo.Version)
		return 0
	case "serve":
		return serve(args[1:], stderr)
	case "bench":
		return benchCmd(args[1:], stdout, stderr)
	case "repair", "extract":
		fmt.Fprintf(stderr, "gonzbd %s: not implemented yet\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "gonzbd: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
