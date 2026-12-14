// Command gonzbd is the gonzbd Usenet downloader. The same binary also runs
// its post-processing worker modes (see GONZBD-ADR-3).
package main

import (
	"fmt"
	"io"
	"os"
	_ "time/tzdata" // zoneinfo for the distroless image, which carries none

	"github.com/piwi3910/gonzbd/internal/buildinfo"
)

const usage = `usage: gonzbd <command> [flags]

commands:
  serve     run the downloader, web UI and APIs
  repair    PAR2 repair worker (started by gonzbd itself)
  extract   archive extraction worker (started by gonzbd itself)
  backup    write a backup archive (online via -url, or offline)
  restore   restore a backup archive into the state directory (offline)
  healthcheck  probe the local instance (exit 0 when ready); used by the image HEALTHCHECK
  reset-password  set a new password for an admin (the way back in when locked out)
  plugin    make keys, pack and sign plugin packages (see docs/plugins.md)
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
	case "backup":
		return backupCmd(args[1:], stdout, stderr)
	case "restore":
		return restoreCmd(args[1:], stdout, stderr)
	case "reset-password":
		return resetPasswordCmd(args[1:], os.Stdin, stdout, stderr)
	case "healthcheck":
		return healthcheckCmd(args[1:], stdout, stderr)
	case "plugin":
		return pluginCmd(args[1:], stdout, stderr)
	case "bench":
		return benchCmd(args[1:], stdout, stderr)
	case "repair", "extract":
		return workerCmd(args[0], args[1:], os.Stdin, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "gonzbd: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
