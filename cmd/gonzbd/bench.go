package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/piwi3910/gonzbd/internal/bench"
)

const benchUsage = `usage: gonzbd bench [flags]

Runs the real download engine against synthetic NNTP servers over loopback and
reports decoded and network throughput, CPU time, peak RSS and allocations.
It measures gonzbd against a local synthetic server; it is not a provider
benchmark. Scenarios: healthy, many-small, few-huge, missing-fallback,
high-latency, par2-repair and rar. par2-repair downloads a PAR2-protected
release with -missing of its articles absent, then verifies and repairs it
in-process with the best GF(2^16) kernel (repair time, CPU and peak RSS are
reported apart from the download, which here is a plain pool+decode+write loop
because the engine does not hand off to PAR2 yet). rar downloads copies of the
RAR fixtures (-files sets) and extracts them in-process. obfuscated-rar needs
M2; slow-storage is a healthy run with -dir on a slow volume).

flags:
`

// benchCmd runs `gonzbd bench`.
func benchCmd(args []string, stdout, stderr io.Writer) int {
	// The scenario sets the defaults of every other flag, so find it first.
	scenario := "healthy"
	for i, a := range args {
		if v, ok := strings.CutPrefix(strings.TrimLeft(a, "-"), "scenario="); ok && strings.HasPrefix(a, "-") {
			scenario = v
		} else if strings.TrimLeft(a, "-") == "scenario" && strings.HasPrefix(a, "-") && i+1 < len(args) {
			scenario = args[i+1]
		}
	}
	p := bench.Preset(scenario)

	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, benchUsage); fs.PrintDefaults() }
	fs.String("scenario", scenario, "scenario preset (sets the defaults of the flags below)")
	size := fs.String("size", bench.FormatSize(p.Size), "total payload size (e.g. 1GiB, 512MiB, 100MB)")
	fs.IntVar(&p.Files, "files", p.Files, "files in the release")
	fs.IntVar(&p.Servers, "servers", p.Servers, "server entries (with -missing the first is lossy, the rest are complete fallbacks)")
	fs.IntVar(&p.Conns, "conns", p.Conns, "connection ceiling per server")
	fs.IntVar(&p.Depth, "depth", p.Depth, "NNTP pipeline depth per connection")
	fs.DurationVar(&p.Latency, "latency", p.Latency, "server response latency (round trip)")
	mem := fs.String("membudget", "256MiB", "engine memory budget")
	fs.StringVar(&p.Dir, "dir", "", "directory for the run's store and download (default: system temp dir)")
	asJSON := fs.Bool("json", false, "print the result as JSON")
	fs.Float64Var(&p.MissingRatio, "missing", p.MissingRatio, "fraction of articles the primary server lacks (needs -servers 2)")
	fs.IntVar(&p.ServerConns, "servercap", 0, "server-side connection cap per server (0 = none)")
	fs.IntVar(&p.BytesPerSec, "connbps", 0, "server-side send rate cap per connection in bytes/s (0 = none)")
	fs.IntVar(&p.ArticleSize, "articlesize", 0, "payload bytes per article (0 = 384000)")
	fs.Int64Var(&p.Seed, "seed", p.Seed, "corpus seed")
	fs.IntVar(&p.MaxActiveJobs, "jobs", 0, "engine MaxActiveJobs (0 = engine default)")
	fs.DurationVar(&p.CheckpointInterval, "ckpt-interval", 0, "engine CheckpointInterval (0 = engine default)")
	fs.IntVar(&p.CheckpointBatch, "ckpt-batch", 0, "engine CheckpointBatch (0 = engine default)")
	fs.Int64Var(&p.CheckpointBytes, "ckpt-bytes", 0, "engine CheckpointBytes: data written between two fsyncs of a job (0 = engine default, 64 MiB)")
	fs.DurationVar(&p.FsyncLag, "fsync-lag", 0, "engine FsyncLag: a finished segment waits this long before a checkpoint records it (0 = engine default, 5s; negative = off)")
	fs.Int64Var(&p.FsyncLagBytes, "fsync-lag-bytes", 0, "engine FsyncLagBytes: bound of the unrecorded data (0 = engine default, 512 MiB)")
	fs.Int64Var(&p.DirtyBytes, "dirty-bytes", 0, "engine DirtyBytes: unrecorded data at which writers wait (0 = derived from the memory the file system may hold dirty, negative = the fixed 640 MiB)")
	fs.BoolVar(&p.NoMetrics, "no-metrics", false, "turn telemetry collection off (baseline of the GONZBD-81.2 overhead measurement)")
	fs.DurationVar(&p.MetricsInterval, "metrics-interval", 0, "sampler and scrape cadence while collecting (0 = 2s, the production default)")
	fs.BoolVar(&p.Verify, "verify", p.Verify, "compare the published files with the release (outside the measurement)")
	fs.BoolVar(&p.InProcess, "inproc", false, "serve from this process; its CPU and corpus then count in the figures")
	fs.IntVar(&p.RecoveryPercent, "recovery", 0, "par2-repair: PAR2 recovery data in percent of the slices (0 = 3x -missing plus 2)")
	fs.IntVar(&p.SliceSize, "slicesize", 0, "par2-repair: PAR2 slice size in bytes (0 = 256KiB)")
	fs.StringVar(&p.Kernel, "kernel", "best", "par2-repair: GF(2^16) kernel: best, reference (gf16 reference) or par2ref (log tables)")
	fs.StringVar(&p.FixtureDir, "fixtures", "testdata/archives", "rar: directory with the RAR fixtures")
	fs.BoolVar(&p.KeepDir, "keep", false, "keep the run directory; par2-repair also keeps the damaged set in damaged/ and prints the path")
	childRepair := fs.Bool("child-repair", false, "internal: run as the PAR2 repair process")
	repairDir := fs.String("repair-dir", "", "internal: directory of the set -child-repair repairs")
	childServer := fs.Bool("child-server", false, "internal: run as the synthetic server process")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *childServer {
		if err := bench.ServeChild(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(stderr, "gonzbd bench:", err)
			return 1
		}
		return 0
	}
	if *childRepair {
		if err := bench.RepairChild(*repairDir, p.Kernel, stdout); err != nil {
			fmt.Fprintln(stderr, "gonzbd bench:", err)
			return 1
		}
		return 0
	}
	sz, err := parseSize(*size)
	if err != nil {
		fmt.Fprintln(stderr, "gonzbd bench: -size:", err)
		return 2
	}
	p.Size = sz
	if p.MemBudget, err = parseSize(*mem); err != nil {
		fmt.Fprintln(stderr, "gonzbd bench: -membudget:", err)
		return 2
	}
	if !p.InProcess {
		exe, err := os.Executable()
		if err != nil {
			fmt.Fprintln(stderr, "gonzbd bench:", err)
			return 1
		}
		p.ChildCmd = []string{exe, "bench", "-child-server"}
		p.RepairCmd = []string{exe, "bench"}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	res, err := bench.Run(ctx, p)
	if err != nil {
		fmt.Fprintln(stderr, "gonzbd bench:", err)
		return 1
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintln(stderr, "gonzbd bench:", err)
			return 1
		}
		return 0
	}
	fmt.Fprint(stdout, bench.Human(res))
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, bench.BenchLine(res))
	return 0
}

// parseSize reads "1GiB", "512MiB", "100MB", "64K" or a plain byte count.
func parseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)
	units := []struct {
		suffix string
		mult   int64
	}{
		{"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10},
		{"GB", 1e9}, {"MB", 1e6}, {"KB", 1e3},
		{"G", 1 << 30}, {"M", 1 << 20}, {"K", 1 << 10}, {"B", 1},
	}
	mult := int64(1)
	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			s, mult = strings.TrimSuffix(s, u.suffix), u.mult
			break
		}
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f < 0 {
		return 0, fmt.Errorf("invalid size %q", s)
	}
	return int64(f * float64(mult)), nil
}
